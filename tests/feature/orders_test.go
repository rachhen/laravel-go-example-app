package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func orderForm(customerID, productID, quantity int64) url.Values {
	return url.Values{
		"customer_id":          {itoa(customerID)},
		"items[0][product_id]": {itoa(productID)},
		"items[0][quantity]":   {itoa(quantity)},
	}
}

func TestPlacingAnOrderComputesTotalsAndReservesStock(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	product := client.Create(factories.Product.For("workspace", workspace), func(product *models.Product) {
		product.PriceCents = 1500
		product.Stock = 10
	})

	client.ActingAs(&owner).Post(
		workspacePath(workspace, "/orders"),
		orderForm(customer.ID, product.ID, 3),
	).AssertRedirectContains("/orders/")

	order := latestOrder(t, client, workspace.ID)

	client.AssertDatabaseHas("orders", db.Values{
		"id":             order.ID,
		"status":         "pending",
		"subtotal_cents": 4500,
		"total_cents":    4500,
	})
	client.AssertDatabaseHas("order_items", db.Values{
		"order_id":         order.ID,
		"product_id":       product.ID,
		"quantity":         3,
		"line_total_cents": 4500,
	})
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 7})
}

func TestOrdersRejectInsufficientStock(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	product := client.Create(factories.Product.For("workspace", workspace), func(product *models.Product) {
		product.Stock = 1
	})

	client.ActingAs(&owner).
		From(workspacePath(workspace, "/orders/create")).
		Post(workspacePath(workspace, "/orders"), orderForm(customer.ID, product.ID, 5)).
		AssertInvalid("items")

	client.AssertDatabaseCount("orders", 0)
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 1})
}

func TestOrdersRejectCustomersFromAnotherWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	_, other := ownerWorkspace(t, client)

	foreignCustomer := client.Create(factories.Customer.For("workspace", other))
	product := client.Create(factories.Product.For("workspace", workspace))

	client.ActingAs(&owner).
		From(workspacePath(workspace, "/orders/create")).
		Post(workspacePath(workspace, "/orders"), orderForm(foreignCustomer.ID, product.ID, 1)).
		AssertInvalid("customer_id")

	client.AssertDatabaseCount("orders", 0)
}

func TestCancellingAnOrderRestoresStock(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	product := client.Create(factories.Product.For("workspace", workspace), func(product *models.Product) {
		product.Stock = 10
	})

	client.ActingAs(&owner).Post(
		workspacePath(workspace, "/orders"),
		orderForm(customer.ID, product.ID, 2),
	)

	order := latestOrder(t, client, workspace.ID)

	orderPath := workspacePath(workspace, "/orders/"+itoa(order.ID))

	client.ActingAs(&owner).
		From(orderPath).
		Post(orderPath+"/cancellation", nil).
		AssertRedirectBack()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "cancelled"})
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 10})
}

func TestFulfillingAnOrderRequiresPayment(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	product := client.Create(factories.Product.For("workspace", workspace), func(product *models.Product) {
		product.PriceCents = 1000
		product.Stock = 5
	})

	client.ActingAs(&owner).Post(
		workspacePath(workspace, "/orders"),
		orderForm(customer.ID, product.ID, 1),
	)

	order := latestOrder(t, client, workspace.ID)
	orderPath := workspacePath(workspace, "/orders/"+itoa(order.ID))

	client.ActingAs(&owner).
		From(orderPath).
		Post(orderPath+"/fulfillment", nil).
		AssertInvalid("order")

	client.ActingAs(&owner).From(orderPath).Post(orderPath+"/payments", url.Values{
		"amount_cents": {itoa(order.TotalCents)},
		"method":       {"card"},
	}).AssertRedirectBack()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "paid"})

	client.ActingAs(&owner).From(orderPath).Post(orderPath+"/fulfillment", nil).AssertRedirectBack()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "fulfilled"})
}

func TestOrdersAreIsolatedAcrossWorkspaces(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	_, other := ownerWorkspace(t, client)

	customer := client.Create(factories.Customer.For("workspace", other))
	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = other.ID
		order.CustomerID = customer.ID
	})

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/orders/"+itoa(order.ID))).
		AssertNotFound()
}

func TestMembersCanCreateOrders(t *testing.T) {
	client := tests.New(t)

	_, workspace := ownerWorkspace(t, client)
	member := joinWorkspace(t, client, workspace, models.RoleMember)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	product := client.Create(factories.Product.For("workspace", workspace), func(product *models.Product) {
		product.Stock = 5
	})

	client.ActingAs(&member).
		Post(workspacePath(workspace, "/orders"), orderForm(customer.ID, product.ID, 1)).
		AssertRedirectContains("/orders/")

	client.AssertDatabaseCount("orders", 1)
}
