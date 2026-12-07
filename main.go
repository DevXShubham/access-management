package main

import (
	"cmp"
	"context"
	"errors"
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

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() error {
	// Handle SIGINT (CTRL+C) gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Set up OpenTelemetry.
	otelShutdown, err := telemetry.SetupOTelSDK(ctx)
	if err != nil {
		return err
	}

	// Handle shutdown properly so nothing leaks.
	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	port := cmp.Or(os.Getenv("PORT"), "8080")

	// Start HTTP server.
	srv := &http.Server{
		Addr:         ":" + port,
		BaseContext:  func(net.Listener) context.Context { return ctx },
		ReadTimeout:  time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      newHTTPHandler(),
	}
	srvErr := make(chan error, 1)
	go func() {
		log.Println("starting http server at http://localhost:8080...")
		srvErr <- srv.ListenAndServe()
	}()

	// Wait for interruption.
	select {
	case err = <-srvErr:
		// Error when starting HTTP server.
		return err
	case <-ctx.Done():
		// Wait for first CTRL+C.
		// Stop receiving signal notifications as soon as possible.
		stop()
	}

	// When Shutdown is called, ListenAndServe immediately returns ErrServerClosed.
	err = srv.Shutdown(context.Background())
	return err
}

func logMiddleWare(handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("serving request %s %s", r.Method, r.URL.Path)
		handlerFunc(w, r)
		log.Printf("served request %s %s", r.Method, r.URL.Path)
	}
}

func newHTTPHandler() http.Handler {
	databaseConnection := sqlite.Connect()

	tenantRepo := sqlite.NewTenantRepository(databaseConnection)
	tenantService := service.NewTenantService(tenantRepo)
	tenantHandler := handler.NewTenantHandler(tenantService)

	mux := http.NewServeMux()

	handlerFunctions := map[string]http.HandlerFunc{
		"POST /tenants":            tenantHandler.CreateTenant,
		"GET /tenants":             tenantHandler.GetAllTenants,
		"GET /tenants/{id}":        tenantHandler.GetTenantByID,
		"GET /tenants/name/{name}": tenantHandler.GetTenantByName,
		"PUT /tenants":             tenantHandler.UpdateTenant,
		"DELETE /tenants/{id}":     tenantHandler.DeleteTenant,
	}

	for route := range handlerFunctions {
		mux.HandleFunc(route, logMiddleWare(handlerFunctions[route]))
	}

	mux.Handle("/metrics", promhttp.Handler())

	mux.HandleFunc("/test-error", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "simulated server error", http.StatusInternalServerError)
	})

	handler := otelhttp.NewHandler(mux, "/")
	return handler
}
