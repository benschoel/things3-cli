package things

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ChecklistItemStatus maps to the Things DB status values.
const (
	ChecklistStatusIncomplete = 0
	ChecklistStatusComplete   = 3
	ChecklistStatusCanceled   = 2
)

// ChecklistItemInput is used to build the Things JSON payload for a checklist item.
type ChecklistItemInput struct {
	Title     string
	Completed bool
	Canceled  bool
}

// BuildUpdateChecklistItemsURL builds a things:///json URL that replaces all
// checklist items on the given task with the provided list. Use this to flip
// the status of a single item: read the current items from the DB, update the
// target item, then call this with the full updated list.
func BuildUpdateChecklistItemsURL(authToken, taskID string, items []ChecklistItemInput) (string, error) {
	if authToken == "" {
		return "", ErrMissingAuthToken
	}
	if taskID == "" {
		return "", errMissingID
	}

	type checklistItemAttrs struct {
		Title     string `json:"title"`
		Completed bool   `json:"completed,omitempty"`
		Canceled  bool   `json:"canceled,omitempty"`
	}
	type checklistItemObj struct {
		Type       string             `json:"type"`
		Attributes checklistItemAttrs `json:"attributes"`
	}
	type toDoAttrs struct {
		ChecklistItems []checklistItemObj `json:"checklist-items"`
	}
	type toDoOp struct {
		Type       string    `json:"type"`
		Operation  string    `json:"operation"`
		ID         string    `json:"id"`
		Attributes toDoAttrs `json:"attributes"`
	}

	checklistObjs := make([]checklistItemObj, len(items))
	for i, item := range items {
		checklistObjs[i] = checklistItemObj{
			Type: "checklist-item",
			Attributes: checklistItemAttrs{
				Title:     item.Title,
				Completed: item.Completed,
				Canceled:  item.Canceled,
			},
		}
	}

	payload := []toDoOp{{
		Type:      "to-do",
		Operation: "update",
		ID:        taskID,
		Attributes: toDoAttrs{
			ChecklistItems: checklistObjs,
		},
	}}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal JSON: %w", err)
	}

	params := []string{
		"auth-token=" + URLEncode(authToken),
		"data=" + URLEncode(string(jsonBytes)),
	}
	return "things:///json?" + strings.Join(params, "&") + "&", nil
}
