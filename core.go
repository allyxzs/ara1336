package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Stop is one poetic stop in the embedded, fixed local catalogue.
// XKm/YKm are relative coordinates (km) inside the city's poetic quarter,
// used only to estimate walking distances between stops of the same city.
type Stop struct {
	ID       string   `json:"id"`
	Place    string   `json:"place"`
	City     string   `json:"city"` // lisbon|recife|buenos-aires
	Poet     string   `json:"poet"`
	Themes   []string `json:"themes"`
	StoryEN  string   `json:"story_en"`
	StoryPT  string   `json:"story_pt"`
	StoryES  string   `json:"story_es"`
	Reading  string   `json:"reading"`
	XKm      float64  `json:"x_km"`
	YKm      float64  `json:"y_km"`
	DwellMin int      `json:"dwell_min"`
}

type RouteRequest struct {
	City    string `json:"city"`
	Theme   string `json:"theme"`
	Stops   int    `json:"stops"`
	Minutes int    `json:"minutes"` // optional time budget; 0 = no budget
}

type RouteStop struct {
	Order    int      `json:"order"`
	ID       string   `json:"id"`
	Place    string   `json:"place"`
	City     string   `json:"city"`
	Poet     string   `json:"poet"`
	Themes   []string `json:"themes"`
	Relevant bool     `json:"relevant"`
	StoryEN  string   `json:"story_en"`
	StoryPT  string   `json:"story_pt"`
	StoryES  string   `json:"story_es"`
	Reading  string   `json:"reading"`
	LegKm    float64  `json:"leg_km"` // walk from previous stop (0 for the first)
	DwellMin int      `json:"dwell_min"`
	XKm      float64  `json:"x_km"`
	YKm      float64  `json:"y_km"`
}

type Route struct {
	Agent         string      `json:"agent"`
	Date          string      `json:"date"`
	City          string      `json:"city"`
	Theme         string      `json:"theme"`
	Stops         []RouteStop `json:"stops"`
	RelevantCount int         `json:"relevant_count"`
	TotalKm       float64     `json:"total_km"`
	WalkMin       int         `json:"walk_min"`
	DwellMin      int         `json:"dwell_min"`
	TotalMin      int         `json:"total_min"`
	BudgetMin     int         `json:"budget_min"`
	FitsBudget    bool        `json:"fits_budget"`
}

var Cities = []string{"lisbon", "recife", "buenos-aires"}
var Themes = []string{"night", "sea", "love", "city", "memory", "freedom"}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// DistanceKm is the straight-line estimate between two stops (relative km grid).
func DistanceKm(a, b Stop) float64 {
	return math.Hypot(a.XKm-b.XKm, a.YKm-b.YKm)
}

// Relevance scores a stop for a theme: 3 when the theme is one of its own,
// 1 otherwise (every stop still belongs to the sarau).
func Relevance(s Stop, theme string) int {
	if contains(s.Themes, theme) {
		return 3
	}
	return 1
}

// BuildRoute selects the most theme-relevant stops of a city and orders them
// as a walk: start at the most relevant stop, then always walk to the
// nearest remaining one (nearest-neighbour). With a time budget, stops are
// dropped (least relevant first) until the estimate fits, keeping at least one.
func BuildRoute(req RouteRequest) (Route, error) {
	city := strings.ToLower(strings.TrimSpace(req.City))
	if city == "" {
		city = "lisbon"
	}
	if !contains(Cities, city) {
		return Route{}, fmt.Errorf("unknown city %q (lisbon|recife|buenos-aires)", req.City)
	}
	theme := strings.ToLower(strings.TrimSpace(req.Theme))
	if theme == "" {
		theme = "night"
	}
	if !contains(Themes, theme) {
		return Route{}, fmt.Errorf("unknown theme %q (%s)", req.Theme, strings.Join(Themes, "|"))
	}
	var pool []Stop
	for _, s := range Catalogue() {
		if s.City == city {
			pool = append(pool, s)
		}
	}
	n := req.Stops
	if n == 0 {
		n = 5
	}
	if n < 1 || n > len(pool) {
		return Route{}, fmt.Errorf("stops must be between 1 and %d for %s", len(pool), city)
	}
	if req.Minutes < 0 || (req.Minutes > 0 && req.Minutes < 20) || req.Minutes > 600 {
		return Route{}, fmt.Errorf("minutes must be 0 (no budget) or between 20 and 600")
	}
	for {
		r := assemble(pool, city, theme, n, req.Minutes)
		if req.Minutes == 0 || r.TotalMin <= req.Minutes || n == 1 {
			r.FitsBudget = req.Minutes == 0 || r.TotalMin <= req.Minutes
			return r, nil
		}
		n--
	}
}

