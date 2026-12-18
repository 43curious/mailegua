package moduleassignments

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store files the selected reservations under one module, or clears it.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageModules()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.ModuleAssignment]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AssignModule(r, form.Codes, form.ModuleID); err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "module.assigned"})

	return web.Back()
}
