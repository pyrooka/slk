package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gammons/slk/internal/core"
	"github.com/gammons/slk/internal/ids"
	"github.com/gammons/slk/internal/ui/messages"
	"github.com/gammons/slk/internal/ui/sidebar"
)

type muteCall struct {
	team, channel string
	muted         bool
}

// muteApp is an App in normal mode on T1/C1 with the messages pane
// focused. The sidebar holds #general (C1, muted as given) and the DM
// alice (D1); SetMuted calls are recorded and answered with err.
func muteApp(t *testing.T, c1Muted bool, err error) (*App, *[]muteCall) {
	t.Helper()
	a := newTestApp(t, withActiveTeam("T1"), withActiveChannel("C1"), withMode(ModeNormal),
		withChannels(
			sidebar.ChannelItem{ID: "C1", Name: "general", Type: "channel", IsMuted: c1Muted},
			sidebar.ChannelItem{ID: "D1", Name: "alice", Type: "dm"},
		))
	a.focusedPanel = PanelMessages
	calls := &[]muteCall{}
	fns := channelFuncsForTest(a)
	fns.SetMuted = func(teamID ids.TeamID, channelID ids.ChannelID, muted bool) core.Cmd {
		*calls = append(*calls, muteCall{string(teamID), string(channelID), muted})
		return func() core.Msg { return ChannelMuteSetMsg{ChannelID: string(channelID), Muted: muted, Err: err} }
	}
	fns.Lookup = func(id ids.ChannelID) (string, string, bool) {
		switch id {
		case "C1":
			return "general", "channel", true
		case "D1":
			return "alice", "dm", true
		}
		return "", "", false
	}
	setChannelFuncsForTest(a, fns)
	return a, calls
}

// pressM presses M through the real Update chain, applies the answer,
// and returns the toast it left.
func pressM(t *testing.T, a *App) string {
	t.Helper()
	_, cmd := a.Update(keyPress('M'))
	for _, m := range deliveredMsgs[ChannelMuteSetMsg](t, cmd) {
		a.Update(m)
	}
	return statusbarText(a)
}

// M flips the open conversation's mute state as the sidebar shows it.
func TestToggleMute_FlipsTheOpenConversation(t *testing.T) {
	for _, tc := range []struct {
		muted bool
		toast string
	}{{false, "Muted #general"}, {true, "Unmuted #general"}} {
		a, calls := muteApp(t, tc.muted, nil)
		toast := pressM(t, a)
		if len(*calls) != 1 || (*calls)[0] != (muteCall{"T1", "C1", !tc.muted}) {
			t.Fatalf("muted=%v: SetMuted calls = %+v; want one {T1 C1 %v}", tc.muted, *calls, !tc.muted)
		}
		if !strings.Contains(toast, tc.toast) {
			t.Fatalf("muted=%v: statusbar = %q; want %q", tc.muted, toast, tc.toast)
		}
	}
}

// With the sidebar focused, M acts on the highlighted row, and a DM is
// named without the channel glyph.
func TestToggleMute_SidebarRowAndDMLabel(t *testing.T) {
	a, calls := muteApp(t, false, nil)
	a.focusedPanel = PanelSidebar
	a.sidebar.SelectByID("D1")
	toast := pressM(t, a)
	if len(*calls) != 1 || (*calls)[0] != (muteCall{"T1", "D1", true}) {
		t.Fatalf("SetMuted calls = %+v; want one {T1 D1 true}", *calls)
	}
	// The status bar's own "#" for the channel is always there; the
	// toast must not put one before the DM's name.
	if !strings.Contains(toast, "Muted alice") || strings.Contains(toast, "#alice") {
		t.Fatalf("statusbar = %q; want \"Muted alice\", not #alice", toast)
	}
}

func TestToggleMute_RefusalToasts(t *testing.T) {
	a, _ := muteApp(t, false, errors.New("channel_not_found"))
	if got := pressM(t, a); !strings.Contains(got, "Could not mute #general") || !strings.Contains(got, "channel_not_found") {
		t.Fatalf("statusbar = %q; want the refusal toast", got)
	}
}

// A conversation with no sidebar row has no known mute state: no call.
func TestToggleMute_NotInSidebar(t *testing.T) {
	a, calls := muteApp(t, false, nil)
	a.activeChannelID = "C9"
	a.Update(keyPress('M'))
	if got := statusbarText(a); len(*calls) != 0 || !strings.Contains(got, "sidebar") {
		t.Fatalf("calls = %+v, statusbar = %q; want no call and a toast", *calls, got)
	}
}

// The header marks a muted channel left of the star, once Slack's mute
// echo swaps the sidebar rows; the star keeps its clickable columns and
// every frame row keeps the terminal's width.
func TestHeaderMuteMark_FollowsTheSidebarRow(t *testing.T) {
	a, starCalls := starApp(t)
	mark := messages.MutedMark + " ☆"
	if strings.Contains(a.View().Content, mark) {
		t.Fatal("precondition: an unmuted channel shows no mute mark")
	}

	a.SetChannels([]sidebar.ChannelItem{{ID: "C1", Name: "general", Type: "channel", IsMuted: true}})
	frame := a.View().Content
	if !strings.Contains(frame, mark) {
		t.Fatalf("the header does not show %q for a muted channel", mark)
	}
	for i, row := range strings.Split(frame, "\n") {
		if w := ansi.StringWidth(row); w != 120 {
			t.Fatalf("row %d is %d cells wide, want 120: %q", i, w, row)
		}
	}
	a.Update(tea.MouseClickMsg{X: headerStarX(a), Y: 1, Button: tea.MouseLeft})
	if len(*starCalls) != 1 {
		t.Fatalf("SetStarred calls = %v; the star must stay clickable beside the mute mark", *starCalls)
	}

	a.SetChannels([]sidebar.ChannelItem{{ID: "C1", Name: "general", Type: "channel"}})
	if strings.Contains(a.View().Content, mark) {
		t.Fatal("the mute mark stayed after unmuting")
	}
}
