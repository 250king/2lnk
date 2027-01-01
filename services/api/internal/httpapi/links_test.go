package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/250king/2lnk/services/api/internal/links"
)

type stubLinkStore struct {
	create   func(context.Context, links.CreateParams) (links.Link, error)
	list     func(context.Context, string, int, int) ([]links.Link, int64, error)
	get      func(context.Context, string, string) (links.Link, error)
	update   func(context.Context, string, string, links.UpdateParams) (links.Link, error)
	delete   func(context.Context, string, string) error
	listLogs func(context.Context, string, string, int, int) ([]links.Log, int64, error)
}

func (s *stubLinkStore) Create(ctx context.Context, params links.CreateParams) (links.Link, error) {
	if s.create != nil {
		return s.create(ctx, params)
	}
	return links.Link{}, nil
}

func (s *stubLinkStore) List(ctx context.Context, userID string, limit, offset int) ([]links.Link, int64, error) {
	if s.list != nil {
		return s.list(ctx, userID, limit, offset)
	}
	return nil, 0, nil
}

func (s *stubLinkStore) Get(ctx context.Context, userID, id string) (links.Link, error) {
	if s.get != nil {
		return s.get(ctx, userID, id)
	}
	return links.Link{}, nil
}

func (s *stubLinkStore) Update(ctx context.Context, userID, id string, params links.UpdateParams) (links.Link, error) {
	if s.update != nil {
		return s.update(ctx, userID, id, params)
	}
	return links.Link{}, nil
}

func (s *stubLinkStore) Delete(ctx context.Context, userID, id string) error {
	if s.delete != nil {
		return s.delete(ctx, userID, id)
	}
	return nil
}

func (s *stubLinkStore) ListLogs(ctx context.Context, userID, linkID string, limit, offset int) ([]links.Log, int64, error) {
	if s.listLogs != nil {
		return s.listLogs(ctx, userID, linkID, limit, offset)
	}
	return nil, 0, nil
}

func newLinksTestRouter(store LinkStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewRouter(Dependencies{Links: store, Logger: logger})
}

func performJSONRequest(t *testing.T, router http.Handler, method, path, userID, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if userID != "" {
		req.Header.Set("X-User-Id", userID)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json response %q: %v", rec.Body.String(), err)
	}
	return body
}

func errorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	body := decodeBody(t, rec)
	message, _ := body["message"].(string)
	return message
}

func TestLinkRoutesRequireUserID(t *testing.T) {
	router := newLinksTestRouter(&stubLinkStore{})
	requests := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/links"},
		{http.MethodGet, "/api/v1/links"},
		{http.MethodGet, "/api/v1/links/link_1"},
		{http.MethodPatch, "/api/v1/links/link_1"},
		{http.MethodDelete, "/api/v1/links/link_1"},
		{http.MethodGet, "/api/v1/links/link_1/logs"},
	}

	for _, tc := range requests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := performJSONRequest(t, router, tc.method, tc.path, "", "")
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body.String())
			}
			if body := decodeBody(t, rec); body["error"] != "unauthorized" {
				t.Fatalf("expected unauthorized error, got %v", body["error"])
			}
		})
	}

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links", strings.Repeat("x", maxUserIDLength+1), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected long X-User-Id to be rejected with 401, got %d", rec.Code)
	}
}

func TestCreateLink(t *testing.T) {
	createdAt := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var captured links.CreateParams

	store := &stubLinkStore{}
	store.create = func(_ context.Context, params links.CreateParams) (links.Link, error) {
		captured = params
		return links.Link{
			ID:          "link_1",
			UserID:      params.UserID,
			URL:         params.URL,
			Slug:        "AbCd1234",
			HasPassword: params.PasswordHash != nil,
			ExpiresAt:   params.ExpiresAt,
			CreatedAt:   createdAt,
			UpdatedAt:   createdAt,
		}, nil
	}

	router := newLinksTestRouter(store)
	rec := performJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/links",
		" user_1 ",
		`{"url":"https://example.com/path?q=1","password":"s3cret","expiresAt":"2028-01-01T08:00:00+08:00"}`,
	)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	if captured.UserID != "user_1" {
		t.Fatalf("expected trimmed user id user_1, got %q", captured.UserID)
	}
	if captured.URL != "https://example.com/path?q=1" {
		t.Fatalf("unexpected url: %q", captured.URL)
	}
	if captured.Slug != "" {
		t.Fatalf("expected omitted slug to be empty for auto-generation, got %q", captured.Slug)
	}
	if captured.PasswordHash == nil || !strings.HasPrefix(*captured.PasswordHash, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("expected argon2id password hash, got %v", captured.PasswordHash)
	}
	wantExpires := time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC)
	if captured.ExpiresAt == nil || !captured.ExpiresAt.Equal(wantExpires) {
		t.Fatalf("expected expiresAt %s, got %v", wantExpires, captured.ExpiresAt)
	}

	body := decodeBody(t, rec)
	if body["id"] != "link_1" || body["userId"] != "user_1" {
		t.Fatalf("unexpected response identity: %v", body)
	}
	if body["slug"] != "AbCd1234" || body["hasPassword"] != true {
		t.Fatalf("unexpected response link fields: %v", body)
	}
	if body["expiresAt"] != "2028-01-01T00:00:00Z" {
		t.Fatalf("unexpected expiresAt response: %v", body["expiresAt"])
	}
	if _, exists := body["password"]; exists {
		t.Fatalf("response must not expose password field: %v", body)
	}
}

