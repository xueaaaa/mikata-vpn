package user

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/xueaaaa/mikata-vpn/internal/backend/errors"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type UserHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	service user.UserService
}

func NewHandler(service user.UserService) UserHandler {
	return &userHandler{
		service: service,
	}
}

func (h *userHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest)
		return
	}

	var dto CreateUserRequestDTO
	err = json.Unmarshal(data, &dto)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest)
		return
	}

	id, err := h.service.Create(r.Context(), dto.TelegramID, dto.Username)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, errors.ErrCreatingUser)
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreateUserResponseDTO{
		ID: id,
	})
}
