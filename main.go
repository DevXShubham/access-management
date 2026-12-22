package main

import (
	"cmp"
	"context"
	"database/sql"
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

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const defaultDatabaseDSN = "database/repository.db"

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
	databaseDSN := cmp.Or(os.Getenv("DATABASE_DSN"), defaultDatabaseDSN)

	db, err := sqlite.Connect(databaseDSN)
	if err != nil {
		return err
	}
	defer db.Close()

	srv := &http.Server{
		Addr:         ":" + port,
		BaseContext:  func(net.Listener) context.Context { return ctx },
		ReadTimeout:  time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      newServer(db),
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

func newServer(db *sql.DB) http.Handler {
	e := echo.New()

	e.HTTPErrorHandler = handler.ErrorHandler
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	tenantRepo := sqlite.NewTenantRepository(db)
	tenantService := service.NewTenantService(tenantRepo)
	tenantHandler := handler.NewTenantHandler(tenantService)

	e.POST("/tenants", tenantHandler.CreateTenant)
	e.GET("/tenants", tenantHandler.GetAllTenants)
	e.GET("/tenants/:id", tenantHandler.GetTenantByID)
	e.GET("/tenants/name/:name", tenantHandler.GetTenantByName)
	e.PATCH("/tenants", tenantHandler.UpdateTenant)
	e.DELETE("/tenants/:id", tenantHandler.DeleteTenant)

	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	e.GET("/test-error", func(c *echo.Context) error {
		return errors.New("simulated server error")
	})

	e.GET("/test-panic", func(c *echo.Context) error {
		panic("simulated panic")
	})

	e.GET("/healthz", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/readyz", func(c *echo.Context) error {
		if err := db.PingContext(c.Request().Context()); err != nil {
			return c.JSON(http.StatusServiceUnavailable,
				map[string]string{"status": "not ready"})
		}

		return c.JSON(http.StatusOK, map[string]string{"status": "ready"})
	})

	return otelhttp.NewHandler(e, "access-management-api")
}
