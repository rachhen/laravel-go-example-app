package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/customerexports"
	"app/handlers/customers"
	"app/handlers/dashboard"
	"app/handlers/invoices"
	"app/handlers/ordercancellations"
	"app/handlers/orderexports"
	"app/handlers/orderfulfillments"
	"app/handlers/orderinvoices"
	"app/handlers/orderpayments"
	"app/handlers/orders"
	"app/handlers/products"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/workspacemembers"
	"app/handlers/workspaces"
	"app/handlers/workspacesettings"
	"app/middleware/tenant"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.RedirectRoute("dashboard")
		}

		return web.RedirectRoute("login")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/workspaces", workspaces.Index).Name("workspaces.index")
		route.Get("/workspaces/create", workspaces.Create).Name("workspaces.create")
		route.Post("/workspaces", workspaces.Store).Name("workspaces.store")
	})

	workspace := route.Prefix("/w/{workspace}").Middleware(auth.Authenticate{}, tenant.Resolve{})

	workspace.Get("/", workspaces.Dashboard).Name("workspaces.dashboard")
	workspace.Get("/settings", workspacesettings.Show).Name("workspaces.settings")
	workspace.Patch("/settings", workspacesettings.Update).Name("workspaces.settings.update")
	workspace.Post("/settings/members", workspacemembers.Store).Name("workspacemembers.store")
	workspace.Patch("/settings/members/{membership}", workspacemembers.Update).
		Where("membership", routing.Number).
		Name("workspacemembers.update")
	workspace.Delete("/settings/members/{membership}", workspacemembers.Destroy).
		Where("membership", routing.Number).
		Name("workspacemembers.destroy")

	workspace.Get("/customers", customers.Index).Name("customers.index")
	workspace.Get("/customers/create", customers.Create).Name("customers.create")
	workspace.Post("/customers", customers.Store).Name("customers.store")
	workspace.Get("/customers/{customer}", customers.Show).
		Where("customer", routing.Number).
		Name("customers.show")
	workspace.Get("/customers/{customer}/edit", customers.Edit).
		Where("customer", routing.Number).
		Name("customers.edit")
	workspace.Patch("/customers/{customer}", customers.Update).
		Where("customer", routing.Number).
		Name("customers.update")
	workspace.Delete("/customers/{customer}", customers.Destroy).
		Where("customer", routing.Number).
		Name("customers.destroy")

	workspace.Get("/products", products.Index).Name("products.index")
	workspace.Get("/products/create", products.Create).Name("products.create")
	workspace.Post("/products", products.Store).Name("products.store")
	workspace.Get("/products/{product}/edit", products.Edit).
		Where("product", routing.Number).
		Name("products.edit")
	workspace.Patch("/products/{product}", products.Update).
		Where("product", routing.Number).
		Name("products.update")
	workspace.Delete("/products/{product}", products.Destroy).
		Where("product", routing.Number).
		Name("products.destroy")

	workspace.Get("/orders", orders.Index).Name("orders.index")
	workspace.Get("/orders/create", orders.Create).Name("orders.create")
	workspace.Post("/orders", orders.Store).Name("orders.store")
	workspace.Get("/orders/{order}", orders.Show).
		Where("order", routing.Number).
		Name("orders.show")
	workspace.Get("/orders/{order}/edit", orders.Edit).
		Where("order", routing.Number).
		Name("orders.edit")
	workspace.Patch("/orders/{order}", orders.Update).
		Where("order", routing.Number).
		Name("orders.update")

	workspace.Post("/orders/{order}/payments", orderpayments.Store).
		Where("order", routing.Number).
		Name("orderpayments.store")
	workspace.Delete("/orders/{order}/payments/{payment}", orderpayments.Destroy).
		Where("order", routing.Number).
		Where("payment", routing.Number).
		Name("orderpayments.destroy")
	workspace.Post("/orders/{order}/invoice", orderinvoices.Store).
		Where("order", routing.Number).
		Name("orderinvoices.store")
	workspace.Post("/orders/{order}/fulfillment", orderfulfillments.Store).
		Where("order", routing.Number).
		Name("orderfulfillments.store")
	workspace.Post("/orders/{order}/cancellation", ordercancellations.Store).
		Where("order", routing.Number).
		Name("ordercancellations.store")

	workspace.Get("/invoices", invoices.Index).Name("invoices.index")
	workspace.Get("/invoices/{invoice}", invoices.Show).
		Where("invoice", routing.Number).
		Name("invoices.show")
	workspace.Get("/invoices/{invoice}/print", invoices.Print).
		Where("invoice", routing.Number).
		Name("invoices.print")

	workspace.Get("/reports", reports.Index).Name("reports.index")
	workspace.Get("/exports/orders", orderexports.Show).Name("orderexports.show")
	workspace.Get("/exports/customers", customerexports.Show).Name("customerexports.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
