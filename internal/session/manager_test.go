package session

import (
	"net/http/httptest"
	"testing"
)

func TestStickySessionRoundTrip(t *testing.T) {
	manager := NewManager()
	recorder := httptest.NewRecorder()

	sessionID := manager.SetStickyServer(recorder, "server-2")
	if sessionID == "" {
		t.Fatal("session id is empty")
	}

	req := httptest.NewRequest("GET", "/", nil)
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies len = %d, want 1", len(cookies))
	}
	req.AddCookie(cookies[0])

	if got := manager.GetStickyServer(req); got != "server-2" {
		t.Fatalf("sticky server = %q, want server-2", got)
	}
}
