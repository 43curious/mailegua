package imports

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Upload struct {
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File, rule.Extensions("csv", "txt"), rule.Max(5120)))
}

// Store imports a CSV of products and units into the inventory.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	result, err := actions.ImportInventoryFor(r, models.CurrentUser(r), file)
	if err != nil {
		return actions.Fail(err)
	}

	inertia.Flash(r, "import", result)

	return web.Back()
}
