package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the demo route as a night-blue sarau map: numbered stops
// joined by the walking path, with leg distances. Deterministic byte-for-byte.
func ChartSVG(r Route) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="Poetry route map, Lisbon night theme">` + "\n")
	b.WriteString(`<rect width="880" height="520" fill="#060d24"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e6ecff">ARA 1336 — Poetry route · Lisbon · night</text>` + "\n")
	// spotlight cone from top centre
	b.WriteString(`<polygon points="440,60 180,470 700,470" fill="#facc15" opacity="0.07"/>` + "\n")
	// map relative km (x -1..2.6, y -1.4..1.6) into the stage area
	px := func(x float64) float64 { return 90 + (x+1)/3.6*700 }
	py := func(y float64) float64 { return 440 - (y+1.4)/3.0*330 }
	for i := 1; i < len(r.Stops); i++ {
		a, c := r.Stops[i-1], r.Stops[i]
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#818cf8" stroke-width="3" stroke-dasharray="7 6"/>`+"\n",
			px(a.XKm), py(a.YKm), px(c.XKm), py(c.YKm)))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-family="monospace" font-size="14" fill="#a5b4fc">%.2f km</text>`+"\n",
			(px(a.XKm)+px(c.XKm))/2+8, (py(a.YKm)+py(c.YKm))/2-8, c.LegKm))
	}
	for _, s := range r.Stops {
		fill := "#38bdf8"
		if s.Relevant {
			fill = "#facc15"
		}
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="17" fill="%s" stroke="#e6ecff" stroke-width="2"/>`,
			px(s.XKm), py(s.YKm), fill))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-family="monospace" font-size="16" font-weight="700" fill="#0a1230" text-anchor="middle">%d</text>`,
			px(s.XKm), py(s.YKm)+5, s.Order))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-family="monospace" font-size="15" fill="#dbe4ff">%s — %s</text>`+"\n",
			px(s.XKm)+24, py(s.YKm)+5, s.Place, s.Poet))
	}
	b.WriteString(fmt.Sprintf(`<text x="40" y="500" font-family="monospace" font-size="15" fill="#93a5d8">total %.2f km · walk %d min · dwell %d min · total %d min · gold = on theme</text>`+"\n",
		r.TotalKm, r.WalkMin, r.DwellMin, r.TotalMin))
	b.WriteString("</svg>\n")
	return b.String()
}
