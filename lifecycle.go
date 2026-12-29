package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"timeline-token/db"
)

type LifecyclePoint struct {
	Date        string  `json:"date"`
	NewsCount   int     `json:"news_count"`
	PortalCount int     `json:"portal_count,omitempty"`
	BurstScore  float64 `json:"burst_score,omitempty"`
}

type DisplacingConcept struct {
	Date       string  `json:"date"`
	Concept    string  `json:"concept"`
	NewsCount  int     `json:"news_count"`
	BurstScore float64 `json:"burst_score"`
}

type ConceptLifecycleSummary struct {
	Concept    string  `json:"concept"`
	BirthDate  string  `json:"birth_date"`
	LastSeen   string  `json:"last_seen"`
	ActiveDays int     `json:"active_days"`
	PeakNews   int     `json:"peak_news"`
	MaxBurst   float64 `json:"max_burst"`
	TotalNews  int     `json:"total_news"`
}

type ConceptLifecycleResponse struct {
	Concept            string              `json:"concept"`
	Source             string              `json:"source"`
	BirthDate          string              `json:"birth_date"`
	PeakDate           string              `json:"peak_date"`
	PeakCount          int                 `json:"peak_count"`
	DecayDate          string              `json:"decay_date,omitempty"`
	DeathDate          string              `json:"death_date,omitempty"`
	LastSeen           string              `json:"last_seen"`
	ActiveDays         int                 `json:"active_days"`
	DurationDays       int                 `json:"duration_days"`
	TotalNews          int                 `json:"total_news"`
	Resurgences        []LifecyclePoint    `json:"resurgences,omitempty"`
	Series             []LifecyclePoint    `json:"series"`
	DisplacingConcepts []DisplacingConcept `json:"displacing_concepts,omitempty"`
}

