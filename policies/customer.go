package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/middleware/tenant"
	"app/models"
)

func CreateCustomer(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return func(*models.User) error {
		if !current(ctx, workspace) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func UpdateCustomer(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return CreateCustomer(ctx, workspace)
}

func DeleteCustomer(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !current(ctx, workspace) {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(tenant.Role(ctx).CanManageCatalog())
	}
}
