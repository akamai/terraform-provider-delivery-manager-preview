package deliverymanager

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/akamai/terraform-provider-delivery-manager-preview/pkg/common/testutils"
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

	if err := os.Setenv("ENVIRONMENTS_DEMO_HOST", server.URL); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Unsetenv("ENVIRONMENTS_DEMO_HOST"); err != nil {
			t.Error(err)
		}
	}()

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
	t.Fatalf("FAIL: %s", t.Name())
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

func writeMockJSON(t *testing.T, w http.ResponseWriter, body any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("write mock JSON response: %v", err)
	}
}
