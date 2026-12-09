package sales

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
)

const cashRequestColumns = `id::STRING, session_id::STRING, movement_type, amount, reason, requested_by::STRING, status, decided_by::STRING, created_at, decided_at`

func scanCashRequest(row cashSessionScanner) (CashMovementRequestRecord, error) {
	var record CashMovementRequestRecord
	var kind string
	var decidedBy *string
	err := row.Scan(&record.ID, &record.SessionID, &kind, &record.Amount, &record.Reason, &record.RequestedBy, &record.Status, &decidedBy, &record.CreatedAt, &record.DecidedAt)
	if decidedBy != nil {
		record.DecidedBy = *decidedBy
	}
	record.Kind = CashMovementKind(kind)
	return record, err
}

func (s cashSessionDB) Request(ctx context.Context, tenantID tenant.ID, actorID, sessionID string, kind CashMovementKind, amount int64, reason, key string) (CashMovementRequestRecord, bool, error) {
	var record CashMovementRequestRecord
	var replayed bool
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		prior, err := scanCashRequest(tx.QueryRow(ctx, `SELECT `+cashRequestColumns+` FROM cash_movement_requests WHERE tenant_id = $1 AND idempotency_key = $2`, string(tenantID), key))
		if err == nil {
			if prior.SessionID != sessionID || prior.Kind != kind || prior.Amount != amount || prior.Reason != reason || prior.RequestedBy != actorID {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada em outra solicitação"))
			}
			record, replayed = prior, true
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var closedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT closed_at FROM cash_sessions WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(tenantID), sessionID).Scan(&closedAt); err != nil {
			return err
		}
		if closedAt != nil {
			return ErrCashSessionClosed
		}
		record, err = scanCashRequest(tx.QueryRow(ctx, `INSERT INTO cash_movement_requests (tenant_id, session_id, movement_type, amount, reason, idempotency_key, requested_by) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+cashRequestColumns, string(tenantID), sessionID, string(kind), amount, reason, key, actorID))
		return err
	})
	return record, replayed, err
}

func (s cashSessionDB) ListRequests(ctx context.Context, tenantID tenant.ID, sessionID, actorID string, admin bool) ([]CashMovementRequestRecord, error) {
	records := []CashMovementRequestRecord{}
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		records = records[:0]
		rows, err := tx.Query(ctx, `SELECT `+cashRequestColumns+` FROM cash_movement_requests WHERE tenant_id = $1 AND session_id = $2 AND ($3 OR requested_by = $4) ORDER BY (status = 'pending') DESC, created_at DESC, id DESC`, string(tenantID), sessionID, admin, actorID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			record, err := scanCashRequest(rows)
			if err != nil {
				return err
			}
			records = append(records, record)
		}
		return rows.Err()
	})
	return records, err
}

func (s cashSessionDB) Decide(ctx context.Context, tenantID tenant.ID, actorID, requestID string, approve bool, key string) (CashMovementRequestRecord, *CashMovementRecord, bool, error) {
	var record CashMovementRequestRecord
	var movement *CashMovementRecord
	var replayed bool
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var sessionID string
		if err := tx.QueryRow(ctx, `SELECT session_id::STRING FROM cash_movement_requests WHERE tenant_id = $1 AND id = $2`, string(tenantID), requestID).Scan(&sessionID); err != nil {
			return err
		}
		var session CashSession
		var closedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT opening_float, cash_sales, cash_refunds, closed_at FROM cash_sessions WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(tenantID), sessionID).Scan(&session.OpeningFloat, &session.CashSales, &session.CashRefunds, &closedAt); err != nil {
			return err
		}
		var decisionKey, movementID *string
		var err error
		record, err = scanCashRequest(tx.QueryRow(ctx, `SELECT `+cashRequestColumns+` FROM cash_movement_requests WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(tenantID), requestID))
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT decision_key::STRING, movement_id::STRING FROM cash_movement_requests WHERE tenant_id = $1 AND id = $2`, string(tenantID), requestID).Scan(&decisionKey, &movementID); err != nil {
			return err
		}
		if record.Status != "pending" {
			if decisionKey == nil || *decisionKey != key || (record.Status == "approved") != approve {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("solicitação já decidida"))
			}
			replayed = true
			if movementID != nil {
				movement, err = scanDecisionMovement(ctx, tx, tenantID, *movementID)
				return err
			}
			return nil
		}
		if closedAt != nil {
			return ErrCashSessionClosed
		}
		if approve {
			if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount) FILTER (WHERE movement_type = 'supply'), 0)::INT8, COALESCE(sum(amount) FILTER (WHERE movement_type = 'withdrawal'), 0)::INT8 FROM cash_movements WHERE tenant_id = $1 AND session_id = $2`, string(tenantID), sessionID).Scan(&session.Supplies, &session.Withdrawals); err != nil {
				return err
			}
			updated, err := ApplyCashMovement(session, record.Kind, record.Amount, record.Reason, true, true)
			if err != nil {
				return err
			}
			expected, err := ExpectedCash(updated)
			if err != nil {
				return err
			}
			var created CashMovementRecord
			if err := tx.QueryRow(ctx, `INSERT INTO cash_movements (tenant_id, session_id, movement_type, amount, reason, idempotency_key, actor_user_id, expected_cash_after) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id::STRING, created_at`, string(tenantID), sessionID, string(record.Kind), record.Amount, record.Reason, key, actorID, expected).Scan(&created.ID, &created.CreatedAt); err != nil {
				return err
			}
			created.SessionID, created.Kind, created.Amount, created.Reason, created.IdempotencyKey, created.ActorUserID = sessionID, record.Kind, record.Amount, record.Reason, key, actorID
			movement = &created
			movementID = &created.ID
		}
		status := "rejected"
		if approve {
			status = "approved"
		}
		record, err = scanCashRequest(tx.QueryRow(ctx, `UPDATE cash_movement_requests SET status = $3, decided_by = $4, decision_key = $5, decided_at = now(), movement_id = $6 WHERE tenant_id = $1 AND id = $2 AND status = 'pending' RETURNING `+cashRequestColumns, string(tenantID), requestID, status, actorID, key, movementID))
		return err
	})
	return record, movement, replayed, err
}

func scanDecisionMovement(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, id string) (*CashMovementRecord, error) {
	var record CashMovementRecord
	var kind string
	err := tx.QueryRow(ctx, `SELECT id::STRING, session_id::STRING, movement_type, amount, reason, idempotency_key::STRING, actor_user_id::STRING, created_at FROM cash_movements WHERE tenant_id = $1 AND id = $2`, string(tenantID), id).Scan(&record.ID, &record.SessionID, &kind, &record.Amount, &record.Reason, &record.IdempotencyKey, &record.ActorUserID, &record.CreatedAt)
	record.Kind = CashMovementKind(kind)
	return &record, err
}
