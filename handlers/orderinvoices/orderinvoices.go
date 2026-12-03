package orderinvoices

import (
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

	if err := auth.Authorize(r, policies.IssueInvoice(r, workspace)); err != nil {
		return web.Fail(err)
	}

	order, err := model.Related[models.Order](workspace, "orders").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if order.Status == models.OrderCancelled {
		return web.Invalid("order", "Cancelled orders can't be invoiced.")
	}

	invoice, err := actions.IssueInvoice(r, workspace, &order)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoices.show", "workspace", workspace.Slug, "invoice", invoice)
}
