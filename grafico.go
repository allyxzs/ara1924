package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders a deterministic bar chart from the demo result rows.
func GraficoSVG(res Result) string {
	rows := ChartRows(res)
	max := 0.0
	for _, r := range rows {
		if r.Value > max {
			max = r.Value
		}
	}
	if max == 0 {
		max = 1
	}
	h := 90 + len(rows)*54
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 %d" font-family="sans-serif">`, h)
	fmt.Fprintf(&b, `<rect width="760" height="%d" fill="#0b1220"/><text x="32" y="44" fill="#eef4fb" font-size="24" font-weight="bold">ARA 1924 · pairing score per wine (0-100)</text>`, h)
	for i, r := range rows {
		y := 72 + i*54
		w := r.Value / max * 360
		fmt.Fprintf(&b, `<text x="32" y="%d" fill="#c8d6e4" font-size="16">%s</text>`, y+20, r.Label)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%.1f" height="26" rx="13" fill="%s"/>`, y, w, r.Color)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#eef4fb" font-size="16" font-weight="bold">%s</text>`, 312+w, y+20, r.Text)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
