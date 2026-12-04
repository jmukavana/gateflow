package seeders

import (
	"context"
	"errors"

	"github.com/google/uuid"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	if err := actions.EnsureDefaultPlans(ctx); err != nil {
		return err
	}

	_, err := model.Query[models.User]().Where("email", "=", "admin@gateflow.dev").First(ctx)
	if err == nil {
		return nil
	}
	var notFound *db.NotFoundError
	if !errors.As(err, &notFound) {
		return err
	}

	hashed, err := hash.Make(ctx, "password123")
	if err != nil {
		return err
	}
	user := models.User{
		Name:     "GateFlow Admin",
		Email:    "admin@gateflow.dev",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	billingEmail := "admin@gateflow.dev"
	org, err := actions.CreateOrganization(ctx, &user, "GateFlow Demo Org", &billingEmail, "127.0.0.1")
	if err != nil {
		return err
	}
	_, _ = actions.AssignPlanToOrganization(ctx, org.ID, "pro")

	desc := "Demo payments gateway project"
	project, err := actions.CreateProject(ctx, org.ID, user.ID, "Payments API", models.EnvDevelopment, "https://httpbin.org", &desc, 10000, 1, "127.0.0.1")
	if err != nil {
		return err
	}

	readScopes := `["payments:read"]`
	_ = model.Create(ctx, &models.UpstreamRoute{
		UUID:           uuid.New(),
		ProjectID:      project.ID,
		Method:         "GET",
		PublicPath:     "/status",
		UpstreamPath:   "/get",
		RequiredScopes: &readScopes,
		IsEnabled:      true,
	})

	return nil
}
