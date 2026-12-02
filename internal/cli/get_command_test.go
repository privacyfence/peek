package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const getDetails = `{"slug":"abc","name":"page.html","owner":"Ann","size":2048,"visibility":"public","url":"http://h/p/abc","created_at":1700000000,"version":3,"can_manage":true}`

func getFake(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/uploads/abc":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(getDetails))
		case "/api/uploads/abc/versions/latest/html", "/api/uploads/abc/versions/2/html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>" + r.URL.Path + "</html>"))
		case "/api/uploads/locked", "/api/uploads/locked/versions/latest/html":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"access denied"}`))
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	t.Cleanup(ts.Close)
	return ts
}

func TestGetDetails(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	code, out, _ := runCaptured(t, "get", "abc")
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	for _, want := range []string{"slug:            abc", "name:            page.html", "owner:           Ann", "visibility:      public", "version:         v3", "created:         2023-11-14T22:13:20Z", "url:             http://h/p/abc"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestGetDetailsWithoutOwner(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"slug":"abc","name":"n","owner":"","size":1,"visibility":"public","url":"u","created_at":1,"version":1}`))
	}))
	t.Cleanup(ts.Close)
	configureTestClient(t, ts.URL)
	code, out, _ := runCaptured(t, "get", "abc")
	if code != 0 || strings.Contains(out, "owner:") {
		t.Fatalf("code %d out %s", code, out)
	}
}

func TestGetJSON(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	code, out, _ := runCaptured(t, "get", "abc", "--json")
	if code != 0 || !strings.Contains(out, "{\n  \"slug\": \"abc\",") {
		t.Fatalf("code %d out %s", code, out)
	}
}

func TestGetHTML(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	code, out, _ := runCaptured(t, "get", "abc", "--html")
	if code != 0 || out != "<html>/api/uploads/abc/versions/latest/html</html>" {
		t.Fatalf("code %d out %q", code, out)
	}
	code, out, _ = runCaptured(t, "get", "abc", "--html", "--version", "2", "-o", "-")
	if code != 0 || !strings.Contains(out, "versions/2/html") {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestGetHTMLToFile(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	name := filepath.Join(t.TempDir(), "out.html")
	code, _, stderr := runCaptured(t, "get", "abc", "--html", "-o", name)
	if code != 0 || !strings.Contains(stderr, "wrote 50 bytes to "+name) {
		t.Fatalf("code %d stderr %s", code, stderr)
	}
	if b, err := os.ReadFile(name); err != nil || !strings.Contains(string(b), "<html>") {
		t.Fatalf("file = %q, %v", b, err)
	}
	code, _, stderr = runCaptured(t, "get", "abc", "--html", "-o", name)
	if code != 1 || !strings.Contains(stderr, name+" already exists") {
		t.Fatalf("code %d stderr %s", code, stderr)
	}
	code, _, _ = runCaptured(t, "get", "abc", "--html", "-o", filepath.Join(t.TempDir(), "missing", "x.html"))
	if code != 1 {
		t.Fatalf("code = %d", code)
	}
}

func TestGetHTMLFailureRemovesFile(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	name := filepath.Join(t.TempDir(), "out.html")
	code, _, stderr := runCaptured(t, "get", "locked", "--html", "-o", name)
	if code != 1 || !strings.Contains(stderr, "error: ") || !strings.Contains(stderr, "access denied") {
		t.Fatalf("code %d stderr %s", code, stderr)
	}
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatalf("file left behind: %v", err)
	}
}

func TestGetFlagErrors(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	usage := "usage: peek get <slug> [--json | --html [--version <n>|latest] [-o <file>]]"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"abc", "--json", "--html"}, "--json and --html cannot be used together"},
		{[]string{"abc", "--version", "2"}, "--version requires --html"},
		{[]string{"abc", "-o", "x"}, "-o requires --html"},
		{[]string{"abc", "--html", "--version"}, "--version requires a value"},
		{[]string{"abc", "--html", "-o"}, "-o requires a value"},
		{[]string{"abc", "--bogus"}, "unknown flag: --bogus"},
		{nil, usage},
		{[]string{"abc", "def"}, usage},
		{[]string{"abc", "--html", "--version", "0"}, `invalid version "0": use a number or latest`},
		{[]string{"abc", "--html", "--version", "x"}, `invalid version "x": use a number or latest`},
	} {
		code, _, stderr := runCaptured(t, append([]string{"get"}, tc.args...)...)
		if code != 1 || !strings.Contains(stderr, "error: "+tc.want) {
			t.Fatalf("%v: code %d stderr %q", tc.args, code, stderr)
		}
	}
}

func TestGetServerErrors(t *testing.T) {
	configureTestClient(t, getFake(t).URL)
	for slug, want := range map[string]string{"locked": "access denied", "nope": "not found"} {
		code, _, stderr := runCaptured(t, "get", slug)
		if code != 1 || !strings.Contains(stderr, "error: ") || !strings.Contains(stderr, want) {
			t.Fatalf("%s: code %d stderr %q", slug, code, stderr)
		}
	}
	if code, _, _ := runCaptured(t, "get", "bad/slug"); code != 1 {
		t.Fatalf("code = %d", code)
	}
}

func TestGetHelp(t *testing.T) {
	_, stdout, stderr := runCaptured(t, "get", "--help")
	if n := strings.Count(stdout+stderr, "\n  peek get "); n != 2 {
		t.Fatalf("help lines = %d: %s%s", n, stdout, stderr)
	}
}

func TestGetBadJSONBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("nope")) }))
	t.Cleanup(ts.Close)
	configureTestClient(t, ts.URL)
	for _, args := range [][]string{{"get", "abc"}, {"get", "abc", "--json"}} {
		if code, _, _ := runCaptured(t, args...); code != 1 {
			t.Fatalf("%v: code = %d", args, code)
		}
	}
}
