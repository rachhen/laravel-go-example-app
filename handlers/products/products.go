package products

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
	Q      string `json:"q"`
	Status string `json:"status"`
	Sort   string `json:"sort"`
}

type StoreProduct struct {
	Name        string  `json:"name"`
	SKU         string  `json:"sku" db:"sku"`
	Description *string `json:"description"`
	PriceCents  int64   `json:"price_cents"`
	Stock       int64   `json:"stock"`
	Active      bool    `json:"active"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(64)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.PriceCents, rule.Required, rule.Min(0)),
		rule.Field(&f.Stock, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	filters := Filters{Sort: "name"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Related[models.Product](workspace, "products")

	if filters.Q != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereLike("name", "%"+filters.Q+"%", false).
				OrWhereLike("sku", "%"+filters.Q+"%", false)
		})
	}

	switch filters.Status {
	case "active":
		query = query.WhereEq("active", true)
	case "inactive":
		query = query.WhereEq("active", false)
	case "low":
		query = query.WhereLe("stock", 5)
	default:
		filters.Status = ""
	}

	switch filters.Sort {
	case "price":
		query = query.OrderByDesc("price_cents").OrderBy("id")
	case "stock":
		query = query.OrderBy("stock").OrderBy("id")
	case "newest":
		query = query.OrderByDesc("created_at").OrderByDesc("id")
	default:
		filters.Sort = "name"
		query = query.OrderBy("name").OrderBy("id")
	}

	products, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Index", inertia.Props{
		"workspace": workspace,
		"products":  products.WithQueryString(),
		"filters":   filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Products/Create", inertia.Props{"workspace": tenant.Current(r)})
}

func Store(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageProducts(r, workspace)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := skuTaken(r, workspace.ID, form.SKU, 0); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("sku", "Another product already uses this SKU.")
	}

	product := models.Product{
		Name:        form.Name,
		SKU:         form.SKU,
		Description: form.Description,
		PriceCents:  form.PriceCents,
		Stock:       form.Stock,
		Active:      form.Active,
	}
	if err := model.CreateRelated(r, workspace, "products", &product); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("products.index", "workspace", workspace.Slug)
}

func Edit(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	product, err := model.Related[models.Product](workspace, "products").FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Edit", inertia.Props{
		"workspace": workspace,
		"product":   product,
	})
}

func Update(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageProducts(r, workspace)); err != nil {
		return web.Fail(err)
	}

	product, err := model.Related[models.Product](workspace, "products").FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := skuTaken(r, workspace.ID, form.SKU, product.ID); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("sku", "Another product already uses this SKU.")
	}

	product.Name = form.Name
	product.SKU = form.SKU
	product.Description = form.Description
	product.PriceCents = form.PriceCents
	product.Stock = form.Stock
	product.Active = form.Active

	if err := model.Save(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("products.index", "workspace", workspace.Slug)
}

func Destroy(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageProducts(r, workspace)); err != nil {
		return web.Fail(err)
	}

	product, err := model.Related[models.Product](workspace, "products").FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	referenced, err := model.Query[models.OrderItem]().WhereEq("product_id", product.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if referenced {
		return web.Invalid("product", "Products on an order can't be deleted. Deactivate it instead.")
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("products.index", "workspace", workspace.Slug)
}

func skuTaken(ctx context.Context, workspaceID int64, sku string, exceptID int64) (bool, error) {
	query := model.Query[models.Product]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("sku", sku)
	if exceptID > 0 {
		query = query.WhereNe("id", exceptID)
	}

	return query.Exists(ctx)
}
