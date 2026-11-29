package main

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

//go:embed web/*
var webFiles embed.FS

type planRequest struct {
	Text            string `json:"text"`
	AvailableMinutes int   `json:"available_minutes"`
}

type planItem struct {
	Task     string `json:"task"`
	Minutes  int    `json:"minutes"`
	Start    string `json:"start"`
	End      string `json:"end"`
	IsBreak  bool   `json:"is_break,omitempty"`
}

type planResponse struct {
	Items          []planItem `json:"items"`
	TotalMinutes   int        `json:"total_minutes"`
	AvailableMinutes int      `json:"available_minutes"`
	OverCapacity   bool       `json:"over_capacity"`
}

var splitTasks = regexp.MustCompile(`(?i)\s*(?:[,;\n]+|\bthen\b|\band\b|\balso\b)\s*`)
var cleanStart = regexp.MustCompile(`(?i)^(?:and\s+|then\s+|also\s+|i\s+(?:need|have|want)\s+to\s+|need\s+to\s+|have\s+to\s+|todo:\s*)`)

func makePlan(text string, available int) planResponse {
	parts := splitTasks.Split(strings.TrimSpace(text), -1)
	tasks := make([]string, 0, len(parts))
	for _, part := range parts {
		task := strings.TrimSpace(cleanStart.ReplaceAllString(strings.TrimSpace(part), ""))
		task = strings.Trim(task, ".!? ")
		if task != "" {
			tasks = append(tasks, task)
		}
	}
	if len(tasks) > 20 {
		tasks = tasks[:20]
	}

	result := planResponse{Items: []planItem{}, AvailableMinutes: available}
	cursor := 9 * 60
	workSinceBreak := 0
	for _, task := range tasks {
		if workSinceBreak >= 90 {
			result.Items = append(result.Items, makeItem("Take a short break", 10, cursor, true))
			cursor += 10
			workSinceBreak = 0
		}
		minutes := estimateMinutes(task)
		result.Items = append(result.Items, makeItem(task, minutes, cursor, false))
		cursor += minutes
		workSinceBreak += minutes
		result.TotalMinutes += minutes
	}
	result.OverCapacity = available > 0 && result.TotalMinutes > available
	return result
}

func estimateMinutes(task string) int {
	s := strings.ToLower(task)
	switch {
	case strings.Contains(s, "workout") || strings.Contains(s, "exercise") || strings.Contains(s, "gym"):
		return 45
	case strings.Contains(s, "grocer") || strings.Contains(s, "shopping") || strings.Contains(s, "errand"):
		return 45
	case strings.Contains(s, "cook") || strings.Contains(s, "clean") || strings.Contains(s, "laundry"):
		return 40
	case strings.Contains(s, "study") || strings.Contains(s, "write") || strings.Contains(s, "assignment") || strings.Contains(s, "project") || strings.Contains(s, "work on"):
		return 60
	case strings.Contains(s, "call") || strings.Contains(s, "email") || strings.Contains(s, "reply") || strings.Contains(s, "pay"):
		return 15
	default:
		return 30
	}
}

func makeItem(task string, minutes, start int, isBreak bool) planItem {
	return planItem{Task: task, Minutes: minutes, Start: clock(start), End: clock(start + minutes), IsBreak: isBreak}
}

func clock(minutes int) string {
	return time.Date(2000, 1, 1, minutes/60%24, minutes%60, 0, 0, time.UTC).Format("3:04 PM")
}

func main() {
	assets, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/plan", handlePlan)
	mux.Handle("GET /", http.FileServer(http.FS(assets)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("IAMSODONE running at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func handlePlan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	var req planRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 12<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil && err != io.EOF {
		http.Error(w, `{"error":"Please send valid JSON."}`, http.StatusBadRequest)
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" || len(req.Text) > 4000 {
		http.Error(w, `{"error":"Add a task list (up to 4,000 characters) first."}`, http.StatusBadRequest)
		return
	}
	if req.AvailableMinutes < 0 || req.AvailableMinutes > 1440 {
		http.Error(w, `{"error":"Available time must be between 0 and 1,440 minutes."}`, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(makePlan(req.Text, req.AvailableMinutes))
}
