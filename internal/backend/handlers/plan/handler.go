package plan

import (
	"encoding/json"
	errors2 "errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend/util"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
)

type PlanHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	CreateTrial(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	GetAll(w http.ResponseWriter, r *http.Request)
	GetTrial(w http.ResponseWriter, r *http.Request)
	GetAllTrials(w http.ResponseWriter, r *http.Request)
	ChangeName(w http.ResponseWriter, r *http.Request)
	ChangeDescription(w http.ResponseWriter, r *http.Request)
	ChangeDevicesSupported(w http.ResponseWriter, r *http.Request)
	ChangeTrafficLimit(w http.ResponseWriter, r *http.Request)
	ChangeDuration(w http.ResponseWriter, r *http.Request)
	ChangeActive(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type planHandler struct {
	service   plan.PlanService
	validator *validator.Validate
	logger    *slog.Logger
}

func NewHandler(
	service plan.PlanService,
	validator *validator.Validate,
	logger *slog.Logger,
) PlanHandler {
	return &planHandler{
		service:   service,
		validator: validator,
		logger:    logger,
	}
}

// Create godoc
// @Summary Create a plan
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body CreatePlanRequestDTO true "Request body"
// @Success 201 {object} CreatePlanResponseDTO
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/ [post]
func (h *planHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreatePlanRequestDTO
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
		dto.Name,
		dto.Description,
		dto.DevicesSupported,
		dto.TrafficLimitGB,
		dto.DurationDays,
		dto.IsActive)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrInvalidDevicesCount) ||
			errors2.Is(err, errors.ErrInvalidTrafficLimit) ||
			errors2.Is(err, errors.ErrInvalidDurationDays):
			util.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreatePlanResponseDTO{
		ID: id,
	})
}

func (h *planHandler) CreateTrial(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto CreateTrialPlanRequestDTO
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

	id, err := h.service.CreateTrial(
		r.Context(),
		dto.Name,
		dto.Description,
		dto.DevicesSupported,
		dto.TrafficLimitGB,
		dto.DurationDays,
		dto.IsActive)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrTrialAlreadyExists):
			util.WriteError(w, http.StatusConflict, err.Error())
		case errors2.Is(err, errors.ErrInvalidDevicesCount) ||
			errors2.Is(err, errors.ErrInvalidTrafficLimit) ||
			errors2.Is(err, errors.ErrInvalidDurationDays):
			util.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusCreated, CreatePlanResponseDTO{
		ID: id,
	})
}

// Get godoc
// @Summary Get a plan
// @Description This endpoint reads a JSON request body. Browser-based Swagger UI cannot send GET bodies; use an HTTP client such as curl.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body GetPlanRequestDTO true "Request body"
// @Success 200 {object} plan.Plan
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/ [get]
func (h *planHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto GetPlanRequestDTO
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

	plan, err := h.service.Get(r.Context(), dto.ID)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, plan)
}

// GetAll godoc
// @Summary Get all plans
// @Tags Plans
// @Produce json
// @Security TelegramAuth
// @Success 200 {array} plan.Plan
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/all [get]
func (h *planHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	plans, err := h.service.GetAll(r.Context())
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	util.WriteResponse(w, http.StatusOK, plans)
}

func (h *planHandler) GetTrial(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	plan, err := h.service.GetTrial(r.Context())
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusOK, plan)
}

// GetTrials godoc
// @Summary List active and inactive trial plans (admin only)
// @Tags Plans
// @Produce json
// @Security TelegramAuth
// @Success 200 {array} plan.Plan
// @Failure 401 "Unauthorized"
// @Failure 403 "Forbidden"
// @Failure 500 {object} errors.ErrorResponse
// @Router /plan/trial [get]
func (h *planHandler) GetAllTrials(w http.ResponseWriter, r *http.Request) {
	plans, err := h.service.GetAllTrials(r.Context())
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}
	util.WriteResponse(w, http.StatusOK, plans)
}

// ChangeName godoc
// @Summary Change plan name
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeNamePlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/name [patch]
func (h *planHandler) ChangeName(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeNamePlanRequestDTO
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

	err = h.service.ChangeName(r.Context(), dto.ID, dto.NewName)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// ChangeDescription godoc
// @Summary Change plan description
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeDescriptionPlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/description [patch]
func (h *planHandler) ChangeDescription(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeDescriptionPlanRequestDTO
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

	err = h.service.ChangeDescription(r.Context(), dto.ID, dto.NewDescription)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// ChangeDevicesSupported godoc
// @Summary Change supported devices
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeDevicesSupportedPlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/devices [patch]
func (h *planHandler) ChangeDevicesSupported(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeDevicesSupportedPlanRequestDTO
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

	err = h.service.ChangeDevicesSupported(r.Context(), dto.ID, dto.NewDevicesSupported)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// ChangeTrafficLimit godoc
// @Summary Change traffic limit
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeTrafficLimitPlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/traffic [patch]
func (h *planHandler) ChangeTrafficLimit(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeTrafficLimitPlanRequestDTO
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

	err = h.service.ChangeTrafficLimit(r.Context(), dto.ID, dto.NewTrafficLimGB)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}

// ChangeDuration godoc
// @Summary Change plan duration
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeDurationPlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/duration [patch]
func (h *planHandler) ChangeDuration(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeDurationPlanRequestDTO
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

	err = h.service.ChangeDuration(r.Context(), dto.ID, dto.NewDurationDays)
	if err != nil {
		switch {
		case errors2.Is(err, errors.ErrPlanNotFound):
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
// @Summary Change plan active status
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body ChangeActivePlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/active [patch]
func (h *planHandler) ChangeActive(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto ChangeActivePlanRequestDTO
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
		case errors2.Is(err, errors.ErrTrialAlreadyExists):
			util.WriteError(w, http.StatusConflict, err.Error())
		case errors2.Is(err, errors.ErrPlanNotFound):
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
// @Summary Delete a plan
// @Description Requires administrator access.
// @Tags Plans
// @Accept json
// @Produce json
// @Security TelegramAuth
// @Param request body DeletePlanRequestDTO true "Request body"
// @Success 204 "No content"
// @Failure 400 {object} errors.ErrorResponse "Invalid request"
// @Failure 401 "Unauthorized (middleware may return plain text)"
// @Failure 403 "Forbidden (middleware may return plain text)"
// @Failure 404 {object} errors.ErrorResponse "Not found"
// @Failure 500 {object} errors.ErrorResponse "Internal server error (middleware may return plain text)"
// @Router /plan/ [delete]
func (h *planHandler) Delete(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
		return
	}

	var dto DeletePlanRequestDTO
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
		case errors2.Is(err, errors.ErrPlanNotFound):
			util.WriteError(w, http.StatusNotFound, err.Error())
		default:
			h.logger.Error(err.Error())
			util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		}
		return
	}

	util.WriteResponse(w, http.StatusNoContent, nil)
}
