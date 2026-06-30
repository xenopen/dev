package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func connect() (*sql.DB, error) {
	bin, err := ioutil.ReadFile("/run/secrets/db-password")
	if err != nil {
		return nil, err
	}
	return sql.Open("mysql", fmt.Sprintf("root:%s@tcp(db:3306)/gbf_guide?parseTime=true", string(bin)))
}

func waitForDB(db *sql.DB) error {
	for i := 0; i < 60; i++ {
		if err := db.Ping(); err == nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return db.Ping()
}

func prepareSchema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS guides (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			slug VARCHAR(128) NOT NULL UNIQUE,
			title VARCHAR(255) NOT NULL,
			title_ja VARCHAR(255) DEFAULT '',
			category VARCHAR(64) NOT NULL,
			description TEXT,
			difficulty VARCHAR(32) DEFAULT '',
			unlock_req TEXT,
			hp_total VARCHAR(64) DEFAULT '',
			time_limit VARCHAR(64) DEFAULT '',
			notes TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS phases (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			guide_id BIGINT NOT NULL,
			name VARCHAR(255) NOT NULL,
			hp_range VARCHAR(64) NOT NULL,
			sort_order INT NOT NULL DEFAULT 0,
			summary TEXT,
			FOREIGN KEY (guide_id) REFERENCES guides(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS action_steps (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			phase_id BIGINT NOT NULL,
			trigger_label VARCHAR(128) NOT NULL,
			omen_name VARCHAR(255) DEFAULT '',
			clear_condition TEXT NOT NULL,
			player_action TEXT NOT NULL,
			notes TEXT,
			is_critical TINYINT(1) NOT NULL DEFAULT 0,
			sort_order INT NOT NULL DEFAULT 0,
			FOREIGN KEY (phase_id) REFERENCES phases(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS prep_items (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			guide_id BIGINT NOT NULL,
			title VARCHAR(255) NOT NULL,
			description TEXT,
			sort_order INT NOT NULL DEFAULT 0,
			FOREIGN KEY (guide_id) REFERENCES guides(id) ON DELETE CASCADE
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func seedIfEmpty(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM guides").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return seedFreeQuests(db)
}
