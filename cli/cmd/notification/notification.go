package notification

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func (r *Commands) InitNotificationCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notification",
		Short: "Manage event notifications",
		Long:  "List, create, update, test, and manage event notification subscriptions and delivery events.",
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationSubscriptionCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "subscription",
		Short: "Manage notification subscriptions",
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationEventCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "event",
		Short: "Manage notification delivery events",
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationEventTypeCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "event-type",
		Short: "List available notification event types",
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationEmailCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "email",
		Short: "Manage notification email verification",
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationWebhookCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Test notification webhooks",
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationSubscriptionList(parent *cobra.Command) *cobra.Command {
	var search, subscriptionType string

	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List notification subscriptions",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := r.API.ListNotificationSubscriptions(cmd.Context(), search, subscriptionType)
			if err != nil {
				return errors.Wrap(err, "list notification subscriptions")
			}
			if len(resp.Subscriptions) == 0 {
				return print.NoNotifications(r.OutputFormat, r.Writer)
			}
			return print.Notifications(r.OutputFormat, r.Writer, resp.Subscriptions)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&search, "search", "", "Text search filter")
	cmd.Flags().StringVar(&subscriptionType, "type", "", "Filter by subscription type: personal|team")
	return cmd
}

func (r *Commands) InitNotificationSubscriptionGet(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get ID",
		Short: "Get a notification subscription",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			subscription, err := r.API.GetNotificationSubscription(cmd.Context(), args[0])
			if err != nil {
				return errors.Wrap(err, "get notification subscription")
			}
			return print.Notification(r.OutputFormat, r.Writer, subscription)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationSubscriptionCreate(parent *cobra.Command) *cobra.Command {
	var file string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a notification subscription from a JSON file",
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := readNotificationCreateRequest(file)
			if err != nil {
				return err
			}
			subscription, err := r.API.CreateNotificationSubscription(cmd.Context(), req)
			if err != nil {
				return errors.Wrap(err, "create notification subscription")
			}
			return print.Notification(r.OutputFormat, r.Writer, subscription)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&file, "file", "", "Path to a JSON file containing the subscription definition")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func (r *Commands) InitNotificationSubscriptionUpdate(parent *cobra.Command) *cobra.Command {
	var file string

	cmd := &cobra.Command{
		Use:   "update ID",
		Short: "Update a notification subscription from a JSON file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := readNotificationUpdateRequest(file)
			if err != nil {
				return err
			}
			subscription, err := r.API.UpdateNotificationSubscription(cmd.Context(), args[0], req)
			if err != nil {
				return errors.Wrap(err, "update notification subscription")
			}
			return print.Notification(r.OutputFormat, r.Writer, subscription)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&file, "file", "", "Path to a JSON file containing the subscription patch")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func (r *Commands) InitNotificationSubscriptionRemove(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "rm ID",
		Aliases: []string{"delete", "remove"},
		Short:   "Delete a notification subscription",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := r.API.DeleteNotificationSubscription(cmd.Context(), args[0]); err != nil {
				return errors.Wrap(err, "delete notification subscription")
			}
			_, err := fmt.Fprintf(r.Writer, "Notification subscription %s deleted\n", args[0])
			if err != nil {
				return err
			}
			return r.Writer.Flush()
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationSubscriptionEvents(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events ID",
		Short: "List delivery events for a notification subscription",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := r.API.ListNotificationSubscriptionEvents(cmd.Context(), args[0])
			if err != nil {
				return errors.Wrap(err, "list notification subscription events")
			}
			if len(resp.Events) == 0 {
				return print.NoNotificationEvents(r.OutputFormat, r.Writer)
			}
			return print.NotificationEvents(r.OutputFormat, r.Writer, resp.Events)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationEventList(parent *cobra.Command) *cobra.Command {
	opts := api.ListNotificationEventsOpts{}

	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List notification delivery events",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.StartTime != "" {
				if _, err := time.Parse(time.RFC3339, opts.StartTime); err != nil {
					return errors.Wrap(err, "parse start-time")
				}
			}
			if opts.EndTime != "" {
				if _, err := time.Parse(time.RFC3339, opts.EndTime); err != nil {
					return errors.Wrap(err, "parse end-time")
				}
			}
			resp, err := r.API.ListNotificationEvents(cmd.Context(), opts)
			if err != nil {
				return errors.Wrap(err, "list notification events")
			}
			if len(resp.Events) == 0 {
				return print.NoNotificationEvents(r.OutputFormat, r.Writer)
			}
			return print.NotificationEvents(r.OutputFormat, r.Writer, resp.Events)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&opts.Type, "type", "", "Filter by category prefix: all|instance|release|customer|channel|support|support_bundle")
	cmd.Flags().StringArrayVar(&opts.EventTypes, "event-type", []string{}, "Filter by event type key (repeatable)")
	cmd.Flags().StringVar(&opts.SubscriptionID, "subscription-id", "", "Filter by subscription ID")
	cmd.Flags().StringVar(&opts.SubscriptionType, "subscription-type", "", "Filter by subscription type: personal|team")
	cmd.Flags().StringVar(&opts.StartTime, "start-time", "", "Filter events after this time (RFC3339)")
	cmd.Flags().StringVar(&opts.EndTime, "end-time", "", "Filter events before this time (RFC3339)")
	cmd.Flags().StringVar(&opts.Search, "search", "", "Search event content")
	cmd.Flags().StringVar(&opts.Status, "status", "", "Filter by status: success|pending|failed")
	cmd.Flags().IntVar(&opts.CurrentPage, "current-page", 0, "Pagination page index")
	cmd.Flags().IntVar(&opts.PageSize, "page-size", 20, "Pagination page size")
	return cmd
}

func (r *Commands) InitNotificationEventRetry(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retry EVENT_ID",
		Short: "Retry a notification event",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := r.API.RetryNotificationEvent(cmd.Context(), args[0])
			if err != nil {
				return errors.Wrap(err, "retry notification event")
			}
			return print.NotificationRetry(r.OutputFormat, r.Writer, resp)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) InitNotificationEventTypeList(parent *cobra.Command) *cobra.Command {
	var query string
	var limit int

	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List notification event types",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := r.API.ListNotificationEventTypes(cmd.Context(), query, limit)
			if err != nil {
				return errors.Wrap(err, "list notification event types")
			}
			return print.NotificationEventTypes(r.OutputFormat, r.Writer, resp)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&query, "q", "", "Search query")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum results to request from the API (0 means no limit)")
	return cmd
}

func (r *Commands) InitNotificationEmailResendVerification(parent *cobra.Command) *cobra.Command {
	var email string

	cmd := &cobra.Command{
		Use:   "resend-verification",
		Short: "Resend a verification email",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(email) == "" {
				return errors.New("the --email flag is required")
			}
			resp, err := r.API.ResendNotificationVerification(cmd.Context(), api.ResendNotificationVerificationRequest{
				EmailAddress: email,
			})
			if err != nil {
				return errors.Wrap(err, "resend verification email")
			}
			return print.NotificationEmailAction(r.OutputFormat, r.Writer, resp)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&email, "email", "", "Email address to verify")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

func (r *Commands) InitNotificationEmailVerify(parent *cobra.Command) *cobra.Command {
	var email, code string

	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Verify an email address for notifications",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(email) == "" {
				return errors.New("the --email flag is required")
			}
			if strings.TrimSpace(code) == "" {
				return errors.New("the --code flag is required")
			}
			resp, err := r.API.VerifyNotificationEmail(cmd.Context(), api.VerifyNotificationEmailRequest{
				EmailAddress:     email,
				VerificationCode: code,
			})
			if err != nil {
				return errors.Wrap(err, "verify notification email")
			}
			return print.NotificationEmailAction(r.OutputFormat, r.Writer, resp)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&email, "email", "", "Email address to verify")
	cmd.Flags().StringVar(&code, "code", "", "Verification code")
	_ = cmd.MarkFlagRequired("email")
	_ = cmd.MarkFlagRequired("code")
	return cmd
}

