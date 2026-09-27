package incident

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateStateUsesIncidentContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/incidents/inc-1/state" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("missing JSON content type")
		}
		var body struct {
			NewState string `json:"newState"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewState != StateRecovering {
			t.Errorf("unexpected body: %+v, %v", body, err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	if err := NewClient(server.URL).UpdateState(context.Background(), "inc-1", StateRecovering); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateStatePropagatesRejection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid transition", http.StatusBadRequest)
	}))
	defer server.Close()
	err := NewClient(server.URL).UpdateState(context.Background(), "inc-1", StateRecovering)
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("expected Incident rejection, got %v", err)
	}
}
