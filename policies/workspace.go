package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/middleware/tenant"
	"app/models"
)

func ManageWorkspace(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !current(ctx, workspace) {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(tenant.Role(ctx).CanManageWorkspace())
	}
}

func current(ctx context.Context, workspace *models.Workspace) bool {
	current := tenant.Current(ctx)

	return current != nil && workspace != nil && current.ID == workspace.ID
}
