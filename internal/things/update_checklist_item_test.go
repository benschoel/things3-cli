package things

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestBuildUpdateChecklistItemsURLErrorMissingAuthToken(t *testing.T) {
	_, err := BuildUpdateChecklistItemsURL("", "task-id", nil)
	if err == nil {
		t.Fatal("expected error for missing auth token")
	}
	if !strings.Contains(err.Error(), "auth token") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildUpdateChecklistItemsURLErrorMissingID(t *testing.T) {
	_, err := BuildUpdateChecklistItemsURL("tok", "", nil)
	if err == nil {
		t.Fatal("expected error for missing id")
	}
	if !strings.Contains(err.Error(), "--id") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildUpdateChecklistItemsURLScheme(t *testing.T) {
	items := []ChecklistItemInput{
		{Title: "shower", Completed: true},
		{Title: "melatonin"},
	}
	raw, err := BuildUpdateChecklistItemsURL("mytoken", "task-uuid", items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(raw, "things:///json?") {
		t.Fatalf("expected things:///json scheme, got %q", raw)
	}
}

func TestBuildUpdateChecklistItemsURLContainsAuthToken(t *testing.T) {
	raw, err := BuildUpdateChecklistItemsURL("mytoken", "task-uuid", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(raw, "auth-token=mytoken") {
		t.Fatalf("expected auth-token in URL, got %q", raw)
	}
}

func TestBuildUpdateChecklistItemsURLJSONStructure(t *testing.T) {
	items := []ChecklistItemInput{
		{Title: "shower", Completed: true},
		{Title: "melatonin", Canceled: false},
		{Title: "read before bed"},
	}
	raw, err := BuildUpdateChecklistItemsURL("tok", "task-123", items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	parsed, err := url.Parse(strings.TrimSuffix(raw, "&"))
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	dataParam := parsed.Query().Get("data")
	if dataParam == "" {
		t.Fatal("expected data param in URL")
	}

	var ops []struct {
		Type      string `json:"type"`
		Operation string `json:"operation"`
		ID        string `json:"id"`
		Attributes struct {
			ChecklistItems []struct {
				Type       string `json:"type"`
				Attributes struct {
					Title     string `json:"title"`
					Completed bool   `json:"completed,omitempty"`
					Canceled  bool   `json:"canceled,omitempty"`
				} `json:"attributes"`
			} `json:"checklist-items"`
		} `json:"attributes"`
	}
	if err := json.Unmarshal([]byte(dataParam), &ops); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}

	if len(ops) != 1 {
		t.Fatalf("expected 1 operation, got %d", len(ops))
	}
	op := ops[0]
	if op.Type != "to-do" {
		t.Errorf("expected type to-do, got %q", op.Type)
	}
	if op.Operation != "update" {
		t.Errorf("expected operation update, got %q", op.Operation)
	}
	if op.ID != "task-123" {
		t.Errorf("expected id task-123, got %q", op.ID)
	}

	ci := op.Attributes.ChecklistItems
	if len(ci) != 3 {
		t.Fatalf("expected 3 checklist items, got %d", len(ci))
	}
	if ci[0].Type != "checklist-item" {
		t.Errorf("expected type checklist-item, got %q", ci[0].Type)
	}
	if ci[0].Attributes.Title != "shower" {
		t.Errorf("expected title shower, got %q", ci[0].Attributes.Title)
	}
	if !ci[0].Attributes.Completed {
		t.Error("expected shower to be completed")
	}
	if ci[1].Attributes.Title != "melatonin" {
		t.Errorf("expected title melatonin, got %q", ci[1].Attributes.Title)
	}
	if ci[1].Attributes.Completed {
		t.Error("expected melatonin to not be completed")
	}
	if ci[2].Attributes.Title != "read before bed" {
		t.Errorf("expected title 'read before bed', got %q", ci[2].Attributes.Title)
	}
}

func TestBuildUpdateChecklistItemsURLCompletedNotOmitted(t *testing.T) {
	// completed:true must appear in JSON so Things marks the item done
	items := []ChecklistItemInput{{Title: "shower", Completed: true}}
	raw, err := BuildUpdateChecklistItemsURL("tok", "task-id", items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(raw, "completed") {
		t.Fatalf("expected 'completed' in URL data, got %q", raw)
	}
}

func TestBuildUpdateChecklistItemsURLEmptyList(t *testing.T) {
	// empty checklist should still produce a valid URL
	raw, err := BuildUpdateChecklistItemsURL("tok", "task-id", []ChecklistItemInput{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(raw, "things:///json?") {
		t.Fatalf("expected valid URL, got %q", raw)
	}
}

func TestBuildUpdateChecklistItemsURLCanceledItem(t *testing.T) {
	items := []ChecklistItemInput{{Title: "shower", Canceled: true}}
	raw, err := BuildUpdateChecklistItemsURL("tok", "task-id", items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(raw, "canceled") {
		t.Fatalf("expected 'canceled' in URL data, got %q", raw)
	}
	if strings.Contains(raw, "completed") {
		t.Fatalf("did not expect 'completed' when canceled is set, got %q", raw)
	}
}

func TestBuildUpdateChecklistItemsURLSpecialCharsInTitle(t *testing.T) {
	items := []ChecklistItemInput{{Title: "read before bed (not blood meridian lol)"}}
	raw, err := BuildUpdateChecklistItemsURL("tok", "task-id", items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// data param should be URL-encoded; verify it round-trips correctly
	parsed, err := url.Parse(strings.TrimSuffix(raw, "&"))
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	dataParam := parsed.Query().Get("data")
	if !strings.Contains(dataParam, "read before bed (not blood meridian lol)") {
		t.Fatalf("title not preserved in JSON, got %q", dataParam)
	}
}

func TestChecklistStatusConstants(t *testing.T) {
	if ChecklistStatusIncomplete != 0 {
		t.Errorf("incomplete should be 0, got %d", ChecklistStatusIncomplete)
	}
	if ChecklistStatusComplete != 3 {
		t.Errorf("complete should be 3, got %d", ChecklistStatusComplete)
	}
	if ChecklistStatusCanceled != 2 {
		t.Errorf("canceled should be 2, got %d", ChecklistStatusCanceled)
	}
}
