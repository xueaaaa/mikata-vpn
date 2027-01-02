package user

import (
	"encoding/json"
	errors2 "errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend/middleware"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type UserHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	UsedTrial(w http.ResponseWriter, r *http.Request)
	ChangeUsername(w http.ResponseWriter, r *http.Request)
	Block(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	service   user.UserService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service user.UserService,
	validator *validator.Validate,
	logger *slog.Logger,
) UserHandler {
	return &userHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

// Create godoc
// @Summary Create a user
// @Tags Users
// @Accept json
// @Produce json
// @Param request body CreateUserRequestDTO true "Request body"
// @Success 201 {object} CreateUserResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 409 {object} errors.ErrorResponse "Conflict"
// @Failure 500 {object} errors.ErrorResponse "Internal server error"
// @Router /user/ [post]
func (h *userHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreateUserRequestDTO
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

	id, err := h.service.Create(r.Context(), dto.TelegramID, dto.Username)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrUserAlreadyExists):
			util.WriteError(w, http.StatusConflict, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreateUserResponseDTO{
		ID: id,
	})
}

// Get godoc
// @Summary Get a user
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl. Allowed for the target user or an administrator.
// @Tags Users
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetUserRequestDTO true "Request body"
// @Success 200 {object} user.User
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 {object} errors.ErrorResponse "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /user/ [get]
func (h *userHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetUserRequestDTO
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

	currentUser, _ := middleware.GetUser(r.Context())
	if dto.TelegramID != currentUser.TelegramID && currentUser.AccessLevel < user.Admin {
		util.WriteError(w, http.StatusForbidden, errors.ErrForbidden.Error())
		return
	}

	user, err := h.service.Get(r.Context(), dto.TelegramID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrUserNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, user)
}

func (h *userHandler) UsedTrial(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	u, _ := middleware.GetUser(r.Context())
	used, err := h.service.UsedTrial(r.Context(), u.ID)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	util.WriteResponse(w, http.StatusOK, UsedTrialResponseDTO{
		TelegramID: u.TelegramID,
		Used:       used,
	})
}

// ChangeUsername godoc
// @Summary Change username
// @Description Allowed for the target user or an administrator.
// @Tags Users
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeUsernameRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 {object} errors.ErrorResponse "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /user/username [patch]
func (h *userHandler) ChangeUsername(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeUsernameRequestDTO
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

	currentUser, _ := middleware.GetUser(r.Context())
	if dto.TelegramID != currentUser.TelegramID && currentUser.AccessLevel < user.Admin {
		util.WriteError(w, http.StatusForbidden, errors.ErrForbidden.Error())
		return
	}

	err = h.service.ChangeUsername(r.Context(), dto.TelegramID, dto.NewUsername)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrUserNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// Block godoc
// @Summary Change user blocked status
// @Description Requires an administrator acting on another user.
// @Tags Users
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body BlockRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 {object} errors.ErrorResponse "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /user/block [patch]
func (h *userHandler) Block(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto BlockRequestDTO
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

	currentUser, _ := middleware.GetUser(r.Context())
	if dto.TelegramID == currentUser.TelegramID || currentUser.AccessLevel < user.Admin {
		util.WriteError(w, http.StatusForbidden, errors.ErrForbidden.Error())
		return
	}

	err = h.service.Block(r.Context(), dto.TelegramID, *dto.Blocked)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrUserNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// Delete godoc
// @Summary Delete a user
// @Description Allowed for the target user or an administrator.
// @Tags Users
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body DeleteUserRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 {object} errors.ErrorResponse "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /user/ [delete]
func (h *userHandler) Delete(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto DeleteUserRequestDTO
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

	currentUser, _ := middleware.GetUser(r.Context())
	if dto.TelegramID != currentUser.TelegramID && currentUser.AccessLevel < user.Admin {
		util.WriteError(w, http.StatusForbidden, errors.ErrForbidden.Error())
		return
	}

	err = h.service.Delete(r.Context(), dto.TelegramID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrUserNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}
