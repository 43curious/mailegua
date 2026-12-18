package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// AssignModule files reservations under a module in one go; a nil module clears it.
// It returns how many reservations changed.
func AssignModule(ctx context.Context, codes []string, moduleID *int64) (int64, error) {
	if len(codes) == 0 {
		return 0, problem("reservations", "Aukeratu gutxienez erreserba bat.")
	}

	if moduleID != nil {
		exists, err := model.Query[models.Module]().WhereEq("id", *moduleID).Exists(ctx)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, problem("module_id", "Modulu hori ez dago.")
		}
	}

	codeList := make([]any, len(codes))
	for i, code := range codes {
		codeList[i] = code
	}

	return model.Query[models.Reservation]().WhereIn("code", codeList).Update(ctx, db.Values{"module_id": moduleID})
}

// ActiveModules is the list people pick from when they reserve.
func ActiveModules(ctx context.Context) ([]models.Module, error) {
	return model.Query[models.Module]().WhereEq("active", true).OrderBy("code").Get(ctx)
}

// ModuleAssignment is the input for assigning reservations to a module in a batch.
type ModuleAssignment struct {
	Codes    []string `json:"codes"`
	ModuleID *int64   `json:"module_id"`
}

func (f *ModuleAssignment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Codes, rule.Required, rule.Max(500)),
	)
}
