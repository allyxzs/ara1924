package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Dish struct {
	Name      string  `json:"name"`
	Protein   string  `json:"protein"` // beef, pork, poultry, fish, shellfish, vegetarian, dessert, cheese
	Fat       float64 `json:"fat"`     // 1..5
	Acidity   float64 `json:"acidity"` // 1..5
	Spice     float64 `json:"spice"`   // 1..5
	Sweetness float64 `json:"sweetness"`
}

type WineIn struct {
	Name       string  `json:"name"`
	Style      string  `json:"style"` // sparkling, white, rose, red, dessert, fortified
	Body       float64 `json:"body"`  // 1..5
	Acidity    float64 `json:"acidity"`
	Tannin     float64 `json:"tannin"` // 0..5
	Sweetness  float64 `json:"sweetness"`
	AlcoholPct float64 `json:"alcohol_pct"`
}

type Request struct {
	Dish  Dish     `json:"dish"`
	Wines []WineIn `json:"wines"`
}

type Wine struct {
	Name      string   `json:"name"`
	Style     string   `json:"style"`
	Score     int      `json:"score"`
	ServeC    string   `json:"serve_c"`
	Glass     string   `json:"glass"`
	DecantMin int      `json:"decant_min"`
	Reasons   []string `json:"reasons"`
}

type Result struct {
	Dish  string `json:"dish"`
	Wines []Wine `json:"wines"`
}

type ChartRow struct {
	Label string
	Value float64
	Color string
	Text  string
}

// protein x style base affinity (0..40)
var affinity = map[string]map[string]float64{
	"beef":       {"red": 40, "rose": 18, "sparkling": 16, "white": 10, "dessert": 4, "fortified": 14},
	"pork":       {"red": 30, "white": 30, "rose": 32, "sparkling": 28, "dessert": 10, "fortified": 16},
	"poultry":    {"white": 36, "red": 26, "rose": 30, "sparkling": 30, "dessert": 8, "fortified": 12},
	"fish":       {"white": 40, "sparkling": 36, "rose": 30, "red": 12, "dessert": 6, "fortified": 8},
	"shellfish":  {"sparkling": 40, "white": 38, "rose": 28, "red": 6, "dessert": 8, "fortified": 10},
	"vegetarian": {"white": 34, "rose": 32, "red": 24, "sparkling": 30, "dessert": 10, "fortified": 12},
	"dessert":    {"dessert": 40, "fortified": 34, "sparkling": 24, "white": 14, "rose": 12, "red": 6},
	"cheese":     {"red": 32, "white": 32, "sparkling": 30, "dessert": 28, "fortified": 34, "rose": 24},
}

var serveTemp = map[string]string{
	"sparkling": "6-8 C", "white": "8-10 C", "rose": "9-11 C",
	"red": "16-18 C", "dessert": "8-10 C", "fortified": "14-16 C",
}
var glassFor = map[string]string{
	"sparkling": "flute", "white": "white-wine", "rose": "white-wine",
	"red": "large red", "dessert": "small dessert", "fortified": "small port",
}

