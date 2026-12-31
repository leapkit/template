package internal_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"go.leapkit.dev/template/internal"
)

func TestHomePage(t *testing.T) {
	app := internal.New()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	app.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "Welcome to") {
		t.Errorf("expected welcome heading in body, got %q", body)
	}

	re := regexp.MustCompile(`href="(/assets/application[^"]*\.css)"`)
	match := re.FindStringSubmatch(body)
	if len(match) < 2 {
		t.Fatalf("expected fingerprinted /assets/application.css link in body, got %q", body)
	}

	cssRec := httptest.NewRecorder()
	cssReq := httptest.NewRequest(http.MethodGet, match[1], nil)
	app.Handler().ServeHTTP(cssRec, cssReq)

	if cssRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 for %s, got %d", match[1], cssRec.Code)
	}
	if ct := cssRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/css") {
		t.Errorf("expected text/css Content-Type, got %q", ct)
	}
}