func handleAPILifecycle(w http.ResponseWriter, r *http.Request) {
	term := strings.TrimSpace(r.URL.Query().Get("concept"))
	if term == "" {
		term = strings.TrimSpace(r.URL.Query().Get("q"))
	}

	if term == "" {
		limit := 20
		if lStr := r.URL.Query().Get("limit"); lStr != "" {
			if n, err := strconv.Atoi(lStr); err == nil && n > 0 && n <= 100 {
				limit = n
			}
		}
		summaries, err := queryTopLifecycles(limit)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"count":      len(summaries),
			"lifecycles": summaries,
		})
		return
	}

	resp, err := queryConceptLifecycle(term)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func queryTopLifecycles(limit int) ([]ConceptLifecycleSummary, error) {
	rows, err := db.DB.Query(`
		SELECT concept,
		       MIN(event_date) AS birth,
		       MAX(event_date) AS last_seen,
		       COUNT(*) AS active_days,
		       MAX(news_count) AS peak_news,
		       ROUND(MAX(burst_score), 2) AS max_burst,
		       SUM(news_count) AS total_news
		FROM daily_concepts
		WHERE news_count >= 3
		GROUP BY concept
		HAVING active_days >= 2 AND active_days <= 45
		ORDER BY (MAX(burst_score) * MAX(news_count)) DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ConceptLifecycleSummary
	for rows.Next() {
		var s ConceptLifecycleSummary
		if err := rows.Scan(&s.Concept, &s.BirthDate, &s.LastSeen, &s.ActiveDays, &s.PeakNews, &s.MaxBurst, &s.TotalNews); err == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

func queryConceptLifecycle(term string) (*ConceptLifecycleResponse, error) {
	source := "daily_concepts"
	var series []LifecyclePoint

	rows, err := db.DB.Query(`
		SELECT event_date, news_count, portal_count, ROUND(burst_score, 2)
		FROM daily_concepts
		WHERE LOWER(concept) = LOWER(?)
		ORDER BY event_date ASC
	`, term)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p LifecyclePoint
		if err := rows.Scan(&p.Date, &p.NewsCount, &p.PortalCount, &p.BurstScore); err == nil {
			series = append(series, p)
		}
	}
	rows.Close()

	// Fallback to news.title for local/specific events not in daily_concepts (e.g. "adamuz")
	if len(series) == 0 {
		source = "news_title"
		likePattern := "%" + strings.ToLower(term) + "%"
		nRows, err := db.DB.Query(`
			SELECT substr(COALESCE(published_date, created_at), 1, 10) AS d, COUNT(*)
			FROM news
			WHERE LOWER(title) LIKE ?
			GROUP BY d
			HAVING length(d) = 10
			ORDER BY d ASC
		`, likePattern)
		if err != nil {
			return nil, err
		}
		for nRows.Next() {
			var p LifecyclePoint
			if err := nRows.Scan(&p.Date, &p.NewsCount); err == nil {
				series = append(series, p)
			}
		}
		nRows.Close()
	}

	resp := &ConceptLifecycleResponse{
		Concept: term,
		Source:  source,
		Series:  series,
	}
	if len(series) == 0 {
		return resp, nil
	}

	resp.BirthDate = series[0].Date
	resp.LastSeen = series[len(series)-1].Date
	resp.ActiveDays = len(series)

	peakIdx := 0
	for i, p := range series {
		resp.TotalNews += p.NewsCount
		if p.NewsCount > series[peakIdx].NewsCount {
			peakIdx = i
		}
	}
	resp.PeakDate = series[peakIdx].Date
	resp.PeakCount = series[peakIdx].NewsCount

	if t0, err1 := time.Parse("2006-01-02", resp.BirthDate); err1 == nil {
		if t1, err2 := time.Parse("2006-01-02", resp.LastSeen); err2 == nil {
			resp.DurationDays = int(t1.Sub(t0).Hours()/24) + 1
		}
	}

	// Find decay date (first point after peak <= 20% of peak)
	decayThreshold := float64(resp.PeakCount) * 0.20
	for i := peakIdx + 1; i < len(series); i++ {
		if float64(series[i].NewsCount) <= decayThreshold {
			resp.DecayDate = series[i].Date
			break
		}
	}

	// Detect resurgences after the initial peak
	resurgenceThreshold := float64(resp.PeakCount) * 0.35
	if resurgenceThreshold < 5 {
		resurgenceThreshold = 5
	}
	for i := peakIdx + 2; i < len(series)-1; i++ {
		prev, cur, next := series[i-1].NewsCount, series[i].NewsCount, series[i+1].NewsCount
		if cur >= prev && cur >= next && float64(cur) >= resurgenceThreshold {
			resp.Resurgences = append(resp.Resurgences, series[i])
		}
	}

	// Find displacing concepts that surged right after this concept peaked
	if peakTime, err := time.Parse("2006-01-02", resp.PeakDate); err == nil {
		winStart := peakTime.AddDate(0, 0, 1).Format("2006-01-02")
		winEnd := peakTime.AddDate(0, 0, 5).Format("2006-01-02")
		dRows, err := db.DB.Query(`
			SELECT event_date, concept, news_count, ROUND(burst_score, 2)
			FROM daily_concepts
			WHERE event_date BETWEEN ? AND ?
			  AND LOWER(concept) != LOWER(?)
			  AND burst_score >= 3.0
			ORDER BY burst_score DESC, news_count DESC
			LIMIT 10
		`, winStart, winEnd, term)
		if err == nil {
			for dRows.Next() {
				var dc DisplacingConcept
				if err := dRows.Scan(&dc.Date, &dc.Concept, &dc.NewsCount, &dc.BurstScore); err == nil {
					resp.DisplacingConcepts = append(resp.DisplacingConcepts, dc)
				}
			}
			dRows.Close()
		}
	}

	// Mark death date as last seen if it dropped near zero
	if len(series) > 1 && float64(series[len(series)-1].NewsCount) <= decayThreshold {
		resp.DeathDate = resp.LastSeen
	}

	return resp, nil
}
