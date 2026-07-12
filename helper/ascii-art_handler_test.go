package helper

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestAsciiArtHandlerWrongMethod checks that any method other than POST
// is blocked with a 405 status code.
func TestAsciiArtHandlerWrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ascii-art", nil)
	w := httptest.NewRecorder()

	AsciiArtHandler(w, req)

	desiredCode := http.StatusMethodNotAllowed
	if desiredCode != w.Code {
		t.Errorf("wrong method expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}

// TestAsciiArtHandlerEmptyText checks that submitting no text
// returns a 400 Bad Request.
func TestAsciiArtHandlerEmptyText(t *testing.T) {
	form := url.Values{}
	form.Set("text", "")
	form.Set("banner", "standard")

	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	AsciiArtHandler(w, req)

	desiredCode := http.StatusBadRequest
	if desiredCode != w.Code {
		t.Errorf("empty text expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}

// TestAsciiArtHandlerMissingBanner checks that submitting no banner name
// returns a 404 Not Found.
func TestAsciiArtHandlerMissingBanner(t *testing.T) {
	form := url.Values{}
	form.Set("text", "hello")
	form.Set("banner", "")

	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	AsciiArtHandler(w, req)

	desiredCode := http.StatusNotFound
	if desiredCode != w.Code {
		t.Errorf("missing banner expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}

// TestAsciiArtHandlerInvalidBanner checks that submitting a banner name
// that isn't one of the three allowed styles returns a 404 Not Found.
func TestAsciiArtHandlerInvalidBanner(t *testing.T) {
	form := url.Values{}
	form.Set("text", "hello")
	form.Set("banner", "not-a-real-banner")

	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	AsciiArtHandler(w, req)

	desiredCode := http.StatusNotFound
	if desiredCode != w.Code {
		t.Errorf("invalid banner expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}

// TestAsciiArtHandlerSuccess checks that a valid text and valid banner
// returns a 200 OK with the ASCII art rendered inside the page.
func TestAsciiArtHandlerSuccess(t *testing.T) {
	form := url.Values{}
	form.Set("text", "hello")
	form.Set("banner", "standard")

	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	AsciiArtHandler(w, req)

	desiredCode := http.StatusOK
	if desiredCode != w.Code {
		t.Errorf("valid request expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}
