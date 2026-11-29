package main

import "testing"

func TestMakePlan(t *testing.T) {
	got := makePlan("Finish assignment, call Amma, buy groceries", 120)
	if len(got.Items) != 3 {
		t.Fatalf("got %d items, want 3", len(got.Items))
	}
	if got.TotalMinutes != 120 {
		t.Fatalf("got %d minutes, want 120", got.TotalMinutes)
	}
	if !got.OverCapacity {
		t.Fatal("expected plan to exceed available time")
	}
	if got.Items[0].Start != "9:00 AM" || got.Items[0].End != "10:00 AM" {
		t.Fatalf("unexpected first task schedule: %+v", got.Items[0])
	}
}

func TestAddsBreakAfterLongFocus(t *testing.T) {
	got := makePlan("study, write, call", 240)
	if len(got.Items) != 4 || !got.Items[2].IsBreak {
		t.Fatalf("expected a break after two focus blocks, got %+v", got.Items)
	}
}
