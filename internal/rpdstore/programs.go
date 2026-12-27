// Package rpdstore persists curriculum drafts in SQLite.
package rpdstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"diplom/internal/rpd"
)

type Summary struct {
	ID         int64  `json:"id"`
	Discipline string `json:"discipline"`
	Direction  string `json:"direction"`
	UpdatedAt  string `json:"updatedAt"`
}

func EnsureSchema(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS rpd_programs (
		id INTEGER PRIMARY KEY,
		discipline TEXT NOT NULL,
		direction TEXT NOT NULL,
		program_json TEXT NOT NULL,
		updated_at_ns INTEGER NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("создание хранилища РПД: %w", err)
	}
	return nil
}

func List(ctx context.Context, db *sql.DB) ([]Summary, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, discipline, direction, updated_at_ns FROM rpd_programs
		ORDER BY updated_at_ns DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	drafts := make([]Summary, 0)
	for rows.Next() {
		var draft Summary
		var timestamp int64
		if err := rows.Scan(&draft.ID, &draft.Discipline, &draft.Direction, &timestamp); err != nil {
			return nil, err
		}
		draft.UpdatedAt = date(timestamp)
		drafts = append(drafts, draft)
	}
	return drafts, rows.Err()
}

func Get(ctx context.Context, db *sql.DB, id int64) (rpd.Program, error) {
	var content string
	var timestamp int64
	if err := db.QueryRowContext(ctx, `SELECT program_json, updated_at_ns FROM rpd_programs WHERE id = ?`, id).
		Scan(&content, &timestamp); err != nil {
		return rpd.Program{}, err
	}
	var program rpd.Program
	if err := json.Unmarshal([]byte(content), &program); err != nil {
		return rpd.Program{}, fmt.Errorf("чтение черновика РПД %d: %w", id, err)
	}
	program.ID = id
	program.UpdatedAt = date(timestamp)
	return program, nil
}

func Save(ctx context.Context, db *sql.DB, program *rpd.Program) error {
	snapshot := *program
	snapshot.ID = 0
	snapshot.UpdatedAt = ""
	content, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	now := time.Now().UnixNano()
	if program.ID == 0 {
		result, err := db.ExecContext(ctx, `INSERT INTO rpd_programs
			(discipline, direction, program_json, updated_at_ns) VALUES (?, ?, ?, ?)`,
			program.Discipline, program.Direction, string(content), now)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		program.ID = id
	} else {
		result, err := db.ExecContext(ctx, `UPDATE rpd_programs SET discipline = ?, direction = ?,
			program_json = ?, updated_at_ns = ? WHERE id = ?`,
			program.Discipline, program.Direction, string(content), now, program.ID)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count == 0 {
			return sql.ErrNoRows
		}
	}
	program.UpdatedAt = date(now)
	return nil
}

func date(ns int64) string {
	return time.Unix(0, ns).UTC().Format(time.RFC3339)
}
