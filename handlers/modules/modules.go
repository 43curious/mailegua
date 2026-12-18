package modules

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ModuleForm struct {
	Code   string  `json:"code"`
	Name   *string `json:"name"`
	Active bool    `json:"active"`
}

func (f *ModuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50)),
		rule.Field(&f.Name, rule.Max(120)),
	)
}

// Index lists every module with how many reservations it has.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageModules()); err != nil {
		return web.Fail(err)
	}

	type row struct {
		models.Module
		Reservations int `json:"reservations"`
	}
	modules, err := db.Select[row](r, `select m.*, (select count(*) from reservations r where r.module_id = m.id) as reservations
		from modules m order by m.active desc, m.code`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Modules", inertia.Props{"modules": modules})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageModules()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ModuleForm]()
	if err != nil {
		return web.Fail(err)
	}

	module := models.Module{Code: strings.TrimSpace(form.Code), Name: form.Name, Active: form.Active}
	if err := model.Create(r, &module); err != nil {
		return saveFailed(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageModules()); err != nil {
		return web.Fail(err)
	}

	module, err := model.FromRoute[models.Module](r, "module")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ModuleForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &module, db.Values{"code": strings.TrimSpace(form.Code), "name": form.Name, "active": form.Active})
	if err != nil {
		return saveFailed(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func saveFailed(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("code", "Badago kode hori duen modulu bat.")
	}

	return web.Fail(err)
}
