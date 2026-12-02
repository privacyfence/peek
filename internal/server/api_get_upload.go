package server

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/privacyfence/peek/internal/models"
)

// viewableUpload looks the page up by slug and applies the token view rule. It writes the
// error answer itself and returns false when the handler must stop. A denied read is audited
// like a denied browser view.
func (s *Server) viewableUpload(w http.ResponseWriter, r *http.Request) (*models.Token, *models.Upload, bool) {
	tok, ok := requireAPIToken(w, r)
	if !ok {
		return nil, nil, false
	}
	slug := r.PathValue("slug")
	u, err := s.store.GetUpload(r.Context(), slug)
	if err != nil {
		if cur, aerr := s.store.ResolveSlugAlias(r.Context(), slug); aerr == nil {
			jsonError(w, http.StatusNotFound, "page was renamed; use slug "+cur)
			return nil, nil, false
		}
		jsonError(w, http.StatusNotFound, "not found")
		return nil, nil, false
	}
	if !s.tokenCanViewUpload(r.Context(), tok, u) {
		who := tok.Email
		if who == "" {
			who = tok.Name
		}
		s.auditRequest(r, who, "page.access.denied", "slug="+slug)
		jsonError(w, http.StatusForbidden, "access denied")
		return nil, nil, false
	}
	return tok, u, true
}

// handleGetUpload answers the details of one page to any token whose account may view it.
// The owner's name is shown only to the owner and admins, as in the browser.
func (s *Server) handleGetUpload(w http.ResponseWriter, r *http.Request) {
	tok, u, ok := s.viewableUpload(w, r)
	if !ok {
		return
	}
	canManage := u.OwnerAccountID == tok.AccountID || tok.IsAdmin
	owner := ""
	if canManage {
		owner = u.OwnerName
	}
	jsonOK(w, struct {
		Slug       string `json:"slug"`
		Name       string `json:"name"`
		Owner      string `json:"owner"`
		Size       int64  `json:"size"`
		Visibility string `json:"visibility"`
		URL        string `json:"url"`
		CreatedAt  int64  `json:"created_at"`
		Version    int    `json:"version"`
		CanManage  bool   `json:"can_manage"`
	}{
		Slug: u.Slug, Name: u.Name, Owner: owner, Size: u.Size, Visibility: u.Visibility,
		URL: s.baseURL + "/p/" + u.Slug, CreatedAt: u.CreatedAt.Unix(),
		Version: u.LatestVersion, CanManage: canManage,
	})
}

// handleGetUploadHTML downloads the stored HTML of one page version ("latest" or a number).
func (s *Server) handleGetUploadHTML(w http.ResponseWriter, r *http.Request) {
	_, u, ok := s.viewableUpload(w, r)
	if !ok {
		return
	}
	n := u.LatestVersion
	if raw := r.PathValue("n"); raw != "latest" {
		var err error
		n, err = strconv.Atoi(raw)
		if err != nil || n < 1 {
			jsonError(w, http.StatusNotFound, "version not found")
			return
		}
	}
	ver, err := s.store.GetUploadVersion(r.Context(), u.ID, n)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			jsonError(w, http.StatusNotFound, "version not found")
		} else {
			jsonError(w, http.StatusInternalServerError, "db error")
		}
		return
	}
	s.serveDownload(w, r, u.Slug, u.Name, ver.ObjectKey)
}
