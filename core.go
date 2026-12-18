package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Set is one performed set.
type Set struct {
	WeightKg float64 `json:"weightKg"`
	Reps     int     `json:"reps"`
	RPE      float64 `json:"rpe,omitempty"` // optional 1-10
}

// Session is one exercise performed on a date.
type Session struct {
	Date     string `json:"date"` // YYYY-MM-DD
	Exercise string `json:"exercise"`
	Sets     []Set  `json:"sets"`
}

type ExerciseReport struct {
	Exercise        string    `json:"exercise"`
	Sessions        int       `json:"sessions"`
	TotalSets       int       `json:"totalSets"`
	TotalReps       int       `json:"totalReps"`
	VolumeKg        float64   `json:"volumeKg"`
	MaxWeightKg     float64   `json:"maxWeightKg"`
	BestE1RMKg      float64   `json:"bestE1rmKg"`
	FirstBestE1RMKg float64   `json:"firstBestE1rmKg"`
	LastBestE1RMKg  float64   `json:"lastBestE1rmKg"`
	ProgressPct     float64   `json:"progressPct"`
	LastDate        string    `json:"lastDate"`
	NextWeightKg    float64   `json:"nextWeightKg"`
	Advice          string    `json:"advice"` // add-load | repeat | deload
	PlatesPerSide   []float64 `json:"platesPerSide"`
}

