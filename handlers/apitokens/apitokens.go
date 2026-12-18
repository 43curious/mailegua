package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// User is the request guard for the API and MCP: it finds the user whose token hash matches the bearer token.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("api_token", Hash(token)).First(r)

	return auth.Found(&user, err)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Profile/Show", inertia.Props{"hasToken": user.APIToken != nil})
}

// Store replaces the user's API token and shows the new one exactly once.
func Store(r *web.Request) *web.Response {
	token := "mlg_" + rand.Text()

	if err := model.Update(r, models.CurrentUser(r), db.Values{"api_token": Hash(token)}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", token)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r), db.Values{"api_token": nil}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
