package database

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestMigrateRecordsAndSkipsCurrentSchemaVersion(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(t.TempDir(), "schema_version.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	wrapped := &DB{DB: db}

	// First run executes full migration and records currentSchemaVersion.
	if err := wrapped.Migrate(); err != nil {
		t.Fatalf("initial Migrate failed: %v", err)
	}

	var version int
	var firstUpdatedAt string
	if err := db.QueryRow(`SELECT version, updated_at FROM schema_meta WHERE id = 1`).Scan(&version, &firstUpdatedAt); err != nil {
		t.Fatalf("read schema_meta after first Migrate: %v", err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("expected schema version %d, got %d", currentSchemaVersion, version)
	}

	// Second run with current version should hit the fast path and leave updated_at untouched.
	time.Sleep(10 * time.Millisecond)
	if err := wrapped.Migrate(); err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}

	var secondUpdatedAt string
	if err := db.QueryRow(`SELECT version, updated_at FROM schema_meta WHERE id = 1`).Scan(&version, &secondUpdatedAt); err != nil {
		t.Fatalf("read schema_meta after second Migrate: %v", err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("expected schema version %d, got %d", currentSchemaVersion, version)
	}
	if secondUpdatedAt != firstUpdatedAt {
		t.Fatalf("expected fast-path skip to preserve updated_at %q, got %q", firstUpdatedAt, secondUpdatedAt)
	}

	// Lowering schema_meta version should trigger a full re-migration and refresh updated_at.
	if _, err := db.Exec(`UPDATE schema_meta SET version = 0 WHERE id = 1`); err != nil {
		t.Fatalf("reset schema_meta version: %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := wrapped.Migrate(); err != nil {
		t.Fatalf("re-migration Migrate failed: %v", err)
	}

	var thirdUpdatedAt string
	if err := db.QueryRow(`SELECT version, updated_at FROM schema_meta WHERE id = 1`).Scan(&version, &thirdUpdatedAt); err != nil {
		t.Fatalf("read schema_meta after re-migration: %v", err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("expected schema version %d after re-migration, got %d", currentSchemaVersion, version)
	}
	if thirdUpdatedAt == firstUpdatedAt {
		t.Fatalf("expected re-migration to refresh updated_at beyond %q", firstUpdatedAt)
	}
}
