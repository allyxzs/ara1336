package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func storyOf(s RouteStop, lang string) string {
	switch lang {
	case "pt":
		return s.StoryPT
	case "es":
		return s.StoryES
	default:
		return s.StoryEN
	}
}

func printRoute(r Route, lang string) {
	titles := map[string]string{
		"en": "ARA 1336 — Poetry Guide (demo, 2026-12-17)",
		"pt": "ARA 1336 — Guia de Poesia (demo, 2026-12-17)",
		"es": "ARA 1336 — Guía de Poesía (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	fmt.Printf("city %s · theme %s · %d stops (%d on theme)\n", r.City, r.Theme, len(r.Stops), r.RelevantCount)
	for _, s := range r.Stops {
		fmt.Printf("%d. %-26s %-28s leg %4.2f km · %d min\n", s.Order, s.Place, s.Poet, s.LegKm, s.DwellMin)
		fmt.Printf("   %s\n", storyOf(s, lang))
		fmt.Printf("   read: %s\n", s.Reading)
	}
	fmt.Printf("total %.2f km · walk %d min · dwell %d min · total %d min\n",
		r.TotalKm, r.WalkMin, r.DwellMin, r.TotalMin)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1336 1.0.0")
	case "demo":
		printRoute(DemoRoute(), lang)
	case "route", "roteiro":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1336 route exemplo/roteiro.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req RouteRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := BuildRoute(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printRoute(r, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRoute())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | route <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
