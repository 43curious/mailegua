package labels

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Product int64 `json:"product"`
	// Damaged keeps only the units whose label would not scan, to print their replacements.
	Damaged bool `json:"damaged"`
}

// Index renders printable barcode labels for every unit (or one product's units).
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	var filters Filters
	_ = r.QueryInto(&filters)

	query := model.Query[models.Item]().With("product").WhereNe("status", models.ItemRetired)
	if filters.Product > 0 {
		query = query.WhereEq("product_id", filters.Product)
	}
	if filters.Damaged {
		query = query.WhereNotNull("label_damaged_at")
	}

	items, err := query.OrderBy("product_id").OrderBy("number").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	viewer := models.CurrentUser(r)
	for i := range items {
		items[i] = items[i].ForViewer(viewer)
	}

	return inertia.Render("Admin/Labels", inertia.Props{"items": items, "filters": filters})
}
