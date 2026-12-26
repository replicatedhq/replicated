package notification

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

// Commands constructs commands with shared services and invocation settings.
// Each constructor allocates its own flag values.
type Commands struct{ *cmdutil.Dependencies }

func New(deps *cmdutil.Dependencies) *Commands {
	return &Commands{Dependencies: deps}
}

// Register attaches the notification commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	notificationCmd := r.InitNotificationCommand(rootCmd)
	notificationSubscriptionCmd := r.InitNotificationSubscriptionCommand(notificationCmd)
	r.InitNotificationSubscriptionList(notificationSubscriptionCmd)
	r.InitNotificationSubscriptionGet(notificationSubscriptionCmd)
	r.InitNotificationSubscriptionCreate(notificationSubscriptionCmd)
	r.InitNotificationSubscriptionUpdate(notificationSubscriptionCmd)
	r.InitNotificationSubscriptionRemove(notificationSubscriptionCmd)
	r.InitNotificationSubscriptionEvents(notificationSubscriptionCmd)
	notificationEventCmd := r.InitNotificationEventCommand(notificationCmd)
	r.InitNotificationEventList(notificationEventCmd)
	r.InitNotificationEventRetry(notificationEventCmd)
	notificationEventTypeCmd := r.InitNotificationEventTypeCommand(notificationCmd)
	r.InitNotificationEventTypeList(notificationEventTypeCmd)
	notificationEmailCmd := r.InitNotificationEmailCommand(notificationCmd)
	r.InitNotificationEmailResendVerification(notificationEmailCmd)
	r.InitNotificationEmailVerify(notificationEmailCmd)
	notificationWebhookCmd := r.InitNotificationWebhookCommand(notificationCmd)
	r.InitNotificationWebhookTest(notificationWebhookCmd)
	cmdutil.Require(notificationCmd, cmdutil.WithAPI)
	return notificationCmd
}
