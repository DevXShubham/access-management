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

	"github.com/gin-gonic/gin"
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

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		if err, ok := recovered.(string); ok {
			c.JSON(http.StatusInternalServerError, handler.ErrorResponse{Error: err})
		}
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

func newServer() http.Handler {
	r := gin.New()

	r.Use(gin.Logger())
	r.Use(Recovery())

	dbConnection := sqlite.Connect()

	tenantRepo := sqlite.NewTenantRepository(dbConnection)
	tenantService := service.NewTenantService(tenantRepo)
	tenantHandler := handler.NewTenantHandler(tenantService)

	r.POST("/tenants", tenantHandler.CreateTenant)
	r.GET("/tenants", tenantHandler.GetAllTenants)
	r.GET("/tenants/{id}", tenantHandler.GetTenantByID)
	r.GET("/tenants/name/{name}", tenantHandler.GetTenantByName)
	r.PATCH("/tenants", tenantHandler.UpdateTenant)
	r.DELETE("/tenants/{id}", tenantHandler.DeleteTenant)

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	r.GET("/test-error", func(c *gin.Context) {
		handler.WriteError(c, errors.New("simulated server error"))
	})

	r.GET("/test-panic", func(ctx *gin.Context) {
		panic("testing panic recovery")
	})

	return otelhttp.NewHandler(r, "access-management-api")
}
