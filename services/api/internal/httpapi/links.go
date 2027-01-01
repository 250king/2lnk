package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/250king/2lnk/services/api/internal/links"
	"github.com/250king/2lnk/services/api/internal/password"
)

type LinkStore interface {
	Create(ctx context.Context, params links.CreateParams) (links.Link, error)
	List(ctx context.Context, userID string, limit, offset int) ([]links.Link, int64, error)
	Get(ctx context.Context, userID, id string) (links.Link, error)
	Update(ctx context.Context, userID, id string, params links.UpdateParams) (links.Link, error)
	Delete(ctx context.Context, userID, id string) error
	ListLogs(ctx context.Context, userID, linkID string, limit, offset int) ([]links.Log, int64, error)
}

type linkHandler struct {
	store  LinkStore
	logger *slog.Logger
}

type createLinkRequest struct {
	URL       string     `json:"url"`
	Slug      *string    `json:"slug"`
	Password  *string    `json:"password"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

type updateLinkRequest struct {
	URL       nullableField[string]    `json:"url"`
	Slug      nullableField[string]    `json:"slug"`
	Password  nullableField[string]    `json:"password"`
	ExpiresAt nullableField[time.Time] `json:"expiresAt"`
}

type linkResponse struct {
	ID          string     `json:"id"`
	UserID      string     `json:"userId"`
	URL         string     `json:"url"`
	Slug        string     `json:"slug"`
	HasPassword bool       `json:"hasPassword"`
	ExpiresAt   *time.Time `json:"expiresAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type logResponse struct {
	ID         int64     `json:"id"`
	LinkID     string    `json:"linkId"`
	Country    *string   `json:"country"`
	City       *string   `json:"city"`
	IPAddress  string    `json:"ipAddress"`
	UserAgent  string    `json:"userAgent"`
	ClientType *string   `json:"clientType"`
	DeviceType *string   `json:"deviceType"`
	OS         *string   `json:"os"`
	Browser    *string   `json:"browser"`
	CreatedAt  time.Time `json:"createdAt"`
}

