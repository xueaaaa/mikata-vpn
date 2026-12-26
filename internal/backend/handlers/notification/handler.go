package notification

import (
	"encoding/json"
	errors2 "errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
)

type NotificationHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	GetUnsent(w http.ResponseWriter, r *http.Request)
	MarkSent(w http.ResponseWriter, r *http.Request)
}

type notificationHandler struct {
	service   notification.NotificationService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service notification.NotificationService,
	validator *validator.Validate,
	logger *slog.Logger,
) NotificationHandler {
	return &notificationHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

// Create godoc
// @Summary Create a notification
// @Description Requires administrator access.
// @Tags Notifications
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body CreateNotificationRequestDTO true "Set user_ids to [] to notify all unblocked users at creation time."
// @Success 201 {object} CreateNotificationResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /notification/ [post]
func (h *notificationHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreateNotificationRequestDTO
	err = json.Unmarshal(data, &dto)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	err = h.validator.StructCtx(r.Context(), dto)
	if err != nil {
		valErr := util.CompileValidationError(err)
		switch {
		case errors2.Is(valErr, errors.ErrInternalServerError):
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, valErr.Error())
		default:
			util.WriteError(w, http.StatusBadRequest, valErr.Error())
		}

		return
	}

	id, err := h.service.Create(
		r.Context(),
		dto.UserIDs,
		dto.Type,
		dto.Message,
		dto.SendAt)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreateNotificationResponseDTO{
		ID: id,
	})
}

// Get godoc
// @Summary Get a notification
// @Description Requires administrator access. This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Notifications
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetNotificationRequestDTO true "Request body"
// @Success 200 {object} notification.Notification
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /notification/ [get]
func (h *notificationHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetNotificationRequestDTO
	err = json.Unmarshal(data, &dto)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	err = h.validator.StructCtx(r.Context(), dto)
	if err != nil {
		valErr := util.CompileValidationError(err)
		switch {
		case errors2.Is(valErr, errors.ErrInternalServerError):
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, valErr.Error())
		default:
			util.WriteError(w, http.StatusBadRequest, valErr.Error())
		}

		return
	}

	notification, err := h.service.Get(r.Context(), dto.ID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrNotificationNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, notification)
}

// GetUnsent godoc
// @Summary Get unsent notifications
// @Description Requires administrator access.
// @Tags Notifications
// @Produce json
// @Security TelegramAuth
// @Success 200 {array} notification.Notification
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /notification/unsent [get]
func (h *notificationHandler) GetUnsent(w http.ResponseWriter, r *http.Request) {
	notifications, err := h.service.GetUnsent(r.Context())
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	util.WriteResponse(w, http.StatusOK, notifications)
}

// MarkSent godoc
// @Summary Mark a notification as sent to a recipient
// @Description Requires administrator access.
// @Tags Notifications
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body MarkSentNotificationRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /notification/sent [patch]
func (h *notificationHandler) MarkSent(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto MarkSentNotificationRequestDTO
	err = json.Unmarshal(data, &dto)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	err = h.validator.StructCtx(r.Context(), dto)
	if err != nil {
		valErr := util.CompileValidationError(err)
		switch {
		case errors2.Is(valErr, errors.ErrInternalServerError):
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, valErr.Error())
		default:
			util.WriteError(w, http.StatusBadRequest, valErr.Error())
		}

		return
	}

	err = h.service.MarkSent(r.Context(), dto.NotificationID, dto.UserID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrNotificationNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}
