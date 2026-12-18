package main

// Core of ARA 1812 Packing List Builder: quantities by trip type, weather
// and duration, with estimated weight/volume and overweight warnings.

import (
	"fmt"
	"math"
	"sort"
)

type TripInput struct {
	TripType      string  `json:"tripType"`
	Days          int     `json:"days"`
	TempMinC      float64 `json:"tempMinC"`
	TempMaxC      float64 `json:"tempMaxC"`
	RainChancePct float64 `json:"rainChancePct"`
	Laundry       bool    `json:"laundry"`
	CarryOnOnly   bool    `json:"carryOnOnly"`
}

type Item struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Qty         int     `json:"qty"`
	WeightGrams int     `json:"weightGrams"`
	VolumeLiters float64 `json:"volumeLiters"`
}

type CategoryTotal struct {
	Category string  `json:"category"`
	Units    int     `json:"units"`
	WeightKg float64 `json:"weightKg"`
}

type Summary struct {
	TotalUnits        int             `json:"totalUnits"`
	DistinctItems     int             `json:"distinctItems"`
	TotalWeightKg     float64         `json:"totalWeightKg"`
	TotalVolumeLiters float64         `json:"totalVolumeLiters"`
	Categories        []CategoryTotal `json:"categories"`
	Warnings          []string        `json:"warnings"`
	Recommendations   []string        `json:"recommendations"`
}

type Result struct {
	Agente        string    `json:"agente"`
	ReferenceDate string    `json:"referenceDate"`
	Input         TripInput `json:"input"`
	Items         []Item    `json:"items"`
	Summary       Summary   `json:"summary"`
}

type catalogEntry struct {
	name, category string
	grams          int
	liters         float64
}

var catalog = map[string]catalogEntry{
	"tops":          {"Tops / t-shirts", "clothing", 180, 0.8},
	"underwear":     {"Underwear", "clothing", 60, 0.2},
	"socks":         {"Socks", "clothing", 50, 0.15},
	"bottoms":       {"Bottoms", "clothing", 350, 1.2},
	"sleepwear":     {"Sleepwear", "clothing", 300, 1.0},
	"extra_shoes":   {"Extra shoes", "clothing", 700, 2.5},
	"swimwear":      {"Swimwear", "clothing", 150, 0.4},
	"formal_outfit": {"Formal outfit", "clothing", 800, 2.0},
	"dress_shoes":   {"Dress shoes", "clothing", 800, 2.5},
	"thermal_layer": {"Thermal layer", "clothing", 250, 0.9},
	"warm_coat":     {"Warm coat", "clothing", 1200, 4.0},
	"gloves":        {"Gloves", "clothing", 80, 0.3},
	"beanie":        {"Beanie", "clothing", 70, 0.3},
	"light_jacket":  {"Light jacket", "clothing", 450, 1.6},
	"sweater":       {"Sweater", "clothing", 400, 1.5},
	"rain_jacket":   {"Rain jacket", "clothing", 350, 1.0},
	"sunscreen":     {"Sunscreen", "health", 200, 0.25},
	"hat":           {"Hat / cap", "gear", 120, 0.8},
	"sunglasses":    {"Sunglasses", "gear", 60, 0.2},
	"beach_towel":   {"Beach towel", "gear", 450, 1.8},
	"sandals":       {"Sandals", "gear", 350, 1.4},
	"dry_bag":       {"Dry bag", "gear", 150, 0.6},
	"hiking_boots":  {"Hiking boots", "gear", 1100, 3.5},
	"backpack":      {"Backpack", "gear", 900, 6.0},
	"headlamp":      {"Headlamp", "gear", 90, 0.2},
	"trekking_poles": {"Trekking poles", "gear", 500, 1.2},
	"daypack":       {"Daypack", "gear", 500, 4.0},
	"ski_set":       {"Ski jacket + pants", "gear", 1800, 6.0},
	"goggles":       {"Ski goggles", "gear", 180, 0.6},
	"umbrella":      {"Umbrella", "gear", 300, 0.7},
	"water_bottle":  {"Reusable bottle", "gear", 180, 0.8},
	"laundry_bag":   {"Laundry bag", "gear", 60, 0.4},
	"passport":      {"Passport / ID", "documents", 50, 0.1},
	"payment_card":  {"Payment card + cash", "documents", 20, 0.05},
	"phone_charger": {"Phone charger", "electronics", 120, 0.2},
	"power_bank":    {"Power bank", "electronics", 200, 0.25},
	"earphones":     {"Earphones", "electronics", 80, 0.1},
	"laptop":        {"Laptop + charger", "electronics", 1800, 2.2},
	"toiletries":    {"Toiletries kit", "health", 400, 0.8},
	"toothbrush":    {"Toothbrush + paste", "health", 40, 0.1},
	"medication":    {"Medication", "health", 150, 0.3},
}

