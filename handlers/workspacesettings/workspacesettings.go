package workspacesettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

type UpdateSettings struct {
	Name string `json:"name"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

func Show(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageWorkspace(r, workspace)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.Membership]().
		WhereEq("workspace_id", workspace.ID).
		With("user").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/Settings", inertia.Props{
		"workspace": workspace,
		"members":   members,
		"role":      tenant.Role(r),
	})
}

func Update(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageWorkspace(r, workspace)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, workspace, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Workspace updated.")
}
