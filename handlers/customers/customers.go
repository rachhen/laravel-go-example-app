package customers

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

type Filters struct {
	Q    string `json:"q"`
	Sort string `json:"sort"`
}

type StoreCustomer struct {
	Name  string  `json:"name"`
	Email *string `json:"email"`
	Phone *string `json:"phone"`
	Notes *string `json:"notes"`
}

func (f *StoreCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Max(255), rule.Email),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	filters := Filters{Sort: "name"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Related[models.Customer](workspace, "customers").
		WithCount("orders")

	if filters.Q != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Customer]) *model.Builder[models.Customer] {
			return q.WhereLike("name", "%"+filters.Q+"%", false).
				OrWhereLike("email", "%"+filters.Q+"%", false)
		})
	}

	switch filters.Sort {
	case "newest":
		query = query.OrderByDesc("created_at").OrderByDesc("id")
	case "oldest":
		query = query.OrderBy("created_at").OrderBy("id")
	default:
		filters.Sort = "name"
		query = query.OrderBy("name").OrderBy("id")
	}

	customers, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Index", inertia.Props{
		"workspace": workspace,
		"customers": customers.WithQueryString(),
		"filters":   filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Customers/Create", inertia.Props{"workspace": tenant.Current(r)})
}

func Store(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.CreateCustomer(r, workspace)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Email != nil && *form.Email != "" {
		taken, err := emailTaken(r, workspace.ID, *form.Email, 0)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("email", "Another customer already uses this email address.")
		}
	}

	customer := models.Customer{
		Name:  form.Name,
		Email: form.Email,
		Phone: form.Phone,
		Notes: form.Notes,
	}
	if err := model.CreateRelated(r, workspace, "customers", &customer); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("customers.show", "workspace", workspace.Slug, "customer", &customer)
}

func Show(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	customer, err := model.Related[models.Customer](workspace, "customers").
		WithCount("orders").
		FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	orders, err := model.Related[models.Order](&customer, "orders").
		WithCount("items").
		Latest("placed_at").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Show", inertia.Props{
		"workspace": workspace,
		"customer":  customer,
		"orders":    orders,
	})
}

func Edit(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	customer, err := model.Related[models.Customer](workspace, "customers").FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Edit", inertia.Props{
		"workspace": workspace,
		"customer":  customer,
	})
}

func Update(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.UpdateCustomer(r, workspace)); err != nil {
		return web.Fail(err)
	}

	customer, err := model.Related[models.Customer](workspace, "customers").FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Email != nil && *form.Email != "" {
		taken, err := emailTaken(r, workspace.ID, *form.Email, customer.ID)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("email", "Another customer already uses this email address.")
		}
	}

	customer.Name = form.Name
	customer.Email = form.Email
	customer.Phone = form.Phone
	customer.Notes = form.Notes

	if err := model.Save(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("customers.show", "workspace", workspace.Slug, "customer", &customer)
}

func Destroy(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.DeleteCustomer(r, workspace)); err != nil {
		return web.Fail(err)
	}

	customer, err := model.Related[models.Customer](workspace, "customers").FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	hasOrders, err := model.Related[models.Order](&customer, "orders").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasOrders {
		return web.Invalid("customer", "Customers with orders can't be deleted.")
	}

	if err := model.Delete(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("customers.index", "workspace", workspace.Slug)
}

func emailTaken(ctx context.Context, workspaceID int64, email string, exceptID int64) (bool, error) {
	query := model.Query[models.Customer]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("email", email)
	if exceptID > 0 {
		query = query.WhereNe("id", exceptID)
	}

	return query.Exists(ctx)
}
