package api

import (
	"strconv"

	"github.com/ricsy/gt/pkg/api/response"
	"github.com/ricsy/gt/pkg/util"
)

// Event is an alias for response.Event.
type Event = response.Event

// ListEventsOptions is an alias for response.ListEventsOptions.
type ListEventsOptions = response.ListEventsOptions

// ListSubscriptionsOptions is an alias for response.ListSubscriptionsOptions.
type ListSubscriptionsOptions = response.ListSubscriptionsOptions

// ListUserSubscriptionsOptions is an alias for response.ListUserSubscriptionsOptions.
type ListUserSubscriptionsOptions = response.ListUserSubscriptionsOptions

// ListSubscribersOptions is an alias for response.ListSubscribersOptions.
type ListSubscribersOptions = response.ListSubscribersOptions

// ListRepoEvents lists repository events.
func (c *Client) ListRepoEvents(owner, repo string, opts ListEventsOptions) ([]Event, error) {
	var events []Event
	err := c.DoFromEndpoint(Activity.List, []interface{}{owner, repo}, opts, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListNetworkEvents lists public repository network events.
func (c *Client) ListNetworkEvents(owner, repo string, opts ListEventsOptions) ([]Event, error) {
	var events []Event
	err := c.DoFromEndpoint(Activity.NetworkEvents, []interface{}{owner, repo}, opts, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListOrgEvents lists organization public events.
func (c *Client) ListOrgEvents(org string, opts ListEventsOptions) ([]Event, error) {
	var events []Event
	err := c.DoFromEndpoint(Activity.OrgEvents, []interface{}{org}, opts, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListUserEvents lists user events.
func (c *Client) ListUserEvents(username string, publicOnly bool, opts ListEventsOptions) ([]Event, error) {
	var events []Event
	endpoint := Activity.Events
	if publicOnly {
		endpoint = Activity.PublicEvents
	}
	err := c.DoFromEndpoint(endpoint, []interface{}{username}, opts, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListUserReceivedEvents lists events received by a user.
func (c *Client) ListUserReceivedEvents(username string, publicOnly bool, opts ListEventsOptions) ([]Event, error) {
	var events []Event
	endpoint := Activity.ReceivedEvents
	if publicOnly {
		endpoint = Activity.ReceivedPublicEvents
	}
	err := c.DoFromEndpoint(endpoint, []interface{}{username}, opts, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListSubscriptions lists repositories watched by the authenticated user.
func (c *Client) ListSubscriptions(opts ListSubscriptionsOptions) ([]Repository, error) {
	var repos []Repository
	err := c.DoFromEndpoint(Activity.Subscriptions, nil, opts, &repos)
	if err != nil {
		return nil, err
	}
	return repos, nil
}

// ListUserSubscriptions lists repositories watched by a user.
func (c *Client) ListUserSubscriptions(username string, opts ListUserSubscriptionsOptions) ([]Repository, error) {
	var repos []Repository
	err := c.DoFromEndpoint(Activity.Get, []interface{}{username}, opts, &repos)
	if err != nil {
		return nil, err
	}
	return repos, nil
}

// CheckSubscription checks whether the authenticated user watches a repository.
func (c *Client) CheckSubscription(owner, repo string) error {
	return c.DoFromEndpoint(Activity.Subscription, []interface{}{owner, repo}, nil, nil)
}

// WatchRepo watches a repository.
func (c *Client) WatchRepo(owner, repo string) error {
	req := map[string]string{"watch_type": "watching"}
	return c.DoFromEndpoint(Activity.StarPut, []interface{}{owner, repo}, req, nil)
}

// UnwatchRepo unwatches a repository.
func (c *Client) UnwatchRepo(owner, repo string) error {
	return c.DoFromEndpoint(Activity.StarDel, []interface{}{owner, repo}, nil, nil)
}

// ListSubscribers lists users watching a repository.
func (c *Client) ListSubscribers(owner, repo string, opts ListSubscribersOptions) ([]User, error) {
	var users []User
	err := c.DoFromEndpoint(Activity.Subscribers, []interface{}{owner, repo}, opts, &users)
	if err != nil {
		return nil, err
	}
	return users, nil
}

// ListRepoNotificationsOptions is an alias for response.ListRepoNotificationsOptions
type ListRepoNotificationsOptions = response.ListRepoNotificationsOptions

// ListNotificationsOptions is an alias for response.ListNotificationsOptions
type ListNotificationsOptions = response.ListNotificationsOptions

// ListMessagesOptions is an alias for response.ListMessagesOptions
type ListMessagesOptions = response.ListMessagesOptions

// MarkNotificationsReadOptions is an alias for response.MarkNotificationsReadOptions
type MarkNotificationsReadOptions = response.MarkNotificationsReadOptions

// MarkMessagesReadOptions is an alias for response.MarkMessagesReadOptions
type MarkMessagesReadOptions = response.MarkMessagesReadOptions

// CreateMessageOptions is an alias for response.CreateMessageOptions
type CreateMessageOptions = response.CreateMessageOptions

// ListRepoNotifications lists notifications for a repo
func (c *Client) ListRepoNotifications(owner, repo string, opts response.ListRepoNotificationsOptions) (*response.UserNotificationList, error) {
	var result response.UserNotificationList
	err := c.DoFromEndpoint(RepoNotifications.List, []interface{}{owner, repo}, opts, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkRepoNotificationsRead marks repo notifications as read
func (c *Client) MarkRepoNotificationsRead(owner, repo string, opts response.MarkNotificationsReadOptions) error {
	return c.DoFromEndpoint(RepoNotifications.Update, []interface{}{owner, repo}, opts, nil)
}

// ListNotifications lists all notifications for the user
func (c *Client) ListNotifications(opts response.ListNotificationsOptions) (*response.UserNotificationList, error) {
	var result response.UserNotificationList
	err := c.DoFromEndpoint(NotificationThreads.List, nil, opts, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkAllNotificationsRead marks all notifications as read
func (c *Client) MarkAllNotificationsRead(opts response.MarkNotificationsReadOptions) error {
	return c.DoFromEndpoint(NotificationThreads.Update, nil, opts, nil)
}

// GetNotification gets a single notification
func (c *Client) GetNotification(id string) (*response.UserNotification, error) {
	var result response.UserNotification
	err := c.DoFromEndpoint(NotificationThreads.Get, []interface{}{id}, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkNotificationRead marks a single notification as read
func (c *Client) MarkNotificationRead(id string) error {
	return c.DoFromEndpoint(NotificationThreads.Patch, []interface{}{id}, nil, nil)
}

// GetNotificationCount gets notification count
func (c *Client) GetNotificationCount(unread *bool) (*response.UserNotificationCount, error) {
	var result response.UserNotificationCount
	query := ""
	if unread != nil {
		query = util.BuildQuery("unread", strconv.FormatBool(*unread))
	}
	err := c.doFromEndpointWithQuery(NotificationCount.Get, nil, query, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ListMessages lists messages for the user
func (c *Client) ListMessages(opts response.ListMessagesOptions) (*response.UserMessageList, error) {
	var result response.UserMessageList
	err := c.DoFromEndpoint(Messages.List, nil, opts, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateMessage creates a new message
func (c *Client) CreateMessage(opts response.CreateMessageOptions) (*response.UserMessage, error) {
	var result response.UserMessage
	err := c.DoFromEndpoint(Messages.Create, nil, opts, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkAllMessagesRead marks all or selected messages as read
func (c *Client) MarkAllMessagesRead(opts response.MarkMessagesReadOptions) error {
	return c.DoFromEndpoint(Messages.Update, nil, opts, nil)
}

// GetMessage gets a single message
func (c *Client) GetMessage(id string) (*response.UserMessage, error) {
	var result response.UserMessage
	err := c.DoFromEndpoint(Messages.Get, []interface{}{id}, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkMessageRead marks a message as read
func (c *Client) MarkMessageRead(id string) error {
	return c.DoFromEndpoint(Messages.Patch, []interface{}{id}, nil, nil)
}
