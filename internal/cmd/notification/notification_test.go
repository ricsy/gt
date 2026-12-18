package notification

import (
	"testing"

	cobraadapter "github.com/ricsy/command-surface-go/adapter/cobra"
	"github.com/ricsy/gt/internal/cmdtest"
)

func TestNotificationCommandFlags(t *testing.T) {
	_, root := cmdtest.BuildTestSurfaceRoot(t, SurfaceDeclarations(),
		cobraadapter.Group{Path: []string{"notification"}, Short: "Manage notifications", RunHelp: true},
		cobraadapter.Group{Path: []string{"notification", "repo"}, Short: "Manage repository notifications", RunHelp: true},
		cobraadapter.Group{Path: []string{"notification", "thread"}, Short: "Manage notification threads", RunHelp: true},
		cobraadapter.Group{Path: []string{"notification", "message"}, Short: "Manage private messages", RunHelp: true},
	)

	notificationNode := cmdtest.FindSubcommand(t, root, "notification")
	if len(notificationNode.Commands()) != 4 {
		t.Errorf("expected 4 notification subcommands, got %d", len(notificationNode.Commands()))
	}

	repoListCmd := cmdtest.FindSubcommand(t, root, "notification", "repo", "list")
	cmdtest.AssertFlagsExist(t, repoListCmd, "repo", "owner", "unread", "participating", "type", "since", "before", "ids", "page", "per-page")

	repoMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "repo", "mark-read")
	cmdtest.AssertFlagsExist(t, repoMarkReadCmd, "repo", "owner", "ids")

	threadListCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "list")
	cmdtest.AssertFlagsExist(t, threadListCmd, "unread", "participating", "type", "since", "before", "ids", "page", "per-page")

	threadMarkAllCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "mark-all-read")
	cmdtest.AssertFlagsExist(t, threadMarkAllCmd, "ids")

	threadViewCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "view")
	cmdtest.AssertFlagsExist(t, threadViewCmd, "id")

	threadMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "thread", "mark-read")
	cmdtest.AssertFlagsExist(t, threadMarkReadCmd, "id")

	countCmd := cmdtest.FindSubcommand(t, root, "notification", "count")
	cmdtest.AssertFlagsExist(t, countCmd, "unread")

	messageListCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "list")
	cmdtest.AssertFlagsExist(t, messageListCmd, "unread", "since", "before", "ids", "page", "per-page")

	messageCreateCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "create")
	cmdtest.AssertFlagsExist(t, messageCreateCmd, "username", "content")

	messageMarkAllCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "mark-all-read")
	cmdtest.AssertFlagsExist(t, messageMarkAllCmd, "ids")

	messageViewCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "view")
	cmdtest.AssertFlagsExist(t, messageViewCmd, "id")

	messageMarkReadCmd := cmdtest.FindSubcommand(t, root, "notification", "message", "mark-read")
	cmdtest.AssertFlagsExist(t, messageMarkReadCmd, "id")
}
