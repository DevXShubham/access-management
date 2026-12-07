package telemetry

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
)

func TestPrometheusExporter(t *testing.T) {
	// Ensure the log directory exists for SetupOTelSDK.
	if err := os.MkdirAll("logs", 0755); err != nil {
		t.Fatal(err)
	}

	shutdown, err := SetupOTelSDK(context.Background())
	if err != nil {
		t.Fatalf("failed to initialize OTel: %v", err)
	}
	defer shutdown(context.Background())

	// Create a test counter.
	meter := otel.Meter("access-management-test")

	counter, err := meter.Int64Counter("test_requests")
	if err != nil {
		t.Fatal(err)
	}

	// Record 5 requests.
	counter.Add(context.Background(), 5)

	// Simulate a Prometheus scrape.
	req := httptest.NewRequest("GET", "/metrics", nil)
	recorder := httptest.NewRecorder()

	promhttp.Handler().ServeHTTP(recorder, req)

	// Check the HTTP response.
	if recorder.Code != 200 {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	body := recorder.Body.String()

	// Verify our metric is present.
	if !strings.Contains(body, "test_requests_total") {
		t.Fatalf("metric not found in response:\n%s", body)
	}

	t.Log("Prometheus successfully exposed test_requests_total")
}