type listResponse[T any] struct {
	Items  []T   `json:"items"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

func formatTime(t time.Time) time.Time {
	return t.UTC()
}

func toLinkResponse(link links.Link) linkResponse {
	var expiresAt *time.Time
	if link.ExpiresAt != nil {
		t := formatTime(*link.ExpiresAt)
		expiresAt = &t
	}
	return linkResponse{
		ID:          link.ID,
		UserID:      link.UserID,
		URL:         link.URL,
		Slug:        link.Slug,
		HasPassword: link.HasPassword,
		ExpiresAt:   expiresAt,
		CreatedAt:   formatTime(link.CreatedAt),
		UpdatedAt:   formatTime(link.UpdatedAt),
	}
}

func toLogResponse(log links.Log) logResponse {
	return logResponse{
		ID:         log.ID,
		LinkID:     log.LinkID,
		Country:    log.Country,
		City:       log.City,
		IPAddress:  log.IPAddress,
		UserAgent:  log.UserAgent,
		ClientType: log.ClientType,
		DeviceType: log.DeviceType,
		OS:         log.OS,
		Browser:    log.Browser,
		CreatedAt:  formatTime(log.CreatedAt),
	}
}

func (h *linkHandler) ensureStore(c *gin.Context) bool {
	if h.store == nil {
		respondInternalError(c, h.logger, "link store is not configured", errors.New("nil link store"))
		return false
	}
	return true
}

func (h *linkHandler) create(c *gin.Context) {
	if !h.ensureStore(c) {
		return
	}

	var req createLinkRequest
	if err := decodeJSON(c, &req); err != nil {
		if errors.Is(err, errRequestTooLarge) {
			respondError(c, http.StatusRequestEntityTooLarge, "payload_too_large", "request body too large")
			return
		}
		respondError(c, http.StatusBadRequest, "invalid_request", "invalid JSON body: "+err.Error())
		return
	}

	urlValue, err := validateURL(req.URL)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	slug := ""
	if req.Slug != nil {
		slug = *req.Slug
		if err := validateSlug(slug); err != nil {
			respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
	}

	var passwordHash *string
	if req.Password != nil {
		if err := validatePassword(*req.Password); err != nil {
			respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		hash, err := password.Hash(*req.Password)
		if err != nil {
			respondInternalError(c, h.logger, "hash link password", err)
			return
		}
		passwordHash = &hash
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t := req.ExpiresAt.UTC()
		expiresAt = &t
	}

	link, err := h.store.Create(c.Request.Context(), links.CreateParams{
		UserID:       currentUserID(c),
		URL:          urlValue,
		Slug:         slug,
		PasswordHash: passwordHash,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		h.handleStoreError(c, "create link", err)
		return
	}

	c.JSON(http.StatusCreated, toLinkResponse(link))
}

func (h *linkHandler) list(c *gin.Context) {
	if !h.ensureStore(c) {
		return
	}

	limit, offset, err := parsePagination(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	items, total, err := h.store.List(c.Request.Context(), currentUserID(c), limit, offset)
	if err != nil {
		h.handleStoreError(c, "list links", err)
		return
	}

	response := listResponse[linkResponse]{
		Items:  make([]linkResponse, 0, len(items)),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	for _, item := range items {
		response.Items = append(response.Items, toLinkResponse(item))
	}
	c.JSON(http.StatusOK, response)
}

func (h *linkHandler) get(c *gin.Context) {
	if !h.ensureStore(c) {
		return
	}

	link, err := h.store.Get(c.Request.Context(), currentUserID(c), c.Param("id"))
	if err != nil {
		h.handleStoreError(c, "get link", err)
		return
	}
	c.JSON(http.StatusOK, toLinkResponse(link))
}

func (h *linkHandler) update(c *gin.Context) {
	if !h.ensureStore(c) {
		return
	}

	var req updateLinkRequest
	if err := decodeJSON(c, &req); err != nil {
		if errors.Is(err, errRequestTooLarge) {
			respondError(c, http.StatusRequestEntityTooLarge, "payload_too_large", "request body too large")
			return
		}
		respondError(c, http.StatusBadRequest, "invalid_request", "invalid JSON body: "+err.Error())
		return
	}

	params := links.UpdateParams{}
	fieldCount := 0

	if req.URL.Set {
		if req.URL.Value == nil {
			respondError(c, http.StatusBadRequest, "invalid_request", "url must not be null")
			return
		}
		urlValue, err := validateURL(*req.URL.Value)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		params.URL = links.Optional[string]{Set: true, Value: &urlValue}
		fieldCount++
	}

	if req.Slug.Set {
		if req.Slug.Value == nil {
			respondError(c, http.StatusBadRequest, "invalid_request", "slug must not be null")
			return
		}
		if err := validateSlug(*req.Slug.Value); err != nil {
			respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		params.Slug = links.Optional[string]{Set: true, Value: req.Slug.Value}
		fieldCount++
	}

	if req.Password.Set {
		if req.Password.Value == nil {
			params.PasswordHash = links.Optional[string]{Set: true, Value: nil}
		} else {
			if err := validatePassword(*req.Password.Value); err != nil {
				respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
				return
			}
			hash, err := password.Hash(*req.Password.Value)
			if err != nil {
				respondInternalError(c, h.logger, "hash link password", err)
				return
			}
			params.PasswordHash = links.Optional[string]{Set: true, Value: &hash}
		}
		fieldCount++
	}

	if req.ExpiresAt.Set {
		if req.ExpiresAt.Value == nil {
			params.ExpiresAt = links.Optional[time.Time]{Set: true, Value: nil}
		} else {
			t := req.ExpiresAt.Value.UTC()
			params.ExpiresAt = links.Optional[time.Time]{Set: true, Value: &t}
		}
		fieldCount++
	}

	if fieldCount == 0 {
		respondError(c, http.StatusBadRequest, "invalid_request", "at least one field must be provided")
		return
	}

	link, err := h.store.Update(c.Request.Context(), currentUserID(c), c.Param("id"), params)
	if err != nil {
		h.handleStoreError(c, "update link", err)
		return
	}
	c.JSON(http.StatusOK, toLinkResponse(link))
}

func (h *linkHandler) delete(c *gin.Context) {
	if !h.ensureStore(c) {
		return
	}

	if err := h.store.Delete(c.Request.Context(), currentUserID(c), c.Param("id")); err != nil {
		h.handleStoreError(c, "delete link", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *linkHandler) listLogs(c *gin.Context) {
	if !h.ensureStore(c) {
		return
	}

	limit, offset, err := parsePagination(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	items, total, err := h.store.ListLogs(
		c.Request.Context(),
		currentUserID(c),
		c.Param("id"),
		limit,
		offset,
	)
	if err != nil {
		h.handleStoreError(c, "list link logs", err)
		return
	}

	response := listResponse[logResponse]{
		Items:  make([]logResponse, 0, len(items)),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	for _, item := range items {
		response.Items = append(response.Items, toLogResponse(item))
	}
	c.JSON(http.StatusOK, response)
}

func (h *linkHandler) handleStoreError(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, links.ErrNotFound):
		respondError(c, http.StatusNotFound, "not_found", "link not found")
	case errors.Is(err, links.ErrSlugTaken):
		respondError(c, http.StatusConflict, "slug_taken", "slug is already in use")
	case errors.Is(err, links.ErrUserNotFound):
		respondError(c, http.StatusUnauthorized, "unauthorized", "user not found")
	default:
		respondInternalError(c, h.logger, operation, err)
	}
}
