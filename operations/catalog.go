package operations

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var (
	staff   = []models.Role{models.RoleAdmin, models.RoleStaff, models.RoleIntern}
	admins  = []models.Role{models.RoleAdmin}
	keepers = []models.Role{models.RoleAdmin, models.RoleStaff}
	stats   = []models.Role{models.RoleAdmin, models.RoleStaff, models.RoleTeacher}
)

var window = []Param{
	{Name: "from", Type: "string", Description: "Leihoaren hasiera, RFC 3339 (2026-12-15T14:30:00+01:00)", Required: true},
	{Name: "to", Type: "string", Description: "Leihoaren amaiera, RFC 3339", Required: true},
}

var lineSchema = map[string]any{
	"type":        "array",
	"description": "Erreserbatzeko materiala. Lerro bakoitzak produktu baten kopuru bat eskatzen du; item_ids-ek unitate jakinak aukeratzen ditu (aukerakoa).",
	"items": map[string]any{
		"type": "object",
		"properties": map[string]any{
			"product_id": map[string]any{"type": "integer"},
			"quantity":   map[string]any{"type": "integer", "minimum": 1},
			"item_ids":   map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
		},
		"required": []string{"product_id"},
	},
}

// All lists every operation, in the order the documentation presents them.
func All() []Operation {
	return []Operation{
		{
			Name: "me", Method: "GET", Path: "/me", ReadOnly: true,
			Summary: "Saioa hasita duen erabiltzailea eta bere rola.",
			Run: func(_ context.Context, user *models.User, _ Args) (any, error) {
				return user, nil
			},
		},
		{
			Name: "products.list", Method: "GET", Path: "/products", ReadOnly: true,
			Summary: "Materialaren katalogoa (produktu motak), unitate kopuruarekin.",
			Params:  []Param{{Name: "category", Type: "string", Description: "Kategoriaz iragazi"}},
			Run:     listProducts,
		},
		{
			Name: "availability.material", Method: "GET", Path: "/availability/material", ReadOnly: true,
			Summary: "Denbora-leiho baterako, produktu bakoitzaren zenbat unitate dauden libre eta unitate bakoitza noiz dagoen okupatuta.",
			Params:  append([]Param{{Name: "product_id", Type: "integer", Description: "Produktu hau bakarrik"}}, window...),
			Run:     materialAvailability,
		},
		{
			Name: "spaces.list", Method: "GET", Path: "/spaces", ReadOnly: true,
			Summary: "Erreserba daitezkeen gelak, platoak eta espazioak, onarpena behar duten adierazita.",
			Run: func(ctx context.Context, _ *models.User, _ Args) (any, error) {
				return model.Query[models.Space]().WhereEq("active", true).OrderBy("name").Get(ctx)
			},
		},
		{
			Name: "modules.list", Method: "GET", Path: "/modules", ReadOnly: true,
			Summary: "Erreserba bat esleitu dakiekeen moduluak (adib. IKO 4.5).",
			Run: func(ctx context.Context, _ *models.User, _ Args) (any, error) {
				return actions.ActiveModules(ctx)
			},
		},
		{
			Name: "reservations.update", Method: "PUT", Path: "/reservations/{code}", Roles: admins, Destructive: true,
			Summary: "Erreserba bat berresleitu: arduraduna, taldea, datak, modulua, oharrak eta unitateak (item_ids osoak) edo espazioa, talkak egiaztatuz.",
			Params: []Param{
				{Name: "code", Type: "string", Required: true, Description: "Erreserbaren kodea"},
				{Name: "user_id", Type: "integer", Required: true, Description: "Arduraduna"},
				{Name: "member_ids", Type: "array", Schema: map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Taldeko gainerakoak"}},
				{Name: "starts_at", Type: "string", Required: true, Description: "Hasiera, RFC 3339"},
				{Name: "ends_at", Type: "string", Required: true, Description: "Amaiera, RFC 3339"},
				{Name: "module_id", Type: "integer", Description: "Modulua"},
				{Name: "notes", Type: "string", Description: "Oharrak"},
				{Name: "item_ids", Type: "array", Schema: map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Materiala: erreserbak izango dituen unitate guztiak"}},
				{Name: "space_id", Type: "integer", Description: "Espazioa: espazio berria"},
			},
			Run: func(ctx context.Context, _ *models.User, args Args) (any, error) {
				found, err := model.Query[models.Reservation]().WhereEq("code", normalizeCode(str(args, "code"))).First(ctx)
				if err != nil {
					return nil, err
				}
				input, err := Decode[actions.ReservationChange](ctx, args)
				if err != nil {
					return nil, err
				}
				if err := actions.UpdateReservation(ctx, &found, input); err != nil {
					return nil, err
				}

				return actions.LoadReservation(ctx, found.Code)
			},
		},
		{
			Name: "reservations.assign_module", Method: "POST", Path: "/reservations/module", Roles: admins,
			Summary: "Hainbat erreserba modulu bati esleitu batera (module_id hutsik: modulua kendu).",
			Params: []Param{
				{Name: "codes", Type: "array", Required: true, Schema: map[string]any{
					"type": "array", "description": "Erreserben kodeak", "items": map[string]any{"type": "string"},
				}},
				{Name: "module_id", Type: "integer", Description: "modules.list-eko modulua; hutsik kentzeko"},
			},
			Run: func(ctx context.Context, _ *models.User, args Args) (any, error) {
				input, err := Decode[actions.ModuleAssignment](ctx, args)
				if err != nil {
					return nil, err
				}

				changed, err := actions.AssignModule(ctx, input.Codes, input.ModuleID)
				if err != nil {
					return nil, err
				}

				return map[string]int64{"updated": changed}, nil
			},
		},
		{
			Name: "availability.spaces", Method: "GET", Path: "/availability/spaces", ReadOnly: true,
			Summary: "Denbora-leiho baterako, zein espazio dauden libre eta haien erreserbak.",
			Params:  append([]Param{{Name: "space_id", Type: "integer", Description: "Espazio hau bakarrik"}}, window...),
			Run:     spaceAvailability,
		},
		{
			Name: "reservations.list", Method: "GET", Path: "/reservations", ReadOnly: true,
			Summary: "Nire erreserbak. Langileek guztiak eska ditzakete all=true erabiliz.",
			Params: []Param{
				{Name: "status", Type: "string", Enum: []string{"pending", "approved", "rejected", "cancelled", "checked_out", "returned", "overdue"}, Description: "Egoeraz iragazi"},
				{Name: "kind", Type: "string", Enum: []string{"material", "space"}, Description: "Motaz iragazi"},
				{Name: "all", Type: "boolean", Description: "Erreserba guztiak (admin, langilea eta bekaduna bakarrik)"},
			},
			Run: listReservations,
		},
		{
			Name: "reservations.show", Method: "GET", Path: "/reservations/{code}", ReadOnly: true,
			Summary: "Erreserba baten xehetasunak, bere kodearen bidez (adib. 8cb7ax).",
			Params:  []Param{{Name: "code", Type: "string", Required: true, Description: "Erreserbaren kodea"}},
			Run:     showReservation,
		},
		{
			Name: "reservations.create_material", Method: "POST", Path: "/reservations/material",
			Summary: "Materiala erreserbatu. Unitateak automatikoki esleitzen dira (libre dauden berrienak), item_ids adierazten ez bada. 72 ordutik gora onarpena behar da.",
			Params: []Param{
				{Name: "starts_at", Type: "string", Required: true, Description: "Hasiera data: jasotzea, RFC 3339"},
				{Name: "ends_at", Type: "string", Required: true, Description: "Entregatze data: itzulketa, RFC 3339"},
				{Name: "lines", Type: "array", Required: true, Schema: lineSchema},
				{Name: "module_id", Type: "integer", Description: "Modulua: modules.list-eko id-a (adib. IKO 4.5)"},
				{Name: "notes", Type: "string", Description: "Langileentzako oharrak"},
				{Name: "user_id", Type: "integer", Description: "Langileak bakarrik (admin, langilea, bekaduna): arduraduna, beste norbaitentzat erreserbatzen bada"},
				{Name: "member_ids", Type: "array", Schema: map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Langileak bakarrik: erreserba partekatzen duten taldeko beste pertsonak"}},
			},
			Run: func(ctx context.Context, user *models.User, args Args) (any, error) {
				input, err := Decode[actions.MaterialRequest](ctx, args)
				if err != nil {
					return nil, err
				}

				reservation, err := actions.ReserveMaterial(ctx, user, input)
				if err != nil {
					return nil, err
				}

				return actions.LoadReservation(ctx, reservation.Code)
			},
		},
		{
			Name: "reservations.create_space", Method: "POST", Path: "/reservations/space",
			Summary: "Gela edo espazio bat erreserbatu. Espazioak baimena behar badu edo 72 ordutik gora irauten badu, onartzeke geratzen da.",
			Params: []Param{
				{Name: "space_id", Type: "integer", Required: true, Description: "Espazioa"},
				{Name: "starts_at", Type: "string", Required: true, Description: "Hasiera, RFC 3339"},
				{Name: "ends_at", Type: "string", Required: true, Description: "Amaiera, RFC 3339"},
				{Name: "module_id", Type: "integer", Description: "Modulua: modules.list-eko id-a"},
				{Name: "notes", Type: "string", Description: "Oharrak"},
				{Name: "user_id", Type: "integer", Description: "Langileak bakarrik (admin, langilea, bekaduna): arduraduna, beste norbaitentzat erreserbatzen bada"},
				{Name: "member_ids", Type: "array", Schema: map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Langileak bakarrik: erreserba partekatzen duten taldeko beste pertsonak"}},
			},
			Run: func(ctx context.Context, user *models.User, args Args) (any, error) {
				input, err := Decode[actions.SpaceRequest](ctx, args)
				if err != nil {
					return nil, err
				}

				reservation, err := actions.ReserveSpace(ctx, user, input)
				if err != nil {
					return nil, err
				}

				return actions.LoadReservation(ctx, reservation.Code)
			},
		},
		{
			Name: "reservations.cancel", Method: "POST", Path: "/reservations/{code}/cancel", Destructive: true,
			Summary: "Oraindik hasi ez den zure erreserba bat bertan behera utzi (edo edozein, admin bazara).",
			Params:  []Param{{Name: "code", Type: "string", Required: true, Description: "Erreserbaren kodea"}},
			Run: func(ctx context.Context, _ *models.User, args Args) (any, error) {
				reservation, err := findReservation(ctx, args)
				if err != nil {
					return nil, err
				}
				if err := auth.Authorize(ctx, models.CancelReservation(reservation)); err != nil {
					return nil, err
				}
				if err := actions.Cancel(ctx, reservation); err != nil {
					return nil, err
				}

				return actions.LoadReservation(ctx, reservation.Code)
			},
		},
		{
			Name: "reviews.pending", Method: "GET", Path: "/reviews", ReadOnly: true, Roles: admins,
			Summary: "Onartzeke dauden erreserbak (72 ordutik gorakoak edo baimena behar duten espazioenak).",
			Run: func(ctx context.Context, _ *models.User, _ Args) (any, error) {
				return model.Query[models.Reservation]().
					With("user", "space", "items.item.product", "module").
					WhereEq("status", models.StatusPending).
					OrderBy("created_at").
					Limit(200).
					Get(ctx)
			},
		},
		{
			Name: "reviews.decide", Method: "POST", Path: "/reviews/{code}", Roles: admins, Destructive: true,
			Summary: "Onartzeke dagoen erreserba bat onartu edo ukatu, eta egileari abisatu.",
			Params: []Param{
				{Name: "code", Type: "string", Required: true, Description: "Erreserbaren kodea"},
				{Name: "decision", Type: "string", Required: true, Enum: []string{"approve", "reject"}, Description: "Erabakia"},
				{Name: "note", Type: "string", Description: "Erabiltzailearentzako arrazoia edo iruzkina"},
			},
			Run: decide,
		},
		{
			Name: "desk.scan", Method: "GET", Path: "/desk/scan", ReadOnly: true, Roles: staff,
			Summary: "Eskaneatutako kode bat ebatzi: erreserba bat (bere kodearen bidez) edo unitate bat (bere etiketaren bidez) eta nork duen.",
			Params:  []Param{{Name: "code", Type: "string", Required: true, Description: "Pistolak irakurritako kodea"}},
			Run: func(ctx context.Context, _ *models.User, args Args) (any, error) {
				return actions.Lookup(ctx, str(args, "code"))
			},
		},
		{
			Name: "desk.checkout", Method: "POST", Path: "/desk/{code}/checkout", Roles: staff,
			Summary: "Onartutako erreserba baten materiala eman.",
			Params:  []Param{{Name: "code", Type: "string", Required: true, Description: "Erreserbaren kodea"}},
			Run: func(ctx context.Context, _ *models.User, args Args) (any, error) {
				reservation, err := findReservation(ctx, args)
				if err != nil {
					return nil, err
				}
				if err := actions.CheckOut(ctx, reservation); err != nil {
					return nil, err
				}

				return actions.LoadReservation(ctx, reservation.Code)
			},
		},
		{
			Name: "desk.return", Method: "POST", Path: "/desk/{code}/return", Roles: staff,
			Summary: "Itzulketa bat erregistratu: unitate bat (item_code) edo mailegu osoa, adierazten ez bada.",
			Params: []Param{
				{Name: "code", Type: "string", Required: true, Description: "Erreserbaren kodea"},
				{Name: "item_code", Type: "string", Description: "Itzulitako unitatearen etiketa"},
			},
			Run: returnMaterial,
		},
		{
			Name: "notifications.list", Method: "GET", Path: "/notifications", ReadOnly: true,
			Summary: "Nire jakinarazpenak, berrienak lehenengo.",
			Params:  []Param{{Name: "unread", Type: "boolean", Description: "Irakurri gabeak bakarrik"}},
			Run: func(ctx context.Context, user *models.User, args Args) (any, error) {
				query := model.Query[models.Notification]().WhereEq("user_id", user.ID)
				if boolean(args, "unread") {
					query = query.WhereNull("read_at")
				}

				return query.OrderByDesc("id").Limit(50).Get(ctx)
			},
		},
		{
			Name: "statistics", Method: "GET", Path: "/statistics", ReadOnly: true, Roles: stats,
			Summary: "Azken 30 egunetako erabilera-estatistikak.",
			Run: func(ctx context.Context, _ *models.User, _ Args) (any, error) {
				return actions.Stats(ctx)
			},
		},
		{
			Name: "inventory.import", Method: "POST", Path: "/inventory/import", Roles: keepers, Destructive: true,
			Summary: "Materiala inbentariora inportatu CSV testutik (zutabeak: " + strings.Join(actions.ImportColumns, ", ") + ").",
			Params:  []Param{{Name: "csv", Type: "string", Required: true, Description: "CSV edukia, goiburuarekin"}},
			Run: func(ctx context.Context, user *models.User, args Args) (any, error) {
				return actions.ImportInventoryFor(ctx, user, strings.NewReader(str(args, "csv")))
			},
		},
	}
}

func listProducts(ctx context.Context, _ *models.User, args Args) (any, error) {
	query := model.Query[models.Product]().
		WithCountQuery("items", func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
			return q.WhereNe("status", models.ItemRetired)
		})
	if category := str(args, "category"); category != "" {
		query = query.WhereEq("category", category)
	}

	return query.OrderBy("category").OrderBy("name").Get(ctx)
}

func materialAvailability(ctx context.Context, _ *models.User, args Args) (any, error) {
	from, to, err := parseWindow(args)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Product]().OrderBy("name")
	if id := integer(args, "product_id"); id > 0 {
		query = query.WhereEq("id", id)
	}

	products, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	return actions.Availability(ctx, products, from, to)
}

type spaceAvailabilityEntry struct {
	Space    models.Space      `json:"space"`
	Free     bool              `json:"free"`
	Bookings []actions.Booking `json:"bookings"`
}

func spaceAvailability(ctx context.Context, _ *models.User, args Args) (any, error) {
	from, to, err := parseWindow(args)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Space]().WhereEq("active", true).OrderBy("name")
	if id := integer(args, "space_id"); id > 0 {
		query = query.WhereEq("id", id)
	}

	spaces, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	spaceIDs := make([]int64, len(spaces))
	for i, space := range spaces {
		spaceIDs[i] = space.ID
	}
	allBookings, err := actions.SpacesBookings(ctx, spaceIDs, from, to)
	if err != nil {
		return nil, err
	}
	bySpace := map[int64][]actions.Booking{}
	for _, booking := range allBookings {
		bySpace[booking.SpaceID] = append(bySpace[booking.SpaceID], booking)
	}

	out := make([]spaceAvailabilityEntry, 0, len(spaces))
	for _, space := range spaces {
		bookings := bySpace[space.ID]
		if bookings == nil {
			bookings = []actions.Booking{}
		}
		out = append(out, spaceAvailabilityEntry{Space: space, Free: len(bookings) == 0, Bookings: bookings})
	}

	return out, nil
}

func listReservations(ctx context.Context, user *models.User, args Args) (any, error) {
	query := model.Query[models.Reservation]().With("user", "space", "items.item.product", "module", "members")

	if !boolean(args, "all") || !user.HasRole(staff...) {
		query = query.WhereGroup(func(q *model.Builder[models.Reservation]) *model.Builder[models.Reservation] {
			return q.WhereEq("user_id", user.ID).OrWhereRaw(models.MemberClause, user.ID)
		})
	}

	switch status := str(args, "status"); status {
	case "":
	case "overdue":
		query = query.WhereEq("status", models.StatusCheckedOut).WhereLt("ends_at", date.Now(ctx))
	default:
		query = query.WhereEq("status", status)
	}
	if kind := str(args, "kind"); kind != "" {
		query = query.WhereEq("kind", kind)
	}

	return query.OrderByDesc("starts_at").Limit(200).Get(ctx)
}

func showReservation(ctx context.Context, _ *models.User, args Args) (any, error) {
	reservation, err := findReservation(ctx, args)
	if err != nil {
		return nil, err
	}

	return reservation, nil
}

func decide(ctx context.Context, user *models.User, args Args) (any, error) {
	reservation, err := findReservation(ctx, args)
	if err != nil {
		return nil, err
	}

	decision := str(args, "decision")
	if decision != "approve" && decision != "reject" {
		return nil, &actions.Problem{Field: "decision", Message: "Erabili approve edo reject."}
	}

	var note *string
	if text := str(args, "note"); text != "" {
		note = &text
	}

	if err := actions.Review(ctx, user, reservation, decision == "approve", note); err != nil {
		return nil, err
	}

	return actions.LoadReservation(ctx, reservation.Code)
}

func returnMaterial(ctx context.Context, user *models.User, args Args) (any, error) {
	reservation, err := findReservation(ctx, args)
	if err != nil {
		return nil, err
	}

	itemCode := strings.ToUpper(strings.TrimSpace(str(args, "item_code")))
	if itemCode == "" {
		if err := models.ReturnWholeLoans()(ctx, user); err != nil {
			return nil, err
		}
		err = actions.ReturnAll(ctx, reservation)
	} else {
		item, findErr := model.Query[models.Item]().WhereEq("code", itemCode).First(ctx)
		if db.IsNotFound(findErr) {
			return nil, &actions.Problem{Field: "item_code", Message: "Kode ezezaguna."}
		}
		if findErr != nil {
			return nil, findErr
		}
		err = actions.ReturnItem(ctx, reservation, item.ID, false)
	}
	if err != nil {
		return nil, err
	}

	return actions.LoadReservation(ctx, reservation.Code)
}

func normalizeCode(raw string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "#"))
}

// findReservation loads a reservation by code, hiding other people's reservations behind a not found.
func findReservation(ctx context.Context, args Args) (*models.Reservation, error) {
	reservation, err := actions.LoadReservation(ctx, normalizeCode(str(args, "code")))
	if err != nil {
		return nil, err
	}

	allowed, err := auth.Can(ctx, models.ViewReservation(reservation))
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, &db.NotFoundError{}
	}

	return reservation, nil
}

func parseWindow(args Args) (time.Time, time.Time, error) {
	from, err := time.Parse(time.RFC3339, str(args, "from"))
	if err != nil {
		return from, from, &actions.Problem{Field: "from", Message: "Erabili RFC 3339 data bat, adib. 2026-12-15T09:00:00+01:00."}
	}

	to, err := time.Parse(time.RFC3339, str(args, "to"))
	if err != nil || !to.After(from) {
		return from, to, &actions.Problem{Field: "to", Message: "Erabili from baino beranduagoko RFC 3339 data bat."}
	}
	if to.Sub(from) > 35*24*time.Hour {
		return from, to, &actions.Problem{Field: "to", Message: "Leihoak ezin ditu 35 egun gainditu."}
	}

	return from, to, nil
}
