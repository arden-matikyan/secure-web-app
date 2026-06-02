package tests

import (
	"encoding/base64"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestSuggestionValidLoggedBase64(t *testing.T) {
	_ = os.Remove("suggestions.log")

	app := setupFiberApp()

	body := `{"suggestion":"Add more calf raises"}`
	req := httptest.NewRequest("POST", "/api/suggestions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	data, err := os.ReadFile("suggestions.log")
	if err != nil {
		t.Fatalf("expected suggestions.log, got error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) == 0 {
		t.Fatal("suggestions.log empty")
	}

	last := lines[len(lines)-1]
	parts := strings.SplitN(last, " - ", 2)
	if len(parts) != 2 {
		t.Fatalf("bad log format: %q", last)
	}

	enc := strings.TrimSpace(parts[1])
	decoded, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		t.Fatalf("not valid base64: %v (line=%q)", err, last)
	}

	if string(decoded) != "Add more calf raises" {
		t.Fatalf("decoded payload mismatch: got %q", string(decoded))
	}
}

func TestSuggestionRejectsEmpty(t *testing.T) {
	app := setupFiberApp()

	req := httptest.NewRequest("POST", "/api/suggestions",
		strings.NewReader(`{"suggestion":"   "}`))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestSuggestionRejectsTooLong(t *testing.T) {
	app := setupFiberApp()

	long := strings.Repeat("a", 2500) // > 2000 max length
	req := httptest.NewRequest(
		"POST",
		"/api/suggestions",
		strings.NewReader(`{"suggestion":"`+long+`"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

// Verify RequestLogger() emits structured log entries
func TestRequestLoggerEmitsHttpRequestEvent(t *testing.T) {
	app := setupFiberApp()

	var buf strings.Builder
	oldOut := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(oldOut)

	req := httptest.NewRequest("GET", "/api/health", nil)
	_, _ = app.Test(req)

	out := buf.String()
	if !strings.Contains(out, `"event":"http_request"`) {
		t.Fatalf("expected http_request event in logs, got: %s", out)
	}
}
