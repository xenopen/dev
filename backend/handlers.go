package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

func listGuidesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		category := r.URL.Query().Get("category")
		var rows *sql.Rows
		var err error
		if category != "" {
			rows, err = db.Query(
				`SELECT id, slug, title, title_ja, category, description, difficulty, unlock_req, hp_total, time_limit, notes
				 FROM guides WHERE category = ? ORDER BY id`, category)
		} else {
			rows, err = db.Query(
				`SELECT id, slug, title, title_ja, category, description, difficulty, unlock_req, hp_total, time_limit, notes
				 FROM guides ORDER BY id`)
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		guides := []Guide{}
		for rows.Next() {
			var g Guide
			if err := rows.Scan(&g.ID, &g.Slug, &g.Title, &g.TitleJa, &g.Category, &g.Description,
				&g.Difficulty, &g.UnlockReq, &g.HpTotal, &g.TimeLimit, &g.Notes); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			guides = append(guides, g)
		}
		writeJSON(w, guides)
	}
}

func getGuideHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := mux.Vars(r)["slug"]
		var g Guide
		err := db.QueryRow(
			`SELECT id, slug, title, title_ja, category, description, difficulty, unlock_req, hp_total, time_limit, notes
			 FROM guides WHERE slug = ?`, slug,
		).Scan(&g.ID, &g.Slug, &g.Title, &g.TitleJa, &g.Category, &g.Description,
			&g.Difficulty, &g.UnlockReq, &g.HpTotal, &g.TimeLimit, &g.Notes)
		if err == sql.ErrNoRows {
			http.Error(w, "not found", 404)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		phases, err := loadPhases(db, g.ID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		steps, err := loadStepsForGuide(db, g.ID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		prep, err := loadPrepItems(db, g.ID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		writeJSON(w, GuideDetail{Guide: g, Phases: phases, Steps: steps, PrepItems: prep})
	}
}

func loadPhases(db *sql.DB, guideID int64) ([]Phase, error) {
	rows, err := db.Query(
		`SELECT id, guide_id, name, hp_range, sort_order, summary FROM phases WHERE guide_id = ? ORDER BY sort_order`, guideID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var phases []Phase
	for rows.Next() {
		var p Phase
		var summary sql.NullString
		if err := rows.Scan(&p.ID, &p.GuideID, &p.Name, &p.HpRange, &p.SortOrder, &summary); err != nil {
			return nil, err
		}
		if summary.Valid {
			p.Summary = summary.String
		}
		phases = append(phases, p)
	}
	return phases, nil
}

func loadStepsForGuide(db *sql.DB, guideID int64) ([]ActionStep, error) {
	rows, err := db.Query(
		`SELECT s.id, s.phase_id, s.trigger_label, s.omen_name, s.clear_condition, s.player_action, s.notes, s.is_critical, s.sort_order
		 FROM action_steps s
		 JOIN phases p ON p.id = s.phase_id
		 WHERE p.guide_id = ?
		 ORDER BY p.sort_order, s.sort_order`, guideID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var steps []ActionStep
	for rows.Next() {
		var s ActionStep
		var omen, notes sql.NullString
		var crit int
		if err := rows.Scan(&s.ID, &s.PhaseID, &s.TriggerLabel, &omen, &s.ClearCondition,
			&s.PlayerAction, &notes, &crit, &s.SortOrder); err != nil {
			return nil, err
		}
		if omen.Valid {
			s.OmenName = omen.String
		}
		if notes.Valid {
			s.Notes = notes.String
		}
		s.IsCritical = crit == 1
		steps = append(steps, s)
	}
	return steps, nil
}

func loadPrepItems(db *sql.DB, guideID int64) ([]PrepItem, error) {
	rows, err := db.Query(
		`SELECT id, guide_id, title, description, sort_order FROM prep_items WHERE guide_id = ? ORDER BY sort_order`, guideID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []PrepItem
	for rows.Next() {
		var p PrepItem
		var desc sql.NullString
		if err := rows.Scan(&p.ID, &p.GuideID, &p.Title, &desc, &p.SortOrder); err != nil {
			return nil, err
		}
		if desc.Valid {
			p.Description = desc.String
		}
		items = append(items, p)
	}
	return items, nil
}

func categoriesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT DISTINCT category FROM guides ORDER BY category`)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var cats []string
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			cats = append(cats, c)
		}
		writeJSON(w, cats)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(v)
}
