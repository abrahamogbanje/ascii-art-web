package helper

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHomeHandlerWrongPath verifies that requesting a URL path other than "/"
// causes HomeHandler to respond with a 404 Not Found status code.
func TestHomeHandlerWrongPath(t *testing.T) {
	// Simulate a GET request to a path that does not exist on the site.
	req := httptest.NewRequest(http.MethodGet, "/wrongpath", nil)
	// Create a recorder to capture the handler's response.
	w := httptest.NewRecorder()

	// Call the handler directly with the fake request and recorder.
	HomeHandler(w, req)

	// Define the status code we expect to see for an invalid path.
	desiredCode := http.StatusNotFound
	// Compare the expected status code against the one the handler actually returned.
	if desiredCode != w.Code {
		t.Errorf("wrong path expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}

// TestHomeHandlerTemplate verifies that the HTML template file used by
// HomeHandler exists and can be parsed without error.
func TestHomeHandlerTemplate(t *testing.T) {
	// Attempt to parse the same template file that HomeHandler relies on.
	// NOTE: this path assumes the working directory has been set to the
	// project root (see TestMain in main_test.go).
	_, err := template.ParseFiles("templates/index.html")
	// Fail the test if the template file is missing or cannot be parsed.
	if err != nil {
		t.Errorf("no such directory templates")
	}
}

// TestHomeHandlerWrongMethod verifies that HomeHandler rejects any HTTP
// method other than GET with a 405 Method Not Allowed status code.
func TestHomeHandlerWrongMethod(t *testing.T) {
	// Simulate a POST request to the homepage, which HomeHandler does not support.
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	// Create a recorder to capture the handler's response.
	w := httptest.NewRecorder()

	// Call the handler directly with the fake request and recorder.
	HomeHandler(w, req)

	// Define the status code we expect to see for an unsupported method.
	desiredCode := http.StatusMethodNotAllowed
	// Compare the expected status code against the one the handler actually returned.
	if desiredCode != w.Code {
		t.Errorf("wrong method expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}

// TestHomeHandlerSuccess verifies that a valid GET request to "/" is
// handled correctly and returns a 200 OK status code.
func TestHomeHandlerSuccess(t *testing.T) {
	// Simulate a normal GET request to the homepage, as a real user would send.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// Create a recorder to capture the handler's response.
	w := httptest.NewRecorder()

	// Call the handler directly with the fake request and recorder.
	HomeHandler(w, req)

	// Define the status code we expect to see for a valid request.
	desiredCode := http.StatusOK
	// Compare the expected status code against the one the handler actually returned.
	if desiredCode != w.Code {
		t.Errorf("expected: %d got: %d, %v", desiredCode, w.Code, w.Body.String())
	}
}
