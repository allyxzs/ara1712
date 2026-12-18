package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders estimated 1RM per exercise (first vs last session)
// as deterministic bars in the amber plate-stack palette.
func ChartSVG(sessions []Session) string {
	sum, err := Analyze(sessions)
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="80"></svg>`
	}
	reps := append([]ExerciseReport{}, sum.Exercises...)
	sort.Slice(reps, func(i, j int) bool { return reps[i].BestE1RMKg > reps[j].BestE1RMKg })
	max := 1.0
	for _, r := range reps {
		if r.BestE1RMKg > max {
			max = r.BestE1RMKg
		}
	}
	var b strings.Builder
	h := 90 + len(reps)*64
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d">`+"\n", h, h)
	fmt.Fprintf(&b, `<rect width="760" height="%d" rx="18" fill="#141005"/>`+"\n", h)
	b.WriteString(`<text x="28" y="38" font-family="sans-serif" font-size="20" font-weight="bold" fill="#fbbf24">ARA 1712 — Estimated 1RM progress (kg)</text>` + "\n")
	b.WriteString(`<text x="28" y="60" font-family="sans-serif" font-size="12" fill="#d6c9a8">first session (dim) vs latest session (amber) · Epley estimate</text>` + "\n")
	y := 84
	for _, r := range reps {
		wFirst := int(r.FirstBestE1RMKg / max * 430)
		wLast := int(r.LastBestE1RMKg / max * 430)
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="sans-serif" font-size="13" fill="#fff7e0">%s</text>`+"\n", y+14, r.Exercise)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="%d" height="12" rx="6" fill="#6b5518"/>`+"\n", y, wFirst)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="%d" height="12" rx="6" fill="#fbbf24"/>`+"\n", y+16, wLast)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="12" fill="#fbbf24">%.1f kg (%+.1f%%)</text>`+"\n", 198+wLast, y+27, r.LastBestE1RMKg, r.ProgressPct)
		y += 64
	}
	b.WriteString("</svg>\n")
	return b.String()
}
