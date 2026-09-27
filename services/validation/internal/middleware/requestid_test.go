package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// newRouterWithRequestID builds a router carrying only the middleware under test.
func newRouterWithRequestID() *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RequestID())
	r.GET("/probe", func(c *gin.Context) {
		v, ok := c.Get("requestId")
		if !ok {
			c.String(http.StatusInternalServerError, "requestId absent from context")
			return
		}
		s, isString := v.(string)
		if !isString {
			c.String(http.StatusInternalServerError, "requestId is not a string")
			return
		}
		c.String(http.StatusOK, s)
	})
	return r
}

func doProbe(t *testing.T, incoming string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	if incoming != "" {
		req.Header.Set("X-Request-Id", incoming)
	}

	rec := httptest.NewRecorder()
	newRouterWithRequestID().ServeHTTP(rec, req)
	return rec
}

// An incoming X-Request-Id must be echoed back unchanged.
func TestRequestID_EchoesIncomingHeader(t *testing.T) {
	const incoming = "req-from-caller-001"

	rec := doProbe(t, incoming)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != incoming {
		t.Errorf("context holds %q, expected the incoming header %q", got, incoming)
	}
	if got := rec.Header().Get("X-Request-Id"); got != incoming {
		t.Errorf("response header is %q, expected the incoming header %q", got, incoming)
	}
}

// With no incoming header the middleware must mint a valid UUID.
func TestRequestID_GeneratesWhenHeaderAbsent(t *testing.T) {
	rec := doProbe(t, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	fromContext := rec.Body.String()
	if fromContext == "" {
		t.Fatal("no request ID was generated")
	}
	if _, err := uuid.Parse(fromContext); err != nil {
		t.Errorf("generated request ID %q is not a valid UUID: %v", fromContext, err)
	}
}

// The context value and the response header must match.
func TestRequestID_ContextAndResponseHeaderAgree(t *testing.T) {
	rec := doProbe(t, "")

	fromContext := rec.Body.String()
	fromHeader := rec.Header().Get("X-Request-Id")

	if fromHeader == "" {
		t.Fatal("X-Request-Id was not set on the response")
	}
	if fromContext != fromHeader {
		t.Errorf("context has %q but the response header has %q -- these must match",
			fromContext, fromHeader)
	}
}

// Two requests must not receive the same generated ID.
func TestRequestID_GeneratesADistinctValuePerRequest(t *testing.T) {
	first := doProbe(t, "").Header().Get("X-Request-Id")
	second := doProbe(t, "").Header().Get("X-Request-Id")

	if first == "" || second == "" {
		t.Fatal("a request ID was not generated")
	}
	if first == second {
		t.Errorf("two requests received the same generated ID %q", first)
	}
}
