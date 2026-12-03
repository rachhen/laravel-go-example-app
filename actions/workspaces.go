package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support"
)

func CreateWorkspace(ctx context.Context, owner *models.User, name string) (*models.Workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Workspace"
	}

	workspace, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Workspace, error) {
		slug, err := uniqueWorkspaceSlug(ctx, support.Slug(name))
		if err != nil {
			return models.Workspace{}, err
		}

		workspace := models.Workspace{Name: name, Slug: slug, Currency: "USD"}
		if err := model.Create(ctx, &workspace); err != nil {
			return workspace, err
		}

		membership := models.Membership{
			WorkspaceID: workspace.ID,
			UserID:      owner.ID,
			Role:        models.RoleOwner,
		}
		if err := model.Create(ctx, &membership); err != nil {
			return workspace, err
		}

		return workspace, nil
	})
	if err != nil {
		return nil, err
	}

	return &workspace, nil
}

func uniqueWorkspaceSlug(ctx context.Context, base string) (string, error) {
	if base == "" {
		base = "workspace"
	}

	candidate := base
	for suffix := 2; ; suffix++ {
		taken, err := model.Query[models.Workspace]().WhereEq("slug", candidate).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}

		candidate = fmt.Sprintf("%s-%d", base, suffix)
	}
}
