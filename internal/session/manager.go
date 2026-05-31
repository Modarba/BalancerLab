package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)
const CookieName = "LB_SERVER"
type Manager struct {
	sessions map[string]string
	mu       sync.RWMutex
}

var fallbackSessionID uint64

func NewManager() *Manager {
	return &Manager{sessions: make(map[string]string)}
}

func (m *Manager) GetStickyServer(r *http.Request) string {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sessions[cookie.Value]
}

func (m *Manager) SetStickyServer(w http.ResponseWriter, serverName string) string {
	sessionID := generateID()

	m.mu.Lock()
	m.sessions[sessionID] = serverName
	m.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    sessionID,
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	return sessionID
}
func generateID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "sess-" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("sess-%d-%d", time.Now().UnixNano(), atomic.AddUint64(&fallbackSessionID, 1))
}