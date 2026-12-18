package main

import (
	"math"
	"testing"
)

func TestE1RM(t *testing.T) {
	if E1RM(100, 1) != 100 {
		t.Fatal("single rep")
	}
	if math.Abs(E1RM(100, 5)-116.67) > 0.01 {
		t.Fatalf("epley: %v", E1RM(100, 5))
	}
}

func TestPlatesPerSide(t *testing.T) {
	p, err := PlatesPerSide(112.5, 20)
	if err != nil || len(p) != 3 || p[0] != 25 || p[1] != 20 || p[2] != 1.25 {
		t.Fatalf("112.5: %v %v", p, err)
	}
	p, err = PlatesPerSide(20, 20)
	if err != nil || len(p) != 0 {
		t.Fatalf("bar only: %v %v", p, err)
	}
	if _, err := PlatesPerSide(61, 20); err == nil {
		t.Fatal("61 kg should not load exactly")
	}
	if _, err := PlatesPerSide(15, 20); err == nil {
		t.Fatal("below bar should fail")
	}
}

func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoSessions())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Exercises) != 4 || s.HeaviestLift != "Deadlift" || s.HeaviestKg != 160 {
		t.Fatalf("summary: %+v", s)
	}
	byName := map[string]ExerciseReport{}
	for _, r := range s.Exercises {
		byName[r.Exercise] = r
		if r.ProgressPct <= 0 {
			t.Fatalf("%s should progress: %+v", r.Exercise, r)
		}
	}
	if byName["Bench Press"].Advice != "add-load" || byName["Bench Press"].NextWeightKg != 77.5 {
		t.Fatalf("bench advice: %+v", byName["Bench Press"])
	}
	if byName["Deadlift"].Advice != "deload" || byName["Deadlift"].NextWeightKg != 152.5 {
		t.Fatalf("deadlift advice: %+v", byName["Deadlift"])
	}
	if byName["Squat"].Advice != "repeat" || byName["Squat"].NextWeightKg != 110 {
		t.Fatalf("squat advice: %+v", byName["Squat"])
	}
	if s.TotalSets != 33 || s.TotalVolume <= 0 {
		t.Fatalf("totals: %+v", s)
	}
}

func TestAnalyzeValidation(t *testing.T) {
	bad := [][]Session{
		{},
		{{Date: "18/12/2026", Exercise: "Squat", Sets: []Set{{WeightKg: 100, Reps: 5}}}},
		{{Date: "2026-12-18", Exercise: "", Sets: []Set{{WeightKg: 100, Reps: 5}}}},
		{{Date: "2026-12-18", Exercise: "Squat"}},
		{{Date: "2026-12-18", Exercise: "Squat", Sets: []Set{{WeightKg: 0, Reps: 5}}}},
		{{Date: "2026-12-18", Exercise: "Squat", Sets: []Set{{WeightKg: 100, Reps: 0}}}},
		{{Date: "2026-12-18", Exercise: "Squat", Sets: []Set{{WeightKg: 100, Reps: 5, RPE: 11}}}},
	}
	for i, b := range bad {
		if _, err := Analyze(b); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoSessions()), ChartSVG(DemoSessions())
	if a != b || len(a) < 500 {
		t.Fatal("chart not deterministic")
	}
}