func TestCreateLinkValidationErrors(t *testing.T) {
	store := &stubLinkStore{}
	store.create = func(context.Context, links.CreateParams) (links.Link, error) {
		t.Fatal("store.Create should not be called for invalid requests")
		return links.Link{}, nil
	}
	router := newLinksTestRouter(store)

	cases := []struct {
		name string
		body string
	}{
		{name: "missing url", body: `{}`},
		{name: "invalid url scheme", body: `{"url":"ftp://example.com"}`},
		{name: "url without host", body: `{"url":"https://"}`},
		{name: "url with space", body: `{"url":"https://example.com/a b"}`},
		{name: "invalid slug", body: `{"url":"https://example.com","slug":"bad slug!"}`},
		{name: "empty slug", body: `{"url":"https://example.com","slug":""}`},
		{name: "empty password", body: `{"url":"https://example.com","password":""}`},
		{name: "password too long", body: `{"url":"https://example.com","password":"` + strings.Repeat("a", maxPasswordLength+1) + `"}`},
		{name: "unknown field", body: `{"url":"https://example.com","extra":true}`},
		{name: "malformed json", body: `{"url":`},
		{name: "invalid expiresAt", body: `{"url":"https://example.com","expiresAt":"tomorrow"}`},
		{name: "empty body", body: ``},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/links", "user_1", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
			if body := decodeBody(t, rec); body["error"] != "invalid_request" {
				t.Fatalf("expected invalid_request, got %v", body)
			}
		})
	}
}

func TestCreateLinkStoreErrors(t *testing.T) {
	cases := []struct {
		name       string
		storeErr   error
		wantStatus int
		wantError  string
	}{
		{name: "user not found", storeErr: links.ErrUserNotFound, wantStatus: http.StatusUnauthorized, wantError: "unauthorized"},
		{name: "slug taken", storeErr: links.ErrSlugTaken, wantStatus: http.StatusConflict, wantError: "slug_taken"},
		{name: "internal error", storeErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantError: "internal_error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &stubLinkStore{}
			store.create = func(context.Context, links.CreateParams) (links.Link, error) {
				return links.Link{}, tc.storeErr
			}
			router := newLinksTestRouter(store)
			rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/links", "user_1", `{"url":"https://example.com"}`)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if body := decodeBody(t, rec); body["error"] != tc.wantError {
				t.Fatalf("expected %q, got %v", tc.wantError, body["error"])
			}
		})
	}
}

