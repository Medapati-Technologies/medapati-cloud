package incident

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateState_UsesIncidentContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/incidents/inc-1/state" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("missing JSON content type")
		}
		var body struct {
			NewState string `json:"newState"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewState != StateValidated {
			t.Errorf("unexpected body: %+v, %v", body, err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	if err := NewClient(server.URL).UpdateState(context.Background(), "inc-1", StateValidated); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateState_PropagatesIncidentRejection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid state transition", http.StatusBadRequest)
	}))
	defer server.Close()
	err := NewClient(server.URL).UpdateState(context.Background(), "inc-1", StateValidated)
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("expected Incident rejection, got %v", err)
	}
}
