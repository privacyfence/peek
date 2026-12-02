package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/privacyfence/peek/internal/models"
)

type getUploadOut struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Owner      string `json:"owner"`
	Size       int64  `json:"size"`
	Visibility string `json:"visibility"`
	URL        string `json:"url"`
	CreatedAt  int64  `json:"created_at"`
	Version    int    `json:"version"`
	CanManage  bool   `json:"can_manage"`
}

func getUploadOK(t *testing.T, s *Server, slug, token string) getUploadOut {
	t.Helper()
	body := apiCovStatus(t, s, http.MethodGet, "/api/uploads/"+slug, token, "", http.StatusOK)
	var out getUploadOut
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return out
}

func autoToken(t *testing.T, s *Server) string {
	t.Helper()
	ctx := context.Background()
	auto, err := s.store.CreateAccount(ctx, "", "automation", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.store.CreateTokenForAccount(ctx, "auto-tok", auto.ID, "auto"); err != nil {
		t.Fatal(err)
	}
	return "auto-tok"
}

func TestGetUploadOwnerAndAdmin(t *testing.T) {
	s, u, ownerTok := apiCovFixture(t, "gu-owner")
	newAccountWithToken(t, s, "admin@example.test", "admin-tok", true)
	for _, tok := range []string{ownerTok, "admin-tok"} {
		out := getUploadOK(t, s, u.Slug, tok)
		if !out.CanManage || out.Owner != u.OwnerName || out.Owner == "" || out.Slug != u.Slug || out.Version != 2 ||
			out.Visibility != models.UploadVisibilityRestricted || out.URL != s.baseURL+"/p/"+u.Slug || out.CreatedAt == 0 || out.Name != "page.html" {
			t.Fatalf("details = %+v", out)
		}
	}
}

func TestGetUploadOpenPages(t *testing.T) {
	for _, vis := range []string{models.UploadVisibilityPublic, models.UploadVisibilitySignedIn} {
		s, _ := newHandlerTestServer(t)
		u := newTwoVersionPage(t, s, "gu-open-"+vis, vis)
		newAccountWithToken(t, s, "stranger@example.test", "stranger-token", false)
		auto := autoToken(t, s)
		for _, tok := range []string{"stranger-token", auto} {
			out := getUploadOK(t, s, u.Slug, tok)
			if out.Owner != "" || out.CanManage || out.Slug != u.Slug || out.Visibility != vis {
				t.Fatalf("%s %s: details = %+v", vis, tok, out)
			}
		}
	}
}

func TestGetUploadRestrictedAccess(t *testing.T) {
	s, u, _ := apiCovFixture(t, "gu-restricted")
	ctx := context.Background()
	newAccountWithToken(t, s, "stranger@example.test", "stranger-token", false)
	grantee := newAccountWithToken(t, s, "grantee@example.test", "grantee-tok", false)
	auto := autoToken(t, s)
	for _, path := range []string{"/api/uploads/gu-restricted", "/api/uploads/gu-restricted/versions/latest/html"} {
		body := apiCovStatus(t, s, http.MethodGet, path, auto, "", http.StatusForbidden)
		if !strings.Contains(body, "access denied") {
			t.Fatalf("body = %s", body)
		}
		body = apiCovStatus(t, s, http.MethodGet, path, "stranger-token", "", http.StatusForbidden)
		if !strings.Contains(body, "access denied") {
			t.Fatalf("body = %s", body)
		}
	}
	if got := auditActions(t, s)["page.access.denied"]; got != "stranger@example.test" {
		t.Fatalf("audit actor = %q", got)
	}
	if _, _, err := s.store.AddUploadGrant(ctx, u.ID, models.UploadGrantUser, grantee.Email, u.OwnerAccountID); err != nil {
		t.Fatal(err)
	}
	out := getUploadOK(t, s, u.Slug, "grantee-tok")
	if out.Owner != "" || out.CanManage {
		t.Fatalf("grantee details = %+v", out)
	}
	apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-restricted/versions/1/html", "grantee-tok", "", http.StatusOK)
}

func TestGetUploadDeniedAuditActorFallsBackToTokenName(t *testing.T) {
	s, _, _ := apiCovFixture(t, "gu-audit")
	auto := autoToken(t, s)
	apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-audit", auto, "", http.StatusForbidden)
	if got := auditActions(t, s)["page.access.denied"]; got != "automation" {
		t.Fatalf("audit actor = %q", got)
	}
}

func TestGetUploadNotFoundRenamedAndNoToken(t *testing.T) {
	s, u, ownerTok := apiCovFixture(t, "gu-old")
	body := apiCovStatus(t, s, http.MethodGet, "/api/uploads/missing", ownerTok, "", http.StatusNotFound)
	if !strings.Contains(body, "not found") {
		t.Fatalf("body = %s", body)
	}
	if err := s.store.RenameUpload(context.Background(), u.ID, "gu-new", "page.html"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/uploads/gu-old", "/api/uploads/gu-old/versions/latest/html"} {
		body = apiCovStatus(t, s, http.MethodGet, path, ownerTok, "", http.StatusNotFound)
		if !strings.Contains(body, "page was renamed; use slug gu-new") {
			t.Fatalf("body = %s", body)
		}
	}
	apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-new", "", "", http.StatusUnauthorized)
	apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-new/versions/latest/html", "", "", http.StatusUnauthorized)
}

func TestGetUploadHTML(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	newTwoVersionPage(t, s, "gu-html", models.UploadVisibilityPublic)
	newAccountWithToken(t, s, "stranger@example.test", "stranger-token", false)
	for ver, want := range map[string]string{"latest": v2Marker, "2": v2Marker, "1": v1Marker} {
		rec := doRequest(t, s, http.MethodGet, "/api/uploads/gu-html/versions/"+ver+"/html", nil, asBearer("stranger-token"))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s: %d %s", ver, rec.Code, rec.Body.String())
		}
		if !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment") {
			t.Fatalf("%s: Content-Disposition = %q", ver, rec.Header().Get("Content-Disposition"))
		}
	}
	for _, ver := range []string{"3", "0", "abc"} {
		body := apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-html/versions/"+ver+"/html", "stranger-token", "", http.StatusNotFound)
		if !strings.Contains(body, "version not found") {
			t.Fatalf("%s: body = %s", ver, body)
		}
	}
}

func TestGetUploadHTMLStoredObjectMissing(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	u := newTwoVersionPage(t, s, "gu-gone", models.UploadVisibilityPublic)
	newAccountWithToken(t, s, "stranger@example.test", "stranger-token", false)
	if err := s.storage.Delete(context.Background(), "versions/"+u.Slug+"/0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-gone/versions/2/html", "stranger-token", "", http.StatusNotFound)
}

func TestGetUploadHTMLDBError(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	newTwoVersionPage(t, s, "gu-db", models.UploadVisibilityPublic)
	newAccountWithToken(t, s, "stranger@example.test", "stranger-token", false)
	apiCovBreakVersionKey(t, s)
	apiCovStatus(t, s, http.MethodGet, "/api/uploads/gu-db/versions/latest/html", "stranger-token", "", http.StatusInternalServerError)
}
