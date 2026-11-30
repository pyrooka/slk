package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/gammons/slk/internal/core"
	"github.com/gammons/slk/internal/ids"
)

type muteCall struct {
	team, channel string
	muted         bool
}

func muteSlashApp(t *testing.T, err error) (*App, *[]muteCall) {
	t.Helper()
	a, _ := slashApp(t, nil)
	calls := &[]muteCall{}
	fns := channelFuncsForTest(a)
	fns.SetMuted = func(teamID ids.TeamID, channelID ids.ChannelID, muted bool) core.Cmd {
		*calls = append(*calls, muteCall{string(teamID), string(channelID), muted})
		return func() core.Msg { return ChannelMuteSetMsg{ChannelID: string(channelID), Muted: muted, Err: err} }
	}
	// C1 is a channel and D1 a DM, so the toast's label can be checked.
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

// muteToast runs the typed command through Enter and applies its answer,
// returning the toast it left.
func muteToast(t *testing.T, a *App) string {
	t.Helper()
	for _, m := range deliveredMsgs[ChannelMuteSetMsg](t, pressEnter(a)) {
		a.Update(m)
	}
	return statusbarText(a)
}

// /mute and /unmute run SetMuted for the composer's conversation in the
// workspace on screen, and toast the outcome.
func TestSlashMute_SendsAndToasts(t *testing.T) {
	a, calls := muteSlashApp(t, nil)
	a.compose.SetValue("/mute")
	toast := muteToast(t, a)
	if len(*calls) != 1 || (*calls)[0] != (muteCall{"T1", "C1", true}) {
		t.Fatalf("SetMuted calls = %+v; want one {T1 C1 true}", *calls)
	}
	if !strings.Contains(toast, "Muted #general") {
		t.Fatalf("statusbar = %q; want \"Muted #general\"", toast)
	}

	a.SetMode(ModeInsert)
	a.focusedPanel = PanelMessages
	a.compose.SetValue("/unmute")
	deliveredMsgs[ChannelMuteSetMsg](t, pressEnter(a))
	if len(*calls) != 2 || (*calls)[1].muted {
		t.Fatalf("SetMuted calls = %+v; want a second false", *calls)
	}
}

func TestSlashMute_RefusalToasts(t *testing.T) {
	a, _ := muteSlashApp(t, errors.New("channel_not_found"))
	a.compose.SetValue("/mute")
	if got := muteToast(t, a); !strings.Contains(got, "Could not mute #general") || !strings.Contains(got, "channel_not_found") {
		t.Fatalf("statusbar = %q; want the refusal toast", got)
	}
}

// A DM is named without the channel glyph.
func TestSlashMute_DMToastHasNoHash(t *testing.T) {
	a, calls := muteSlashApp(t, nil)
	a.activeChannelID = "D1"
	a.compose.SetDraftContext("T1", "D1", "")
	a.compose.SetValue("/mute")
	toast := muteToast(t, a)
	if len(*calls) != 1 || (*calls)[0].channel != "D1" {
		t.Fatalf("SetMuted calls = %+v; want one for D1", *calls)
	}
	if !strings.Contains(toast, "Muted alice") || strings.Contains(toast, "#alice") {
		t.Fatalf("statusbar = %q; want \"Muted alice\", not #alice", toast)
	}
}

// A thread composer mutes the thread's channel: mute is per conversation.
func TestSlashMute_ThreadComposerMutesChannel(t *testing.T) {
	a, calls := muteSlashApp(t, nil)
	showThread(t, a)
	a.threadCompose.SetValue("/mute")
	_ = muteToast(t, a)
	if len(*calls) != 1 || (*calls)[0] != (muteCall{"T1", "C1", true}) {
		t.Fatalf("SetMuted calls = %+v; want one {T1 C1 true}", *calls)
	}
}
