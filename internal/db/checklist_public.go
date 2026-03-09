package db

import (
	"database/sql"
	"fmt"
)

// ChecklistItemWithTask holds a checklist item and its parent task ID.
type ChecklistItemWithTask struct {
	ChecklistItem
	TaskID string
}

// ChecklistItemByID looks up a single checklist item by its UUID, returning
// the item and its parent task ID.
func (s *Store) ChecklistItemByID(id string) (*ChecklistItemWithTask, error) {
	row := s.conn.QueryRow(
		`SELECT uuid, title, status, "index", stopDate, creationDate, userModificationDate, task
		 FROM TMChecklistItem WHERE uuid = ?`,
		id,
	)
	var item ChecklistItem
	var taskID string
	var stopDate, created, modified sql.NullFloat64
	err := row.Scan(&item.UUID, &item.Title, &item.Status, &item.Index,
		&stopDate, &created, &modified, &taskID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Error: item not found")
	}
	if err != nil {
		return nil, err
	}
	if stopDate.Valid {
		item.StopDate = formatTimestamp(stopDate.Float64)
	}
	if created.Valid {
		item.Created = formatTimestamp(created.Float64)
	}
	if modified.Valid {
		item.Modified = formatTimestamp(modified.Float64)
	}
	return &ChecklistItemWithTask{ChecklistItem: item, TaskID: taskID}, nil
}

// ChecklistItemsForTask returns all checklist items for the given task UUID,
// ordered by their index.
func (s *Store) ChecklistItemsForTask(taskID string) ([]ChecklistItem, error) {
	items, err := loadChecklistItems(s.conn, []string{taskID})
	if err != nil {
		return nil, err
	}
	return items[taskID], nil
}
