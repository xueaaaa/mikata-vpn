package subscription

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
	"github.com/xueaaaa/mikata-vpn/internal/service/subscription"
)

type SubscriptionHandler interface {
	Trial(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	GetForUser(w http.ResponseWriter, r *http.Request)
	GetByOrder(w http.ResponseWriter, r *http.Request)
	Renew(w http.ResponseWriter, r *http.Request)
}

type subscriptionHandler struct {
	service   subscription.SubscriptionService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service subscription.SubscriptionService,
	validator *validator.Validate,
	logger *slog.Logger,
) SubscriptionHandler {
	return &subscriptionHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

func (h *subscriptionHandler) Trial(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	user, ok := middleware.GetUser(r.Context())
	if !ok {
		util.WriteError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
		return
	}

	id, err := h.service.CreateTrial(r.Context(), user.TelegramID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrTrialAlreadyUsed):
			util.WriteError(w, http.StatusConflict, err.Error())
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError,
				errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, TrialResponseDTO{
		ID: id,
	})
}

// Get godoc
// @Summary Get a subscription
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetSubscriptionRequestDTO true "Request body"
// @Success 200 {object} subscription.Subscription
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 {object} errors.ErrorResponse "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /subscription/ [get]
func (h *subscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetSubscriptionRequestDTO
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

	sub, err := h.service.Get(r.Context(), dto.ID)
	if err != nil {
		if errors2.Is(err, errors.ErrSubscriptionNotFound) {
			util.WriteError(w, http.StatusNotFound, errors.ErrSubscriptionNotFound.Error())
			return
		}
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}
	if sub.UserID != user.ID {
		util.WriteError(w, http.StatusNotFound, errors.ErrSubscriptionNotFound.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	util.WriteResponse(w, http.StatusOK, sub)
}

// GetForUser godoc
// @Summary List subscriptions for the authenticated user
// @Tags Subscriptions
// @Produce json
// @Security TelegramAuth
// @Success 200 {array} subscription.Subscription
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /subscription/all [get]
func (h *subscriptionHandler) GetForUser(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		util.WriteError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
		return
	}

	subs, err := h.service.GetForUser(r.Context(), user.ID)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	util.WriteResponse(w, http.StatusOK, subs)
}

// GetByOrder godoc
// @Summary Get a subscription by order ID
// @Description A renewal order can reference a subscription before payment. Check the order status and subscription_applied_at separately.
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetByOrderSubscriptionRequestDTO true "Request body"
// @Success 200 {object} subscription.Subscription
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 {object} errors.ErrorResponse "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /subscription/order [get]
func (h *subscriptionHandler) GetByOrder(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetByOrderSubscriptionRequestDTO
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

	sub, err := h.service.GetByOrder(r.Context(), dto.OrderID)
	if err != nil {
		if errors2.Is(err, errors.ErrSubscriptionNotFound) {
			util.WriteError(w, http.StatusNotFound, errors.ErrSubscriptionNotFound.Error())
			return
		}
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}
	if sub.UserID != user.ID {
		util.WriteError(w, http.StatusNotFound, errors.ErrSubscriptionNotFound.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	util.WriteResponse(w, http.StatusOK, sub)
}

// Renew godoc
// @Summary Create a subscription renewal order
// @Description Returns an unpaid order for the current plan. Use POST /order/pay to initiate payment.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body RenewSubscriptionRequestDTO true "Subscription ID and payment provider ID"
// @Success 201 {object} RenewSubscriptionResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Subscription not found"
// @Failure 422 {object} errors.ErrorResponse "Renewal unavailable"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /subscription/renew [post]
func (h *subscriptionHandler) Renew(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto RenewSubscriptionRequestDTO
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

	orderID, err := h.service.CreateRenewalOrder(
		r.Context(),
		user.ID,
		dto.ID,
		dto.PaymentProviderID,
	)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrSubscriptionNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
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

	util.WriteResponse(w, http.StatusCreated, RenewSubscriptionResponseDTO{
		OrderID: orderID,
	})
}
