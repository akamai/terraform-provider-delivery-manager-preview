// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package deliverymanager

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/common/testutils"
)

func TestMain(m *testing.M) {
	testutils.TestRunner(m)
}

// Only allow one test at a time to patch the mock server
var serverLock sync.Mutex

// useMockServer creates a mock HTTP server and sets the ENVIRONMENTS_DEMO_HOST env var
// for the duration of the given func
func useMockServer(t *testing.T, handler http.Handler, f func()) {
	t.Helper()
	serverLock.Lock()
	defer serverLock.Unlock()

	server := httptest.NewServer(handler)
	defer server.Close()

	os.Setenv("ENVIRONMENTS_DEMO_HOST", server.URL)
	defer os.Unsetenv("ENVIRONMENTS_DEMO_HOST")

	f()
}

// Wrapper to intercept mock's call of t.FailNow(). The Terraform test driver runs the provider code on
// goroutines other than the one created for the test. When t.FailNow() is called from any other goroutine, it causes
// the test to hang because the TF test driver is still waiting to serve requests.
// Use this struct to wrap a *testing.T and the failure will print the failing test's name.
//
// NB: You should only need to use this where your test uses the Terraform test driver
type T struct{ *testing.T }

// FailNow overrides testing.T.FailNow() so when a test fails, we see which test had failed before it hangs
func (t T) FailNow() {
	t.T.Fatalf("FAIL: %s", t.T.Name())
}

// mockHandler is a helper type for building mock HTTP responses
type mockHandler struct {
	t        *testing.T
	handlers map[string]map[string]func(w http.ResponseWriter, r *http.Request)
	calls    []string // Records calls as "METHOD /path"
}

// newMockHandler creates a new mock handler
func newMockHandler(t *testing.T) *mockHandler {
	return &mockHandler{
		t:        t,
		handlers: make(map[string]map[string]func(w http.ResponseWriter, r *http.Request)),
		calls:    []string{},
	}
}

// On registers a handler for a specific method and path
func (m *mockHandler) On(method, path string, handler func(w http.ResponseWriter, r *http.Request)) *mockHandler {
	if m.handlers[path] == nil {
		m.handlers[path] = make(map[string]func(w http.ResponseWriter, r *http.Request))
	}
	m.handlers[path][method] = handler
	return m
}

// ServeHTTP implements http.Handler
func (m *mockHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.calls = append(m.calls, r.Method+" "+r.URL.Path)
	w.Header().Set("Content-Type", "application/json")

	if pathHandlers, ok := m.handlers[r.URL.Path]; ok {
		if handler, ok := pathHandlers[r.Method]; ok {
			handler(w, r)
			return
		}
	}

	m.t.Logf("Unexpected request: %s %s", r.Method, r.URL.Path)
	http.Error(w, `{"type": "not-found", "title": "Not Found"}`, http.StatusNotFound)
}

// CallCount returns the number of HTTP calls made
func (m *mockHandler) CallCount() int {
	return len(m.calls)
}

// Calls returns all recorded calls
func (m *mockHandler) Calls() []string {
	return m.calls
}

// mockJSONResponse writes a JSON response with the given status and body
func mockJSONResponse(w http.ResponseWriter, status int, body string) {
	w.WriteHeader(status)
	w.Write([]byte(body))
}

// mockFileResponse writes a response with contents from a fixture file
func mockFileResponse(t *testing.T, w http.ResponseWriter, status int, fixturePath string) {
	t.Helper()
	w.WriteHeader(status)
	w.Write(testutils.LoadFixtureBytes(t, fixturePath))
}