func assemble(pool []Stop, city, theme string, n, budget int) Route {
	ranked := append([]Stop(nil), pool...)
	sort.SliceStable(ranked, func(i, j int) bool {
		ri, rj := Relevance(ranked[i], theme), Relevance(ranked[j], theme)
		if ri != rj {
			return ri > rj
		}
		return ranked[i].ID < ranked[j].ID
	})
	selected := ranked[:n]
	// nearest-neighbour walk starting from the most relevant selected stop
	remaining := append([]Stop(nil), selected[1:]...)
	ordered := []Stop{selected[0]}
	for len(remaining) > 0 {
		last := ordered[len(ordered)-1]
		best := 0
		for i, s := range remaining {
			d, bd := DistanceKm(last, s), DistanceKm(last, remaining[best])
			if d < bd || (d == bd && s.ID < remaining[best].ID) {
				best = i
			}
		}
		ordered = append(ordered, remaining[best])
		remaining = append(remaining[:best], remaining[best+1:]...)
	}
	r := Route{Agent: "ara1336", Date: "2026-12-17", City: city, Theme: theme, BudgetMin: budget}
	for i, s := range ordered {
		leg := 0.0
		if i > 0 {
			leg = DistanceKm(ordered[i-1], s)
		}
		rel := Relevance(s, theme) == 3
		if rel {
			r.RelevantCount++
		}
		r.TotalKm += leg
		r.DwellMin += s.DwellMin
		r.Stops = append(r.Stops, RouteStop{
			Order: i + 1, ID: s.ID, Place: s.Place, City: s.City, Poet: s.Poet,
			Themes: s.Themes, Relevant: rel, StoryEN: s.StoryEN, StoryPT: s.StoryPT,
			StoryES: s.StoryES, Reading: s.Reading, LegKm: round2(leg),
			DwellMin: s.DwellMin, XKm: s.XKm, YKm: s.YKm,
		})
	}
	r.TotalKm = round2(r.TotalKm)
	r.WalkMin = int(math.Round(r.TotalKm / 4.5 * 60)) // 4.5 km/h stroll
	r.TotalMin = r.WalkMin + r.DwellMin
	return r
}

// DemoRoute is the deterministic offline demo: Lisbon, night theme, 5 stops.
func DemoRoute() Route {
	r, _ := BuildRoute(RouteRequest{City: "lisbon", Theme: "night", Stops: 5})
	return r
}

