package actions

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ImportColumns are the CSV headers the importer understands; only product is required.
var ImportColumns = []string{"product", "category", "number", "code", "serial_number", "purchased_on", "components", "status", "notes", "requires_approval"}

type ImportResult struct {
	Created  int      `json:"created"`
	Updated  int      `json:"updated"`
	Products int      `json:"products"`
	Errors   []string `json:"errors"`
}

// ImportInventory reads a CSV (comma or semicolon separated) and creates or updates
// products and their items. Rows match existing items by code, or by product and number.
func ImportInventory(ctx context.Context, src io.Reader) (ImportResult, error) {
	return importInventory(ctx, src, true)
}

// ImportInventoryFor runs ImportInventory with field permissions scoped to actor.
// Only administrators may write serial_number and purchased_on.
func ImportInventoryFor(ctx context.Context, actor *models.User, src io.Reader) (ImportResult, error) {
	return importInventory(ctx, src, actor != nil && actor.IsAdmin())
}

func importInventory(ctx context.Context, src io.Reader, allowAdminFields bool) (ImportResult, error) {
	result := ImportResult{Errors: []string{}}

	rows, err := readCSV(src)
	if err != nil {
		return result, problem("file", "Ezin izan da CSVa irakurri: "+err.Error())
	}
	if len(rows) < 2 {
		return result, problem("file", "CSVak ez du errenkadarik.")
	}

	header := make([]string, len(rows[0]))
	for i, name := range rows[0] {
		header[i] = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
	}
	if !slices.Contains(header, "product") {
		return result, problem("file", "Derrigorrezko \"product\" zutabea falta da.")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		products := map[string]*models.Product{}
		maxNumber := map[int64]int{}

		for n, cells := range rows[1:] {
			row := map[string]string{}
			for i, name := range header {
				if i < len(cells) {
					row[name] = strings.TrimSpace(cells[i])
				}
			}
			if row["product"] == "" {
				continue
			}

			if err := importRow(ctx, row, products, maxNumber, allowAdminFields, &result); err != nil {
				var p *Problem
				if errors.As(err, &p) {
					result.Errors = append(result.Errors, fmt.Sprintf("%d. errenkada: %s", n+2, p.Message))

					continue
				}

				return err
			}
		}

		result.Products = len(products)

		return nil
	})

	return result, err
}

func importRow(ctx context.Context, row map[string]string, products map[string]*models.Product, maxNumber map[int64]int, allowAdminFields bool, result *ImportResult) error {
	product, err := importProduct(ctx, row, products)
	if err != nil {
		return err
	}

	components := splitList(row["components"])
	if len(components) == 0 {
		components = product.Components.V
	}

	status := models.ItemStatus(orDefault(row["status"], string(models.ItemAvailable)))
	if !slices.Contains(models.ItemStatuses, status) {
		return problem("status", "egoera ezezaguna: "+row["status"])
	}

	var purchased *date.Date
	if allowAdminFields && row["purchased_on"] != "" {
		parsed, err := time.Parse("2006-01-02", row["purchased_on"])
		if err != nil {
			return problem("purchased_on", "erosketa data okerra (erabili UUUU-HH-EE)")
		}
		d := date.Of(parsed)
		purchased = &d
	}

	number := 0
	if row["number"] != "" {
		number, err = strconv.Atoi(row["number"])
		if err != nil || number < 1 {
			return problem("number", "unitate zenbaki okerra")
		}
	}

	code := strings.ToUpper(row["code"])
	existing, err := findImportedItem(ctx, product.ID, code, number)
	if err != nil {
		return err
	}

	if existing != nil {
		values := db.Values{"components": db.NewJSON(components), "status": status}
		if code != "" && existing.Code != code {
			values["code"] = code
		}
		if allowAdminFields && row["serial_number"] != "" {
			values["serial_number"] = row["serial_number"]
		}
		if allowAdminFields && purchased != nil {
			values["purchased_on"] = purchased
		}
		if row["notes"] != "" {
			values["notes"] = row["notes"]
		}
		if err := model.Update(ctx, existing, values); err != nil {
			return err
		}
		result.Updated++

		return nil
	}

	if number == 0 {
		highest, ok := maxNumber[product.ID]
		if !ok {
			found, err := model.Query[models.Item]().WhereEq("product_id", product.ID).Max[*int64](ctx, "number")
			if err != nil {
				return err
			}
			if found != nil {
				highest = int(*found)
			}
		}
		number = highest + 1
	}

	var serial *string
	if allowAdminFields {
		serial = optional(row["serial_number"])
	}

	item := models.Item{
		ProductID:    product.ID,
		Number:       number,
		Code:         orDefault(code, NewItemCode()),
		SerialNumber: serial,
		PurchasedOn:  purchased,
		Components:   db.NewJSON(components),
		Status:       status,
		Notes:        optional(row["notes"]),
	}
	if err := model.Create(ctx, &item); err != nil {
		return err
	}
	if number > maxNumber[product.ID] {
		maxNumber[product.ID] = number
	}
	result.Created++

	return nil
}

func importProduct(ctx context.Context, row map[string]string, cache map[string]*models.Product) (*models.Product, error) {
	name := row["product"]
	if product, ok := cache[strings.ToLower(name)]; ok {
		return product, nil
	}

	product, err := model.Query[models.Product]().WhereEq("name", name).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	if db.IsNotFound(err) {
		product = models.Product{
			Name:             name,
			Category:         orDefault(row["category"], "Besteak"),
			Components:       db.NewJSON(splitList(row["components"])),
			RequiresApproval: isTrue(row["requires_approval"]),
		}
		if err := model.Create(ctx, &product); err != nil {
			return nil, err
		}
	}

	cache[strings.ToLower(name)] = &product

	return &product, nil
}

func findImportedItem(ctx context.Context, productID int64, code string, number int) (*models.Item, error) {
	if code != "" {
		item, err := model.Query[models.Item]().WhereEq("code", code).First(ctx)
		if err == nil {
			if item.ProductID != productID {
				return nil, problem("code", "kode hau beste material bati dagokio")
			}

			return &item, nil
		}
		if !db.IsNotFound(err) {
			return nil, err
		}
	}

	if number > 0 {
		item, err := model.Query[models.Item]().WhereEq("product_id", productID).WhereEq("number", number).First(ctx)
		if err == nil {
			return &item, nil
		}
		if !db.IsNotFound(err) {
			return nil, err
		}
	}

	return nil, nil
}

const itemCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NewItemCode returns a label code that barcode scanners read reliably (no 0/O or 1/I).
func NewItemCode() string {
	buf := make([]byte, 7)
	_, _ = rand.Read(buf)

	for i := range buf {
		buf[i] = itemCodeAlphabet[int(buf[i])%len(itemCodeAlphabet)]
	}

	return "M" + string(buf)
}

func readCSV(src io.Reader) ([][]string, error) {
	raw, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}

	text := string(raw)
	firstLine, _, _ := strings.Cut(text, "\n")

	reader := csv.NewReader(strings.NewReader(text))
	reader.FieldsPerRecord = -1
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		reader.Comma = ';'
	}

	return reader.ReadAll()
}

func splitList(value string) []string {
	parts := []string{}
	for part := range strings.SplitSeq(value, "|") {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}

	return parts
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func isTrue(value string) bool {
	switch strings.ToLower(value) {
	case "1", "true", "yes", "bai", "si", "sí", "x":
		return true
	default:
		return false
	}
}