func Analyze(req Request) (Result, error) {
	protein := strings.ToLower(strings.TrimSpace(req.Dish.Protein))
	aff, ok := affinity[protein]
	if !ok {
		return Result{}, fmt.Errorf("unknown protein %q (beef, pork, poultry, fish, shellfish, vegetarian, dessert, cheese)", req.Dish.Protein)
	}
	if len(req.Wines) == 0 {
		return Result{}, fmt.Errorf("wines must not be empty")
	}
	for _, v := range []float64{req.Dish.Fat, req.Dish.Acidity, req.Dish.Spice, req.Dish.Sweetness} {
		if v < 1 || v > 5 {
			return Result{}, fmt.Errorf("dish fat/acidity/spice/sweetness must be 1..5")
		}
	}
	res := Result{Dish: req.Dish.Name}
	for _, w := range req.Wines {
		style := strings.ToLower(strings.TrimSpace(w.Style))
		base, ok := aff[style]
		if !ok {
			return Result{}, fmt.Errorf("unknown style %q for %s (sparkling, white, rose, red, dessert, fortified)", w.Style, w.Name)
		}
		if w.Body < 1 || w.Body > 5 || w.Acidity < 1 || w.Acidity > 5 ||
			w.Tannin < 0 || w.Tannin > 5 || w.Sweetness < 1 || w.Sweetness > 5 ||
			w.AlcoholPct <= 0 || w.AlcoholPct > 25 {
			return Result{}, fmt.Errorf("wine %s has out-of-range body/acidity/tannin/sweetness/alcohol_pct", w.Name)
		}
		score := base
		reasons := []string{fmt.Sprintf("%s with %s is a classic base", style, protein)}
		// tannin binds fat and protein: reward tannin when the dish is fatty,
		// punish it with lean/spicy dishes where it turns bitter
		score += w.Tannin * (req.Dish.Fat - 2.5) * 2.2
		if w.Tannin >= 3 && req.Dish.Fat >= 4 {
			reasons = append(reasons, "tannin cuts the fat")
		}
		if w.Tannin >= 3 && req.Dish.Fat <= 2 {
			reasons = append(reasons, "tannin may overwhelm a lean dish")
		}
		// acidity refreshes richness and must at least match dish acidity
		score += w.Acidity * req.Dish.Fat * 1.4
		if w.Acidity < req.Dish.Acidity {
			score -= (req.Dish.Acidity - w.Acidity) * 6
			reasons = append(reasons, "wine acidity below the dish tastes flat")
		}
		// wine must be at least as sweet as the dish
		if w.Sweetness < req.Dish.Sweetness {
			score -= (req.Dish.Sweetness - w.Sweetness) * 8
			reasons = append(reasons, "dish is sweeter than the wine")
		} else if req.Dish.Sweetness >= 3 {
			reasons = append(reasons, "sweetness meets the dish")
		}
		// spice amplifies alcohol heat and tannin bitterness
		if req.Dish.Spice >= 3 {
			pen := (req.Dish.Spice - 2) * math.Max(0, w.AlcoholPct-12) * 3
			score -= pen + (req.Dish.Spice-2)*w.Tannin*1.5
			if pen > 0 {
				reasons = append(reasons, "spice amplifies alcohol heat")
			}
		}
		// body should roughly match dish richness
		score -= math.Abs(w.Body-req.Dish.Fat) * 2.5
		decant := 0
		if style == "red" && w.Tannin >= 4 {
			decant = 60
		} else if style == "red" && w.Tannin >= 3 {
			decant = 30
		}
		final := int(math.Round(math.Max(0, math.Min(100, score))))
		res.Wines = append(res.Wines, Wine{
			Name: w.Name, Style: style, Score: final, ServeC: serveTemp[style],
			Glass: glassFor[style], DecantMin: decant, Reasons: reasons,
		})
	}
	sort.SliceStable(res.Wines, func(i, j int) bool { return res.Wines[i].Score > res.Wines[j].Score })
	return res, nil
}

func ChartRows(res Result) []ChartRow {
	colors := map[string]string{"sparkling": "#fde68a", "white": "#fbbf24", "rose": "#f9a8d4",
		"red": "#be123c", "dessert": "#b45309", "fortified": "#a78bfa"}
	rows := make([]ChartRow, 0, len(res.Wines))
	for _, w := range res.Wines {
		rows = append(rows, ChartRow{w.Name, float64(w.Score), colors[w.Style],
			fmt.Sprintf("%d/100", w.Score)})
	}
	return rows
}

func DemoRequest() Request {
	return Request{
		Dish: Dish{"Grilled ribeye", "beef", 5, 1, 1, 1},
		Wines: []WineIn{
			{"Sparkling Brut", "sparkling", 2, 5, 0, 1, 12},
			{"Sauvignon Blanc", "white", 2, 5, 0, 1, 12.5},
			{"Dry Rosé", "rose", 2, 4, 1, 1, 12},
			{"Cabernet Sauvignon", "red", 5, 3, 5, 1, 14},
			{"Pinot Noir", "red", 3, 4, 2, 1, 13},
		},
	}
}
