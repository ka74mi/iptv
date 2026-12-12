package handler

import (
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	w := do(HealthHandler(), HealthPattern, "/health")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("health = %d %q", w.Code, w.Body.String())
	}
}
