package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"diplom/internal/domain"
)

func TestInstitutionFieldsSurviveLegacySchemaMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, setupErr := legacy.Exec(`CREATE TABLE drafts (
		id INTEGER PRIMARY KEY,
		template_id TEXT NOT NULL,
		discipline TEXT NOT NULL,
		topic TEXT NOT NULL,
		audience TEXT NOT NULL,
		level TEXT NOT NULL,
		minutes INTEGER NOT NULL,
		constraints TEXT NOT NULL,
		sections_json TEXT NOT NULL,
		updated_at_ns INTEGER NOT NULL
	);
	INSERT INTO drafts VALUES (1, 'formal', 'Базы данных', 'SELECT', '', '', 90, '', '[]', 0);`)
	legacy.Close()
	if setupErr != nil {
		t.Fatal(setupErr)
	}

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	draft, err := Get(ctx, db, 1)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Topic != "SELECT" || draft.Discipline != "Базы данных" || draft.Minutes != 90 || draft.University != "" || draft.Faculty != "" {
		t.Fatalf("unexpected migrated draft: %+v", draft)
	}
	draft.University, draft.Faculty = "Учебный университет", "Факультет информационных технологий"
	if _, err = Save(ctx, db, draft); err != nil {
		t.Fatal(err)
	}
	newDraft := domain.Draft{TemplateID: "compact", University: "Технический университет", Faculty: "Факультет информатики"}
	id, err := Save(ctx, db, newDraft)
	if err != nil || id == draft.ID {
		t.Fatalf("insert new draft: id=%d, err=%v", id, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	drafts, err := List(ctx, reopened)
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 2 ||
		drafts[0].ID != id || drafts[0].University != newDraft.University || drafts[0].Faculty != newDraft.Faculty ||
		drafts[1].ID != draft.ID || drafts[1].University != draft.University || drafts[1].Faculty != draft.Faculty {
		t.Fatalf("institution fields did not survive reopen: %+v", drafts)
	}
}