// Catalogue is the fixed embedded catalogue: 18 stops, 6 per city.
// Places are illustrative literary stops; coordinates are relative, not GPS.
func Catalogue() []Stop {
	return []Stop{
		// Lisbon
		{ID: "lis-alfama", Place: "Alfama viewpoint", City: "lisbon", Poet: "Fernando Pessoa", Themes: []string{"night", "city", "memory"}, Reading: "Livro do Desassossego (The Book of Disquiet)", XKm: 0.0, YKm: 0.0, DwellMin: 20,
			StoryEN: "From the old quarter's miradouro, the tram bells answer the river; Pessoa's many selves would each sign a different postcard here.",
			StoryPT: "Do miradouro do bairro antigo, os sinos do elétrico respondem ao rio; os muitos eus de Pessoa assinariam aqui postais diferentes.",
			StoryES: "Desde el mirador del barrio antiguo, las campanas del tranvía responden al río; los muchos yo de Pessoa firmarían aquí postales distintas."},
		{ID: "lis-cafe", Place: "Chiado café table", City: "lisbon", Poet: "Mário de Sá-Carneiro", Themes: []string{"night", "love"}, Reading: "Dispersão", XKm: 1.1, YKm: 0.5, DwellMin: 25,
			StoryEN: "A marble table, a coffee gone cold, a letter never sent: the modernist sarau rehearsed its longing in cafés like this one.",
			StoryPT: "Uma mesa de mármore, um café frio, uma carta nunca enviada: o sarau modernista ensaiava a sua saudade em cafés como este.",
			StoryES: "Una mesa de mármol, un café frío, una carta nunca enviada: la velada modernista ensayaba su nostalgia en cafés como este."},
		{ID: "lis-tejo", Place: "Tagus river steps", City: "lisbon", Poet: "Sophia de Mello Breyner Andresen", Themes: []string{"sea", "freedom"}, Reading: "Mar Novo", XKm: 0.6, YKm: -0.9, DwellMin: 15,
			StoryEN: "Stone steps down to the Tagus: Sophia's clear, exact sea begins where the city lets go of the shore.",
			StoryPT: "Degraus de pedra até ao Tejo: o mar claro e exato de Sophia começa onde a cidade larga a margem.",
			StoryES: "Escalones de piedra hasta el Tajo: el mar claro y exacto de Sophia empieza donde la ciudad suelta la orilla."},
		{ID: "lis-jardim", Place: "Estrela garden bench", City: "lisbon", Poet: "Cesário Verde", Themes: []string{"city", "memory"}, Reading: "O Livro de Cesário Verde", XKm: 2.2, YKm: 1.0, DwellMin: 15,
			StoryEN: "Cesário walked the city like a notebook, noting fruit stalls and gaslight; this bench is where the walk becomes a verse.",
			StoryPT: "Cesário percorria a cidade como um caderno, anotando bancas de fruta e candeeiros; este banco é onde o passeio vira verso.",
			StoryES: "Cesário recorría la ciudad como un cuaderno, anotando puestos de fruta y faroles; este banco es donde el paseo se vuelve verso."},
		{ID: "lis-janela", Place: "Bairro Alto window", City: "lisbon", Poet: "Florbela Espanca", Themes: []string{"love", "night"}, Reading: "Charneca em Flor", XKm: 1.6, YKm: 0.9, DwellMin: 15,
			StoryEN: "A lit window above the night streets: Florbela's sonnets turn waiting into a blaze of declared feeling.",
			StoryPT: "Uma janela acesa sobre as ruas da noite: os sonetos de Florbela transformam a espera num incêndio de sentimento declarado.",
			StoryES: "Una ventana encendida sobre las calles de la noche: los sonetos de Florbela convierten la espera en un incendio de sentimiento declarado."},
		{ID: "lis-largo", Place: "Graça square at dusk", City: "lisbon", Poet: "Eugénio de Andrade", Themes: []string{"memory", "freedom"}, Reading: "As Mãos e os Frutos", XKm: -0.7, YKm: 0.8, DwellMin: 15,
			StoryEN: "At dusk the square keeps the day's last light in its hands, the way Eugénio keeps a fruit, a hand, a summer.",
			StoryPT: "Ao entardecer, o largo guarda nas mãos a última luz do dia, como Eugénio guarda um fruto, uma mão, um verão.",
			StoryES: "Al atardecer, la plaza guarda en las manos la última luz del día, como Eugénio guarda un fruto, una mano, un verano."},
		// Recife
		{ID: "rec-aurora", Place: "Rua da Aurora riverbank", City: "recife", Poet: "Manuel Bandeira", Themes: []string{"memory", "city"}, Reading: "Estrela da Manhã", XKm: 0.0, YKm: 0.0, DwellMin: 20,
			StoryEN: "Bandeira's Recife lives on this riverbank of old houses, where childhood keeps answering from the other shore.",
			StoryPT: "O Recife de Bandeira vive nesta margem de casarões, onde a infância continua respondendo da outra margem.",
			StoryES: "El Recife de Bandeira vive en esta orilla de casonas, donde la infancia sigue respondiendo desde la otra orilla."},
		{ID: "rec-ponte", Place: "Maurício de Nassau bridge", City: "recife", Poet: "João Cabral de Melo Neto", Themes: []string{"city", "freedom"}, Reading: "Morte e Vida Severina", XKm: 0.5, YKm: -0.4, DwellMin: 15,
			StoryEN: "João Cabral built poems like bridges: exact, load-bearing, no ornament that does not work.",
			StoryPT: "João Cabral construía poemas como pontes: exatos, estruturais, sem ornamento que não trabalhe.",
			StoryES: "João Cabral construía poemas como puentes: exactos, estructurales, sin ornamento que no trabaje."},
		{ID: "rec-mercado", Place: "São José market hall", City: "recife", Poet: "Ascenso Ferreira", Themes: []string{"city", "love"}, Reading: "Catimbó", XKm: 0.9, YKm: -1.0, DwellMin: 20,
			StoryEN: "Between market stalls, Ascenso's verses carry the rhythm of the street fair and the northeastern interior.",
			StoryPT: "Entre as bancas do mercado, os versos de Ascenso carregam o ritmo da feira e do interior nordestino.",
			StoryES: "Entre los puestos del mercado, los versos de Ascenso llevan el ritmo de la feria y del interior nordestino."},
		{ID: "rec-marco", Place: "Marco Zero by the sea", City: "recife", Poet: "Carlos Pena Filho", Themes: []string{"sea", "night"}, Reading: "Livro Geral", XKm: 1.4, YKm: 0.6, DwellMin: 15,
			StoryEN: "Where the city meets the reef, Pena Filho's blue hour turns the port lights into a slow sarau.",
			StoryPT: "Onde a cidade encontra o arrecife, a hora azul de Pena Filho transforma as luzes do porto num sarau lento.",
			StoryES: "Donde la ciudad encuentra el arrecife, la hora azul de Pena Filho convierte las luces del puerto en una velada lenta."},
		{ID: "rec-patio", Place: "Pátio de São Pedro", City: "recife", Poet: "Mauro Mota", Themes: []string{"memory", "night"}, Reading: "Elegias", XKm: 0.7, YKm: -0.7, DwellMin: 15,
			StoryEN: "A quiet churchyard square where Mauro Mota's elegies keep company with the evening bells.",
			StoryPT: "Um pátio quieto de igreja onde as elegias de Mauro Mota fazem companhia aos sinos da tarde.",
			StoryES: "Un patio tranquilo de iglesia donde las elegías de Mauro Mota acompañan a las campanas de la tarde."},
		{ID: "rec-mangue", Place: "Mangrove boardwalk", City: "recife", Poet: "Miró da Muribeca", Themes: []string{"freedom", "sea"}, Reading: "Poemas para ler na cama", XKm: -0.8, YKm: -1.2, DwellMin: 15,
			StoryEN: "Miró's street poetry walks the mangrove edge, where the city invents itself again every tide.",
			StoryPT: "A poesia de rua de Miró caminha pela beira do mangue, onde a cidade se reinventa a cada maré.",
			StoryES: "La poesía callejera de Miró camina por el borde del manglar, donde la ciudad se reinventa con cada marea."},
		// Buenos Aires
		{ID: "bue-laberint", Place: "San Telmo corner", City: "buenos-aires", Poet: "Jorge Luis Borges", Themes: []string{"memory", "city", "night"}, Reading: "Fervor de Buenos Aires", XKm: 0.0, YKm: 0.0, DwellMin: 20,
			StoryEN: "Borges founded his Buenos Aires on corners like this one, where the street grid turns into a labyrinth of memory.",
			StoryPT: "Borges fundou a sua Buenos Aires em esquinas como esta, onde a grade de ruas vira labirinto de memória.",
			StoryES: "Borges fundó su Buenos Aires en esquinas como esta, donde la cuadrícula de calles se vuelve laberinto de memoria."},
		{ID: "bue-rio", Place: "Costanera river walk", City: "buenos-aires", Poet: "Alfonsina Storni", Themes: []string{"sea", "freedom", "love"}, Reading: "El dulce daño", XKm: 1.8, YKm: 0.4, DwellMin: 15,
			StoryEN: "Facing the wide river, Alfonsina's verses claim the horizon in a woman's own voice.",
			StoryPT: "Diante do rio largo, os versos de Alfonsina reivindicam o horizonte com voz própria de mulher.",
			StoryES: "Frente al río ancho, los versos de Alfonsina reclaman el horizonte con voz propia de mujer."},
		{ID: "bue-cafe", Place: "Avenida de Mayo café", City: "buenos-aires", Poet: "Oliverio Girondo", Themes: []string{"city", "night"}, Reading: "Veinte poemas para ser leídos en el tranvía", XKm: -1.0, YKm: 0.7, DwellMin: 20,
			StoryEN: "Girondo read the city from a tram window; this café table is the sarau's front row.",
			StoryPT: "Girondo lia a cidade da janela do bonde; esta mesa de café é a primeira fila do sarau.",
			StoryES: "Girondo leía la ciudad desde la ventana del tranvía; esta mesa de café es la primera fila de la velada."},
		{ID: "bue-cuarto", Place: "Recoleta quiet street", City: "buenos-aires", Poet: "Alejandra Pizarnik", Themes: []string{"night", "love"}, Reading: "La extracción de la piedra de locura", XKm: -2.0, YKm: 1.6, DwellMin: 15,
			StoryEN: "A hushed street for Pizarnik's brief, burning poems, written as if each word cost a night.",
			StoryPT: "Uma rua silenciosa para os poemas breves e ardentes de Pizarnik, escritos como se cada palavra custasse uma noite.",
			StoryES: "Una calle silenciosa para los poemas breves y ardientes de Pizarnik, escritos como si cada palabra costara una noche."},
		{ID: "bue-arbol", Place: "Palermo tree-lined block", City: "buenos-aires", Poet: "Baldomero Fernández Moreno", Themes: []string{"memory", "city"}, Reading: "Setenta balcones y ninguna flor", XKm: -2.8, YKm: 2.2, DwellMin: 15,
			StoryEN: "Seventy balconies and not one flower: Baldomero counted the block until it confessed a poem.",
			StoryPT: "Setenta varandas e nenhuma flor: Baldomero contou o quarteirão até ele confessar um poema.",
			StoryES: "Setenta balcones y ninguna flor: Baldomero contó la manzana hasta que confesó un poema."},
		{ID: "bue-plaza", Place: "Plaza de Mayo arcades", City: "buenos-aires", Poet: "Juana Bignozzi", Themes: []string{"freedom", "memory"}, Reading: "La ley tu ley", XKm: -0.6, YKm: 0.2, DwellMin: 15,
			StoryEN: "Under the arcades, Bignozzi's clear-eyed verses keep history and the street in the same frame.",
			StoryPT: "Sob as arcadas, os versos lúcidos de Bignozzi mantêm a história e a rua no mesmo quadro.",
			StoryES: "Bajo las recovas, los versos lúcidos de Bignozzi mantienen la historia y la calle en el mismo cuadro."},
	}
}
