package payment_provider

import (
	"encoding/json"
	errors2 "errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
)

type PaymentProviderHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	ChangeName(w http.ResponseWriter, r *http.Request)
	ChangeActive(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type paymentProviderHandler struct {
	service   payment_provider.PaymentProviderService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service payment_provider.PaymentProviderService,
	validator *validator.Validate,
	logger *slog.Logger,
) PaymentProviderHandler {
	return &paymentProviderHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

// Create godoc
// @Summary Create a payment provider
// @Description Requires administrator access.
// @Tags Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body CreatePaymentProviderRequestDTO true "Request body"
// @Success 201 {object} CreatePaymentProviderResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 409 {object} errors.ErrorResponse "Conflict"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /payment-provider/ [post]
func (h *paymentProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreatePaymentProviderRequestDTO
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

	id, err := h.service.Create(r.Context(), dto.Code, dto.Name, dto.IsActive)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPaymentProviderAlreadyExists):
			util.WriteError(w, http.StatusConflict, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreatePaymentProviderResponseDTO{
		ID: id,
	})
}

// Get godoc
// @Summary Get a payment provider
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetPaymentProviderRequestDTO true "Request body"
// @Success 200 {object} payment_provider.PaymentProvider
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /payment-provider/ [get]
func (h *paymentProviderHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetPaymentProviderRequestDTO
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

	pp, err := h.service.GetByID(r.Context(), dto.ID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, pp)
}

// ChangeName godoc
// @Summary Change provider name
// @Description Requires administrator access.
// @Tags Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeNamePaymentProviderRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /payment-provider/name [patch]
func (h *paymentProviderHandler) ChangeName(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeNamePaymentProviderRequestDTO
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

	err = h.service.ChangeName(r.Context(), dto.Code, dto.NewName)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPaymentProviderNotFound):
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
// @Summary Change provider active status
// @Description Requires administrator access.
// @Tags Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeActivePaymentProviderRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /payment-provider/active [patch]
func (h *paymentProviderHandler) ChangeActive(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeActivePaymentProviderRequestDTO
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

	err = h.service.ChangeActive(r.Context(), dto.Code, *dto.IsActive)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPaymentProviderNotFound):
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
// @Summary Delete a payment provider
// @Description Requires administrator access.
// @Tags Payment Providers
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body DeletePaymentProviderDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /payment-provider/ [delete]
func (h *paymentProviderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto DeletePaymentProviderDTO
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

	err = h.service.Delete(r.Context(), dto.Code)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPaymentProviderNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}
