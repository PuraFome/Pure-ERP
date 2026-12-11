CREATE TABLE sale_returns (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  sale_id UUID NOT NULL,
  cash_session_id UUID NOT NULL,
  status STRING NOT NULL CHECK (status IN ('completed', 'refund_pending', 'refunded')),
  reason STRING NOT NULL CHECK (length(reason) BETWEEN 3 AND 500),
  idempotency_key UUID NOT NULL,
  request_fingerprint BYTES NOT NULL,
  requested_refund_minor INT8 NOT NULL DEFAULT 0 CHECK (requested_refund_minor >= 0),
  refund_amount_minor INT8 NOT NULL DEFAULT 0 CHECK (refund_amount_minor >= 0),
  refund_method STRING NULL CHECK (refund_method IS NULL OR refund_method IN ('cash', 'card', 'pix', 'other')),
  refund_reference STRING NULL,
  actor_user_id UUID NOT NULL,
  approved_by UUID NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  refunded_at TIMESTAMPTZ NULL,
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  FOREIGN KEY (tenant_id, sale_id) REFERENCES sales (tenant_id, id),
  FOREIGN KEY (tenant_id, cash_session_id) REFERENCES cash_sessions (tenant_id, id),
  FOREIGN KEY (tenant_id, actor_user_id) REFERENCES tenant_memberships (tenant_id, user_id),
  FOREIGN KEY (tenant_id, approved_by) REFERENCES tenant_memberships (tenant_id, user_id)
);
CREATE INDEX sale_returns_sale_idx ON sale_returns (tenant_id, sale_id, created_at DESC, id);

CREATE TABLE sale_return_items (
  tenant_id UUID NOT NULL,
  sale_return_id UUID NOT NULL,
  sale_id UUID NOT NULL,
  product_id UUID NOT NULL,
  sku STRING NOT NULL,
  product_name STRING NOT NULL,
  quantity_returned INT8 NOT NULL CHECK (quantity_returned > 0),
  quantity_restockable INT8 NOT NULL CHECK (quantity_restockable >= 0 AND quantity_restockable <= quantity_returned),
  quantity_discarded INT8 NOT NULL CHECK (quantity_discarded >= 0 AND quantity_discarded <= quantity_returned),
  PRIMARY KEY (tenant_id, sale_return_id, product_id),
  CHECK (quantity_restockable + quantity_discarded = quantity_returned),
  FOREIGN KEY (tenant_id, sale_return_id) REFERENCES sale_returns (tenant_id, id),
  FOREIGN KEY (tenant_id, sale_id, product_id) REFERENCES sale_items (tenant_id, sale_id, product_id)
);

CREATE TABLE payment_records (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  sale_id UUID NOT NULL,
  sale_return_id UUID NULL,
  cash_session_id UUID NOT NULL,
  direction STRING NOT NULL CHECK (direction IN ('collection', 'refund')),
  method STRING NOT NULL CHECK (method IN ('cash', 'card', 'pix', 'other')),
  amount_minor INT8 NOT NULL CHECK ((direction = 'collection' AND amount_minor >= 0) OR (direction = 'refund' AND amount_minor > 0)),
  currency_code_snapshot STRING NOT NULL CHECK (length(currency_code_snapshot) = 3),
  recorded_by UUID NOT NULL,
  reference STRING NULL CHECK (reference IS NULL OR length(reference) <= 200),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CHECK ((direction = 'collection' AND sale_return_id IS NULL) OR (direction = 'refund' AND sale_return_id IS NOT NULL)),
  FOREIGN KEY (tenant_id, sale_id) REFERENCES sales (tenant_id, id),
  FOREIGN KEY (tenant_id, sale_return_id) REFERENCES sale_returns (tenant_id, id),
  FOREIGN KEY (tenant_id, cash_session_id) REFERENCES cash_sessions (tenant_id, id),
  FOREIGN KEY (tenant_id, recorded_by) REFERENCES tenant_memberships (tenant_id, user_id)
);
CREATE UNIQUE INDEX payment_records_return_idx ON payment_records (tenant_id, sale_return_id) WHERE sale_return_id IS NOT NULL;

INSERT INTO payment_records (tenant_id,sale_id,cash_session_id,direction,method,amount_minor,currency_code_snapshot,recorded_by)
SELECT sp.tenant_id,sp.sale_id,s.session_id,'collection',sp.method,sp.amount_minor,s.currency_code,s.actor_user_id
FROM sale_payments sp
JOIN sales s ON s.tenant_id=sp.tenant_id AND s.id=sp.sale_id;

ALTER TABLE sale_returns ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_returns FORCE ROW LEVEL SECURITY;
CREATE POLICY sale_returns_isolation ON sale_returns
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
ALTER TABLE sale_return_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_return_items FORCE ROW LEVEL SECURITY;
CREATE POLICY sale_return_items_isolation ON sale_return_items
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
ALTER TABLE payment_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_records FORCE ROW LEVEL SECURITY;
CREATE POLICY payment_records_isolation ON payment_records
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT, UPDATE ON TABLE sale_returns TO runtime;
GRANT SELECT, INSERT ON TABLE sale_return_items, payment_records TO runtime;
GRANT UPDATE ON TABLE stock_balances, cash_sessions TO runtime;
GRANT INSERT ON TABLE stock_movements, audit_events TO runtime;
