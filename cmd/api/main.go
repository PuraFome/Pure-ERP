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
	"github.com/PuraFome/Pure-ERP/internal/security"
)

type healthService struct{}

func (healthService) Check(context.Context, *connect.Request[stockv1.CheckRequest]) (*connect.Response[stockv1.CheckResponse], error) {
	return connect.NewResponse(&stockv1.CheckResponse{Status: "healthy"}), nil
}

type identityService struct{}

func (identityService) GetCurrentIdentity(context.Context, *connect.Request[stockv1.GetCurrentIdentityRequest]) (*connect.Response[stockv1.GetCurrentIdentityResponse], error) {
	return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("autenticação ainda não configurada"))
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	publicOrigin := os.Getenv("PUBLIC_ORIGIN")
	if publicOrigin == "" {
		logger.Fatal("PUBLIC_ORIGIN é obrigatório para validar origens CSRF")
	}
	mux := http.NewServeMux()
	mux.Handle(stockv1connect.NewHealthServiceHandler(healthService{}))
	mux.Handle(stockv1connect.NewIdentityServiceHandler(identityService{}))
	mux.HandleFunc("GET /csrf", security.CSRFToken)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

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
