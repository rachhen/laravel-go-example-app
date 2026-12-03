package orders

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

type Filters struct {
	Q      string `json:"q"`
	Status string `json:"status"`
	Sort   string `json:"sort"`
}

type OrderItemInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func (f *OrderItemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(1000)),
	)
}

type StoreOrder struct {
	CustomerID int64            `json:"customer_id"`
	Notes      *string          `json:"notes"`
	Items      []OrderItemInput `json:"items"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, rule.Min(1)),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.Items, rule.Required, rule.Max(50)),
	)
}

type UpdateOrder struct {
	CustomerID int64   `json:"customer_id"`
	Notes      *string `json:"notes"`
}

func (f *UpdateOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, rule.Min(1)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	filters := Filters{Sort: "newest"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Related[models.Order](workspace, "orders").
		With("customer").
		WithCount("items")

	if filters.Q != "" {
		query = query.WhereLike("number", "%"+filters.Q+"%", false)
	}

	switch models.OrderStatus(filters.Status) {
	case models.OrderPending, models.OrderPaid, models.OrderFulfilled, models.OrderCancelled:
		query = query.WhereEq("status", models.OrderStatus(filters.Status))
	default:
		filters.Status = ""
	}

	switch filters.Sort {
	case "oldest":
		query = query.OrderBy("placed_at").OrderBy("id")
	case "total":
		query = query.OrderByDesc("total_cents").OrderByDesc("id")
	case "number":
		query = query.OrderBy("number")
	default:
		filters.Sort = "newest"
		query = query.OrderByDesc("placed_at").OrderByDesc("id")
	}

	orders, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Index", inertia.Props{
		"workspace": workspace,
		"orders":    orders.WithQueryString(),
		"filters":   filters,
	})
}

func Create(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	customers, err := model.Related[models.Customer](workspace, "customers").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Related[models.Product](workspace, "products").
		WhereEq("active", true).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Create", inertia.Props{
		"workspace": workspace,
		"customers": customers,
		"products":  products,
	})
}

func Store(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.CreateOrder(r, workspace)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	customer, err := model.Related[models.Customer](workspace, "customers").
		WhereEq("id", form.CustomerID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !customer {
		return web.Invalid("customer_id", "Choose a customer in this workspace.")
	}

	items := make([]actions.NewOrderItem, 0, len(form.Items))
	for _, item := range form.Items {
		items = append(items, actions.NewOrderItem{ProductID: item.ProductID, Quantity: item.Quantity})
	}

	order, err := actions.PlaceOrder(r, workspace, actions.NewOrder{
		CustomerID: form.CustomerID,
		Notes:      form.Notes,
		Items:      items,
	})
	if err != nil {
		if errors.Is(err, actions.ErrInsufficientStock) ||
			errors.Is(err, actions.ErrProductInactive) ||
			errors.Is(err, actions.ErrInvalidQuantity) {
			return web.Invalid("items", err.Error())
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", "workspace", workspace.Slug, "order", order)
}

func Show(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	order, err := model.Related[models.Order](workspace, "orders").
		With("customer", "invoice").
		WithQuery("items", func(q *model.Builder[models.OrderItem]) *model.Builder[models.OrderItem] {
			return q.OrderBy("id")
		}).
		WithQuery("events", func(q *model.Builder[models.OrderEvent]) *model.Builder[models.OrderEvent] {
			return q.OrderByDesc("created_at").OrderByDesc("id")
		}).
		WithSum("payments", "amount_cents").
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	payments, err := model.Related[models.Payment](&order, "payments").
		OrderByDesc("paid_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := auth.Can(r, policies.ManageOrder(r, workspace))
	if err != nil {
		return web.Fail(err)
	}

	canInvoice, err := auth.Can(r, policies.IssueInvoice(r, workspace))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{
		"workspace":    workspace,
		"order":        order,
		"payments":     payments,
		"balanceCents": order.BalanceCents(),
		"canEdit":      canManage && order.CanEdit(),
		"canCancel":    canManage && order.CanCancel(),
		"canFulfill":   canManage && order.CanFulfill(),
		"canPay":       canManage && order.Status != models.OrderCancelled,
		"canInvoice":   canInvoice,
		"canVoid":      canManage && order.Status != models.OrderCancelled,
	})
}

func Edit(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageOrder(r, workspace)); err != nil {
		return web.Fail(err)
	}

	order, err := model.Related[models.Order](workspace, "orders").
		With("customer").
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if !order.CanEdit() {
		return web.Invalid("order", "This order can no longer be edited.")
	}

	customers, err := model.Related[models.Customer](workspace, "customers").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Edit", inertia.Props{
		"workspace": workspace,
		"order":     order,
		"customers": customers,
	})
}

func Update(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageOrder(r, workspace)); err != nil {
		return web.Fail(err)
	}

	order, err := model.Related[models.Order](workspace, "orders").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if !order.CanEdit() {
		return web.Invalid("order", "This order can no longer be edited.")
	}

	form, err := r.Validate[UpdateOrder]()
	if err != nil {
		return web.Fail(err)
	}

	customer, err := model.Related[models.Customer](workspace, "customers").
		WhereEq("id", form.CustomerID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !customer {
		return web.Invalid("customer_id", "Choose a customer in this workspace.")
	}

	if err := model.Update(r, &order, db.Values{
		"customer_id": form.CustomerID,
		"notes":       form.Notes,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", "workspace", workspace.Slug, "order", &order)
}
