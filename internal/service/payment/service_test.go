package payment

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
	"github.com/xueaaaa/mikata-vpn/internal/service/subscription"
)

type paymentRepositoryMock struct {
	payment.PaymentRepository
	externalID string
	status     int
	orderID    uuid.UUID
}

func (r *paymentRepositoryMock) ChangeStatus(ctx context.Context, externalID string, status int) error {
	if externalID != r.externalID {
		return errors.New("unknown payment")
	}
	r.status = status
	return nil
}

func (r *paymentRepositoryMock) GetByExternalPaymentID(ctx context.Context, externalID string) (payment.Payment, error) {
	if externalID != r.externalID {
		return payment.Payment{}, errors.New("unknown payment")
	}
	return payment.Payment{OrderID: r.orderID, Status: r.status}, nil
}

type subscriptionServiceMock struct {
	subscription.SubscriptionService
	fulfilled []uuid.UUID
}

func (s *subscriptionServiceMock) Fulfill(ctx context.Context, orderID uuid.UUID) error {
	s.fulfilled = append(s.fulfilled, orderID)
	return nil
}

func TestApplyWebhook(t *testing.T) {
	repo := &paymentRepositoryMock{externalID: "payment-1", orderID: uuid.UUID{1}}
	subs := &subscriptionServiceMock{}
	service := NewService(repo, subs, nil)

	for _, status := range []PaymentStatus{PaymentPending, PaymentFailed, PaymentCancelled, PaymentRefunded} {
		if err := service.ApplyWebhook(t.Context(), repo.externalID, status); err != nil {
			t.Fatal(err)
		}
		if repo.status != int(status) || len(subs.fulfilled) != 0 {
			t.Fatalf("status %d: stored %d, fulfilled %v", status, repo.status, subs.fulfilled)
		}
	}
	if err := service.ApplyWebhook(t.Context(), "missing", PaymentPaid); err == nil || len(subs.fulfilled) != 0 {
		t.Fatalf("unknown payment: %v, fulfilled %v", err, subs.fulfilled)
	}
	if err := service.ApplyWebhook(t.Context(), repo.externalID, PaymentPaid); err != nil {
		t.Fatal(err)
	}
	if repo.status != int(PaymentPaid) || len(subs.fulfilled) != 1 || subs.fulfilled[0] != repo.orderID {
		t.Fatalf("paid order: status %d, fulfilled %v", repo.status, subs.fulfilled)
	}
}
