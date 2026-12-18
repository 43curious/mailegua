package products

import (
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

type ProductForm struct {
	Name             string   `json:"name"`
	Category         string   `json:"category"`
	Description      *string  `json:"description"`
	Components       []string `json:"components"`
	RequiresApproval bool     `json:"requires_approval"`
}

func (f *ProductForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Category, rule.Required, rule.Max(60)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Components, rule.Max(30), rule.Each(rule.Required, rule.Max(80))),
	)
}

// Index is the inventory tab: every product with its units, including admin-only fields for admins.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		WithQuery("items", func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
			return q.OrderBy("number")
		}).
		OrderBy("category").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	viewer := models.CurrentUser(r)
	for i := range products {
		for j := range products[i].Items {
			products[i].Items[j] = products[i].Items[j].ForViewer(viewer)
		}
	}

	return inertia.Render("Admin/Inventory", inertia.Props{
		"products":      products,
		"importColumns": actions.ImportColumns,
		"statuses":      models.ItemStatuses,
	})
}

// Edit is the page for one product: its details, the components a new unit starts with,
// and each unit (01, 02…) with the components it actually carries.
func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	found, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	product, err := model.Query[models.Product]().
		WithQuery("items", func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
			return q.OrderBy("number")
		}).
		Find(r, found.ID)
	if err != nil {
		return web.Fail(err)
	}

	viewer := models.CurrentUser(r)
	for i := range product.Items {
		product.Items[i] = product.Items[i].ForViewer(viewer)
	}

	categories, err := db.Select[string](r, `select distinct category from products order by category`)
	if err != nil {
		return web.Fail(err)
	}

	// How many reservations each unit appears in: a unit with history is retired, not deleted.
	type usage struct {
		ItemID int64 `json:"item_id"`
		Count  int   `json:"count"`
	}
	rows, err := db.Select[usage](r, `select ri.item_id, count(*) as count from reservation_items ri
		join items i on i.id = ri.item_id where i.product_id = ? group by ri.item_id`, product.ID)
	if err != nil {
		return web.Fail(err)
	}
	bookings := map[int64]int{}
	for _, row := range rows {
		bookings[row.ItemID] = row.Count
	}

	return inertia.Render("Admin/Product", inertia.Props{
		"product":    product,
		"statuses":   models.ItemStatuses,
		"categories": categories,
		"bookings":   bookings,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		Name:             form.Name,
		Category:         form.Category,
		Description:      form.Description,
		Components:       db.NewJSON(nonNil(form.Components)),
		RequiresApproval: form.RequiresApproval,
	}
	if err := model.Create(r, &product); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Badago izen hori duen material bat.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.RedirectRoute("admin.products.edit", "product", &product)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &product, db.Values{
		"name":              form.Name,
		"category":          form.Category,
		"description":       form.Description,
		"components":        db.NewJSON(nonNil(form.Components)),
		"requires_approval": form.RequiresApproval,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Badago izen hori duen material bat.")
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

	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.ReservationItem]().
		WhereRelationEq("item", "product_id", product.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		return web.Invalid("product", "Material honek erreserbak ditu. Kendu bere unitateak ezabatu beharrean.")
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.products.index")
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}
