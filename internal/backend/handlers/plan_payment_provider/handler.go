package plan_payment_provider

import (
	"encoding/json"
	errors2 "errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
)

type PlanPaymentProviderHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	GetForPlan(w http.ResponseWriter, r *http.Request)
	ChangePrice(w http.ResponseWriter, r *http.Request)
	ChangeCurrency(w http.ResponseWriter, r *http.Request)
	ChangeActive(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type planPaymentProviderHandler struct {
	service   plan_payment_provider.PlanPaymentProviderService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service plan_payment_provider.PlanPaymentProviderService,
	validator *validator.Validate,
	logger *slog.Logger,
) PlanPaymentProviderHandler {
	return &planPaymentProviderHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

// Create godoc
// @Summary Create a plan payment provider
// @Description Requires administrator access.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body CreatePlanPaymentProviderRequestDTO true "Request body"
// @Success 201 {object} CreatePlanPaymentProviderResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 409 {object} errors.ErrorResponse "Conflict"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/ [post]
func (h *planPaymentProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreatePlanPaymentProviderRequestDTO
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

	id, err := h.service.Create(r.Context(), dto.PlanID, dto.PaymentProviderID, *dto.Price, dto.Currency, dto.IsActive)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanPaymentProviderAlreadyExists):
			util.WriteError(w, http.StatusConflict, err.Error())
		case errors2.Is(err, errors.ErrInvalidPrice):
			util.WriteError(w, http.StatusBadRequest, err.Error())
		case errors2.Is(err, errors.ErrLinkingPlan) ||
			errors2.Is(err, errors.ErrLinkingPaymentProvider):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreatePlanPaymentProviderResponseDTO{
		ID: id,
	})
}

// Get godoc
// @Summary Get a plan payment provider
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetPlanPaymentProviderRequestDTO true "Request body"
// @Success 200 {object} plan_payment_provider.PlanPaymentProvider
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/ [get]
func (h *planPaymentProviderHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetPlanPaymentProviderRequestDTO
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

	ppp, err := h.service.Get(r.Context(), dto.ID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, ppp)
}

// GetForPlan godoc
// @Summary Get payment providers for a plan
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetForPlanPlanPaymentProviderRequestDTO true "Request body"
// @Success 200 {array} plan_payment_provider.PlanPaymentProvider
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/plan [get]
func (h *planPaymentProviderHandler) GetForPlan(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetForPlanPlanPaymentProviderRequestDTO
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

	ppps, err := h.service.GetForPlan(r.Context(), dto.PlanID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, ppps)
}

// ChangePrice godoc
// @Summary Change price
// @Description Requires administrator access.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangePricePlanPaymentProviderRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/price [patch]
func (h *planPaymentProviderHandler) ChangePrice(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangePricePlanPaymentProviderRequestDTO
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

	err = h.service.ChangePrice(r.Context(), dto.ID, *dto.NewPrice)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrInvalidPrice):
			util.WriteError(w, http.StatusBadRequest, err.Error())
		case errors2.Is(err, errors.ErrPlanPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// ChangeCurrency godoc
// @Summary Change currency
// @Description Requires administrator access.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeCurrencyPlanPaymentProviderRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/currency [patch]
func (h *planPaymentProviderHandler) ChangeCurrency(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeCurrencyPlanPaymentProviderRequestDTO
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

	err = h.service.ChangeCurrency(r.Context(), dto.ID, dto.NewCurrency)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// ChangeActive godoc
// @Summary Change active status
// @Description Requires administrator access.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeActivePlanPaymentProviderRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/active [patch]
func (h *planPaymentProviderHandler) ChangeActive(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeActivePlanPaymentProviderRequestDTO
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

	err = h.service.ChangeActive(r.Context(), dto.ID, *dto.IsActive)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanPaymentProviderNotFound):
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
// @Summary Delete a plan payment provider
// @Description Requires administrator access.
// @Tags Plan Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body DeletePlanPaymentProviderRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan-payment-provider/ [delete]
func (h *planPaymentProviderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto DeletePlanPaymentProviderRequestDTO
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

	err = h.service.Delete(r.Context(), dto.ID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}
