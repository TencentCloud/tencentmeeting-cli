package meeting

import (
	"tmeet/internal"

	"github.com/spf13/cobra"
)

// NewBaseCmd is the meeting command.
func NewBaseCmd(tmeet *internal.Tmeet) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "meeting",
		Short: "about meeting operator cmd",
	}

	cmd.AddCommand(
		// Create meeting
		newCreateCmd(tmeet),
		// Cancel meeting
		newCancelCmd(tmeet),
		// Get meeting details
		newGetCmd(tmeet),
		// Update meeting
		newUpdateCmd(tmeet),
		// List meetings
		newListCmd(tmeet),
		// List ended meetings
		newListEndedCmd(tmeet),
		// Add an existing meeting to my meeting list
		newListAddCmd(tmeet),
		// Search meetings
		newSearchCmd(tmeet),
		// List meeting invitees
		newInviteesCmd(tmeet),
		// Add meeting invitees
		newInviteesAddCmd(tmeet),
		// Remove meeting invitees
		newInviteesRemoveCmd(tmeet),
		// Replace meeting invitees
		newInviteesReplaceCmd(tmeet),
		// Download a meeting attachment to local disk
		newAttachmentDownloadCmd(tmeet),
	)
	return cmd
}