func (r *Commands) InitNotificationWebhookTest(parent *cobra.Command) *cobra.Command {
	var file string

	cmd := &cobra.Command{
		Use:   "test",
		Short: "Send a test webhook from a JSON file",
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := readNotificationWebhookTestRequest(file)
			if err != nil {
				return err
			}
			resp, err := r.API.TestNotificationWebhook(cmd.Context(), req)
			if err != nil {
				return errors.Wrap(err, "test notification webhook")
			}
			return print.NotificationWebhookTest(r.OutputFormat, r.Writer, resp)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&file, "file", "", "Path to a JSON file containing the webhook test payload")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func readNotificationCreateRequest(path string) (api.CreateNotificationSubscriptionRequest, error) {
	var req api.CreateNotificationSubscriptionRequest
	if err := readJSONFile(path, &req); err != nil {
		return req, err
	}
	if len(req.EventConfigs) == 0 {
		return req, errors.New("eventConfigs must contain at least one event config")
	}
	if strings.TrimSpace(req.EmailAddress) == "" && strings.TrimSpace(req.WebhookURL) == "" {
		return req, errors.New("one of emailAddress or webhookUrl must be set")
	}
	return req, nil
}

func readNotificationUpdateRequest(path string) (api.UpdateNotificationSubscriptionRequest, error) {
	var req api.UpdateNotificationSubscriptionRequest
	if err := readJSONFile(path, &req); err != nil {
		return req, err
	}
	if req.Name == nil && len(req.EventConfigs) == 0 && req.IsEnabled == nil && req.EmailAddress == "" && req.WebhookURL == "" && req.WebhookSecret == "" && req.CustomHeaders == nil {
		return req, errors.New("subscription update file must include at least one field")
	}
	return req, nil
}

func readNotificationWebhookTestRequest(path string) (api.TestNotificationWebhookRequest, error) {
	var req api.TestNotificationWebhookRequest
	if err := readJSONFile(path, &req); err != nil {
		return req, err
	}
	if strings.TrimSpace(req.WebhookURL) == "" {
		return req, errors.New("webhookUrl is required")
	}
	if strings.TrimSpace(req.EventType) == "" {
		return req, errors.New("eventType is required")
	}
	return req, nil
}

func readJSONFile(path string, target interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.Wrap(err, "read file")
	}
	if !json.Valid(data) {
		return errors.New("file is not valid JSON")
	}
	if err := json.Unmarshal(data, target); err != nil {
		return errors.Wrap(err, "unmarshal json")
	}
	return nil
}
