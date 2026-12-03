package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCustomersAreCreatedInsideAWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)

	client.ActingAs(&owner).Post(workspacePath(workspace, "/customers"), url.Values{
		"name":  {"Ada Lovelace"},
		"email": {"ada@example.com"},
		"phone": {""},
		"notes": {""},
	}).AssertRedirectContains("/customers/")

	client.AssertDatabaseHas("customers", db.Values{
		"workspace_id": workspace.ID,
		"name":         "Ada Lovelace",
		"email":        "ada@example.com",
	})
}

func TestCustomerEmailsAreUniqueWithinAWorkspace(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	client.Create(factories.Customer.For("workspace", workspace), func(customer *models.Customer) {
		email := "ada@example.com"
		customer.Email = &email
	})

	client.ActingAs(&owner).From(workspacePath(workspace, "/customers/create")).
		Post(workspacePath(workspace, "/customers"), url.Values{
			"name":  {"Another Ada"},
			"email": {"ada@example.com"},
		}).AssertInvalid("email")

	client.AssertDatabaseCount("customers", 1)
}

func TestCustomersCannotBeReadAcrossWorkspaces(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	_, other := ownerWorkspace(t, client)

	customer := client.Create(factories.Customer.For("workspace", other))

	client.ActingAs(&owner).
		Get(workspacePath(workspace, "/customers/"+itoa(customer.ID))).
		AssertNotFound()
}

func TestCustomersWithOrdersCannotBeDeleted(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	client.Create(factories.Order, func(order *models.Order) {
		order.WorkspaceID = workspace.ID
		order.CustomerID = customer.ID
		order.TotalCents = 1000
		order.SubtotalCents = 1000
	})

	path := workspacePath(workspace, "/customers/"+itoa(customer.ID))

	client.ActingAs(&owner).From(path).Delete(path).AssertInvalid("customer")

	client.AssertDatabaseHas("customers", db.Values{"id": customer.ID})
}

func TestCustomersWithoutOrdersCanBeDeleted(t *testing.T) {
	client := tests.New(t)

	owner, workspace := ownerWorkspace(t, client)
	customer := client.Create(factories.Customer.For("workspace", workspace))

	path := workspacePath(workspace, "/customers/"+itoa(customer.ID))

	client.ActingAs(&owner).Delete(path).AssertRedirect(workspacePath(workspace, "/customers"))

	client.AssertDatabaseMissing("customers", db.Values{"id": customer.ID})
}
