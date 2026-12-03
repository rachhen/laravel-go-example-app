package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPaymentsPromoteAnOrderToPaid(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.Status = models.OrderPending
		order.SubtotalCents = 5000
		order.TotalCents = 5000
	})

	orderPath := workspacePath(workspace, "/orders/"+itoa(order.ID))

	client.ActingAs(&owner).From(orderPath).Post(orderPath+"/payments", url.Values{
		"amount_cents": {"2500"},
		"method":       {"bank_transfer"},
	}).AssertRedirectBack().AssertSessionHas("status", "Payment recorded.")

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "pending"})
	client.AssertDatabaseCount("payments", 1)

	client.ActingAs(&owner).From(orderPath).Post(orderPath+"/payments", url.Values{
		"amount_cents": {"2500"},
		"method":       {"card"},
	}).AssertRedirectBack()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "paid"})
	client.AssertDatabaseCount("payments", 2)
}

func TestVoidingAPaymentReopensTheOrder(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.TotalCents = 5000
	})

	orderPath := workspacePath(workspace, "/orders/"+itoa(order.ID))

	client.ActingAs(&owner).Post(orderPath+"/payments", url.Values{
		"amount_cents": {"5000"},
		"method":       {"card"},
	})

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "paid"})

	payment := latestPayment(t, client, order.ID)

	client.ActingAs(&owner).
		From(orderPath).
		Delete(orderPath + "/payments/" + itoa(payment.ID)).
		AssertRedirectBack()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "pending"})
	client.AssertDatabaseCount("payments", 0)
}

func TestMembersCannotRecordPayments(t *testing.T) {
	client := tests.New(t)

	_, workspace := ownerWorkspace(t, client)
	member := joinWorkspace(t, client, workspace, models.RoleMember)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	order := client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.TotalCents = 1000
	})

	orderPath := workspacePath(workspace, "/orders/"+itoa(order.ID))

	client.ActingAs(&member).Post(orderPath+"/payments", url.Values{
		"amount_cents": {"1000"},
		"method":       {"cash"},
	}).AssertForbidden()
}
