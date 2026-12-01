package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gammons/slk/internal/core"
	"github.com/gammons/slk/internal/ids"
)

// toggleMute is M in normal mode: it mutes the conversation if it is
// unmuted, and unmutes it if it is muted. The conversation is the
// highlighted sidebar row when the sidebar has focus, else the open
// one. The state comes from the sidebar row; nothing is changed
// locally, since Slack's pref_change echo updates MuteStore and the
// sidebar (OnPrefChange in cmd/slk).
func (a *App) toggleMute() tea.Cmd {
	chID := a.activeChannelID
	if a.focusedPanel == PanelSidebar && a.sidebarVisible {
		if item, ok := a.sidebar.SelectedItem(); ok {
			chID = item.ID
		}
	}
	if chID == "" {
		return toastWithClear(a, "No conversation to mute", 3*time.Second)
	}
	muted, ok := a.sidebar.IsItemMuted(chID)
	if !ok {
		return toastWithClear(a, "Only conversations in the sidebar can be muted", 3*time.Second)
	}
	name := a.draftLabel(core.DraftKey{ChannelID: chID}) // "#" only for channels
	inner := teaCmd(a.channels.SetMuted(ids.TeamID(a.activeTeamID), ids.ChannelID(chID), !muted))
	if inner == nil {
		return toastWithClear(a, "Muting isn't available", 3*time.Second)
	}
	return func() tea.Msg {
		msg, ok := inner().(ChannelMuteSetMsg)
		if !ok {
			return nil
		}
		msg.Name = name
		return msg
	}
}
