package user

import (
	"encoding/json"
	"gost/internal/apperr"
	"gost/internal/middleware"
	"gost/internal/utils"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

var (
	errInvalidSettings = apperr.New(apperr.KindInvalid, "invalid settings")
	errInvalidLimit    = apperr.New(apperr.KindInvalid, "invalid storage limit")
)

type UserHandler struct {
	service UserServiceInterface
	resp    *apperr.Responder
}

func NewUserHandler(srv UserServiceInterface, resp *apperr.Responder) *UserHandler {
	return &UserHandler{
		service: srv,
		resp:    resp,
	}
}

func (h *UserHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.ListUsers)
	r.Get("/storage", h.GetStorage)
	r.Put("/{id}/storage-limit", h.SetStorageLimit)
	return r
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	result, err := h.service.ListUsers(r.Context(), r.URL.Query().Get("cursor"), pageSize)
	if err != nil {
		h.resp.AdminError(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, result)
}

func (h *UserHandler) GetStorage(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetStorage(r.Context())
	if err != nil {
		h.resp.AdminError(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, result)
}

// SetStorageLimit sets or removes one user's storage limit. The users routes are an admin view, so their errors go
// out unfiltered.
func (h *UserHandler) SetStorageLimit(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.URLParamID(r, "id")
	if err != nil {
		h.resp.AdminError(w, r, err)
		return
	}

	var req StorageLimitRequest
	var limit *int64
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.StorageLimitBytes) == 0 ||
		json.Unmarshal(req.StorageLimitBytes, &limit) != nil || (limit != nil && *limit < 1) {
		h.resp.AdminError(w, r, errInvalidLimit)
		return
	}

	result, err := h.service.SetStorageLimit(r.Context(), userID, limit)
	if err != nil {
		h.resp.AdminError(w, r, err)
		return
	}

	message := "Storage limit removed for " + result.Email + "."
	if limit != nil {
		message = "Storage limit set to " + utils.FormatSize(*limit) + " for " + result.Email + "."
	}
	h.resp.JSON(w, http.StatusOK, StorageLimitResponse{
		SuccessResponse: apperr.SuccessResponse{Title: "Success", Message: message},
		User:            result,
	})
}

func (h *UserHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, apperr.New(apperr.KindUnauthorized, "unauthenticated"))
		return
	}

	result, err := h.service.GetSettings(r.Context(), userID)
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, result)
}

// SaveSettings answers with the saved settings and no message: the page saves each switch as it changes.
func (h *UserHandler) SaveSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, apperr.New(apperr.KindUnauthorized, "unauthenticated"))
		return
	}

	var req SettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		req.SortFavoritesFirst == nil || req.SortFoldersFirst == nil || req.ShowHidden == nil || req.ShowExtensions == nil ||
		req.Use24HourClock == nil {
		h.resp.Error(w, r, errInvalidSettings)
		return
	}

	result, err := h.service.SaveSettings(r.Context(), userID, Settings{
		SortFavoritesFirst: *req.SortFavoritesFirst,
		SortFoldersFirst:   *req.SortFoldersFirst,
		ShowHidden:         *req.ShowHidden,
		ShowExtensions:     *req.ShowExtensions,
		Use24HourClock:     *req.Use24HourClock,
	})
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, result)
}
