package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

func EnsureDefaultPlans(ctx context.Context) error {
	defaults := []models.Plan{
		{
			UUID:              uuid.New(),
			Name:              "Free",
			Slug:              "free",
			MaxProjects:       3,
			MaxAPIKeys:        5,
			RequestsPerMinute: 60,
			MonthlyQuota:      10000,
			MaxConcurrency:    5,
			IsActive:          true,
		},
		{
			UUID:              uuid.New(),
			Name:              "Pro",
			Slug:              "pro",
			MaxProjects:       25,
			MaxAPIKeys:        100,
			RequestsPerMinute: 600,
			MonthlyQuota:      500000,
			MaxConcurrency:    50,
			IsActive:          true,
		},
		{
			UUID:              uuid.New(),
			Name:              "Enterprise",
			Slug:              "enterprise",
			MaxProjects:       500,
			MaxAPIKeys:        5000,
			RequestsPerMinute: 6000,
			MonthlyQuota:      10000000,
			MaxConcurrency:    500,
			IsActive:          true,
		},
	}

	for _, plan := range defaults {
		_, err := model.Query[models.Plan]().Where("slug", "=", plan.Slug).First(ctx)
		if err == nil {
			continue
		}
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return err
		}
		if err := model.Create(ctx, &plan); err != nil {
			return err
		}
	}
	return nil
}

func AssignPlanToOrganization(ctx context.Context, orgID int64, planSlug string) (models.Subscription, error) {
	if err := EnsureDefaultPlans(ctx); err != nil {
		return models.Subscription{}, err
	}
	plan, err := model.Query[models.Plan]().Where("slug", "=", planSlug).First(ctx)
	if err != nil {
		return models.Subscription{}, err
	}

	now := date.Now(ctx).UTC()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0)

	sub := models.Subscription{
		UUID:               uuid.New(),
		OrganizationID:     orgID,
		PlanID:             plan.ID,
		Status:             "active",
		Provider:           "manual",
		CurrentPeriodStart: periodStart,
		CurrentPeriodEnd:   periodEnd,
	}
	err = model.Create(ctx, &sub)
	return sub, err
}

func CreateProject(ctx context.Context, orgID int64, actorUserID int64, name, env, upstreamBaseURL string, description *string, timeoutMS, maxRetries int, ip string) (models.Project, error) {
	if timeoutMS <= 0 {
		timeoutMS = 10000
	}
	if maxRetries < 0 {
		maxRetries = 0
	}
	slug := fmt.Sprintf("%s-%s", str.Slug(name), strings.Split(uuid.NewString(), "-")[0])
	project := models.Project{
		UUID:            uuid.New(),
		OrganizationID:  orgID,
		Name:            name,
		Slug:            slug,
		Description:     description,
		Environment:     env,
		UpstreamBaseURL: strings.TrimRight(upstreamBaseURL, "/"),
		Status:          models.ProjectActive,
		TimeoutMS:       timeoutMS,
		MaxRetries:      maxRetries,
	}
	if err := model.Create(ctx, &project); err != nil {
		return models.Project{}, err
	}
	_ = RecordAuditLog(ctx, &orgID, &actorUserID, "project.created", "project", project.UUID.String(), map[string]any{"name": project.Name, "slug": project.Slug}, ip)
	return project, nil
}
