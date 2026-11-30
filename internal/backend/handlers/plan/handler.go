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
	Get(w http.ResponseWriter, r *http.Request)
	GetAll(w http.ResponseWriter, r *http.Request)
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

func (h *planHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	plans, err := h.service.GetAll(r.Context())
	if err != nil {
		h.logger.Error(err.Error())
		util.WriteError(w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
		return
	}

	util.WriteResponse(w, http.StatusOK, plans)
}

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
