package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProductsAreCreatedInsideAWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)

	client.ActingAs(&owner).Post(workspacePath(workspace, "/products"), url.Values{
		"name":        {"Mechanical Keyboard"},
		"sku":         {"KB-01"},
		"description": {"A clicky keyboard"},
		"price_cents": {"1500"},
		"stock":       {"25"},
		"active":      {"1"},
	}).AssertRedirect(workspacePath(workspace, "/products"))

	client.AssertDatabaseHas("products", db.Values{
		"workspace_id": workspace.ID,
		"sku":          "KB-01",
		"price_cents":  1500,
		"stock":        25,
		"active":       true,
	})
}

func TestProductSKUsAreUniqueWithinAWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	client.Create(factories.Product.For("workspace", workspace), func(product *models.Product) {
		product.SKU = "KB-01"
	})

	client.ActingAs(&owner).From(workspacePath(workspace, "/products/create")).
		Post(workspacePath(workspace, "/products"), url.Values{
			"name":        {"Another Keyboard"},
			"sku":         {"KB-01"},
			"price_cents": {"2000"},
			"stock":       {"5"},
			"active":      {"1"},
		}).AssertInvalid("sku")
}

func TestMembersCannotManageTheCatalog(t *testing.T) {
	client := tests.New(t)

	_, workspace := ownerWorkspace(t, client)
	member := joinWorkspace(t, client, workspace, models.RoleMember)

	client.ActingAs(&member).Post(workspacePath(workspace, "/products"), url.Values{
		"name":        {"Sneaky Product"},
		"sku":         {"SNEAK-1"},
		"price_cents": {"100"},
		"stock":       {"1"},
		"active":      {"1"},
	}).AssertForbidden()
}

func TestProductsOnAnOrderCannotBeDeleted(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	product := client.Create(factories.Product.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.TotalCents = 1000
		order.SubtotalCents = 1000
	})

	client.Create(factories.OrderItem, func(item *models.OrderItem) {
		item.OrderID = order.ID
		item.ProductID = &product.ID
		item.UnitPriceCents = 1000
		item.Quantity = 1
		item.LineTotalCents = 1000
	})

	path := workspacePath(workspace, "/products/"+itoa(product.ID)+"/edit")
	deletePath := workspacePath(workspace, "/products/"+itoa(product.ID))

	client.ActingAs(&owner).From(path).Delete(deletePath).AssertInvalid("product")

	client.AssertDatabaseHas("products", db.Values{"id": product.ID})
}
