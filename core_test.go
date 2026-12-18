package main

import "testing"

func qtyOf(r Result, code string) int {
	for _, it := range r.Items {
		if it.Code == code {
			return it.Qty
		}
	}
	return 0
}

func TestDemoBeachWeek(t *testing.T) {
	r := Demo()
	if r.Summary.TotalUnits != 44 {
		t.Errorf("totalUnits = %d, want 44", r.Summary.TotalUnits)
	}
	if r.Summary.DistinctItems != 23 {
		t.Errorf("distinct = %d, want 23", r.Summary.DistinctItems)
	}
	if r.Summary.TotalWeightKg != 7.0 {
		t.Errorf("weight = %.1f, want 7.0", r.Summary.TotalWeightKg)
	}
	if qtyOf(r, "tops") != 7 || qtyOf(r, "bottoms") != 3 || qtyOf(r, "swimwear") != 2 {
		t.Errorf("quantities off: tops %d bottoms %d swim %d",
			qtyOf(r, "tops"), qtyOf(r, "bottoms"), qtyOf(r, "swimwear"))
	}
	found := false
	for _, wn := range r.Summary.Warnings {
		if wn == "sun_strong" {
			found = true
		}
		if wn == "overweight_carryon" {
			t.Error("demo must fit carry-on")
		}
	}
	if !found {
		t.Error("expected sun_strong warning")
	}
}

func TestLaundryReducesClothes(t *testing.T) {
	in := DemoInput()
	in.Laundry = true
	r, err := BuildList(in)
	if err != nil {
		t.Fatal(err)
	}
	if qtyOf(r, "tops") != 4 || qtyOf(r, "underwear") != 4 {
		t.Errorf("laundry quantities: tops %d underwear %d", qtyOf(r, "tops"), qtyOf(r, "underwear"))
	}
	if r.Summary.TotalWeightKg >= Demo().Summary.TotalWeightKg {
		t.Error("laundry list should be lighter")
	}
}

func TestColdSkiKitAndRain(t *testing.T) {
	r, err := BuildList(TripInput{TripType: "ski", Days: 10, TempMinC: -8, TempMaxC: 2,
		RainChancePct: 60, CarryOnOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"ski_set", "goggles", "thermal_layer", "warm_coat", "rain_jacket"} {
		if qtyOf(r, code) == 0 {
			t.Errorf("missing %s", code)
		}
	}
	if r.Summary.TotalWeightKg <= 10 {
		t.Errorf("ski kit should exceed 10 kg, got %.1f", r.Summary.TotalWeightKg)
	}
	over := false
	for _, wn := range r.Summary.Warnings {
		if wn == "overweight_carryon" {
			over = true
		}
	}
	if !over {
		t.Error("expected overweight_carryon")
	}
}

func TestBusinessKit(t *testing.T) {
	r, err := BuildList(TripInput{TripType: "business", Days: 3, TempMinC: 12, TempMaxC: 20})
	if err != nil {
		t.Fatal(err)
	}
	if qtyOf(r, "laptop") != 1 || qtyOf(r, "formal_outfit") != 1 || qtyOf(r, "light_jacket") != 1 {
		t.Error("business kit incomplete")
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []TripInput{
		{TripType: "moon", Days: 3},
		{TripType: "city", Days: 0},
		{TripType: "city", Days: 3, TempMinC: 30, TempMaxC: 10},
		{TripType: "city", Days: 3, RainChancePct: 101},
	} {
		if _, err := BuildList(in); err == nil {
			t.Errorf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	a, b := GraficoSVG(Demo()), GraficoSVG(Demo())
	if a != b {
		t.Error("chart not deterministic")
	}
	if len(a) < 500 {
		t.Error("chart too small")
	}
}
