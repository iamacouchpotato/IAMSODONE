package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

//go:embed web/*
var webFiles embed.FS

const (
	maxRequestBytes = 12 << 10
	maxTaskLength   = 4000
	maxTaskCount    = 20
	startMinute     = 9 * 60
)

var (
	taskSeparator = regexp.MustCompile(`(?i)(?:[,;\n]|\b(?:then|also)\b|\band\b)`)
	taskPrefix    = regexp.MustCompile(`(?i)^\s*(?:i\s+(?:need|have|want)\s+to|need\s+to|have\s+to|todo:|and|then|also)\s+`)
)

type planRequest struct {
	Text             string `json:"text"`
	AvailableMinutes int    `json:"available_minutes"`
}

type planItem struct {
	Task    string `json:"task"`
	Minutes int    `json:"minutes"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Break   bool   `json:"is_break,omitempty"`
}

type planResponse struct {
	Items             []planItem `json:"items"`
	TotalMinutes      int        `json:"total_minutes"`
	AvailableMinutes  int        `json:"available_minutes"`
	OverCapacity      bool       `json:"over_capacity"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func main() {
	mux := newRouter()
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:
			":" + port,
		Handler:
			mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:
			10 * time.Second,
		WriteTimeout:
			10 * time.Second,
		IdleTimeout:
			60 * time.Second,
	}

	log.Printf("IAMSODONE listening on http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}

func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/plan", handlePlan)
	mux.HandleFunc("GET /{$}", serveIndex)
	mux.Handle("GET /", http.FileServer(http.FS(webFiles)))
	return securityHeaders(mux)
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	content, err := webFiles.ReadFile("web/index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load the app.")
		return
	}
	_, _ = w.Write(content)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; connect-src 'self'; media-src 'self';")
		next.ServeHTTP(w, r)
	})
}

func handlePlan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var req planRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		if err == io.EOF {
			writeError(w, http.StatusBadRequest, "Add a task list first.")
			return
		}
		writeError(w, http.StatusBadRequest, "Please send valid JSON.")
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Send one JSON object only.")
		return
	}

	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		writeError(w, http.StatusBadRequest, "Add a task list first.")
		return
	}
	if len(req.Text) > maxTaskLength {
		writeError(w, http.StatusBadRequest, "Keep the task list under 4,000 characters.")
		return
	}
	if req.AvailableMinutes < 1 || req.AvailableMinutes > 1440 {
		writeError(w, http.StatusBadRequest, "Available time must be between 1 and 1,440 minutes.")
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(makePlan(req.Text, req.AvailableMinutes)); err != nil {
		log.Printf("failed to encode plan response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}

func makePlan(text string, availableMinutes int) planResponse {
	items := make([]planItem, 0, maxTaskCount)
	tasks := parseTasks(text)

	cursor := startMinute
	focusMinutes := 0
	totalMinutes := 0

	for _, task := range tasks {
		if focusMinutes >= 90 {
			items = append(items, makeItem("Take a short break", 10, cursor, true))
			cursor += 10
			focusMinutes = 0
		}

		minutes := estimateMinutes(task)
		items = append(items, makeItem(task, minutes, cursor, false))
		cursor += minutes
		focusMinutes += minutes
		totalMinutes += minutes
	}

	return planResponse{
		Items:            items,
		TotalMinutes:     totalMinutes,
		AvailableMinutes: availableMinutes,
		OverCapacity:     availableMinutes > 0 && totalMinutes > availableMinutes,
	}
}

func parseTasks(text string) []string {
	parts := taskSeparator.Split(strings.TrimSpace(text), -1)
	tasks := make([]string, 0, len(parts))

	for _, part := range parts {
		task := taskPrefix.ReplaceAllString(strings.TrimSpace(part), "")
		task = strings.TrimSpace(strings.Trim(task, ".!? "))
		if task != "" {
			tasks = append(tasks, task)
		}
		if len(tasks) == maxTaskCount {
			break
		}
	}

	return tasks
}

func estimateMinutes(task string) int {
	words := strings.ToLower(task)
	durations := []struct {
		minutes int
		terms   []string
	}{
		{60, []string{"study", "write", "assignment", "project", "work on", "prepare"}},
		{45, []string{"workout", "exercise", "gym", "grocer", "shopping", "errand", "walk"}},
		{40, []string{"cook", "clean", "laundry", "dishes"}},
		{15, []string{"call", "email", "reply", "pay", "message", "check"}},
	}

	for _, duration := range durations {
		for _, term := range duration.terms {
			if strings.Contains(words, term) {
				return duration.minutes
			}
		}
	}
	return 30
}

func makeItem(task string, minutes, start int, isBreak bool) planItem {
	return planItem{
		Task:    task,
		Minutes: minutes,
		Start:   clock(start),
		End:     clock(start + minutes),
		Break:   isBreak,
	}
}

func clock(totalMinutes int) string {
	day := totalMinutes / (24 * 60)
	minuteOfDay := totalMinutes % (24 * 60)
	if minuteOfDay < 0 {
		minuteOfDay += 24 * 60
	}

	hour := minuteOfDay / 60
	minute := minuteOfDay % 60
	period := "AM"
	if hour >= 12 {
		period = "PM"
	}
	if hour == 0 {
		hour = 12
	} else if hour > 12 {
		hour -= 12
	}

	if day > 0 {
		return fmt.Sprintf("%d:%02d %s (+%d day)", hour, minute, period, day)
	}
	return fmt.Sprintf("%d:%02d %s", hour, minute, period)
}

func sortedKeys(values map[string]int) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
