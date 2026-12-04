package products

import (
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	perPage := 20
	if raw := r.URL.Query().Get("per_page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			return web.Invalid("per_page", "The per page field must be an integer between 1 and 100.")
		}
		perPage = n
	}

	products, err := model.Query[models.Product]().
		OrderBy("id").
		CursorPaginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(products)
}
