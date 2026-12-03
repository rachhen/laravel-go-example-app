package workspaces

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware/tenant"
	"app/models"
)

type StoreWorkspace struct {
	Name string `json:"name"`
}

func (f *StoreWorkspace) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	memberships, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		With("workspace").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/Index", inertia.Props{"memberships": memberships})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Workspaces/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreWorkspace]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := actions.CreateWorkspace(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("workspaces.dashboard", "workspace", workspace.Slug)
}

func Dashboard(r *web.Request) *web.Response {
	workspace := tenant.Current(r)
	now := date.Now(r)

	recentOrders, err := model.Query[models.Order]().
		WhereEq("workspace_id", workspace.ID).
		With("customer").
		WithCount("items").
		Latest("placed_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lowStock, err := model.Query[models.Product]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("active", true).
		WhereLe("stock", 5).
		OrderBy("stock").
		OrderBy("name").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	revenue, err := model.Query[models.Payment]().
		WhereEq("workspace_id", workspace.ID).
		WhereGe("paid_at", now.AddDate(0, 0, -30)).
		Sum[int64](r, "amount_cents")
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Query[models.Customer]().WhereEq("workspace_id", workspace.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().WhereEq("workspace_id", workspace.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	orderCounts := map[string]int{}
	for _, status := range []models.OrderStatus{
		models.OrderPending,
		models.OrderPaid,
		models.OrderFulfilled,
		models.OrderCancelled,
	} {
		count, err := model.Query[models.Order]().
			WhereEq("workspace_id", workspace.ID).
			WhereEq("status", status).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}

		orderCounts[string(status)] = count
	}

	return inertia.Render("Dashboard", inertia.Props{
		"workspace":     workspace,
		"role":          tenant.Role(r),
		"recentOrders":  recentOrders,
		"lowStock":      lowStock,
		"revenueCents":  revenue,
		"customerCount": customers,
		"productCount":  products,
		"orderCounts":   orderCounts,
	})
}
