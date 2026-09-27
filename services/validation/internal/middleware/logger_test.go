package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
)

// captureLogs redirects zerolog's global logger into a buffer for one test.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	original := zlog.Logger
	zlog.Logger = zerolog.New(&buf)
	t.Cleanup(func() { zlog.Logger = original })

	return &buf
}

// runThroughLogger sends one request through a router carrying only Logger.
func runThroughLogger(t *testing.T, method, path string, status int) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Logger())
	r.Handle(method, path, func(c *gin.Context) {
		c.Status(status)
	})

	req := httptest.NewRequest(method, path, nil)
	r.ServeHTTP(httptest.NewRecorder(), req)
}

// Method, path and status must all appear in the log line.
func TestLogger_RecordsMethodPathAndStatus(t *testing.T) {
	buf := captureLogs(t)

	runThroughLogger(t, http.MethodGet, "/validations", http.StatusOK)

	out := buf.String()
	if out == "" {
		t.Fatal("middleware produced no log output")
	}

	for _, want := range []string{
		`"method":"GET"`,
		`"path":"/validations"`,
		`"status":200`,
		`"message":"request completed"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("log line missing %s\ngot: %s", want, out)
		}
	}
}

// Failures must be logged, not just successes.
func TestLogger_RecordsFailureStatus(t *testing.T) {
	buf := captureLogs(t)

	runThroughLogger(t, http.MethodPost, "/validations", http.StatusBadRequest)

	out := buf.String()
	if !strings.Contains(out, `"status":400`) {
		t.Errorf("expected status 400 in the log line, got: %s", out)
	}
	if !strings.Contains(out, `"method":"POST"`) {
		t.Errorf("expected method POST in the log line, got: %s", out)
	}
}

// Logging middleware must not swallow the request.
func TestLogger_PassesTheRequestThrough(t *testing.T) {
	captureLogs(t)
	gin.SetMode(gin.TestMode)

	handlerRan := false
	r := gin.New()
	r.Use(Logger())
	r.GET("/probe", func(c *gin.Context) {
		handlerRan = true
		c.String(http.StatusOK, "reached")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/probe", nil))

	if !handlerRan {
		t.Error("the downstream handler never ran")
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "reached" {
		t.Errorf("handler response was altered: %q", rec.Body.String())
	}
}

// Duration must be emitted so slow endpoints are visible.
func TestLogger_RecordsDuration(t *testing.T) {
	buf := captureLogs(t)

	runThroughLogger(t, http.MethodGet, "/health", http.StatusOK)

	if !strings.Contains(buf.String(), `"duration":`) {
		t.Errorf("log line has no duration field: %s", buf.String())
	}
}
