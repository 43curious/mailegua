package users

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(models.Roles...)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

type RoleChange struct {
	Role string `json:"role"`
}

func (f *RoleChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, rule.In(models.Roles...)))
}

const usersPerPage = 50

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	total, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	lastPage := max(1, (total+usersPerPage-1)/usersPerPage)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = min(max(1, page), lastPage)

	users, err := model.Query[models.User]().
		OrderBy("name").
		Limit(usersPerPage).
		Offset((page - 1) * usersPerPage).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users", inertia.Props{
		"users": users,
		"roles": models.Roles,
		"pagination": map[string]int{
			"page":      page,
			"per_page":  usersPerPage,
			"total":     total,
			"last_page": lastPage,
		},
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: models.Role(form.Role), Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RoleChange]()
	if err != nil {
		return web.Fail(err)
	}

	if user.ID == models.CurrentUser(r).ID && form.Role != string(models.RoleAdmin) {
		return web.Invalid("role", "Ezin diozu zeure buruari administratzaile rola kendu.")
	}

	if err := model.Update(r, &user, db.Values{"role": form.Role}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"key": "saved"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Invalid("user", "Ezin duzu zure kontua ezabatu.")
	}

	hasReservations, err := model.Query[models.Reservation]().WhereEq("user_id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasReservations {
		return web.Invalid("user", "Erabiltzaile honek erreserbak ditu eta ezin da ezabatu.")
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
