package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type SalesFilters struct {
	DateFrom    date.Date
	DateTo      date.Date
	CategoryIDs []int64
	RegionIDs   []int64
}

type SalesSummaryReport struct {
	Categories []CategorySummary `json:"categories"`
	Regions    []RegionSummary   `json:"regions"`
	Daily      []DailySummary    `json:"daily"`
}

type CategorySummary struct {
	CategoryID    int64    `json:"category_id"`
	Revenue       float64  `json:"revenue"`
	GrowthPercent *float64 `json:"growth_percent"`
}

type RegionSummary struct {
	RegionID    int64            `json:"region_id"`
	TopProducts []ProductRevenue `json:"top_products"`
}

type ProductRevenue struct {
	ProductID int64   `json:"product_id"`
	Revenue   float64 `json:"revenue"`
}

type DailySummary struct {
	Day           string  `json:"day"`
	Revenue       float64 `json:"revenue"`
	MovingAverage float64 `json:"moving_average_7d"`
}

type dailySale struct {
	Day        date.Date
	RegionID   int64
	ProductID  int64
	CategoryID int64
	Revenue    float64
}

type categoryRevenue struct {
	CategoryID int64
	Revenue    float64
}

// SalesSummary aggregates in SQL, then ranks, grows and smooths in memory, mirroring the PHP and Rust handlers.
func SalesSummary(ctx context.Context, f SalesFilters) (SalesSummaryReport, error) {
	filters := func(from, to date.Date) (string, []any) {
		args := []any{from, to}
		for _, id := range f.CategoryIDs {
			args = append(args, id)
		}
		for _, id := range f.RegionIDs {
			args = append(args, id)
		}

		return `from orders o
			join order_items oi on oi.order_id = o.id
			join products p on p.id = oi.product_id
			where o.ordered_on between ? and ?
			  and p.category_id in (` + placeholders(len(f.CategoryIDs)) + `)
			  and o.region_id in (` + placeholders(len(f.RegionIDs)) + `)`, args
	}

	span := f.DateFrom.DaysUntil(f.DateTo) + 1
	previousTo := f.DateFrom.AddDays(-1)
	previousFrom := previousTo.AddDays(-(span - 1))

	join, args := filters(f.DateFrom, f.DateTo)
	sales, err := db.Select[dailySale](ctx,
		`select o.ordered_on as day, o.region_id, oi.product_id, p.category_id,
			cast(sum(oi.quantity * oi.unit_price) as double) as revenue `+join+
			` group by o.ordered_on, o.region_id, oi.product_id, p.category_id`, args...)
	if err != nil {
		return SalesSummaryReport{}, err
	}

	join, args = filters(previousFrom, previousTo)
	previous, err := db.Select[categoryRevenue](ctx,
		`select p.category_id, cast(sum(oi.quantity * oi.unit_price) as double) as revenue `+join+
			` group by p.category_id`, args...)
	if err != nil {
		return SalesSummaryReport{}, err
	}

	return summarize(sales, previous), nil
}

func placeholders(n int) string {
	return "?" + strings.Repeat(",?", n-1)
}

func summarize(sales []dailySale, previous []categoryRevenue) SalesSummaryReport {
	byCategory := map[int64]float64{}
	byRegion := map[int64]map[int64]float64{}
	byDay := map[date.Date]float64{}

	for _, s := range sales {
		byCategory[s.CategoryID] += s.Revenue
		if byRegion[s.RegionID] == nil {
			byRegion[s.RegionID] = map[int64]float64{}
		}
		byRegion[s.RegionID][s.ProductID] += s.Revenue
		byDay[s.Day] += s.Revenue
	}

	before := map[int64]float64{}
	for _, p := range previous {
		before[p.CategoryID] = p.Revenue
	}

	categories := make([]CategorySummary, 0, len(byCategory))
	for _, id := range sortedKeys(byCategory) {
		c := CategorySummary{CategoryID: id, Revenue: byCategory[id]}
		if prev := before[id]; prev > 0 {
			c.GrowthPercent = new((c.Revenue - prev) / prev * 100)
		}
		categories = append(categories, c)
	}

	regions := make([]RegionSummary, 0, len(byRegion))
	for _, id := range sortedKeys(byRegion) {
		products := byRegion[id]
		ids := sortedKeys(products)
		slices.SortStableFunc(ids, func(a, b int64) int {
			switch {
			case products[a] > products[b]:
				return -1
			case products[a] < products[b]:
				return 1
			}

			return 0
		})

		top := make([]ProductRevenue, 0, 5)
		for _, pid := range ids[:min(5, len(ids))] {
			top = append(top, ProductRevenue{ProductID: pid, Revenue: products[pid]})
		}
		regions = append(regions, RegionSummary{RegionID: id, TopProducts: top})
	}

	days := make([]date.Date, 0, len(byDay))
	for day := range byDay {
		days = append(days, day)
	}
	slices.SortFunc(days, func(a, b date.Date) int { return a.DaysUntil(b) * -1 })

	daily := make([]DailySummary, len(days))
	for i, day := range days {
		window := days[max(0, i-6) : i+1]
		var sum float64
		for _, d := range window {
			sum += byDay[d]
		}
		daily[i] = DailySummary{Day: day.String(), Revenue: byDay[day], MovingAverage: sum / float64(len(window))}
	}

	return SalesSummaryReport{Categories: categories, Regions: regions, Daily: daily}
}

func sortedKeys[V any](m map[int64]V) []int64 {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	return keys
}
