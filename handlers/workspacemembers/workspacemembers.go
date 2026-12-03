package workspacemembers

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/middleware/tenant"
	"app/models"
	"app/policies"
)

type StoreMember struct {
	Email string      `json:"email" transform:"lowercase"`
	Role  models.Role `json:"role"`
}

func (f *StoreMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, model.Exists[models.User]("email")),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleMember)),
	)
}

type UpdateMember struct {
	Role models.Role `json:"role"`
}

func (f *UpdateMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleOwner, models.RoleAdmin, models.RoleMember)),
	)
}

func Store(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageWorkspace(r, workspace)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreMember]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("email", "No account uses that email address.")
		}

		return web.Fail(err)
	}

	member, err := model.Query[models.Membership]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("user_id", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if member {
		return web.Invalid("email", "That person is already a member.")
	}

	if err := model.Create(r, &models.Membership{
		WorkspaceID: workspace.ID,
		UserID:      user.ID,
		Role:        form.Role,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Member added.")
}

func Update(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageWorkspace(r, workspace)); err != nil {
		return web.Fail(err)
	}

	membership, err := model.Related[models.Membership](workspace, "memberships").FromRoute(r, "membership")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMember]()
	if err != nil {
		return web.Fail(err)
	}

	if membership.Role == models.RoleOwner && form.Role != models.RoleOwner {
		owners, err := ownerCount(r, workspace.ID)
		if err != nil {
			return web.Fail(err)
		}
		if owners <= 1 {
			return web.Invalid("role", "A workspace needs at least one owner.")
		}
	}

	if err := model.Update(r, &membership, db.Values{"role": form.Role}); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Member updated.")
}

func Destroy(r *web.Request) *web.Response {
	workspace := tenant.Current(r)

	if err := auth.Authorize(r, policies.ManageWorkspace(r, workspace)); err != nil {
		return web.Fail(err)
	}

	membership, err := model.Related[models.Membership](workspace, "memberships").FromRoute(r, "membership")
	if err != nil {
		return web.Fail(err)
	}

	if membership.Role == models.RoleOwner {
		owners, err := ownerCount(r, workspace.ID)
		if err != nil {
			return web.Fail(err)
		}
		if owners <= 1 {
			return web.Invalid("member", "A workspace needs at least one owner.")
		}
	}

	leaving := membership.UserID == models.CurrentUser(r).ID

	if err := model.Delete(r, &membership); err != nil {
		return web.Fail(err)
	}

	if leaving {
		return web.RedirectRoute("workspaces.index").With("status", "You left the workspace.")
	}

	return web.Back().With("status", "Member removed.")
}

func ownerCount(ctx context.Context, workspaceID int64) (int, error) {
	return model.Query[models.Membership]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("role", models.RoleOwner).
		Count(ctx)
}
