package workspaces

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

type WorkspaceForm struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (f *WorkspaceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Color, rule.In(models.ProjectColors...)),
	)
}

type SwitchForm struct {
	WorkspaceID *int64 `json:"workspace_id"`
}

func (f *SwitchForm) Rules() validation.Rules {
	return validation.For(f)
}

type AddMemberForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *AddMemberForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In(models.WorkspaceRoleAdmin, models.WorkspaceRoleMember)),
	)
}

type UpdateMemberForm struct {
	Role string `json:"role"`
}

func (f *UpdateMemberForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.WorkspaceRoleAdmin, models.WorkspaceRoleMember)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	ids, err := models.AccessibleWorkspaceIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	items := []models.Workspace{}
	if len(ids) > 0 {
		items, err = model.Query[models.Workspace]().
			WhereIn("id", ids).
			With("owner").
			WithWhere("members", func(q *model.Builder[models.WorkspaceMember]) *model.Builder[models.WorkspaceMember] {
				return q.With("user").OrderBy("id")
			}).
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Workspaces/Index", inertia.Props{
		"items":  items,
		"colors": models.ProjectColors,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[WorkspaceForm]()
	if err != nil {
		return web.Fail(err)
	}

	color := form.Color
	if color == "" {
		color = "indigo"
	}

	slug := slugify(form.Name)
	exists, err := model.Query[models.Workspace]().WhereEq("slug", slug).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		slug = fmt.Sprintf("%s-%d", slug, user.ID)
	}
	// If still taken, append incrementing suffix.
	for i := 2; ; i++ {
		taken, err := model.Query[models.Workspace]().WhereEq("slug", slug).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !taken {
			break
		}
		slug = fmt.Sprintf("%s-%d-%d", slugify(form.Name), user.ID, i)
	}

	ws := models.Workspace{
		OwnerID: user.ID,
		Name:    strings.TrimSpace(form.Name),
		Slug:    slug,
		Color:   color,
	}
	if err := model.Create(r, &ws); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, user.ID)
	inertia.Flash(r, "toast", "Workspace created.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	ws, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageWorkspace(&ws)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[WorkspaceForm]()
	if err != nil {
		return web.Fail(err)
	}

	color := ws.Color
	if form.Color != "" {
		color = form.Color
	}

	if err := model.Update(r, &ws, db.Values{
		"name":  strings.TrimSpace(form.Name),
		"color": color,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Workspace updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	ws, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteWorkspace(&ws)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &ws); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, models.CurrentUser(r).ID)
	inertia.Flash(r, "toast", "Workspace deleted.")
	return web.Back()
}

func Switch(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[SwitchForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.WorkspaceID != nil {
		allowed, err := models.CanAccessWorkspaceID(r, *form.WorkspaceID, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Abort(http.StatusForbidden)
		}
	}

	if err := model.Update(r, user, db.Values{
		"current_workspace_id": form.WorkspaceID,
	}); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, user.ID)
	if form.WorkspaceID == nil {
		inertia.Flash(r, "toast", "Switched to All Workspaces.")
	} else {
		inertia.Flash(r, "toast", "Workspace switched.")
	}
	return web.Back()
}

func AddMember(r *web.Request) *web.Response {
	ws, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageWorkspace(&ws)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AddMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Fail(&web.InputError{
				Fields: validation.Errors{{
					Field:    "email",
					Messages: []string{"No Largo user found with that email."},
				}},
			})
		}
		return web.Fail(err)
	}
	if target.ID == ws.OwnerID {
		inertia.Flash(r, "toast", "User is already the workspace owner.")
		return web.Back()
	}

	exists, err := model.Query[models.WorkspaceMember]().
		WhereEq("workspace_id", ws.ID).
		WhereEq("user_id", target.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		inertia.Flash(r, "toast", "User is already a member of this workspace.")
		return web.Back()
	}

	member := models.WorkspaceMember{
		WorkspaceID: ws.ID,
		UserID:      target.ID,
		Role:        form.Role,
	}
	if err := model.Create(r, &member); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, target.ID, ws.OwnerID)
	inertia.Flash(r, "toast", fmt.Sprintf("Added %s to %s.", target.Name, ws.Name))
	return web.Back()
}

func UpdateMember(r *web.Request) *web.Response {
	ws, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return web.Fail(err)
	}
	member, err := model.FromRoute[models.WorkspaceMember](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if member.WorkspaceID != ws.ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ManageWorkspace(&ws)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &member, db.Values{"role": form.Role}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Member role updated.")
	return web.Back()
}

func RemoveMember(r *web.Request) *web.Response {
	ws, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return web.Fail(err)
	}
	member, err := model.FromRoute[models.WorkspaceMember](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if member.WorkspaceID != ws.ID {
		return web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	if member.UserID != user.ID {
		if err := auth.Authorize(r, models.ManageWorkspace(&ws)); err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Delete(r, &member); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateWorkspaceCache(r, member.UserID, ws.OwnerID)
	inertia.Flash(r, "toast", "Member removed from workspace.")
	return web.Back()
}

func slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "workspace"
	}
	return s
}