var categoryOrder = []string{"clothing", "gear", "health", "electronics", "documents"}

func ceilDiv(a, b int) int { return (a + b - 1) / b }
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func BuildList(in TripInput) (Result, error) {
	switch in.TripType {
	case "beach", "business", "hiking", "city", "ski":
	default:
		return Result{}, fmt.Errorf("tripType must be beach, business, hiking, city or ski")
	}
	if in.Days < 1 || in.Days > 90 {
		return Result{}, fmt.Errorf("days must be between 1 and 90")
	}
	if in.TempMinC > in.TempMaxC || in.TempMinC < -40 || in.TempMaxC > 55 {
		return Result{}, fmt.Errorf("temperature range is invalid")
	}
	if in.RainChancePct < 0 || in.RainChancePct > 100 {
		return Result{}, fmt.Errorf("rainChancePct must be between 0 and 100")
	}

	qty := map[string]int{}
	add := func(code string, n int) {
		if n > 0 {
			qty[code] += n
		}
	}
	d := in.Days
	if in.Laundry {
		add("tops", minInt(ceilDiv(d, 3)+1, 7))
		add("underwear", minInt(d, 4))
		add("socks", minInt(d, 4))
	} else {
		add("tops", minInt(d, 14))
		add("underwear", minInt(d, 14))
		add("socks", minInt(d, 14))
	}
	add("bottoms", ceilDiv(d, 4)+1)
	add("sleepwear", 1)
	if d > 3 {
		add("extra_shoes", 1)
	}
	// Weather layers.
	if in.TempMaxC >= 26 {
		add("sunscreen", 1)
		add("hat", 1)
		add("sunglasses", 1)
	}
	if in.TempMinC <= 5 {
		add("thermal_layer", 2)
		add("warm_coat", 1)
		add("gloves", 1)
		add("beanie", 1)
	} else if in.TempMinC <= 15 {
		add("light_jacket", 1)
		add("sweater", 2)
	}
	if in.RainChancePct >= 40 {
		add("rain_jacket", 1)
		add("umbrella", 1)
	}
	// Trip-type kits.
	switch in.TripType {
	case "beach":
		add("swimwear", 2)
		add("beach_towel", 1)
		add("sandals", 1)
		add("dry_bag", 1)
		if qty["sunscreen"] == 0 {
			add("sunscreen", 1)
		}
	case "business":
		add("formal_outfit", minInt(ceilDiv(d, 3), 3))
		add("dress_shoes", 1)
		add("laptop", 1)
	case "hiking":
		add("hiking_boots", 1)
		add("backpack", 1)
		add("headlamp", 1)
		add("trekking_poles", 1)
	case "city":
		add("daypack", 1)
	case "ski":
		add("ski_set", 1)
		add("goggles", 1)
		if qty["thermal_layer"] == 0 {
			add("thermal_layer", 2)
		}
		if qty["gloves"] == 0 {
			add("gloves", 1)
		}
	}
	// Always.
	for _, code := range []string{"passport", "payment_card", "phone_charger",
		"power_bank", "earphones", "toiletries", "toothbrush", "medication",
		"water_bottle", "laundry_bag"} {
		add(code, 1)
	}

	items := []Item{}
	for code, n := range qty {
		e := catalog[code]
		items = append(items, Item{Code: code, Name: e.name, Category: e.category,
			Qty: n, WeightGrams: e.grams, VolumeLiters: e.liters})
	}
	rank := map[string]int{}
	for i, c := range categoryOrder {
		rank[c] = i
	}
	sort.Slice(items, func(i, j int) bool {
		if rank[items[i].Category] != rank[items[j].Category] {
			return rank[items[i].Category] < rank[items[j].Category]
		}
		return items[i].Code < items[j].Code
	})

	totalUnits, totalGrams := 0, 0
	totalLiters := 0.0
	catUnits := map[string]int{}
	catGrams := map[string]int{}
	for _, it := range items {
		totalUnits += it.Qty
		totalGrams += it.Qty * it.WeightGrams
		totalLiters += float64(it.Qty) * it.VolumeLiters
		catUnits[it.Category] += it.Qty
		catGrams[it.Category] += it.Qty * it.WeightGrams
	}
	cats := []CategoryTotal{}
	for _, c := range categoryOrder {
		if catUnits[c] > 0 {
			cats = append(cats, CategoryTotal{Category: c, Units: catUnits[c],
				WeightKg: round1(float64(catGrams[c]) / 1000)})
		}
	}
	weightKg := round1(float64(totalGrams) / 1000)
	warnings := []string{}
	if in.CarryOnOnly && weightKg > 10 {
		warnings = append(warnings, "overweight_carryon")
	}
	if weightKg > 15 {
		warnings = append(warnings, "heavy_bag")
	}
	if in.RainChancePct >= 40 {
		warnings = append(warnings, "rain_expected")
	}
	if in.TempMinC <= 5 {
		warnings = append(warnings, "cold_snap")
	}
	if in.TempMaxC >= 30 {
		warnings = append(warnings, "sun_strong")
	}
	recs := []string{"weigh_bag", "liquids_rule", "wear_heaviest", "documents_copy"}
	if in.Laundry {
		recs = append(recs, "laundry_plan")
	}
	return Result{
		Agente: "ara1812", ReferenceDate: "2026-12-18", Input: in, Items: items,
		Summary: Summary{
			TotalUnits: totalUnits, DistinctItems: len(items),
			TotalWeightKg: weightKg, TotalVolumeLiters: round1(totalLiters),
			Categories: cats, Warnings: warnings, Recommendations: recs,
		},
	}, nil
}

