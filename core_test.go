package main

import (
	"os"
	"strings"
	"testing"
)

func TestCatalogue(t *testing.T) {
	cat := Catalogue()
	if len(cat) != 18 {
		t.Fatalf("catalogue %d stops, want 18", len(cat))
	}
	perCity := map[string]int{}
	ids := map[string]bool{}
	for _, s := range cat {
		perCity[s.City]++
		if ids[s.ID] || s.Place == "" || s.Poet == "" || s.Reading == "" ||
			s.StoryEN == "" || s.StoryPT == "" || s.StoryES == "" || len(s.Themes) == 0 {
			t.Fatalf("incomplete stop %+v", s)
		}
		ids[s.ID] = true
		for _, th := range s.Themes {
			if !contains(Themes, th) {
				t.Fatalf("stop %s unknown theme %s", s.ID, th)
			}
		}
	}
	for _, c := range Cities {
		if perCity[c] != 6 {
			t.Fatalf("city %s has %d stops, want 6", c, perCity[c])
		}
	}
}

func TestDemoRoute(t *testing.T) {
	r := DemoRoute()
	if r.City != "lisbon" || r.Theme != "night" || len(r.Stops) != 5 {
		t.Fatalf("demo %+v", r)
	}
	// night stops in Lisbon: alfama, cafe, janela -> all 3 selected first
	if r.RelevantCount != 3 {
		t.Fatalf("relevant %d, want 3", r.RelevantCount)
	}
	if r.Stops[0].LegKm != 0 || r.TotalKm <= 0 || r.TotalMin != r.WalkMin+r.DwellMin {
		t.Fatalf("totals %+v", r)
	}
	seen := map[string]bool{}
	for i, s := range r.Stops {
		if s.Order != i+1 || seen[s.ID] {
			t.Fatalf("order/dup at %d %+v", i, s)
		}
		seen[s.ID] = true
	}
}

func TestNearestNeighbourOrder(t *testing.T) {
	// Recife sea: relevant marco + mangue; start at marco (id order among
	// relevant), then nearest remaining must come before the far mangue.
	r, err := BuildRoute(RouteRequest{City: "recife", Theme: "sea", Stops: 4})
	if err != nil {
		t.Fatal(err)
	}
	if r.Stops[0].ID != "rec-mangue" && r.Stops[0].ID != "rec-marco" {
		t.Fatalf("starts at non-relevant %s", r.Stops[0].ID)
	}
	// legs after the first are the nearest available: no leg may be
	// replaceable by a strictly shorter hop to a later stop from same point
	byID := map[string]Stop{}
	for _, s := range Catalogue() {
		byID[s.ID] = s
	}
	for i := 1; i < len(r.Stops); i++ {
		prev := byID[r.Stops[i-1].ID]
		chosen := DistanceKm(prev, byID[r.Stops[i].ID])
		for j := i + 1; j < len(r.Stops); j++ {
			if DistanceKm(prev, byID[r.Stops[j].ID]) < chosen-1e-9 {
				t.Fatalf("leg %d not nearest neighbour", i)
			}
		}
	}
}

func TestBudgetDropsStops(t *testing.T) {
	full, _ := BuildRoute(RouteRequest{City: "buenos-aires", Theme: "memory", Stops: 6})
	if full.TotalMin <= 60 {
		t.Fatalf("fixture too short: %d", full.TotalMin)
	}
	r, err := BuildRoute(RouteRequest{City: "buenos-aires", Theme: "memory", Stops: 6, Minutes: 60})
	if err != nil || !r.FitsBudget || r.TotalMin > 60 || len(r.Stops) >= 6 || len(r.Stops) < 1 {
		t.Fatalf("budget route %+v %v", r, err)
	}
}

func TestRouteErrors(t *testing.T) {
	for _, req := range []RouteRequest{
		{City: "paris"}, {Theme: "war"}, {Stops: 7}, {Stops: -1},
		{Minutes: 10}, {Minutes: 900},
	} {
		if _, err := BuildRoute(req); err == nil {
			t.Errorf("request %+v should fail", req)
		}
	}
	// defaults: empty request = Lisbon night 5
	r, err := BuildRoute(RouteRequest{})
	if err != nil || r.City != "lisbon" || len(r.Stops) != 5 {
		t.Fatalf("defaults %+v %v", r, err)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRoute()), ChartSVG(DemoRoute())
	if a != b || !strings.Contains(a, "ARA 1336") || !strings.Contains(a, "km") {
		t.Fatal("chart not deterministic / incomplete")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1336-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "city", "city_lisbon", "city_recife", "city_ba",
		"theme", "theme_night", "theme_sea", "theme_love", "theme_city", "theme_memory",
		"theme_freedom", "stops", "budget", "build", "hint", "programme", "act", "read",
		"totalkm", "walktime", "dwell", "totaltime", "ontheme", "leg", "dwellmin",
		"ok", "err", "fits", "over", "limits"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg",
			"127.0.0.1:13360", "/api/route"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
