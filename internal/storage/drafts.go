package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"diplom/internal/domain"
	_ "modernc.org/sqlite"
)

const draftColumns = `id, template_id, university, faculty, department, work_number,
	discipline, topic, audience, level, minutes, constraints, sections_json, updated_at_ns`

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := ensureDraftSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize draft storage: %w", err)
	}
	return db, nil
}

func ensureDraftSchema(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS drafts (
		id INTEGER PRIMARY KEY,
		template_id TEXT NOT NULL,
		university TEXT NOT NULL DEFAULT '',
		faculty TEXT NOT NULL DEFAULT '',
		department TEXT NOT NULL DEFAULT '',
		work_number TEXT NOT NULL DEFAULT '',
		discipline TEXT NOT NULL,
		topic TEXT NOT NULL,
		audience TEXT NOT NULL,
		level TEXT NOT NULL,
		minutes INTEGER NOT NULL,
		constraints TEXT NOT NULL,
		sections_json TEXT NOT NULL,
		updated_at_ns INTEGER NOT NULL
	)`); err != nil {
		return err
	}

	for _, column := range []string{"university", "faculty", "department", "work_number"} {
		var exists bool
		err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM pragma_table_info('drafts') WHERE name = ?)`, column).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := tx.Exec(`ALTER TABLE drafts ADD COLUMN ` + column + ` TEXT NOT NULL DEFAULT ''`); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func List(ctx context.Context, db *sql.DB) ([]domain.Draft, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+draftColumns+` FROM drafts
		ORDER BY updated_at_ns DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var drafts []domain.Draft
	for rows.Next() {
		draft, err := scanDraft(rows.Scan)
		if err != nil {
			return nil, err
		}
		drafts = append(drafts, draft)
	}
	return drafts, rows.Err()
}

func Get(ctx context.Context, db *sql.DB, id int64) (domain.Draft, error) {
	row := db.QueryRowContext(ctx, `SELECT `+draftColumns+` FROM drafts WHERE id = ?`, id)
	return scanDraft(row.Scan)
}

func Save(ctx context.Context, db *sql.DB, draft domain.Draft) (int64, error) {
	sections, err := json.Marshal(draft.Sections)
	if err != nil {
		return 0, fmt.Errorf("encode draft sections: %w", err)
	}
	values := []any{draft.TemplateID, draft.University, draft.Faculty, draft.Department, draft.WorkNumber,
		draft.Discipline, draft.Topic, draft.Audience, draft.Level, draft.Minutes, draft.Constraints,
		string(sections), time.Now().UnixNano()}

	if draft.ID == 0 {
		result, err := db.ExecContext(ctx, `INSERT INTO drafts
			(template_id, university, faculty, department, work_number, discipline, topic, audience, level,
				minutes, constraints, sections_json, updated_at_ns)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, values...)
		if err != nil {
			return 0, err
		}
		return result.LastInsertId()
	}

	result, err := db.ExecContext(ctx, `UPDATE drafts SET
		template_id = ?, university = ?, faculty = ?, department = ?, work_number = ?,
		discipline = ?, topic = ?, audience = ?, level = ?, minutes = ?,
		constraints = ?, sections_json = ?, updated_at_ns = ?
		WHERE id = ?`, append(values, draft.ID)...)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, sql.ErrNoRows
	}
	return draft.ID, nil
}

func scanDraft(scan func(...any) error) (domain.Draft, error) {
	var draft domain.Draft
	var sections string
	var updatedAt int64
	err := scan(&draft.ID, &draft.TemplateID, &draft.University, &draft.Faculty, &draft.Department,
		&draft.WorkNumber, &draft.Discipline, &draft.Topic, &draft.Audience, &draft.Level,
		&draft.Minutes, &draft.Constraints, &sections, &updatedAt)
	if err != nil {
		return domain.Draft{}, err
	}
	if err := json.Unmarshal([]byte(sections), &draft.Sections); err != nil {
		return domain.Draft{}, fmt.Errorf("decode draft %d sections: %w", draft.ID, err)
	}
	draft.UpdatedAt = time.Unix(0, updatedAt).UTC()
	return draft, nil
}