func DemoInput() TripInput {
	return TripInput{TripType: "beach", Days: 7, TempMinC: 22, TempMaxC: 31,
		RainChancePct: 20, Laundry: false, CarryOnOnly: true}
}

func Demo() Result {
	r, err := BuildList(DemoInput())
	if err != nil {
		panic(err)
	}
	return r
}

var titles = map[string]string{
	"en": "ARA 1812 — Packing List Builder (demo, 2026-12-18)",
	"pt": "ARA 1812 — Montador de Lista de Bagagem (demo, 2026-12-18)",
	"es": "ARA 1812 — Creador de Lista de Equipaje (demo, 2026-12-18)",
}

func Report(r Result, lang string) string {
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	out := title + "\n"
	out += fmt.Sprintf("%s · %d days · %.0f–%.0f°C · rain %.0f%%\n",
		r.Input.TripType, r.Input.Days, r.Input.TempMinC, r.Input.TempMaxC, r.Input.RainChancePct)
	for _, c := range r.Summary.Categories {
		out += fmt.Sprintf("[%s] %.1f kg\n", c.Category, c.WeightKg)
		for _, it := range r.Items {
			if it.Category == c.Category {
				out += fmt.Sprintf("- %-24s x%d\n", it.Name, it.Qty)
			}
		}
	}
	s := r.Summary
	out += fmt.Sprintf("%d units · %d distinct · %.1f kg · %.1f L", s.TotalUnits,
		s.DistinctItems, s.TotalWeightKg, s.TotalVolumeLiters)
	if len(s.Warnings) > 0 {
		out += " · warnings: "
		for i, wn := range s.Warnings {
			if i > 0 {
				out += ", "
			}
			out += wn
		}
	} else {
		out += " · no warnings"
	}
	return out + "\n"
}
