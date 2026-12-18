package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createModulesTable turns the free-text module on reservations into a fixed list,
// keeping every module already typed in as an entry of that list.
func createModulesTable(ctx context.Context) error {
	err := schema.Create(ctx, "modules", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(50).Unique()
		table.String("name").Nullable()
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "reservations", func(table *schema.Blueprint) {
		table.ForeignID("module_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `insert into modules (code, active, created_at, updated_at)
		select distinct trim(module), true, current_timestamp, current_timestamp
		from reservations where module is not null and trim(module) != ''`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update reservations
		set module_id = (select id from modules where modules.code = trim(reservations.module))
		where module is not null`); err != nil {
		return err
	}

	return schema.Alter(ctx, "reservations", func(table *schema.Blueprint) {
		table.DropColumn("module")
	})
}
