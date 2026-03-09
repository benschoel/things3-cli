package db

import (
	"database/sql"
	"testing"
)

func seedChecklistDB(conn *sql.DB) error {
	statements := []string{
		`CREATE TABLE TMArea (uuid TEXT PRIMARY KEY, title TEXT, visible INTEGER, "index" INTEGER);`,
		`CREATE TABLE TMTask (
			uuid TEXT PRIMARY KEY, type INTEGER, status INTEGER, trashed INTEGER,
			title TEXT, notes TEXT, area TEXT, project TEXT, heading TEXT,
			start INTEGER, startDate INTEGER, deadline INTEGER,
			deadlineSuppressionDate INTEGER, creationDate REAL,
			userModificationDate REAL, stopDate REAL, "index" INTEGER,
			rt1_recurrenceRule BLOB, todayIndex INTEGER
		);`,
		`CREATE TABLE TMTag (uuid TEXT PRIMARY KEY, title TEXT, shortcut TEXT, parent TEXT);`,
		`CREATE TABLE TMTaskTag (tasks TEXT NOT NULL, tags TEXT NOT NULL);`,
		`CREATE TABLE TMChecklistItem (
			uuid TEXT PRIMARY KEY,
			userModificationDate REAL,
			creationDate REAL,
			title TEXT,
			status INTEGER,
			stopDate REAL,
			"index" INTEGER,
			task TEXT
		);`,
	}
	for _, stmt := range statements {
		if _, err := conn.Exec(stmt); err != nil {
			return err
		}
	}

	if _, err := conn.Exec(`INSERT INTO TMTask (uuid, type, status, trashed, title) VALUES ('TASK1', ?, ?, 0, 'Pre Bed Checklist');`, TaskTypeTodo, StatusIncomplete); err != nil {
		return err
	}
	if _, err := conn.Exec(`INSERT INTO TMTask (uuid, type, status, trashed, title) VALUES ('TASK2', ?, ?, 0, 'Other Task');`, TaskTypeTodo, StatusIncomplete); err != nil {
		return err
	}

	// Insert checklist items for TASK1 in order
	items := []struct {
		uuid   string
		title  string
		status int
		index  int
	}{
		{"CI1", "read before bed", StatusIncomplete, -400},
		{"CI2", "shower", StatusIncomplete, -300},
		{"CI3", "nose strip", StatusIncomplete, -200},
		{"CI4", "melatonin", StatusIncomplete, -100},
		{"CI5", "chamomile tea", StatusIncomplete, 0},
	}
	for _, item := range items {
		if _, err := conn.Exec(
			`INSERT INTO TMChecklistItem (uuid, title, status, "index", task) VALUES (?, ?, ?, ?, 'TASK1');`,
			item.uuid, item.title, item.status, item.index,
		); err != nil {
			return err
		}
	}

	// One completed item for TASK2
	if _, err := conn.Exec(
		`INSERT INTO TMChecklistItem (uuid, title, status, "index", task) VALUES ('CI6', 'done item', ?, 0, 'TASK2');`,
		StatusCompleted,
	); err != nil {
		return err
	}

	return nil
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := seedChecklistDB(conn); err != nil {
		t.Fatalf("seed db: %v", err)
	}
	return &Store{conn: conn, path: ":memory:"}
}

// --- ChecklistItemByID ---

func TestChecklistItemByIDFound(t *testing.T) {
	store := newTestStore(t)
	item, err := store.ChecklistItemByID("CI2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.UUID != "CI2" {
		t.Errorf("expected UUID CI2, got %q", item.UUID)
	}
	if item.Title != "shower" {
		t.Errorf("expected title shower, got %q", item.Title)
	}
	if item.TaskID != "TASK1" {
		t.Errorf("expected task TASK1, got %q", item.TaskID)
	}
	if item.Status != StatusIncomplete {
		t.Errorf("expected incomplete status, got %d", item.Status)
	}
}

func TestChecklistItemByIDNotFound(t *testing.T) {
	store := newTestStore(t)
	_, err := store.ChecklistItemByID("DOES_NOT_EXIST")
	if err == nil {
		t.Fatal("expected error for missing checklist item")
	}
	if err.Error() != "Error: item not found" {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestChecklistItemByIDCompletedItem(t *testing.T) {
	store := newTestStore(t)
	item, err := store.ChecklistItemByID("CI6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.Status != StatusCompleted {
		t.Errorf("expected completed status, got %d", item.Status)
	}
	if item.TaskID != "TASK2" {
		t.Errorf("expected task TASK2, got %q", item.TaskID)
	}
}

func TestChecklistItemByIDReturnsCorrectTask(t *testing.T) {
	store := newTestStore(t)
	// Items from different tasks should resolve to their respective task IDs
	item1, err := store.ChecklistItemByID("CI1")
	if err != nil {
		t.Fatalf("CI1: %v", err)
	}
	if item1.TaskID != "TASK1" {
		t.Errorf("CI1 should belong to TASK1, got %q", item1.TaskID)
	}

	item6, err := store.ChecklistItemByID("CI6")
	if err != nil {
		t.Fatalf("CI6: %v", err)
	}
	if item6.TaskID != "TASK2" {
		t.Errorf("CI6 should belong to TASK2, got %q", item6.TaskID)
	}
}

// --- ChecklistItemsForTask ---

func TestChecklistItemsForTaskReturnsAllItems(t *testing.T) {
	store := newTestStore(t)
	items, err := store.ChecklistItemsForTask("TASK1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("expected 5 items, got %d", len(items))
	}
}

func TestChecklistItemsForTaskOrderedByIndex(t *testing.T) {
	store := newTestStore(t)
	items, err := store.ChecklistItemsForTask("TASK1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"read before bed", "shower", "nose strip", "melatonin", "chamomile tea"}
	for i, item := range items {
		if item.Title != expected[i] {
			t.Errorf("item %d: expected %q, got %q", i, expected[i], item.Title)
		}
	}
}

func TestChecklistItemsForTaskEmptyTask(t *testing.T) {
	store := newTestStore(t)
	items, err := store.ChecklistItemsForTask("TASK_NO_CHECKLIST")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if items != nil && len(items) != 0 {
		t.Fatalf("expected empty slice for task with no checklist, got %d items", len(items))
	}
}

func TestChecklistItemsForTaskCorrectStatuses(t *testing.T) {
	store := newTestStore(t)
	items, err := store.ChecklistItemsForTask("TASK2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item for TASK2, got %d", len(items))
	}
	if items[0].Status != StatusCompleted {
		t.Errorf("expected completed status, got %d", items[0].Status)
	}
}

func TestChecklistItemsForTaskIsolatedByTask(t *testing.T) {
	store := newTestStore(t)
	// TASK1 items should not bleed into TASK2 query
	items, err := store.ChecklistItemsForTask("TASK2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, item := range items {
		if item.Title == "shower" || item.Title == "melatonin" {
			t.Errorf("TASK1 item %q appeared in TASK2 results", item.Title)
		}
	}
}

func TestChecklistItemByIDPopulatesAllFields(t *testing.T) {
	store := newTestStore(t)
	item, err := store.ChecklistItemByID("CI3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.UUID == "" {
		t.Error("UUID should not be empty")
	}
	if item.Title == "" {
		t.Error("Title should not be empty")
	}
	if item.TaskID == "" {
		t.Error("TaskID should not be empty")
	}
}
