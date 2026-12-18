// Package api exposes the operations catalogue as a JSON REST API under /api.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/operations"
)

const maxBodyBytes = 6 << 20

// Register adds one route per operation. Arguments come from the query string on GET,
// from the JSON body otherwise, and from path parameters such as {code}.
func Register(route *routing.Router) {
	for _, op := range operations.All() {
		handler := handle(op)

		switch op.Method {
		case "GET":
			route.Get(op.Path, handler).Name("api." + op.Name)
		case "POST":
			route.Post(op.Path, handler).Name("api." + op.Name)
		case "PUT":
			route.Put(op.Path, handler).Name("api." + op.Name)
		default:
			panic("api: unsupported method " + op.Method + " for " + op.Name)
		}
	}
}

// Catalogue describes every operation, so CLIs and agents can discover the API.
func Catalogue(*web.Request) *web.Response {
	return web.JSON(map[string]any{"data": operations.All()})
}

func handle(op operations.Operation) web.Handler {
	return func(r *web.Request) *web.Response {
		args, err := operations.FromQuery(op, r.URL.Query())
		if err != nil {
			return Fail(err)
		}

		if op.Method != "GET" {
			raw, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
			if err != nil {
				return web.Fail(err)
			}
			if len(raw) > maxBodyBytes {
				return web.Abort(http.StatusRequestEntityTooLarge)
			}
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &args); err != nil {
					return web.Invalid("body", "Gorputzak JSON objektu bat izan behar du.")
				}
				if args == nil {
					return web.Invalid("body", "Gorputzak JSON objektu bat izan behar du.")
				}
			}
		}

		if code := r.PathValue("code"); code != "" {
			args["code"] = code
		}

		result, err := operations.Call(r, op, models.CurrentUser(r), args)
		if err != nil {
			return Fail(err)
		}

		return web.JSON(map[string]any{"data": result})
	}
}

func Fail(err error) *web.Response {
	if invalid, ok := errors.AsType[*operations.InvalidError](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}

	return actions.Fail(err)
}
