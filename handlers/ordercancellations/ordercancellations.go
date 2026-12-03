package ordercancellations

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageOrder(r, workspace)); err != nil {
		return web.Fail(err)
	}

	order, err := model.Related[models.Order](workspace, "orders").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CancelOrder(r, &order); err != nil {
		if errors.Is(err, actions.ErrInvalidStatus) {
			return web.Invalid("order", "This order can't be cancelled.")
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Order cancelled and stock restored.")
}
