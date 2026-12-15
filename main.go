package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"iam/handler"
	"iam/repository/sqlite"
	"iam/service"
	"iam/telemetry"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	otelShutdown, err := telemetry.SetupOTelSDK(ctx)
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	port := cmp.Or(os.Getenv("PORT"), "8080")

	srv := &http.Server{
		Addr:         ":" + port,
		BaseContext:  func(net.Listener) context.Context { return ctx },
		ReadTimeout:  time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      newServer(),
	}
	srvErr := make(chan error, 1)

	go func() {
		log.Printf("starting http server at http://localhost:%s...", port)
		srvErr <- srv.ListenAndServe()
	}()

	select {
	case err = <-srvErr:
		return err
	case <-ctx.Done():
		// Wait for first CTRL+C.
		stop()
	}

	err = srv.Shutdown(context.Background())
	return err
}

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic recovered: %v", recovered)
				handler.WriteError(w, fmt.Errorf("panic: %v", recovered))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func newServer() http.Handler {
	dbConnection := sqlite.Connect()

	tenantRepo := sqlite.NewTenantRepository(dbConnection)
	tenantService := service.NewTenantService(tenantRepo)
	tenantHandler := handler.NewTenantHandler(tenantService)

	r := mux.NewRouter()

	r.Use(Recovery)

	r.HandleFunc("/tenants", tenantHandler.CreateTenant).Methods(http.MethodPost)
	r.HandleFunc("/tenants", tenantHandler.GetAllTenants).Methods(http.MethodGet)
	r.HandleFunc("/tenants/{id}", tenantHandler.GetTenantByID).Methods(http.MethodGet)
	r.HandleFunc("/tenants/name/{name}", tenantHandler.GetTenantByName).Methods(http.MethodGet)
	r.HandleFunc("/tenants", tenantHandler.UpdateTenant).Methods(http.MethodPatch)
	r.HandleFunc("/tenants/{id}", tenantHandler.DeleteTenant).Methods(http.MethodDelete)

	r.Path("/metrics").Handler(promhttp.Handler())

	r.Path("/test-error").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.WriteError(w, errors.New("simulated server error"))
	})

	r.Path("/test-panic").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("testing panic recovery")
	})

	return otelhttp.NewHandler(r, "access-management-api")
}
