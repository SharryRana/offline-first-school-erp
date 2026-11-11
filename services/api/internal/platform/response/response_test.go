package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrEnvelope(t *testing.T) {
	rec := httptest.NewRecorder()
	Err(rec, http.StatusBadRequest, "validation_error", "invalid payload", map[string]string{"field": "name"}, "cid-1")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	var env Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if env.Success {
		t.Fatalf("expected success false")
	}

	if env.CorrelationID != "cid-1" {
		t.Fatalf("expected correlation id cid-1, got %s", env.CorrelationID)
	}
}
