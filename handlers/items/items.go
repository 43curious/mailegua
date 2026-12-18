package items

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ItemFields struct {
	Number       int        `json:"number"`
	Code         *string    `json:"code" transform:"uppercase"`
	SerialNumber *string    `json:"serial_number"`
	PurchasedOn  *date.Date `json:"purchased_on"`
	Components   []string   `json:"components"`
	Status       string     `json:"status"`
	Notes        *string    `json:"notes"`
	// LabelDamaged flags (or, once a new label is on, clears) a label that will not scan.
	LabelDamaged *bool `json:"label_damaged"`
}

func (f *ItemFields) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Required, rule.Between(1, 999)),
		rule.Field(&f.Code, rule.Max(32), rule.AlphaDash),
		rule.Field(&f.SerialNumber, rule.Max(120)),
		rule.Field(&f.Components, rule.Max(30), rule.Each(rule.Required, rule.Max(80))),
		rule.Field(&f.Status, rule.Required, rule.In(models.ItemStatuses...)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

type ItemForm struct {
	ProductID int64 `json:"product_id"`
	ItemFields
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&f.Number, rule.Required, rule.Between(1, 999)),
		rule.Field(&f.Code, rule.Max(32), rule.AlphaDash),
		rule.Field(&f.SerialNumber, rule.Max(120)),
		rule.Field(&f.Components, rule.Max(30), rule.Each(rule.Required, rule.Max(80))),
		rule.Field(&f.Status, rule.Required, rule.In(models.ItemStatuses...)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}

	code := actions.NewItemCode()
	if form.Code != nil && *form.Code != "" {
		code = *form.Code
	}

	item := models.Item{
		ProductID:  form.ProductID,
		Number:     form.Number,
		Code:       code,
		Components: db.NewJSON(components(form.Components)),
		Status:     models.ItemStatus(form.Status),
		Notes:      form.Notes,
	}
	if models.CurrentUser(r).IsAdmin() {
		item.SerialNumber = form.SerialNumber
		item.PurchasedOn = form.PurchasedOn
	}

	if err := model.Create(r, &item); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("number", "Badago zenbaki edo kode hori duen unitate bat.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.Item](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ItemFields]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"number":     form.Number,
		"components": db.NewJSON(components(form.Components)),
		"status":     form.Status,
		"notes":      form.Notes,
	}
	if form.Code != nil && *form.Code != "" {
		values["code"] = *form.Code
	}
	if form.LabelDamaged != nil && *form.LabelDamaged != (item.LabelDamagedAt != nil) {
		values["label_damaged_at"] = nil
		if *form.LabelDamaged {
			values["label_damaged_at"] = date.Now(r)
		}
	}
	if models.CurrentUser(r).IsAdmin() {
		values["serial_number"] = form.SerialNumber
		values["purchased_on"] = form.PurchasedOn
	}

	if err := model.Update(r, &item, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("number", "Badago zenbaki edo kode hori duen unitate bat.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.Item](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.ReservationItem]().WhereEq("item_id", item.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		if err := model.Update(r, &item, db.Values{"status": models.ItemRetired}); err != nil {
			return web.Fail(err)
		}
	} else if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func components(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}
