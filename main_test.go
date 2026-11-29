package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
	if len(got.Items) != 4 || !got.Items[2].Break {
		t.Fatalf("expected a break after two focus blocks, got %+v", got.Items)
	}
}

func TestPlanAPI(t *testing.T) {
	body := []byte(`{"text":"study, call Amma","available_minutes":240}`)
	req := httptest.NewRequest(http.MethodPost, "/api/plan", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	newRouter().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", recorder.Code, recorder.Body.String())
	}
	var got planResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if len(got.Items) != 2 || got.Items[0].Task != "study" {
		t.Fatalf("unexpected plan response: %+v", got)
	}
}

func TestPlanAPIRejectsInvalidRequest(t *testing.T) {
	for _, body := range []string{
		`{`,
		`{"text":"","available_minutes":60}`,
		`{"text":"study","available_minutes":0}`,
		`{"text":"study","available_minutes":60} {}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/plan", bytes.NewBufferString(body))
		recorder := httptest.NewRecorder()
		newRouter().ServeHTTP(recorder, req)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want 400", body, recorder.Code)
		}
	}
}

func TestIndexIsServed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	newRouter().ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("unexpected index response: status=%d content-type=%q", recorder.Code, recorder.Header().Get("Content-Type"))
	}
}
