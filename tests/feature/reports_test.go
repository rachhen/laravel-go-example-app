package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOrderExportDownloadsCSV(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.TotalCents = 2500
		order.SubtotalCents = 2500
	})

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/exports/orders")).
		AssertOK().
		AssertDownload("orders.csv").
		AssertHeaderContains("Content-Type", "text/csv").
		AssertSee(order.Number)
}

func TestCustomerExportDownloadsCSV(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace), func(customer *models.Customer) {
		customer.Name = "Grace Hopper"
	})

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/exports/customers")).
		AssertOK().
		AssertDownload("customers.csv").
		AssertSee(customer.Name)
}

func TestReportsSummarizeTheRange(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.Status = models.OrderPaid
		order.TotalCents = 2500
		order.SubtotalCents = 2500
	})

	client.Create(factories.Payment, func(payment *models.Payment) {
		payment.WorkspaceID = workspace.ID
		payment.OrderID = order.ID
		payment.AmountCents = 2500
	})

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/reports?range=30")).
		AssertInertia("Reports/Index").
		AssertProp("revenueCents", 2500).
		AssertProp("orderCount", 1).
		AssertProp("paidOrders", 1)
}
