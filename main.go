package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1712 — Strength Training Log (demo, 2026-12-18)",
		"pt": "ARA 1712 — Registro de Treino de Força (demo, 2026-12-18)",
		"es": "ARA 1712 — Registro de Entrenamiento de Fuerza (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Exercises {
		fmt.Printf("- %-15s e1RM %6.1f kg  progress %+5.1f%%  volume %8.0f kg  next %6.1f kg (%s) plates/side %v\n",
			r.Exercise, r.BestE1RMKg, r.ProgressPct, r.VolumeKg, r.NextWeightKg, r.Advice, r.PlatesPerSide)
	}
	fmt.Printf("total volume %.0f kg · %d sets · %d reps · heaviest %s %.1f kg\n",
		s.TotalVolume, s.TotalSets, s.TotalReps, s.HeaviestLift, s.HeaviestKg)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1712 1.0.0")
	case "demo":
		s, err := Analyze(DemoSessions())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "analyze", "analisar", "analizar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1712 analyze exemplo/sessions.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fail(err)
		}
		s, err := Analyze(req.Sessions)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoSessions())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
