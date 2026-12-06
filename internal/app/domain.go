package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "canary-controller"
const ProjectName = "Canary Controller"
const ProjectTagline = "Progressive delivery with an automatic rollback safety net"
const ProjectDescription = "Compare canary and baseline error rates, advance traffic in safe steps, and roll back before users feel it."
const ResourceName = "Rollout"

var Actions = []Action{
	{Key: "advance", Label: "Advance"},
	{Key: "promote", Label: "Promote"},
	{Key: "rollback", Label: "Rollback"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout-v42", Owner: "payments", Fields: map[string]any{"baseline": 0.8, "canary": 0.9, "trafficPct": 20, "step": 10, "phase": "ACTIVE"}},
		{Name: "search-v18", Owner: "discovery", Fields: map[string]any{"baseline": 1.2, "canary": 1.4, "trafficPct": 50, "step": 10, "phase": "ACTIVE"}},
		{Name: "ledger-v7", Owner: "payments", Fields: map[string]any{"baseline": 0.5, "canary": 0.6, "trafficPct": 100, "step": 10, "phase": "PROMOTED"}},
	}
}

func Defaults(it *Item) {
	if Num(it, "step") == 0 {
		SetNum(it, "step", 10)
	}
	if Str(it, "phase") == "" {
		SetStr(it, "phase", "ACTIVE")
	}
	if Num(it, "baseline") == 0 {
		SetNum(it, "baseline", 1)
	}
	if Num(it, "canary") == 0 {
		SetNum(it, "canary", 1)
	}
}

func Evaluate(it *Item) error {
	baseline := Num(it, "baseline")
	canary := Num(it, "canary")
	delta := canary - baseline
	SetNum(it, "deltaPct", Round(delta, 3))
	phase := Str(it, "phase")
	if phase == "" {
		phase = "ACTIVE"
		SetStr(it, "phase", phase)
	}
	switch phase {
	case "PROMOTED", "ROLLED_BACK":
		it.Status = phase
	default:
		switch {
		case delta > 5:
			it.Status = "ROLLBACK"
		case delta > 1:
			it.Status = "HOLD"
		default:
			it.Status = "PROMOTE"
		}
	}
	it.Score = Round(delta, 2)
	if it.Score < 0 {
		it.Score = 0
	}
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "advance":
		next := Clamp(Num(it, "trafficPct")+Num(it, "step"), 0, 100)
		SetNum(it, "trafficPct", next)
		if next >= 100 {
			SetStr(it, "phase", "PROMOTED")
		}
		return fmt.Sprintf("traffic advanced to %.0f%%", next), nil
	case "promote":
		SetNum(it, "trafficPct", 100)
		SetStr(it, "phase", "PROMOTED")
		return "rollout promoted", nil
	case "rollback":
		SetNum(it, "trafficPct", 0)
		SetStr(it, "phase", "ROLLED_BACK")
		return "rollout rolled back", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	delta := (rand.Float64() - 0.45) * 2.5
	SetNum(it, "canary", Clamp(Num(it, "baseline")+delta, 0, 100))
	if rand.Float64() < 0.15 {
		SetStr(it, "phase", "ACTIVE")
	}
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Status]++
	}
	for k, v := range counts {
		out[k] = v
	}
	return out
}
