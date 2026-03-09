package cli

import (
	"fmt"

	"github.com/ossianhempel/things3-cli/internal/db"
	"github.com/ossianhempel/things3-cli/internal/things"
	"github.com/spf13/cobra"
)

// NewUpdateChecklistItemCommand builds the update-checklist-item subcommand.
func NewUpdateChecklistItemCommand(app *App) *cobra.Command {
	var id string
	var completed bool
	var canceled bool
	var incomplete bool
	var authToken string
	var dbPath string

	cmd := &cobra.Command{
		Use:   "update-checklist-item",
		Short: "Complete, cancel, or reopen a checklist item",
		Long: `Update the status of a single checklist item within a to-do.

Requires the UUID of the checklist item (obtainable via the Things database
or the JSON output of list commands with --checklist-items).

Exactly one of --completed, --canceled, or --incomplete must be specified.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if id == "" {
				return fmt.Errorf("Error: --id is required")
			}
			if !completed && !canceled && !incomplete {
				return fmt.Errorf("Error: one of --completed, --canceled, or --incomplete is required")
			}
			if (completed && canceled) || (completed && incomplete) || (canceled && incomplete) {
				return fmt.Errorf("Error: only one of --completed, --canceled, or --incomplete may be specified")
			}

			token, err := resolveAuthToken(app, authToken)
			if err != nil {
				return err
			}

			store, _, err := db.OpenDefault(dbPath)
			if err != nil {
				return formatDBError(err)
			}
			defer store.Close()

			// Look up the checklist item and its parent task.
			target, err := store.ChecklistItemByID(id)
			if err != nil {
				return err
			}

			// Fetch all checklist items for the parent task to preserve the full list.
			allItems, err := store.ChecklistItemsForTask(target.TaskID)
			if err != nil {
				return formatDBError(err)
			}

			// Build the updated list, flipping only the target item.
			inputs := make([]things.ChecklistItemInput, len(allItems))
			for i, item := range allItems {
				if item.UUID == id {
					inputs[i] = things.ChecklistItemInput{
						Title:     item.Title,
						Completed: completed,
						Canceled:  canceled,
					}
				} else {
					inputs[i] = things.ChecklistItemInput{
						Title:     item.Title,
						Completed: item.Status == things.ChecklistStatusComplete,
						Canceled:  item.Status == things.ChecklistStatusCanceled,
					}
				}
			}

			url, err := things.BuildUpdateChecklistItemsURL(token, target.TaskID, inputs)
			if err != nil {
				return err
			}

			if app.DryRun {
				fmt.Fprintln(app.Out, url)
				return nil
			}

			return openURL(app, url)
		},
	}

	cmd.Flags().StringVar(&id, "id", "", "UUID of the checklist item to update (required)")
	cmd.Flags().BoolVar(&completed, "completed", false, "Mark the checklist item as completed")
	cmd.Flags().BoolVar(&canceled, "canceled", false, "Mark the checklist item as canceled")
	cmd.Flags().BoolVar(&incomplete, "incomplete", false, "Mark the checklist item as incomplete (reopens it)")
	cmd.Flags().StringVar(&authToken, "auth-token", "", "Things URL scheme authorization token")
	cmd.Flags().StringVar(&dbPath, "db", "", "Path to the Things database")

	return cmd
}
