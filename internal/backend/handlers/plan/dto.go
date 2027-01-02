package plan

import "uuid"

type CreatePlanRequestDTO struct {
	Name             string  `json:"name" validate:"required,min=3,max=255"`
	Description      *string `json:"description" validate:"omitempty"`
	DevicesSupported int     `json:"devices_supported" validate:"required,gt=0,lte=100"`
	TrafficLimitGB   *int    `json:"traffic_limit_gb" validate:"omitempty,gt=0,lte=2147483647"`
	DurationDays     int     `json:"duration_days" validate:"required,gt=0,lte=106751"`
	IsActive         bool    `json:"is_active"`
}

type CreateTrialPlanRequestDTO struct {
	Name             string  `json:"name" validate:"required,min=3,max=255"`
	Description      *string `json:"description" validate:"omitempty"`
	DevicesSupported int     `json:"devices_supported" validate:"required,gt=0,lte=100"`
	TrafficLimitGB   *int    `json:"traffic_limit_gb" validate:"omitempty,gt=0,lte=2147483647"`
	DurationDays     int     `json:"duration_days" validate:"required,gt=0,lte=106751"`
	IsActive         bool    `json:"is_active"`
}

type CreatePlanResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetPlanRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type ChangeNamePlanRequestDTO struct {
	ID      uuid.UUID `json:"id" validate:"required"`
	NewName string    `json:"new_name" validate:"required,min=3,max=255"`
}

type ChangeDescriptionPlanRequestDTO struct {
	ID             uuid.UUID `json:"id" validate:"required"`
	NewDescription *string   `json:"new_description" validate:"omitempty"`
}

type ChangeDevicesSupportedPlanRequestDTO struct {
	ID                  uuid.UUID `json:"id" validate:"required"`
	NewDevicesSupported int       `json:"new_devices_supported" validate:"required,gt=0,lte=100"`
}

type ChangeTrafficLimitPlanRequestDTO struct {
	ID              uuid.UUID `json:"id" validate:"required"`
	NewTrafficLimGB *int      `json:"new_traffic_limit_gb" validate:"omitempty,gt=0,lte=2147483647"`
}

type ChangeDurationPlanRequestDTO struct {
	ID              uuid.UUID `json:"id" validate:"required"`
	NewDurationDays int       `json:"new_duration_days" validate:"required,gt=0,lte=106751"`
}

type ChangeActivePlanRequestDTO struct {
	ID       uuid.UUID `json:"id" validate:"required"`
	IsActive *bool     `json:"is_active" validate:"required"`
}

type DeletePlanRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}
