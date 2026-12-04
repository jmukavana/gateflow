package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// Provider defines the payment-provider abstraction so Stripe or regional
// providers can replace ManualProvider without altering Control Plane flows.
type Provider interface {
	Name() string
	AssignPlan(ctx context.Context, org *models.Organization, plan *models.Plan) (models.Subscription, error)
	CancelSubscription(ctx context.Context, sub *models.Subscription) error
}

type ManualProvider struct{}

func (ManualProvider) Name() string {
	return "manual"
}

func (ManualProvider) AssignPlan(ctx context.Context, org *models.Organization, plan *models.Plan) (models.Subscription, error) {
	existing, err := model.Query[models.Subscription]().
		Where("organization_id", "=", org.ID).
		Where("status", "=", "active").
		Get(ctx)
	if err != nil {
		return models.Subscription{}, fmt.Errorf("lookup active subscriptions: %w", err)
	}
	for _, s := range existing {
		s.Status = "canceled"
		if err := model.Save(ctx, &s); err != nil {
			return models.Subscription{}, fmt.Errorf("cancel previous subscription: %w", err)
		}
	}

	now := date.Now(ctx).UTC()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0)

	sub := models.Subscription{
		UUID:               uuid.New(),
		OrganizationID:     org.ID,
		PlanID:             plan.ID,
		Status:             "active",
		Provider:           "manual",
		CurrentPeriodStart: periodStart,
		CurrentPeriodEnd:   periodEnd,
	}
	if err := model.Create(ctx, &sub); err != nil {
		return models.Subscription{}, fmt.Errorf("create subscription: %w", err)
	}
	return sub, nil
}

func (ManualProvider) CancelSubscription(ctx context.Context, sub *models.Subscription) error {
	sub.Status = "canceled"
	return model.Save(ctx, sub)
}
