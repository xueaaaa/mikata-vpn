package order

import (
	"encoding/json"
	errors2 "errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend/middleware"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
	"github.com/xueaaaa/mikata-vpn/internal/service/order"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment"
)

type OrderHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	Pay(w http.ResponseWriter, r *http.Request)
	HandleWebhook(w http.ResponseWriter, r *http.Request)
}

type orderHandler struct {
	orderService   order.OrderService
	paymentService payment.PaymentService
	pgRegistry     *payment_gateway.PaymentGatewayRegistry
	validator      *validator.Validate
	logger         *slog.Logger
}

func NewHandler(
	orderService order.OrderService,
	paymentService payment.PaymentService,
	pgRegistry *payment_gateway.PaymentGatewayRegistry,
	validator *validator.Validate,
	logger *slog.Logger,
) OrderHandler {
	return &orderHandler{
		orderService:   orderService,
		paymentService: paymentService,
		pgRegistry:     pgRegistry,
		validator:      validator,
		logger:         logger,
	}
}

// Create godoc
// @Summary Create an order
// @Tags Orders
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body CreateOrderRequestDTO true "Request body"
// @Success 201 {object} CreateOrderResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 422 {object} errors.ErrorResponse "Unprocessable entity"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /order/ [post]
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
	id, err := h.orderService.Create(r.Context(), usr.ID, dto.PlanID, dto.PaymentProviderID)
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

// Get godoc
// @Summary Get an order
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Orders
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetOrderRequestDTO true "Request body"
// @Success 200 {object} order.Order
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 {object} errors.ErrorResponse "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /order/ [get]
func (h *orderHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetOrderRequestDTO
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

	user, ok := middleware.GetUser(r.Context())
	if !ok {
		util.WriteError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
		return
	}

	o, err := h.orderService.Get(r.Context(), dto.ID)
	if err != nil {
		if errors2.Is(err, errors.ErrOrderNotFound) {
			util.WriteError(w, http.StatusNotFound, errors.ErrOrderNotFound.Error())
			return
		}
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}
	if o.UserID != user.ID {
		util.WriteError(w, http.StatusNotFound, errors.ErrOrderNotFound.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	util.WriteResponse(w, http.StatusOK, o)
}

// Pay godoc
// @Summary Initiate order payment
// @Tags Orders
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body PayRequestDTO true "Request body"
// @Success 201 {object} PayResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /order/pay [post]
func (h *orderHandler) Pay(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto PayRequestDTO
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

	user, _ := middleware.GetUser(r.Context())

	id, paymentURL, err := h.paymentService.Create(r.Context(), dto.OrderID, user.ID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPaymentGatewayCreate):
			util.WriteError(w, http.StatusBadRequest, err.Error())
		case errors2.Is(err, errors.ErrOrderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, PayResponseDTO{
		InternalPaymentID: id,
		PaymentURL:        paymentURL,
	})
}

// HandleWebhook godoc
// @Summary Handle payment webhook
// @Description Payload depends on the provider. The currently registered mock provider expects the documented JSON fields.
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param provider path string true "Payment provider code"
// @Param request body MockWebhookRequest true "Mock provider webhook payload"
// @Success 200 "Webhook processed"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error"
// @Router /webhooks/payments/{provider} [post]
func (h *orderHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	providerCode := chi.URLParam(r, "provider")
	gateway, ok := h.pgRegistry.Get(providerCode)
	if !ok {
		util.WriteError(w, http.StatusNotFound, errors.ErrPaymentProviderNotFound.Error())
		return
	}

	event, err := gateway.VerifyWebhook(r)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.paymentService.ApplyWebhook(r.Context(), event.ExternalID, payment.PaymentStatus(event.Status))
	if err != nil {
		if errors2.Is(err, errors.ErrPaymentNotFound) {
			util.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	util.WriteResponse(w, http.StatusOK, nil)
}
