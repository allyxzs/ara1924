package main

import "testing"

func TestDemoCabernetWinsForRibeye(t *testing.T) {
	res, err := Analyze(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if res.Wines[0].Name != "Cabernet Sauvignon" {
		t.Fatalf("best = %+v", res.Wines[0])
	}
	if res.Wines[0].Score < 85 || res.Wines[0].DecantMin != 60 || res.Wines[0].ServeC != "16-18 C" {
		t.Fatalf("cabernet = %+v", res.Wines[0])
	}
	for i := 1; i < len(res.Wines); i++ {
		if res.Wines[i].Score > res.Wines[i-1].Score {
			t.Fatal("not ranked")
		}
	}
}

func TestSeafoodPrefersSparklingAndWhite(t *testing.T) {
	req := Request{
		Dish: Dish{"Oysters", "shellfish", 1, 3, 1, 1},
		Wines: []WineIn{
			{"Big Red", "red", 5, 2, 5, 1, 14.5},
			{"Champagne", "sparkling", 2, 5, 0, 1, 12},
		},
	}
	res, err := Analyze(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wines[0].Name != "Champagne" {
		t.Fatalf("best = %+v", res.Wines[0])
	}
}

func TestSweetDishNeedsSweetWine(t *testing.T) {
	req := Request{
		Dish: Dish{"Chocolate cake", "dessert", 3, 1, 1, 5},
		Wines: []WineIn{
			{"Dry Red", "red", 4, 3, 3, 1, 13.5},
			{"Late Harvest", "dessert", 3, 4, 0, 5, 11},
		},
	}
	res, _ := Analyze(req)
	if res.Wines[0].Name != "Late Harvest" {
		t.Fatalf("best = %+v", res.Wines[0])
	}
}

func TestSpicePunishesAlcohol(t *testing.T) {
	mk := func(abv float64) int {
		req := Request{
			Dish:  Dish{"Thai curry", "poultry", 3, 2, 5, 2},
			Wines: []WineIn{{"Riesling", "white", 2, 5, 0, 2, abv}},
		}
		res, _ := Analyze(req)
		return res.Wines[0].Score
	}
	if mk(14.5) >= mk(9) {
		t.Fatal("high alcohol should score worse with spice")
	}
}

func TestErrors(t *testing.T) {
	if _, err := Analyze(Request{Dish: Dish{"X", "insects", 3, 3, 3, 3},
		Wines: DemoRequest().Wines}); err == nil {
		t.Fatal("unknown protein should fail")
	}
	req := DemoRequest()
	req.Wines = nil
	if _, err := Analyze(req); err == nil {
		t.Fatal("no wines should fail")
	}
	req = DemoRequest()
	req.Wines[0].Style = "orange"
	if _, err := Analyze(req); err == nil {
		t.Fatal("unknown style should fail")
	}
}
