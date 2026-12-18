package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/tests"
)

func TestTheAPIRequiresAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/reservations").AssertUnauthorized()
	client.WithToken("mlg_wrong").GetJSON("/api/me").AssertUnauthorized()
}

func TestAgentsReserveThroughTheRESTAPI(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	token := "mlg_test_token"
	student := client.Create(factories.User, func(u *models.User) { u.APIToken = new(apitokens.Hash(token)) })
	product := kit(t, client, 2)
	start := client.Now().Add(time.Hour)

	client.WithToken(token).GetJSON("/api/me").AssertOK().AssertJSONPath("data.email", student.Email)

	client.WithToken(token).
		GetJSON(path("/api/availability/material?product_id=%d&from=%s&to=%s", product.ID, rfc(start), rfc(start.Add(time.Hour)))).
		AssertOK().
		AssertJSONPath("data.0.free", 2)

	client.WithToken(token).
		PostJSON("/api/reservations/material", materialBody(start, start.Add(time.Hour), line(product, 1))).
		AssertOK().
		AssertJSONPath("data.status", "approved").
		AssertJSONPath("data.items.0.item.serial_number", nil)

	client.WithToken(token).
		PostJSON("/api/reservations/material", map[string]any{"lines": []any{}}).
		AssertUnprocessable().
		AssertInvalid("starts_at")

	client.WithToken(token).GetJSON("/api/reviews").AssertForbidden()
}

func TestTheMCPServerListsToolsByRoleAndCallsThem(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	token := "mlg_mcp_token"
	student := client.Create(factories.User, func(u *models.User) { u.APIToken = new(apitokens.Hash(token)) })
	product := kit(t, client, 1)
	start := client.Now().Add(time.Hour)

	client.WithToken(token).
		PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-06-18"}}).
		AssertOK().
		AssertJSONPath("result.serverInfo.name", "maileguak").
		AssertJSONPath("result.protocolVersion", "2025-06-18")

	client.WithToken(token).
		PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}).
		AssertAccepted()

	tools := client.WithToken(token).
		PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}).
		AssertOK().
		JSON[struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}]()

	names := map[string]bool{}
	for _, tool := range tools.Result.Tools {
		names[tool.Name] = true
	}
	if !names["reservations_create_material"] || names["reviews_decide"] {
		t.Fatalf("unexpected tools for a student: %v", names)
	}

	client.WithToken(token).
		PostJSON("/api/mcp", map[string]any{
			"jsonrpc": "2.0", "id": 3, "method": "tools/call",
			"params": map[string]any{
				"name":      "reservations_create_material",
				"arguments": materialBody(start, start.Add(time.Hour), line(product, 1)),
			},
		}).
		AssertOK().
		AssertJSONPath("result.isError", false)

	client.AssertDatabaseHas("reservations", db.Values{"user_id": student.ID, "status": models.StatusApproved})

	client.WithToken(token).
		PostJSON("/api/mcp", map[string]any{
			"jsonrpc": "2.0", "id": 4, "method": "tools/call",
			"params": map[string]any{"name": "reservations_create_material", "arguments": materialBody(start, start.Add(time.Hour), line(product, 1))},
		}).
		AssertOK().
		AssertJSONPath("result.isError", true)

	count, err := model.Query[models.Reservation]().WhereEq("user_id", student.ID).Count(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("reservations = %d (%v), want 1", count, err)
	}
}
