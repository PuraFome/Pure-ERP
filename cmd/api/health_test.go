package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
)

type fakeDatabasePinger struct {
	err error
}

func (p fakeDatabasePinger) Ping(context.Context) error {
	return p.err
}

func TestHealthServiceCheckReflectsDatabaseReadiness(t *testing.T) {
	t.Run("available", func(t *testing.T) {
		service := healthService{db: fakeDatabasePinger{}}
		response, err := service.Check(context.Background(), connect.NewRequest(&stockv1.CheckRequest{}))
		if err != nil {
			t.Fatalf("Check() error = %v", err)
		}
		if response.Msg.GetStatus() != "healthy" {
			t.Fatalf("status = %q, want healthy", response.Msg.GetStatus())
		}
	})

	t.Run("unavailable hides database details", func(t *testing.T) {
		service := healthService{db: fakeDatabasePinger{err: errors.New("connection password=private")}}
		_, err := service.Check(context.Background(), connect.NewRequest(&stockv1.CheckRequest{}))
		if connect.CodeOf(err) != connect.CodeUnavailable {
			t.Fatalf("Check() code = %v, want %v", connect.CodeOf(err), connect.CodeUnavailable)
		}
		if strings.Contains(err.Error(), "private") {
			t.Fatalf("Check() leaked database error: %v", err)
		}
	})
}

func TestReadyzChecksDatabaseAndDoesNotExposeErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "ready", wantStatus: http.StatusOK, wantBody: "ready\n"},
		{name: "database unavailable", err: errors.New("connection password=private"), wantStatus: http.StatusServiceUnavailable, wantBody: "unavailable\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := healthService{db: fakeDatabasePinger{err: test.err}}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/readyz", nil)

			handler.readyz(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if recorder.Body.String() != test.wantBody {
				t.Fatalf("body = %q, want %q", recorder.Body.String(), test.wantBody)
			}
			if strings.Contains(recorder.Body.String(), "private") {
				t.Fatalf("readyz leaked database error: %q", recorder.Body.String())
			}
		})
	}
}
