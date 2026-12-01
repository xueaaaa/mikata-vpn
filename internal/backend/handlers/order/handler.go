package order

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
	"github.com/xueaaaa/mikata-vpn/internal/service/order"
)

type OrderHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
}

type orderHandler struct {
	service   order.OrderService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service order.OrderService,
	validator *validator.Validate,
	logger *slog.Logger,
) OrderHandler {
	return &orderHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

func (h *orderHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreateOrderRequestDTO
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

	usr, _ := middleware.GetUser(r.Context())
	id, err := h.service.Create(r.Context(), usr.ID, dto.PlanID, dto.PaymentMethodID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrOrderOptionUnavailable):
			util.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		case errors2.Is(err, errors.ErrUserNotFound) || errors2.Is(err, errors.ErrLinkingPlan):
			util.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreateOrderResponseDTO{
		ID: id,
	})
}
