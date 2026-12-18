package api

import (
	"strconv"

	"github.com/ricsy/gt/pkg/api/response"
	"github.com/ricsy/gt/pkg/util"
)

// Event is an alias for response.Event.
type Event = response.Event

// ListActivityOptions is an alias for response.ListActivityOptions.
type ListActivityOptions = response.ListActivityOptions

// ListRepoEvents lists repository events.
func (c *Client) ListRepoEvents(owner, repo string, opts ListActivityOptions) ([]Event, error) {
	var events []Event
	err := c.doFromEndpointWithQuery(Activity.List, []interface{}{owner, repo}, buildActivityEventsQuery(opts), nil, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListNetworkEvents lists public repository network events.
func (c *Client) ListNetworkEvents(owner, repo string, opts ListActivityOptions) ([]Event, error) {
	var events []Event
	err := c.doFromEndpointWithQuery(Activity.NetworkEvents, []interface{}{owner, repo}, buildActivityEventsQuery(opts), nil, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListOrgEvents lists organization public events.
func (c *Client) ListOrgEvents(org string, opts ListActivityOptions) ([]Event, error) {
	var events []Event
	err := c.doFromEndpointWithQuery(Activity.OrgEvents, []interface{}{org}, buildActivityEventsQuery(opts), nil, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListUserEvents lists user events.
func (c *Client) ListUserEvents(username string, publicOnly bool, opts ListActivityOptions) ([]Event, error) {
	var events []Event
	endpoint := Activity.Events
	if publicOnly {
		endpoint = Activity.PublicEvents
	}
	err := c.doFromEndpointWithQuery(endpoint, []interface{}{username}, buildActivityEventsQuery(opts), nil, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListUserReceivedEvents lists events received by a user.
func (c *Client) ListUserReceivedEvents(username string, publicOnly bool, opts ListActivityOptions) ([]Event, error) {
	var events []Event
	endpoint := Activity.ReceivedEvents
	if publicOnly {
		endpoint = Activity.ReceivedPublicEvents
	}
	err := c.doFromEndpointWithQuery(endpoint, []interface{}{username}, buildActivityEventsQuery(opts), nil, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// ListSubscriptions lists repositories watched by the authenticated user.
func (c *Client) ListSubscriptions(opts ListActivityOptions) ([]Repository, error) {
	var repos []Repository
	err := c.doFromEndpointWithQuery(Activity.Subscriptions, nil, buildActivitySubscriptionsQuery(opts), nil, &repos)
	if err != nil {
		return nil, err
	}
	return repos, nil
}

// ListUserSubscriptions lists repositories watched by a user.
func (c *Client) ListUserSubscriptions(username string, opts ListActivityOptions) ([]Repository, error) {
	var repos []Repository
	err := c.doFromEndpointWithQuery(Activity.Get, []interface{}{username}, buildActivitySubscriptionsQuery(opts), nil, &repos)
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
func (c *Client) ListSubscribers(owner, repo string, opts ListActivityOptions) ([]User, error) {
	return c.listUsersByEndpoint(Activity.Subscribers, []interface{}{owner, repo}, opts.Page, opts.PerPage)
}

func buildActivityEventsQuery(opts ListActivityOptions) string {
	params := paginationParams(opts.Page, opts.PerPage)
	if opts.PrevID > 0 {
		params = append(params, "prev_id", strconv.Itoa(opts.PrevID))
	}
	if opts.Limit > 0 {
		params = append(params, "limit", strconv.Itoa(opts.Limit))
	}
	return util.BuildQuery(params...)
}

func buildActivitySubscriptionsQuery(opts ListActivityOptions) string {
	params := paginationParams(opts.Page, opts.PerPage)
	if opts.Sort != "" {
		params = append(params, "sort", opts.Sort)
	}
	if opts.Direction != "" {
		params = append(params, "direction", opts.Direction)
	}
	if opts.PrevID > 0 {
		params = append(params, "prev_id", strconv.Itoa(opts.PrevID))
	}
	if opts.Limit > 0 {
		params = append(params, "limit", strconv.Itoa(opts.Limit))
	}
	return util.BuildQuery(params...)
}
