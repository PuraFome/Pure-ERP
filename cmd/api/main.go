package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/catalog"
	"github.com/PuraFome/Pure-ERP/internal/fiscalprofile"
	"github.com/PuraFome/Pure-ERP/internal/inventory"
	"github.com/PuraFome/Pure-ERP/internal/ratelimit"
	"github.com/PuraFome/Pure-ERP/internal/reports"
	"github.com/PuraFome/Pure-ERP/internal/sales"
	"github.com/PuraFome/Pure-ERP/internal/security"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5/pgxpool"
)

type databasePinger interface {
	Ping(context.Context) error
}

type healthService struct {
	db databasePinger
}

func (s healthService) Check(ctx context.Context, _ *connect.Request[stockv1.CheckRequest]) (*connect.Response[stockv1.CheckResponse], error) {
	if !s.databaseReady(ctx) {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("service unavailable"))
	}
	return connect.NewResponse(&stockv1.CheckResponse{Status: "healthy"}), nil
}

func (s healthService) databaseReady(ctx context.Context) bool {
	if s.db == nil {
		return false
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.db.Ping(pingCtx) == nil
}

func (s healthService) readyz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if !s.databaseReady(r.Context()) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready\n"))
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	publicOrigin := os.Getenv("PUBLIC_ORIGIN")
	if publicOrigin == "" {
		logger.Fatal("PUBLIC_ORIGIN é obrigatório para validar origens CSRF")
	}
	trustedProxyCIDRs, err := security.ParseTrustedProxyCIDRs(os.Getenv("TRUSTED_PROXY_CIDRS"))
	if err != nil {
		logger.Fatal("TRUSTED_PROXY_CIDRS inválida")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		logger.Fatal("DATABASE_URL é obrigatório")
	}
	mfaKey, err := auth.EncryptionKeyFromEnv(os.Getenv("MFA_ENCRYPTION_KEY"))
	if err != nil {
		logger.Fatal(err)
	}
	sessionConfig, err := auth.SessionConfigFromEnv()
	if err != nil {
		logger.Fatal(err)
	}
	dbConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		logger.Fatalf("DATABASE_URL inválida: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), dbConfig)
	if err != nil {
		logger.Fatalf("não foi possível abrir o banco: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatalf("não foi possível conectar ao banco: %v", err)
	}
	identity, err := auth.NewIdentityService(pool, mfaKey, sessionConfig, logger)
	if err != nil {
		logger.Fatalf("não foi possível inicializar autenticação: %v", err)
	}
	mux := http.NewServeMux()
	health := healthService{db: pool}
	mux.Handle(stockv1connect.NewHealthServiceHandler(health))
	mux.Handle(stockv1connect.NewIdentityServiceHandler(identity))
	fiscalProfileService := fiscalprofile.NewService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewFiscalProfileServiceHandler(fiscalProfileService))
	privacyService := catalog.NewPrivacyService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewPrivacyServiceHandler(privacyService))
	catalogService := catalog.NewService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewCatalogServiceHandler(catalogService))
	publicCatalogService := catalog.NewPublicService(pool, tenant.Wrap(pool))
	publicCatalogService.SetTrustedProxyCIDRs(trustedProxyCIDRs)
	mux.HandleFunc("GET /public/catalog/{slug}", publicCatalogService.ServeCatalog)
	mux.HandleFunc("POST /public/catalog/{slug}/requests", publicCatalogService.SubmitCatalogRequest)
	mux.HandleFunc("GET /public/catalog/{slug}/images/{filename}", publicCatalogService.ServeCatalogImage)
	inventoryService := inventory.NewService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewInventoryServiceHandler(inventoryService))
	cashRegisterService := sales.NewCashRegisterService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewCashRegisterServiceHandler(cashRegisterService))
	cashSessionService := sales.NewCashSessionService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewCashSessionServiceHandler(cashSessionService))
	saleService := sales.NewSaleService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewSalesServiceHandler(saleService))
	reportsService := reports.NewService(identity, tenant.Wrap(pool))
	mux.Handle(stockv1connect.NewReportsServiceHandler(reportsService))
	mux.HandleFunc("GET /reports/csv/{dataset}", reportsService.ExportCSV)
	mux.HandleFunc("POST /uploads/product-images", catalogService.UploadProductImage)
	mux.HandleFunc("GET /uploads/product-images/{filename}", catalogService.ServeProductImage)
	mux.HandleFunc("GET /csrf", security.CSRFToken)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /readyz", health.readyz)

	handler, err := security.CSRFMiddleware(mux, publicOrigin)
	if err != nil {
		logger.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fiscalWorker := sales.NewFiscalWorker(pool, tenant.Wrap(pool), logger)
	go fiscalWorker.Run(ctx)
	go publicCatalogService.RunRetentionWorker(ctx)
	go ratelimit.RunPruneWorker(ctx, pool, logger)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Printf("HTTP shutdown failed: %v", err)
		}
	}()

	logger.Printf("API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal(err)
	}
}
