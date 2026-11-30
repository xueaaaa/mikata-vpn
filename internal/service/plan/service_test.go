package plan

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
	"uuid"

	domain "github.com/xueaaaa/mikata-vpn/internal/errors"
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/plan"
)

type planRepositoryMock struct {
	called      bool
	ctx         context.Context
	id          uuid.UUID
	name        string
	description *string
	devices     int
	traffic     *int
	days        int
	active      bool
	err         error
	plan        repository.Plan
	plans       []repository.Plan
}

func (s *planRepositoryMock) Create(ctx context.Context, name string, description *string, devices int, traffic *int, days int, active bool) (uuid.UUID, error) {
	s.called, s.ctx, s.name, s.description, s.devices, s.traffic, s.days, s.active = true, ctx, name, description, devices, traffic, days, active
	if s.err != nil {
		return uuid.Nil(), s.err
	}
	return uuid.Max(), nil
}

func (s *planRepositoryMock) Get(ctx context.Context, id uuid.UUID) (repository.Plan, error) {
	s.called, s.ctx, s.id = true, ctx, id
	return s.plan, s.err
}

func (s *planRepositoryMock) GetAll(ctx context.Context) ([]repository.Plan, error) {
	s.called, s.ctx = true, ctx
	return s.plans, s.err
}

func (s *planRepositoryMock) ChangeName(ctx context.Context, id uuid.UUID, name string) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.name = name
	return s.err
}

func (s *planRepositoryMock) ChangeDescription(ctx context.Context, id uuid.UUID, description *string) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.description = description
	return s.err
}

func (s *planRepositoryMock) ChangeDevicesSupported(ctx context.Context, id uuid.UUID, devices int) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.devices = devices
	return s.err
}

func (s *planRepositoryMock) ChangeTrafficLimit(ctx context.Context, id uuid.UUID, traffic *int) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.traffic = traffic
	return s.err
}

func (s *planRepositoryMock) ChangeDuration(ctx context.Context, id uuid.UUID, days int) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.days = days
	return s.err
}

func (s *planRepositoryMock) ChangeActive(ctx context.Context, id uuid.UUID, active bool) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.active = active
	return s.err
}

func (s *planRepositoryMock) Delete(ctx context.Context, id uuid.UUID) error {
	s.called, s.ctx, s.id = true, ctx, id

	return s.err
}

var _ repository.PlanRepository = (*planRepositoryMock)(nil)

