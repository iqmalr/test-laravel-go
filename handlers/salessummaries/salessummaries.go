package salessummaries

import (
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Filters has no Rules: Query answers 400 for failed required fields, and the API contract is 422.
type Filters struct {
	DateFrom    date.Date `json:"date_from"`
	DateTo      date.Date `json:"date_to"`
	CategoryIDs []int64   `json:"category_ids"`
	RegionIDs   []int64   `json:"region_ids"`
}

func Store(r *web.Request) *web.Response {
	if !slices.Contains([]string{"admin", "manager"}, models.CurrentUser(r).Role) {
		return web.Abort(http.StatusForbidden)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	var invalid validation.Errors
	if filters.DateFrom.IsZero() {
		invalid.Add("date_from", "The date from field is required.")
	}
	if filters.DateTo.IsZero() {
		invalid.Add("date_to", "The date to field is required.")
	} else if !filters.DateFrom.IsZero() && filters.DateTo.Before(filters.DateFrom) {
		invalid.Add("date_to", "The date to field must be a date after or equal to date from.")
	}
	if len(filters.CategoryIDs) == 0 {
		invalid.Add("category_ids", "The category ids field is required.")
	}
	if len(filters.RegionIDs) == 0 {
		invalid.Add("region_ids", "The region ids field is required.")
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	summary, err := actions.SalesSummary(r, actions.SalesFilters(filters))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(summary)
}
