package slackclient

import (
	"context"
	"net/url"
	"strconv"

	"github.com/gammons/slk/internal/debuglog"
)

// SetChannelMuted mutes or unmutes channelID for the authenticated user,
// the per-channel notification pref the web client's "Mute channel"
// writes (users.prefs.setNotifications, undocumented). Slack then sends
// a pref_change for all_notifications_prefs, which updates MuteStore
// (OnPrefChange); callers keep no mute state of their own.
//
// shortcut: request shape from memory, not a scrubbed web-client capture;
// record one into testdata/ and pin it with assertFormMatchesCapture.
func (c *Client) SetChannelMuted(ctx context.Context, channelID string, muted bool) error {
	debuglog.General("users.prefs.setNotifications: channel=%s muted=%v", channelID, muted)
	raw, err := c.postForm(ctx, "users.prefs.setNotifications", url.Values{
		"name":       {"muted"},
		"value":      {strconv.FormatBool(muted)},
		"channel_id": {channelID},
		"global":     {"false"},
	})
	if err != nil {
		return err
	}
	return parseOKResponse("users.prefs.setNotifications", raw)
}
