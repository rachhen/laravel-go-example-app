package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/middleware/tenant"
	"app/models"
)

func CreateOrder(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return func(*models.User) error {
		if !current(ctx, workspace) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ManageOrder(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !current(ctx, workspace) {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(tenant.Role(ctx).CanManageOrders())
	}
}

func ViewReports(ctx context.Context, workspace *models.Workspace) auth.Ability[models.User] {
	return func(*models.User) error {
		if !current(ctx, workspace) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