type Summary struct {
	Exercises    []ExerciseReport `json:"exercises"`
	TotalVolume  float64          `json:"totalVolumeKg"`
	TotalSets    int              `json:"totalSets"`
	TotalReps    int              `json:"totalReps"`
	HeaviestLift string           `json:"heaviestLift"`
	HeaviestKg   float64          `json:"heaviestKg"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// E1RM estimates a one-rep max with the Epley formula.
func E1RM(weightKg float64, reps int) float64 {
	if reps <= 1 {
		return weightKg
	}
	return weightKg * (1 + float64(reps)/30)
}

var plateSizes = []float64{25, 20, 15, 10, 5, 2.5, 1.25}

// PlatesPerSide greedily loads a bar (default 20 kg) to reach targetKg.
// Returns plates for ONE side, heaviest first (innermost on the bar).
func PlatesPerSide(targetKg, barKg float64) ([]float64, error) {
	if barKg <= 0 {
		barKg = 20
	}
	if targetKg < barKg {
		return nil, fmt.Errorf("target %.2f kg is below the %.2f kg bar", targetKg, barKg)
	}
	perSide := (targetKg - barKg) / 2
	var out []float64
	for _, p := range plateSizes {
		for perSide >= p-1e-9 {
			out = append(out, p)
			perSide = round2(perSide - p)
		}
	}
	if perSide > 0.001 {
		return nil, fmt.Errorf("cannot load %.2f kg exactly with standard plates (%.2f kg left per side)", targetKg, perSide)
	}
	if out == nil {
		out = []float64{}
	}
	return out, nil
}

// Analyze aggregates sessions into per-exercise reports with a
// progressive-overload suggestion based on the most recent session:
// all sets at RPE <= 8.5 (or unknown) and >= 5 reps -> add 2.5 kg;
// any set at RPE >= 9.5 -> deload 5%; otherwise repeat the load.
func Analyze(sessions []Session) (Summary, error) {
	if len(sessions) == 0 {
		return Summary{}, errors.New("no sessions provided")
	}
	byEx := map[string][]Session{}
	var order []string
	for _, s := range sessions {
		name := strings.TrimSpace(s.Exercise)
		if name == "" {
			return Summary{}, errors.New("session with empty exercise name")
		}
		if len(s.Date) != 10 || s.Date[4] != '-' || s.Date[7] != '-' {
			return Summary{}, fmt.Errorf("invalid date %q, want YYYY-MM-DD", s.Date)
		}
		if len(s.Sets) == 0 {
			return Summary{}, fmt.Errorf("%s on %s has no sets", name, s.Date)
		}
		for _, set := range s.Sets {
			if set.WeightKg <= 0 || set.WeightKg > 600 {
				return Summary{}, fmt.Errorf("%s: weight %.2f kg out of range", name, set.WeightKg)
			}
			if set.Reps < 1 || set.Reps > 100 {
				return Summary{}, fmt.Errorf("%s: reps %d out of range", name, set.Reps)
			}
			if set.RPE < 0 || set.RPE > 10 {
				return Summary{}, fmt.Errorf("%s: RPE %.1f out of range", name, set.RPE)
			}
		}
		s.Exercise = name
		if _, ok := byEx[name]; !ok {
			order = append(order, name)
		}
		byEx[name] = append(byEx[name], s)
	}
	sort.Strings(order)

	var sum Summary
	for _, name := range order {
		list := byEx[name]
		sort.Slice(list, func(i, j int) bool { return list[i].Date < list[j].Date })
		rep := ExerciseReport{Exercise: name, Sessions: len(list), LastDate: list[len(list)-1].Date}
		for i, s := range list {
			best := 0.0
			for _, set := range s.Sets {
				rep.TotalSets++
				rep.TotalReps += set.Reps
				rep.VolumeKg += set.WeightKg * float64(set.Reps)
				if set.WeightKg > rep.MaxWeightKg {
					rep.MaxWeightKg = set.WeightKg
				}
				if e := E1RM(set.WeightKg, set.Reps); e > best {
					best = e
				}
			}
			if best > rep.BestE1RMKg {
				rep.BestE1RMKg = best
			}
			if i == 0 {
				rep.FirstBestE1RMKg = best
			}
			if i == len(list)-1 {
				rep.LastBestE1RMKg = best
			}
		}
		if rep.FirstBestE1RMKg > 0 {
			rep.ProgressPct = round2((rep.LastBestE1RMKg - rep.FirstBestE1RMKg) / rep.FirstBestE1RMKg * 100)
		}
		// Progressive overload from the last session's top weight.
		last := list[len(list)-1]
		top, hard, easy := 0.0, false, true
		for _, set := range last.Sets {
			if set.WeightKg > top {
				top = set.WeightKg
			}
			if set.RPE >= 9.5 {
				hard = true
			}
			if set.Reps < 5 || (set.RPE > 0 && set.RPE > 8.5) {
				easy = false
			}
		}
		switch {
		case hard:
			rep.Advice = "deload"
			rep.NextWeightKg = math.Round(top*0.95/2.5) * 2.5
		case easy:
			rep.Advice = "add-load"
			rep.NextWeightKg = top + 2.5
		default:
			rep.Advice = "repeat"
			rep.NextWeightKg = top
		}
		if plates, err := PlatesPerSide(rep.NextWeightKg, 20); err == nil {
			rep.PlatesPerSide = plates
		} else {
			rep.PlatesPerSide = []float64{}
		}
		rep.VolumeKg = round2(rep.VolumeKg)
		rep.BestE1RMKg = round2(rep.BestE1RMKg)
		rep.FirstBestE1RMKg = round2(rep.FirstBestE1RMKg)
		rep.LastBestE1RMKg = round2(rep.LastBestE1RMKg)
		rep.NextWeightKg = round2(rep.NextWeightKg)
		sum.Exercises = append(sum.Exercises, rep)
		sum.TotalVolume += rep.VolumeKg
		sum.TotalSets += rep.TotalSets
		sum.TotalReps += rep.TotalReps
		if rep.MaxWeightKg > sum.HeaviestKg {
			sum.HeaviestKg = rep.MaxWeightKg
			sum.HeaviestLift = name
		}
	}
	sum.TotalVolume = round2(sum.TotalVolume)
	return sum, nil
}

// DemoSessions is deterministic fictional data (reference date 2026-12-18).
func DemoSessions() []Session {
	mk := func(date, ex string, w float64, reps []int, rpe float64) Session {
		s := Session{Date: date, Exercise: ex}
		for _, r := range reps {
			s.Sets = append(s.Sets, Set{WeightKg: w, Reps: r, RPE: rpe})
		}
		return s
	}
	return []Session{
		mk("2026-11-27", "Squat", 100, []int{5, 5, 5}, 8),
		mk("2026-12-04", "Squat", 105, []int{5, 5, 5}, 8.5),
		mk("2026-12-11", "Squat", 110, []int{5, 5, 4}, 9),
		mk("2026-11-28", "Bench Press", 70, []int{6, 6, 6}, 8),
		mk("2026-12-05", "Bench Press", 72.5, []int{6, 6, 5}, 8.5),
		mk("2026-12-12", "Bench Press", 75, []int{5, 5, 5}, 8),
		mk("2026-11-29", "Deadlift", 140, []int{4, 4}, 8.5),
		mk("2026-12-06", "Deadlift", 150, []int{4, 3}, 9),
		mk("2026-12-13", "Deadlift", 160, []int{3, 2}, 9.5),
		mk("2026-12-02", "Overhead Press", 45, []int{6, 6, 6}, 8),
		mk("2026-12-09", "Overhead Press", 47.5, []int{6, 6, 6}, 8),
		mk("2026-12-16", "Overhead Press", 50, []int{5, 5, 5}, 8.5),
	}
}
