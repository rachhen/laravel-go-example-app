package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func paidOrder(t *testing.T, client *laraveltest.Client, workspace models.Workspace, customerID int64) models.Order {
	t.Helper()

	return client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customerID
		order.Status = models.OrderPaid
		order.SubtotalCents = 5000
		order.TotalCents = 5000
	})
}

func TestInvoicesAreIssuedOnceAndNumberedPerWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	order := paidOrder(t, client, workspace, customer.ID)

	orderPath := workspacePath(workspace, "/orders/"+itoa(order.ID))

	client.ActingAs(&owner).Post(orderPath+"/invoice", nil).AssertRedirectContains("/invoices/")

	client.AssertDatabaseCount("invoices", 1)

	client.ActingAs(&owner).Post(orderPath+"/invoice", nil).AssertRedirectContains("/invoices/")

	client.AssertDatabaseCount("invoices", 1)

	second := paidOrder(t, client, workspace, customer.ID)

	client.ActingAs(&owner).Post(
		workspacePath(workspace, "/orders/"+itoa(second.ID)+"/invoice"),
		nil,
	).AssertRedirectContains("/invoices/")

	invoices, err := model.Query[models.Invoice]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(invoices) != 2 {
		t.Fatalf("expected two invoices, got %d", len(invoices))
	}
	if invoices[0].Number != "INV-00001" || invoices[1].Number != "INV-00002" {
		t.Fatalf("unexpected invoice numbers: %s, %s", invoices[0].Number, invoices[1].Number)
	}
}

func TestInvoicePagesRenderForTheWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	order := paidOrder(t, client, workspace, customer.ID)

	client.ActingAs(&owner).Post(
		workspacePath(workspace, "/orders/"+itoa(order.ID)+"/invoice"),
		nil,
	)

	invoice := latestInvoice(t, client, workspace.ID)

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/invoices/"+itoa(invoice.ID))).
		AssertInertia("Invoices/Show").
		AssertProp("invoice.number", invoice.Number)
}

func TestTheInvoicePrintPageIsStandalone(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))
	order := paidOrder(t, client, workspace, customer.ID)

	client.ActingAs(&owner).Post(
		workspacePath(workspace, "/orders/"+itoa(order.ID)+"/invoice"),
		nil,
	)

	invoice := latestInvoice(t, client, workspace.ID)

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/invoices/"+itoa(invoice.ID)+"/print")).
		AssertOK().
		AssertSee("<!DOCTYPE html>").
		AssertSee(invoice.Number).
		AssertSee(customer.Name).
		AssertSee("Balance due")
}

func TestCancelledOrdersCannotBeInvoiced(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.Status = models.OrderCancelled
		order.TotalCents = 5000
	})

	path := workspacePath(workspace, "/orders/"+itoa(order.ID)+"/invoice")

	client.ActingAs(&owner).From(path).Post(path, nil).AssertInvalid("order")

	client.AssertDatabaseCount("invoices", 0)
}
