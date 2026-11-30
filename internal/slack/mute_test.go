package slackclient

import (
	"context"
	"net/http"
	"testing"
)

func TestSetChannelMuted_PostsForm(t *testing.T) {
	for _, muted := range []bool{true, false} {
		c, got, _ := deleteAttachmentServer(t, http.StatusOK, `{"ok":true}`)
		if err := c.SetChannelMuted(context.Background(), "C1", muted); err != nil {
			t.Fatalf("SetChannelMuted(%v): %v", muted, err)
		}
		if got.URL.Path != "/api/users.prefs.setNotifications" {
			t.Errorf("path = %q", got.URL.Path)
		}
		want := map[string]string{"name": "muted", "channel_id": "C1", "global": "false", "value": "false"}
		if muted {
			want["value"] = "true"
		}
		for field, v := range want {
			if g := got.PostForm.Get(field); g != v {
				t.Errorf("muted=%v: form %s = %q, want %q", muted, field, g, v)
			}
		}
	}
}

func TestSetChannelMuted_Refusal(t *testing.T) {
	c, _, _ := deleteAttachmentServer(t, http.StatusOK, `{"ok":false,"error":"channel_not_found"}`)
	if err := c.SetChannelMuted(context.Background(), "C1", true); err == nil {
		t.Fatal("want an error for ok:false")
	}
}
