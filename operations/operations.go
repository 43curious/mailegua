// Package operations is the single catalogue of what Maileguak can do. The REST API,
// the MCP server and the CLI are thin adapters over it, so the three never drift apart.
package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"

	"app/actions"
	"app/models"
)

type Param struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Description string         `json:"description"`
	Required    bool           `json:"required,omitempty"`
	Enum        []string       `json:"enum,omitempty"`
	Schema      map[string]any `json:"schema,omitempty"`
}

type Operation struct {
	Name        string                                                               `json:"name"`
	Method      string                                                               `json:"method"`
	Path        string                                                               `json:"path"`
	Summary     string                                                               `json:"summary"`
	Roles       []models.Role                                                        `json:"roles,omitempty"`
	ReadOnly    bool                                                                 `json:"read_only"`
	Destructive bool                                                                 `json:"destructive,omitempty"`
	Params      []Param                                                              `json:"params"`
	Run         func(ctx context.Context, user *models.User, args Args) (any, error) `json:"-"`
}

// Args is the flat JSON object an operation receives, whatever the transport.
type Args map[string]any

// InvalidError carries field errors from validating an operation's arguments.
type InvalidError struct {
	Fields validation.Errors
}

func (e *InvalidError) Error() string {
	for field, messages := range e.Fields.All() {
		return field + ": " + messages[0]
	}

	return "invalid input"
}

func Find(name string) (Operation, bool) {
	for _, op := range All() {
		if op.Name == name {
			return op, true
		}
	}

	return Operation{}, false
}

// Call runs an operation as the given user after checking the operation's roles.
func Call(ctx context.Context, op Operation, user *models.User, args Args) (any, error) {
	if len(op.Roles) > 0 && !user.HasRole(op.Roles...) {
		return nil, auth.Deny("Ez duzu baimenik eragiketa honetarako.")
	}
	if args == nil {
		args = Args{}
	}

	result, err := op.Run(ctx, user, args)
	if err != nil {
		return nil, err
	}

	return redact(result, user), nil
}

func redact(result any, viewer *models.User) any {
	switch value := result.(type) {
	case *models.Reservation:
		actions.Redact(viewer, value)
	case []models.Reservation:
		for i := range value {
			actions.Redact(viewer, &value[i])
		}
	case actions.Scan:
		actions.Redact(viewer, value.Reservation)
		if value.Item != nil {
			visible := value.Item.ForViewer(viewer)
			value.Item = &visible
		}

		return value
	}

	return result
}

// Decode turns the arguments into a typed input and runs the input's validation rules.
func Decode[T any](ctx context.Context, args Args) (*T, error) {
	raw, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}

	var input T
	if err := json.Unmarshal(raw, &input); err != nil {
		return nil, &actions.Problem{Field: "input", Message: "Formatu okerreko datuak: " + err.Error()}
	}

	failed, err := validation.Validate(ctx, &input)
	if err != nil {
		return nil, err
	}
	if len(failed) > 0 {
		return nil, &InvalidError{Fields: failed}
	}

	return &input, nil
}

// FromQuery converts query-string values to Args, using each parameter's declared type.
func FromQuery(op Operation, query url.Values) (Args, error) {
	args := Args{}

	for _, param := range op.Params {
		value := query.Get(param.Name)
		if value == "" {
			continue
		}

		switch param.Type {
		case "integer":
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return nil, &actions.Problem{Field: param.Name, Message: "Zenbaki oso bat izan behar du."}
			}
			args[param.Name] = n
		case "boolean":
			args[param.Name] = value == "1" || value == "true"
		default:
			args[param.Name] = value
		}
	}

	return args, nil
}

// Message describes an error for a person or an agent reading plain text without leaking internal details.
func Message(err error) string {
	if invalid, ok := errors.AsType[*InvalidError](err); ok {
		out := "Datu okerrak:"
		for field, messages := range invalid.Fields.All() {
			for _, message := range messages {
				out += fmt.Sprintf("\n- %s: %s", field, message)
			}
		}

		return out
	}
	if problem, ok := errors.AsType[*actions.Problem](err); ok {
		return problem.Field + ": " + problem.Message
	}
	if denied, ok := errors.AsType[*auth.Denial](err); ok {
		return denied.Error()
	}
	if db.IsNotFound(err) {
		return "Ez da aurkitu."
	}

	return "Barne-errorea gertatu da."
}

func str(args Args, name string) string {
	value, _ := args[name].(string)

	return value
}

func integer(args Args, name string) int64 {
	switch value := args[name].(type) {
	case float64:
		return int64(value)
	case int64:
		return value
	case int:
		return int64(value)
	case string:
		n, _ := strconv.ParseInt(value, 10, 64)

		return n
	default:
		return 0
	}
}

func boolean(args Args, name string) bool {
	switch value := args[name].(type) {
	case bool:
		return value
	case string:
		return value == "1" || value == "true"
	default:
		return false
	}
}
