package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
	"app/operations"
)

// ListOperations prints the operations catalogue that the API, MCP and this CLI share.
type ListOperations struct {
	json bool
}

func (*ListOperations) Name() string { return "ops:list" }
func (*ListOperations) Description() string {
	return "List every Maileguak operation (shared by the REST API, MCP and the CLI)"
}

func (l *ListOperations) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&l.json, "json", false, "Print the catalogue as JSON")
}

func (l *ListOperations) Run(ctx context.Context, c *console.Console) error {
	if l.json {
		out, err := json.MarshalIndent(operations.All(), "", "  ")
		if err != nil {
			return err
		}
		c.Line(string(out))

		return nil
	}

	for _, op := range operations.All() {
		c.Line(fmt.Sprintf("%-30s %-5s /api%-32s %s", op.Name, op.Method, op.Path, op.Summary))
		for _, param := range op.Params {
			required := ""
			if param.Required {
				required = " (derrigorrezkoa)"
			}
			c.Line(fmt.Sprintf("%38s %s: %s%s", "·", param.Name, param.Type, required))
		}
	}

	return nil
}

// CallOperation runs one operation in-process as a given user, with JSON arguments.
type CallOperation struct {
	as string
}

func (*CallOperation) Name() string { return "ops:call" }
func (*CallOperation) Description() string {
	return "Run an operation as a user: ops:call --as=email name '{\"arg\":1}'"
}

func (o *CallOperation) Flags(flags *flag.FlagSet) {
	flags.StringVar(&o.as, "as", "", "Email of the user to act as")
}

func (*CallOperation) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "operation", Description: "Operation name, as ops:list shows it", Required: true},
		{Name: "json", Description: "Arguments as a JSON object"},
	}
}

func (o *CallOperation) Run(ctx context.Context, c *console.Console) error {
	op, ok := operations.Find(c.Args[0])
	if !ok {
		c.Errorf("Unknown operation %q. Run ops:list.", c.Args[0])

		return console.Exit(2)
	}

	if o.as == "" {
		c.Errorf("Pass --as=email to choose the user.")

		return console.Exit(2)
	}

	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(o.as)).First(ctx)
	if err != nil {
		return fmt.Errorf("find user %s: %w", o.as, err)
	}

	args := operations.Args{}
	if len(c.Args) > 1 {
		if err := json.Unmarshal([]byte(c.Args[1]), &args); err != nil {
			return fmt.Errorf("arguments must be a JSON object: %w", err)
		}
	}

	result, err := operations.Call(auth.WithUser(ctx, &user), op, &user, args)
	if err != nil {
		c.Errorf("%s", operations.Message(err))

		return console.Exit(1)
	}

	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	c.Line(string(out))

	return nil
}
