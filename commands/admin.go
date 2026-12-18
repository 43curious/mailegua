package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// ImportInventory loads products and units from a CSV file into the inventory.
type ImportInventory struct{}

func (*ImportInventory) Name() string { return "inventory:import" }
func (*ImportInventory) Description() string {
	return "Import material from a CSV file into the inventory"
}

func (*ImportInventory) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "file", Description: "Path to the CSV file", Required: true}}
}

func (*ImportInventory) Run(ctx context.Context, c *console.Console) error {
	file, err := os.Open(c.Args[0])
	if err != nil {
		return err
	}
	defer file.Close()

	result, err := actions.ImportInventory(ctx, file)
	if err != nil {
		return err
	}

	c.Successf("Created %d units, updated %d, across %d products.", result.Created, result.Updated, result.Products)
	for _, problem := range result.Errors {
		c.Warnf("%s", problem)
	}

	return nil
}

// CreateUser adds an account, for example the first administrator.
type CreateUser struct {
	name, email, role, password string
}

func (*CreateUser) Name() string { return "users:create" }
func (*CreateUser) Description() string {
	return "Create a user (admin, irakaslea, ikaslea, langilea or bekaduna)"
}

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.name, "name", "", "Full name")
	flags.StringVar(&u.email, "email", "", "Email address")
	flags.StringVar(&u.role, "role", string(models.RoleStudent), "Role")
	flags.StringVar(&u.password, "password", "", "Password (at least 8 characters)")
}

func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	if u.name == "" || u.email == "" || len(u.password) < 8 {
		c.Errorf("--name, --email and --password (8+ characters) are required.")

		return console.Exit(2)
	}
	if !slices.Contains(models.Roles, models.Role(u.role)) {
		c.Errorf("Unknown role %q.", u.role)

		return console.Exit(2)
	}

	hashed, err := hash.Make(ctx, u.password)
	if err != nil {
		return err
	}

	user := models.User{Name: u.name, Email: strings.ToLower(u.email), Role: models.Role(u.role), Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	c.Successf("Created %s <%s> as %s.", user.Name, user.Email, user.Role)

	return nil
}

// SendReminders runs the reminder and overdue notifications now, outside the scheduler.
type SendReminders struct{}

func (*SendReminders) Name() string { return "reservations:remind" }
func (*SendReminders) Description() string {
	return "Send upcoming-pickup reminders and overdue notices"
}

func (*SendReminders) Run(ctx context.Context, c *console.Console) error {
	sent, err := actions.SendReminders(ctx)
	if err != nil {
		return err
	}

	c.Successf("Sent %d notifications.", sent)

	return nil
}
