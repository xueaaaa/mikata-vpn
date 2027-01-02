package plan

import (
	"context"
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
)

type PlanService interface {
	Create(
		ctx context.Context,
		name string,
		description *string,
		devicesSupported int,
		trafficLimitGB *int,
		durationDays int,
		isActive bool,
	) (uuid.UUID, error)
	CreateTrial(
		ctx context.Context,
		name string,
		description *string,
		devicesSupported int,
		trafficLimitGB *int,
		durationDays int,
		isActive bool,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Plan, error)
	GetAll(ctx context.Context) ([]Plan, error)
	GetTrial(ctx context.Context) (Plan, error)
	GetAllTrials(ctx context.Context) ([]Plan, error)
	ChangeName(ctx context.Context, ID uuid.UUID, newName string) error
	ChangeDescription(ctx context.Context, ID uuid.UUID, newDesc *string) error
	ChangeDevicesSupported(ctx context.Context, ID uuid.UUID, newCount int) error
	ChangeTrafficLimit(ctx context.Context, ID uuid.UUID, newTrafficLimGB *int) error
	ChangeDuration(ctx context.Context, ID uuid.UUID, newDurationDays int) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type planService struct {
	repository plan.PlanRepository
}

func NewService(repository plan.PlanRepository) PlanService {
	return &planService{
		repository: repository,
	}
}

func (s *planService) Create(
	ctx context.Context,
	name string,
	description *string,
	devicesSupported int,
	trafficLimitGB *int,
	durationDays int,
	isActive bool,
) (uuid.UUID, error) {
	return s.repository.Create(ctx, name, description, devicesSupported, trafficLimitGB, durationDays, isActive)
}

func (s *planService) CreateTrial(
	ctx context.Context,
	name string,
	description *string,
	devicesSupported int,
	trafficLimitGB *int,
	durationDays int,
	isActive bool,
) (uuid.UUID, error) {
	return s.repository.CreateTrial(ctx, name, description, devicesSupported, trafficLimitGB, durationDays, isActive)
}

func (s *planService) Get(ctx context.Context, ID uuid.UUID) (Plan, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return Plan{}, err
	}

	return Plan{
		ID:               dbModel.ID,
		Name:             dbModel.Name,
		Description:      dbModel.Description,
		DevicesSupported: dbModel.DevicesSupported,
		TrafficLimitGB:   dbModel.TrafficLimitGB,
		Duration:         time.Duration(dbModel.DurationDays) * 24 * time.Hour,
		IsActive:         dbModel.IsActive,
		IsTrial:          dbModel.IsTrial,
		CreatedAt:        dbModel.CreatedAt,
		UpdatedAt:        dbModel.UpdatedAt,
	}, nil
}

func (s *planService) GetAll(ctx context.Context) ([]Plan, error) {
	dbModels, err := s.repository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	domains := make([]Plan, len(dbModels))
	for i, m := range dbModels {
		domains[i] = Plan{
			ID:               m.ID,
			Name:             m.Name,
			Description:      m.Description,
			DevicesSupported: m.DevicesSupported,
			TrafficLimitGB:   m.TrafficLimitGB,
			Duration:         time.Duration(m.DurationDays) * 24 * time.Hour,
			IsActive:         m.IsActive,
			IsTrial:          m.IsTrial,
			CreatedAt:        m.CreatedAt,
			UpdatedAt:        m.UpdatedAt,
		}
	}

	return domains, nil
}

func (s *planService) GetTrial(ctx context.Context) (Plan, error) {
	dbModel, err := s.repository.GetTrial(ctx)
	if err != nil {
		return Plan{}, err
	}

	return Plan{
		ID:               dbModel.ID,
		Name:             dbModel.Name,
		Description:      dbModel.Description,
		DevicesSupported: dbModel.DevicesSupported,
		TrafficLimitGB:   dbModel.TrafficLimitGB,
		Duration:         time.Duration(dbModel.DurationDays) * 24 * time.Hour,
		IsActive:         dbModel.IsActive,
		IsTrial:          dbModel.IsTrial,
		CreatedAt:        dbModel.CreatedAt,
		UpdatedAt:        dbModel.UpdatedAt,
	}, nil
}

func (s *planService) GetAllTrials(ctx context.Context) ([]Plan, error) {
	dbModels, err := s.repository.GetAllTrials(ctx)
	if err != nil {
		return nil, err
	}

	domains := make([]Plan, len(dbModels))
	for i, m := range dbModels {
		domains[i] = Plan{
			ID:               m.ID,
			Name:             m.Name,
			Description:      m.Description,
			DevicesSupported: m.DevicesSupported,
			TrafficLimitGB:   m.TrafficLimitGB,
			Duration:         time.Duration(m.DurationDays) * 24 * time.Hour,
			IsActive:         m.IsActive,
			IsTrial:          m.IsTrial,
			CreatedAt:        m.CreatedAt,
			UpdatedAt:        m.UpdatedAt,
		}
	}

	return domains, nil
}

func (s *planService) ChangeName(ctx context.Context, ID uuid.UUID, newName string) error {
	return s.repository.ChangeName(ctx, ID, newName)
}

func (s *planService) ChangeDescription(ctx context.Context, ID uuid.UUID, newDesc *string) error {
	return s.repository.ChangeDescription(ctx, ID, newDesc)
}

func (s *planService) ChangeDevicesSupported(ctx context.Context, ID uuid.UUID, newCount int) error {
	return s.repository.ChangeDevicesSupported(ctx, ID, newCount)
}

func (s *planService) ChangeTrafficLimit(ctx context.Context, ID uuid.UUID, newTrafficLimGB *int) error {
	return s.repository.ChangeTrafficLimit(ctx, ID, newTrafficLimGB)
}

func (s *planService) ChangeDuration(ctx context.Context, ID uuid.UUID, newDurationDays int) error {
	return s.repository.ChangeDuration(ctx, ID, newDurationDays)
}

func (s *planService) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	return s.repository.ChangeActive(ctx, ID, isActive)
}

func (s *planService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.repository.Delete(ctx, ID)
}
