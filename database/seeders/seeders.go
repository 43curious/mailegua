package seeders

import (
	"bytes"
	"context"
	_ "embed"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

//go:embed inventory.csv
var inventoryCSV []byte

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database seeds a demo: one account per role (password "password"), the example
// inventory through the CSV importer, a few spaces and some reservations.
func database(ctx context.Context) error {
	people := []struct {
		name  string
		email string
		role  models.Role
	}{
		{"Admin Maileguak", "admin@example.com", models.RoleAdmin},
		{"Ane Irakaslea", "irakaslea@example.com", models.RoleTeacher},
		{"Mikel Galdos Bustero", "ikaslea@example.com", models.RoleStudent},
		{"Jon Langilea", "langilea@example.com", models.RoleStaff},
		{"Irati Bekaduna", "bekaduna@example.com", models.RoleIntern},
	}

	users := map[models.Role]models.User{}
	for _, person := range people {
		user, err := factories.User.Create(ctx, func(u *models.User) {
			u.Name, u.Email, u.Role = person.name, person.email, person.role
		})
		if err != nil {
			return err
		}
		users[person.role] = user
	}

	if _, err := actions.ImportInventory(ctx, bytes.NewReader(inventoryCSV)); err != nil {
		return err
	}

	spaces := []models.Space{
		{Name: "Plató 1", Kind: "Platóa", Location: new("A eraikina, 0.1"), Capacity: 25, RequiresApproval: true, Active: true},
		{Name: "Irrati estudioa", Kind: "Estudioa", Location: new("A eraikina, 1.4"), Capacity: 6, RequiresApproval: true, Active: true},
		{Name: "Edizio gela 2.1", Kind: "Gela", Location: new("B eraikina, 2.1"), Capacity: 24, Active: true},
		{Name: "Gela 2.3", Kind: "Gela", Location: new("B eraikina, 2.3"), Capacity: 40, Active: true},
		{Name: "Bilera gela", Kind: "Bilera gela", Location: new("B eraikina, 0.2"), Capacity: 10, Active: true},
	}
	if err := model.CreateMany(ctx, spaces); err != nil {
		return err
	}

	return reservations(ctx, users, spaces)
}

func reservations(ctx context.Context, users map[models.Role]models.User, spaces []models.Space) error {
	camera, err := model.Query[models.Product]().WhereEq("name", "Kamara prof. 1").First(ctx)
	if err != nil {
		return err
	}
	mic, err := model.Query[models.Product]().WhereEq("name", "Mikrofono solapa").First(ctx)
	if err != nil {
		return err
	}
	tripod, err := model.Query[models.Product]().WhereEq("name", "Tripode domestiko").First(ctx)
	if err != nil {
		return err
	}

	tomorrow := date.Now(ctx).Truncate(time.Hour).Add(24 * time.Hour)
	modules := []models.Module{
		{Code: "IKO 1.3", Active: true},
		{Code: "IKO 2.2", Active: true},
		{Code: "IKO 3.4", Active: true},
		{Code: "IKO 4.5", Active: true},
	}
	if err := model.CreateMany(ctx, modules); err != nil {
		return err
	}
	module := &modules[3].ID
	student, teacher := users[models.RoleStudent], users[models.RoleTeacher]

	_, err = actions.ReserveMaterial(ctx, &student, &actions.MaterialRequest{
		StartsAt: tomorrow,
		EndsAt:   tomorrow.Add(26*time.Hour + 45*time.Minute),
		ModuleID: module,
		Lines: []actions.MaterialLine{
			{ProductID: camera.ID, Quantity: 1},
			{ProductID: mic.ID, Quantity: 1},
			{ProductID: tripod.ID, Quantity: 1},
		},
	})
	if err != nil {
		return err
	}

	_, err = actions.ReserveMaterial(ctx, &teacher, &actions.MaterialRequest{
		StartsAt: tomorrow.Add(48 * time.Hour),
		EndsAt:   tomorrow.Add(5 * 24 * time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: camera.ID, Quantity: 4}},
	})
	if err != nil {
		return err
	}

	_, err = actions.ReserveSpace(ctx, &student, &actions.SpaceRequest{
		SpaceID:  spaces[0].ID,
		StartsAt: tomorrow.Add(3 * time.Hour),
		EndsAt:   tomorrow.Add(6 * time.Hour),
		ModuleID: module,
	})
	if err != nil {
		return err
	}

	_, err = actions.ReserveSpace(ctx, &teacher, &actions.SpaceRequest{
		SpaceID:  spaces[2].ID,
		StartsAt: tomorrow.Add(-2 * time.Hour),
		EndsAt:   tomorrow,
	})
	if err != nil {
		return err
	}

	return today(ctx, student, teacher, module)
}

// today gives the desk something to do on the day the database is seeded:
// a pickup to prepare and a loan that is out and due back.
func today(ctx context.Context, student, teacher models.User, module *int64) error {
	homeCamera, err := model.Query[models.Product]().WhereEq("name", "Kamara domestikoa").First(ctx)
	if err != nil {
		return err
	}
	recorder, err := model.Query[models.Product]().WhereEq("name", "Grabagailua Zoom H6").First(ctx)
	if err != nil {
		return err
	}
	led, err := model.Query[models.Product]().WhereEq("name", "LED panela").First(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx).Truncate(time.Minute)

	if _, err := actions.ReserveMaterial(ctx, &student, &actions.MaterialRequest{
		StartsAt: now.Add(2 * time.Hour),
		EndsAt:   now.Add(5 * time.Hour),
		ModuleID: module,
		Lines: []actions.MaterialLine{
			{ProductID: homeCamera.ID, Quantity: 1},
			{ProductID: recorder.ID, Quantity: 1},
		},
	}); err != nil {
		return err
	}

	loan, err := actions.ReserveMaterial(ctx, &teacher, &actions.MaterialRequest{
		StartsAt: now,
		EndsAt:   now.Add(3 * time.Hour),
		Lines:    []actions.MaterialLine{{ProductID: led.ID, Quantity: 2}},
	})
	if err != nil {
		return err
	}

	return actions.CheckOut(ctx, loan)
}
