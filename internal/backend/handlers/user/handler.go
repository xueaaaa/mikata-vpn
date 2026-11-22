package user

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/xueaaaa/mikata-vpn/internal/backend/errors"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type UserHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	service user.UserService
	logger  *slog.Logger
}

func NewHandler(service user.UserService, logger *slog.Logger) UserHandler {
	return &userHandler{
		service: service,
		logger:  logger,
	}
}

func (h *userHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest)
		return
	}

	var dto CreateUserRequestDTO
	err = json.Unmarshal(data, &dto)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest)
		return
	}

	id, err := h.service.Create(r.Context(), dto.TelegramID, dto.Username)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrCreatingUser)
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreateUserResponseDTO{
		ID: id,
	})
}

func (h *userHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest)
		return
	}

	var dto GetUserRequestDTO
	err = json.Unmarshal(data, &dto)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest)
		return
	}

	user, err := h.service.Get(r.Context(), dto.TelegramID)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrGettingUser)
		return
	}

	util.WriteResponse(w, http.StatusOK, user)
}
