package cost

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAllocationRejectsUpstreamErrorEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":500,"status":"error","message":"private upstream diagnostic","data":null}`))
	}))
	defer server.Close()

	result, err := New(server.URL).Allocation(context.Background(), "24h", "namespace")
	if err == nil {
		t.Fatalf("expected upstream error, received success: %s", result)
	}
	if result != nil {
		t.Fatalf("error response must not become cost data: %s", result)
	}
	if strings.Contains(err.Error(), "private upstream diagnostic") {
		t.Fatalf("upstream diagnostics leaked: %v", err)
	}
}
