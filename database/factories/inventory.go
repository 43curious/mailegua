package factories

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/actions"
	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:       "Kamara " + fake.Unique().Word(),
		Category:   "Kamerak",
		Components: db.NewJSON([]string{"Tapa", "Bateria"}),
	}
})

// Item makes a unit numbered after its position in the call, so Has("items", 3, Item) gives 01, 02 and 03.
var Item = factory.New(func(fake *factory.Faker) models.Item {
	return models.Item{
		Code:       actions.NewItemCode(),
		Components: db.NewJSON([]string{"Tapa", "Bateria"}),
		Status:     models.ItemAvailable,
	}
}).Sequence(func(_ *factory.Faker, item *models.Item, i int) {
	item.Number = i + 1
}).For("product", Product)

var Space = factory.New(func(fake *factory.Faker) models.Space {
	return models.Space{
		Name:     "Gela " + fake.Unique().Word(),
		Kind:     "Gela",
		Capacity: 30,
		Active:   true,
	}
})

func NeedsApproval(_ *factory.Faker, space *models.Space) {
	space.RequiresApproval = true
}

var Module = factory.New(func(fake *factory.Faker) models.Module {
	return models.Module{
		Code:   fmt.Sprintf("IKO %.1f", float64(fake.Unique().Number(10, 99))/10),
		Active: true,
	}
})

func Inactive(_ *factory.Faker, module *models.Module) {
	module.Active = false
}
