package managedspaces

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SpaceForm struct {
	Name             string  `json:"name"`
	Kind             string  `json:"kind"`
	Location         *string `json:"location"`
	Capacity         int     `json:"capacity"`
	Description      *string `json:"description"`
	RequiresApproval bool    `json:"requires_approval"`
	Active           bool    `json:"active"`
}

func (f *SpaceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Kind, rule.Required, rule.Max(60)),
		rule.Field(&f.Location, rule.Max(120)),
		rule.Field(&f.Capacity, rule.Between(0, 2000)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSpaces()); err != nil {
		return web.Fail(err)
	}

	spaces, err := model.Query[models.Space]().OrderBy("kind").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Spaces", inertia.Props{"spaces": spaces})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSpaces()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SpaceForm]()
	if err != nil {
		return web.Fail(err)
	}

	space := models.Space{
		Name: form.Name, Kind: form.Kind, Location: form.Location, Capacity: form.Capacity,
		Description: form.Description, RequiresApproval: form.RequiresApproval, Active: form.Active,
	}
	if err := model.Create(r, &space); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Badago izen hori duen espazio bat.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSpaces()); err != nil {
		return web.Fail(err)
	}

	space, err := model.FromRoute[models.Space](r, "space")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SpaceForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &space, db.Values{
		"name": form.Name, "kind": form.Kind, "location": form.Location, "capacity": form.Capacity,
		"description": form.Description, "requires_approval": form.RequiresApproval, "active": form.Active,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Badago izen hori duen espazio bat.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}