func TestPlanService_Create(t *testing.T) {
	description, traffic := "Monthly plan", 100
	for _, tc := range []struct {
		name        string
		description *string
		traffic     *int
		active      bool
	}{
		{"limited", &description, &traffic, true},
		{"unlimited", nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := &planRepositoryMock{}
			service := NewService(mock)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			id, err := service.Create(ctx, "Standard", tc.description, 5, tc.traffic, 30, tc.active)
			if err != nil {
				t.Fatalf("create plan: %v", err)
			}
			if id != uuid.Max() {
				t.Errorf("unexpected ID: %v", id)
			}
			if !mock.called || mock.ctx != ctx || mock.name != "Standard" || !reflect.DeepEqual(mock.description, tc.description) || mock.devices != 5 || !reflect.DeepEqual(mock.traffic, tc.traffic) || mock.days != 30 || mock.active != tc.active {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_Create_Error(t *testing.T) {
	for _, want := range []error{domain.ErrInvalidDevicesCount, domain.ErrInvalidTrafficLimit, domain.ErrInvalidDurationDays, io.ErrUnexpectedEOF} {
		t.Run(want.Error(), func(t *testing.T) {
			mock := &planRepositoryMock{err: want}
			id, err := NewService(mock).Create(context.Background(), "Standard", nil, 5, nil, 30, true)
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if id != uuid.Nil() {
				t.Errorf("expected nil ID, got %v", id)
			}
		})
	}
}

func TestPlanService_Get(t *testing.T) {
	description, traffic := "Monthly plan", 100
	created := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	for _, tc := range []struct {
		name        string
		description *string
		traffic     *int
		days        int
		active      bool
	}{
		{"limited", &description, &traffic, 30, true},
		{"unlimited", nil, nil, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := &planRepositoryMock{plan: repository.Plan{
				ID: uuid.Max(), Name: "Standard", Description: tc.description,
				DevicesSupported: 5, TrafficLimitGB: tc.traffic, DurationDays: tc.days,
				IsActive: tc.active, CreatedAt: created, UpdatedAt: updated,
			}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			got, err := NewService(mock).Get(ctx, uuid.Max())
			if err != nil {
				t.Fatalf("get plan: %v", err)
			}
			want := Plan{
				ID: uuid.Max(), Name: "Standard", Description: tc.description,
				DevicesSupported: 5, TrafficLimitGB: tc.traffic, Duration: time.Duration(tc.days) * 24 * time.Hour,
				IsActive: tc.active, CreatedAt: created, UpdatedAt: updated,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("expected %+v, got %+v", want, got)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_Get_Error(t *testing.T) {
	for _, want := range []error{domain.ErrPlanNotFound, io.ErrUnexpectedEOF} {
		t.Run(want.Error(), func(t *testing.T) {
			mock := &planRepositoryMock{err: want, plan: repository.Plan{ID: uuid.Max(), Name: "Partial result"}}
			got, err := NewService(mock).Get(context.Background(), uuid.Max())
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if got != (Plan{}) {
				t.Errorf("expected empty plan on failure, got %+v", got)
			}
		})
	}
}

func TestPlanService_GetAll(t *testing.T) {
	description, traffic := "Monthly plan", 100
	created := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	mock := &planRepositoryMock{plans: []repository.Plan{
		{ID: uuid.Max(), Name: "Standard", Description: &description, DevicesSupported: 5, TrafficLimitGB: &traffic, DurationDays: 30, IsActive: true, CreatedAt: created, UpdatedAt: updated},
		{ID: uuid.MustParse("11111111-1111-4111-8111-111111111111"), Name: "Unlimited", DevicesSupported: 1, DurationDays: 1, CreatedAt: updated, UpdatedAt: updated},
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got, err := NewService(mock).GetAll(ctx)
	if err != nil {
		t.Fatalf("get all plans: %v", err)
	}
	want := []Plan{
		{ID: uuid.Max(), Name: "Standard", Description: &description, DevicesSupported: 5, TrafficLimitGB: &traffic, Duration: 720 * time.Hour, IsActive: true, CreatedAt: created, UpdatedAt: updated},
		{ID: uuid.MustParse("11111111-1111-4111-8111-111111111111"), Name: "Unlimited", DevicesSupported: 1, Duration: 24 * time.Hour, CreatedAt: updated, UpdatedAt: updated},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected %+v, got %+v", want, got)
	}
	if !mock.called || mock.ctx != ctx {
		t.Errorf("unexpected repository arguments: %+v", mock)
	}
}

func TestPlanService_GetAll_Empty(t *testing.T) {
	for _, plans := range [][]repository.Plan{nil, {}} {
		got, err := NewService(&planRepositoryMock{plans: plans}).GetAll(context.Background())
		if err != nil {
			t.Fatalf("get all plans: %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("expected non-nil empty slice, got %+v", got)
		}
	}
}

func TestPlanService_GetAll_Error(t *testing.T) {
	for _, want := range []error{domain.ErrNoPlans, io.ErrUnexpectedEOF} {
		t.Run(want.Error(), func(t *testing.T) {
			mock := &planRepositoryMock{err: want, plans: []repository.Plan{{ID: uuid.Max()}}}
			got, err := NewService(mock).GetAll(context.Background())
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if got != nil {
				t.Errorf("expected nil plans on failure, got %+v", got)
			}
		})
	}
}

func TestPlanService_ChangeName(t *testing.T) {

	for _, want := range []error{nil, domain.ErrPlanNotFound, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).ChangeName(ctx, uuid.Max(), "New name")
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || mock.name != "New name" {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_ChangeDescription(t *testing.T) {
	description := "Updated description"
	for _, want := range []error{nil, domain.ErrPlanNotFound, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).ChangeDescription(ctx, uuid.Max(), &description)
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || mock.description == nil || *mock.description != description {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_ChangeDevicesSupported(t *testing.T) {

	for _, want := range []error{nil, domain.ErrPlanNotFound, domain.ErrInvalidDevicesCount, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).ChangeDevicesSupported(ctx, uuid.Max(), 5)
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || mock.devices != 5 {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_ChangeTrafficLimit(t *testing.T) {
	traffic := 200
	for _, want := range []error{nil, domain.ErrPlanNotFound, domain.ErrInvalidTrafficLimit, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).ChangeTrafficLimit(ctx, uuid.Max(), &traffic)
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || mock.traffic == nil || *mock.traffic != traffic {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_ChangeDuration(t *testing.T) {

	for _, want := range []error{nil, domain.ErrPlanNotFound, domain.ErrInvalidDurationDays, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).ChangeDuration(ctx, uuid.Max(), 90)
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || mock.days != 90 {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_ChangeActive(t *testing.T) {

	for _, want := range []error{nil, domain.ErrPlanNotFound, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).ChangeActive(ctx, uuid.Max(), false)
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || mock.active {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_Delete(t *testing.T) {

	for _, want := range []error{nil, domain.ErrPlanNotFound, io.ErrUnexpectedEOF} {
		name := "success"
		if want != nil {
			name = want.Error()
		}
		t.Run(name, func(t *testing.T) {
			mock := &planRepositoryMock{err: want, active: true}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := NewService(mock).Delete(ctx, uuid.Max())
			if !errors.Is(err, want) {
				t.Errorf("expected %v, got %v", want, err)
			}
			if !mock.called || mock.ctx != ctx || mock.id != uuid.Max() || false {
				t.Errorf("unexpected repository arguments: %+v", mock)
			}
		})
	}
}

func TestPlanService_ChangeDescription_Nil(t *testing.T) {
	mock := &planRepositoryMock{}
	if err := NewService(mock).ChangeDescription(context.Background(), uuid.Max(), nil); err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() || mock.description != nil {
		t.Errorf("unexpected repository arguments: %+v", mock)
	}
}

func TestPlanService_ChangeTrafficLimit_Unlimited(t *testing.T) {
	mock := &planRepositoryMock{}
	if err := NewService(mock).ChangeTrafficLimit(context.Background(), uuid.Max(), nil); err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() || mock.traffic != nil {
		t.Errorf("unexpected repository arguments: %+v", mock)
	}
}

func TestPlanService_ChangeActive_True(t *testing.T) {
	mock := &planRepositoryMock{}
	if err := NewService(mock).ChangeActive(context.Background(), uuid.Max(), true); err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() || !mock.active {
		t.Errorf("unexpected repository arguments: %+v", mock)
	}
}