func TestListLinks(t *testing.T) {
	createdAt := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var gotUserID string
	var gotLimit, gotOffset int

	store := &stubLinkStore{}
	store.list = func(_ context.Context, userID string, limit, offset int) ([]links.Link, int64, error) {
		gotUserID, gotLimit, gotOffset = userID, limit, offset
		return []links.Link{
			{ID: "l1", UserID: userID, URL: "https://one.example", Slug: "one", CreatedAt: createdAt, UpdatedAt: createdAt},
			{ID: "l2", UserID: userID, URL: "https://two.example", Slug: "two", HasPassword: true, CreatedAt: createdAt, UpdatedAt: createdAt},
		}, 5, nil
	}

	router := newLinksTestRouter(store)
	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links?limit=2&offset=3", "user_1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if gotUserID != "user_1" || gotLimit != 2 || gotOffset != 3 {
		t.Fatalf("unexpected store args: user=%q limit=%d offset=%d", gotUserID, gotLimit, gotOffset)
	}

	var body struct {
		Items  []map[string]any `json:"items"`
		Total  int64            `json:"total"`
		Limit  int              `json:"limit"`
		Offset int              `json:"offset"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Items) != 2 || body.Total != 5 || body.Limit != 2 || body.Offset != 3 {
		t.Fatalf("unexpected list response: %+v", body)
	}
	if body.Items[0]["expiresAt"] != nil {
		t.Fatalf("expected null expiresAt, got %v", body.Items[0]["expiresAt"])
	}
}

func TestListLinksEmptyAndPaginationErrors(t *testing.T) {
	store := &stubLinkStore{}
	store.list = func(context.Context, string, int, int) ([]links.Link, int64, error) {
		return nil, 0, nil
	}
	router := newLinksTestRouter(store)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links", "user_1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("expected empty items array, got %s", rec.Body.String())
	}

	for _, query := range []string{"limit=0", "limit=101", "limit=abc", "offset=-1", "offset=abc"} {
		t.Run(query, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links?"+query, "user_1", "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestGetLink(t *testing.T) {
	createdAt := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	store := &stubLinkStore{}
	store.get = func(_ context.Context, userID, id string) (links.Link, error) {
		if userID != "user_1" || id != "link_1" {
			t.Fatalf("unexpected store args: user=%q id=%q", userID, id)
		}
		return links.Link{ID: id, UserID: userID, URL: "https://example.com", Slug: "abc", CreatedAt: createdAt, UpdatedAt: createdAt}, nil
	}
	router := newLinksTestRouter(store)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links/link_1", "user_1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if body := decodeBody(t, rec); body["id"] != "link_1" {
		t.Fatalf("unexpected body: %v", body)
	}

	store.get = func(context.Context, string, string) (links.Link, error) {
		return links.Link{}, links.ErrNotFound
	}
	rec = performJSONRequest(t, router, http.MethodGet, "/api/v1/links/missing", "user_1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpdateLink(t *testing.T) {
	createdAt := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var gotParams links.UpdateParams
	var gotUserID, gotID string

	store := &stubLinkStore{}
	store.update = func(_ context.Context, userID, id string, params links.UpdateParams) (links.Link, error) {
		gotUserID, gotID, gotParams = userID, id, params
		return links.Link{
			ID:          id,
			UserID:      userID,
			URL:         *params.URL.Value,
			Slug:        *params.Slug.Value,
			HasPassword: false,
			CreatedAt:   createdAt,
			UpdatedAt:   createdAt,
		}, nil
	}
	router := newLinksTestRouter(store)

	rec := performJSONRequest(
		t,
		router,
		http.MethodPatch,
		"/api/v1/links/link_1",
		"user_1",
		`{"url":"https://new.example/x","slug":"new_slug","password":null,"expiresAt":null}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if gotUserID != "user_1" || gotID != "link_1" {
		t.Fatalf("unexpected store args: user=%q id=%q", gotUserID, gotID)
	}
	if !gotParams.URL.Set || gotParams.URL.Value == nil || *gotParams.URL.Value != "https://new.example/x" {
		t.Fatalf("unexpected URL update params: %+v", gotParams.URL)
	}
	if !gotParams.Slug.Set || gotParams.Slug.Value == nil || *gotParams.Slug.Value != "new_slug" {
		t.Fatalf("unexpected slug update params: %+v", gotParams.Slug)
	}
	if !gotParams.PasswordHash.Set || gotParams.PasswordHash.Value != nil {
		t.Fatalf("expected password to be cleared, got %+v", gotParams.PasswordHash)
	}
	if !gotParams.ExpiresAt.Set || gotParams.ExpiresAt.Value != nil {
		t.Fatalf("expected expiresAt to be cleared, got %+v", gotParams.ExpiresAt)
	}
}

func TestUpdateLinkPasswordHashAndValidation(t *testing.T) {
	var gotParams links.UpdateParams
	store := &stubLinkStore{}
	store.update = func(_ context.Context, userID, id string, params links.UpdateParams) (links.Link, error) {
		gotParams = params
		return links.Link{ID: id, UserID: userID, URL: "https://example.com", Slug: "abc", HasPassword: true}, nil
	}
	router := newLinksTestRouter(store)

	rec := performJSONRequest(t, router, http.MethodPatch, "/api/v1/links/link_1", "user_1", `{"password":"newpass"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !gotParams.PasswordHash.Set || gotParams.PasswordHash.Value == nil {
		t.Fatalf("expected hashed password, got %+v", gotParams.PasswordHash)
	}
	if !strings.HasPrefix(*gotParams.PasswordHash.Value, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("unexpected password hash: %q", *gotParams.PasswordHash.Value)
	}

	invalidBodies := []string{
		`{}`,
		`{"url":null}`,
		`{"slug":null}`,
		`{"url":"ftp://bad.example"}`,
		`{"slug":"bad slug"}`,
		`{"password":""}`,
		`{"extra":true}`,
	}
	for _, body := range invalidBodies {
		t.Run(body, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodPatch, "/api/v1/links/link_1", "user_1", body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}

	for _, tc := range []struct {
		storeErr   error
		wantStatus int
		wantError  string
	}{
		{storeErr: links.ErrSlugTaken, wantStatus: http.StatusConflict, wantError: "slug_taken"},
		{storeErr: links.ErrNotFound, wantStatus: http.StatusNotFound, wantError: "not_found"},
	} {
		store.update = func(context.Context, string, string, links.UpdateParams) (links.Link, error) {
			return links.Link{}, tc.storeErr
		}
		rec := performJSONRequest(t, router, http.MethodPatch, "/api/v1/links/link_1", "user_1", `{"url":"https://example.com"}`)
		if rec.Code != tc.wantStatus || decodeBody(t, rec)["error"] != tc.wantError {
			t.Fatalf("unexpected error response: %d %s", rec.Code, rec.Body.String())
		}
	}
}

func TestDeleteLink(t *testing.T) {
	var gotUserID, gotID string
	store := &stubLinkStore{}
	store.delete = func(_ context.Context, userID, id string) error {
		gotUserID, gotID = userID, id
		return nil
	}
	router := newLinksTestRouter(store)

	rec := performJSONRequest(t, router, http.MethodDelete, "/api/v1/links/link_1", "user_1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %q", rec.Body.String())
	}
	if gotUserID != "user_1" || gotID != "link_1" {
		t.Fatalf("unexpected store args: user=%q id=%q", gotUserID, gotID)
	}

	store.delete = func(context.Context, string, string) error {
		return links.ErrNotFound
	}
	rec = performJSONRequest(t, router, http.MethodDelete, "/api/v1/links/missing", "user_1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestListLogs(t *testing.T) {
	createdAt := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	country := "SG"
	city := "Singapore"
	clientType := "browser"
	deviceType := "desktop"
	osName := "Windows"
	browser := "Chrome"
	var gotUserID, gotLinkID string
	var gotLimit, gotOffset int

	store := &stubLinkStore{}
	store.listLogs = func(_ context.Context, userID, linkID string, limit, offset int) ([]links.Log, int64, error) {
		gotUserID, gotLinkID, gotLimit, gotOffset = userID, linkID, limit, offset
		return []links.Log{
			{
				ID:         2,
				LinkID:     linkID,
				Country:    &country,
				City:       &city,
				IPAddress:  "185.36.193.85",
				UserAgent:  "Chrome",
				ClientType: &clientType,
				DeviceType: &deviceType,
				OS:         &osName,
				Browser:    &browser,
				CreatedAt:  createdAt,
			},
			{
				ID:        1,
				LinkID:    linkID,
				IPAddress: "127.0.0.1",
				UserAgent: "",
				CreatedAt: createdAt,
			},
		}, 2, nil
	}
	router := newLinksTestRouter(store)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links/link_1/logs?limit=10&offset=1", "user_1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if gotUserID != "user_1" || gotLinkID != "link_1" || gotLimit != 10 || gotOffset != 1 {
		t.Fatalf("unexpected store args: user=%q link=%q limit=%d offset=%d", gotUserID, gotLinkID, gotLimit, gotOffset)
	}

	var body struct {
		Items  []map[string]any `json:"items"`
		Total  int64            `json:"total"`
		Limit  int              `json:"limit"`
		Offset int              `json:"offset"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Items) != 2 || body.Total != 2 || body.Limit != 10 || body.Offset != 1 {
		t.Fatalf("unexpected logs response: %+v", body)
	}
	if body.Items[0]["country"] != "SG" || body.Items[0]["city"] != "Singapore" {
		t.Fatalf("unexpected geo fields: %v", body.Items[0])
	}
	if body.Items[1]["country"] != nil || body.Items[1]["city"] != nil {
		t.Fatalf("expected null geo fields, got %v", body.Items[1])
	}

	for _, query := range []string{"limit=0", "offset=-1"} {
		rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/links/link_1/logs?"+query, "user_1", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %s, got %d", query, rec.Code)
		}
	}

	store.listLogs = func(context.Context, string, string, int, int) ([]links.Log, int64, error) {
		return nil, 0, links.ErrNotFound
	}
	rec = performJSONRequest(t, router, http.MethodGet, "/api/v1/links/missing/logs", "user_1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
