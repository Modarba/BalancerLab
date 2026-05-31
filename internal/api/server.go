package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go-app/internal/cache"
	"go-app/internal/lb"
	"go-app/internal/messaging"
	"go-app/internal/session"
)

type App struct {
	servers []*lb.Server
	cache   *cache.Store
	queue   *messaging.Queue
	session *session.Manager

	rr       *lb.RoundRobin
	lc       *lb.LeastConnections
	p2c      *lb.PowerOfTwoChoices
	wrr      *lb.WeightedRoundRobin
	adaptive *lb.AdaptiveLB
	hash     *lb.ConsistentHash
	jiq      *lb.JoinIdleQueue

	mu            sync.Mutex
	lastMessages  []messaging.Message
	fetchedValues map[string]int
}

type serverView struct {
	Name           string  `json:"name"`
	URL            string  `json:"url"`
	Weight         int     `json:"weight"`
	Healthy        bool    `json:"healthy"`
	ActiveConns    int64   `json:"active_conns"`
	TotalRequests  int64   `json:"total_requests"`
	FailedRequests int64   `json:"failed_requests"`
	ResponseTimeMs int64   `json:"response_time_ms"`
	CPUPct         float64 `json:"cpu_pct"`
	MemoryPct      float64 `json:"memory_pct"`
	ErrorRate      float64 `json:"error_rate"`
}

func NewApp() *App {
	app := &App{
		servers: []*lb.Server{
			lb.NewServer("server-1", "http://localhost:8081", 4),
			lb.NewServer("server-2", "http://localhost:8082", 2),
			lb.NewServer("server-3", "http://localhost:8083", 1),
		},
		cache:         cache.NewStore(),
		queue:         messaging.NewQueue("events", 32),
		session:       session.NewManager(),
		rr:            lb.NewRoundRobin(),
		lc:            lb.NewLeastConnections(),
		p2c:           lb.NewP2C(),
		wrr:           lb.NewWeightedRoundRobin(),
		adaptive:      lb.NewAdaptiveLB(),
		hash:          lb.NewConsistentHash(),
		jiq:           lb.NewJIQ(16),
		fetchedValues: make(map[string]int),
	}

	app.servers[1].IncrementConns()
	app.servers[1].IncrementConns()
	app.servers[2].SetHealthy(false)
	app.hash.Rebuild(app.servers)
	app.jiq.RegisterIdle(app.servers[0])

	app.queue.Subscribe(func(msg messaging.Message) error {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.lastMessages = append(app.lastMessages, msg)
		if len(app.lastMessages) > 20 {
			app.lastMessages = app.lastMessages[len(app.lastMessages)-20:]
		}
		return nil
	})

	return app
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/health", a.handleHealth)
	mux.HandleFunc("/servers", a.handleServers)
	mux.HandleFunc("/servers/health", a.handleSetServerHealth)
	mux.HandleFunc("/servers/metrics", a.handleSetServerMetrics)
	mux.HandleFunc("/lb/select", a.handleLBSelect)
	mux.HandleFunc("/jiq/register", a.handleJIQRegister)
	mux.HandleFunc("/jiq/select", a.handleJIQSelect)
	mux.HandleFunc("/cache", a.handleCache)
	mux.HandleFunc("/queue", a.handleQueue)
	mux.HandleFunc("/queue/pending", a.handleQueuePending)
	mux.HandleFunc("/session/set", a.handleSessionSet)
	mux.HandleFunc("/session/get", a.handleSessionGet)
	return mux
}

func (a *App) Close() {
	a.queue.Close()
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Distributed Go demo API is running",
		"endpoints": []string{
			"GET /health",
			"GET /servers",
			"POST /servers/health?name=server-3&healthy=true",
			"POST /servers/metrics?name=server-2&cpu=97&memory=70&errors=20",
			"GET /lb/select?strategy=round_robin",
			"GET /lb/select?strategy=consistent_hash&user_id=user-42",
			"POST /jiq/register?name=server-1",
			"GET /jiq/select",
			"GET /cache?key=config",
			"DELETE /cache?key=config",
			"POST /queue",
			"GET /queue/pending",
			"GET /session/set?server=server-1",
			"GET /session/get",
		},
	})
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleServers(w http.ResponseWriter, r *http.Request) {
	views := make([]serverView, 0, len(a.servers))
	for _, server := range a.servers {
		views = append(views, viewServer(server))
	}
	writeJSON(w, http.StatusOK, views)
}

func (a *App) handleSetServerHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	server, err := a.serverFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	healthy, err := strconv.ParseBool(r.URL.Query().Get("healthy"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "healthy must be true or false")
		return
	}

	server.SetHealthy(healthy)
	a.hash.Rebuild(a.servers)
	writeJSON(w, http.StatusOK, viewServer(server))
}

func (a *App) handleSetServerMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	server, err := a.serverFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	query := r.URL.Query()
	cpu, err := parseFloat(query.Get("cpu"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "cpu must be a number")
		return
	}
	memory, err := parseFloat(query.Get("memory"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "memory must be a number")
		return
	}
	errorsPct, err := parseFloat(query.Get("errors"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "errors must be a number")
		return
	}

	server.UpdateResourceMetrics(cpu, memory, errorsPct)
	if responseMs := query.Get("response_ms"); responseMs != "" {
		ms, err := strconv.ParseInt(responseMs, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "response_ms must be an integer")
			return
		}
		server.RecordResponse(time.Duration(ms)*time.Millisecond, errorsPct > 0)
	}

	if cpu > 95 || errorsPct > 15 {
		server.SetHealthy(false)
		a.hash.Rebuild(a.servers)
	}

	writeJSON(w, http.StatusOK, viewServer(server))
}

func (a *App) handleLBSelect(w http.ResponseWriter, r *http.Request) {
	strategy := strings.ToLower(r.URL.Query().Get("strategy"))
	if strategy == "" {
		strategy = "round_robin"
	}

	selected, strategyName, err := a.selectServer(strategy, r.URL.Query().Get("user_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if selected == nil {
		writeError(w, http.StatusServiceUnavailable, "no server is available")
		return
	}

	start := time.Now()
	selected.IncrementConns()
	time.Sleep(5 * time.Millisecond)
	selected.DecrementConns()
	selected.RecordResponse(time.Since(start), false)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"strategy": strategyName,
		"selected": viewServer(selected),
	})
}

func (a *App) handleJIQRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	server, err := a.serverFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	a.jiq.RegisterIdle(server)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"registered": server.Name,
		"queue_size": a.jiq.QueueSize(),
	})
}

func (a *App) handleJIQSelect(w http.ResponseWriter, r *http.Request) {
	selected := a.jiq.Select()
	if selected == nil {
		writeError(w, http.StatusServiceUnavailable, "no idle servers are currently registered")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"strategy":   a.jiq.Name(),
		"selected":   viewServer(selected),
		"queue_size": a.jiq.QueueSize(),
	})
}

func (a *App) handleCache(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		key = "config"
	}

	if r.Method == http.MethodDelete {
		a.cache.Invalidate(key)
		writeJSON(w, http.StatusOK, map[string]string{"invalidated": key})
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET or DELETE")
		return
	}

	value, err := a.cache.GetOrFetch(key, time.Minute, func() (interface{}, error) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.fetchedValues[key]++
		return fmt.Sprintf("source-value-%s-%d", key, a.fetchedValues[key]), nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"key":   key,
		"value": value,
		"ttl":   "1m",
	})
}

func (a *App) handleQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		a.mu.Lock()
		defer a.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"last_messages": a.lastMessages,
		})
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use GET or POST")
		return
	}

	var payload struct {
		Body interface{} `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "body must be valid JSON, example: {\"body\":\"order-created\"}")
		return
	}

	if err := a.queue.Publish(payload.Body); err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]interface{}{
		"published": true,
		"pending":   a.queue.Pending(),
	})
}

func (a *App) handleQueuePending(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"name":    a.queue.Name(),
		"pending": a.queue.Pending(),
	})
}

func (a *App) handleSessionSet(w http.ResponseWriter, r *http.Request) {
	serverName := r.URL.Query().Get("server")
	if serverName == "" {
		serverName = "server-1"
	}
	if _, err := a.findServer(serverName); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	sessionID := a.session.SetStickyServer(w, serverName)
	writeJSON(w, http.StatusOK, map[string]string{
		"session_id": sessionID,
		"server":     serverName,
	})
}

func (a *App) handleSessionGet(w http.ResponseWriter, r *http.Request) {
	serverName := a.session.GetStickyServer(r)
	if serverName == "" {
		writeError(w, http.StatusNotFound, "no sticky session cookie was found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"server": serverName})
}

func (a *App) selectServer(strategy, userID string) (*lb.Server, string, error) {
	switch strategy {
	case "round_robin", "rr":
		return a.rr.Select(a.servers), a.rr.Name(), nil
	case "least_connections", "least-connections", "lc":
		return a.lc.Select(a.servers), a.lc.Name(), nil
	case "p2c", "power_of_two":
		return a.p2c.Select(a.servers), a.p2c.Name(), nil
	case "weighted", "weighted_round_robin", "wrr":
		return a.wrr.Select(a.servers), a.wrr.Name(), nil
	case "adaptive":
		return a.adaptive.Select(a.servers), a.adaptive.Name(), nil
	case "consistent_hash", "hash":
		if userID == "" {
			userID = "user-42"
		}
		return a.hash.Select(userID), a.hash.Name(), nil
	default:
		return nil, "", fmt.Errorf("unknown strategy %q", strategy)
	}
}

func (a *App) serverFromRequest(r *http.Request) (*lb.Server, error) {
	name := r.URL.Query().Get("name")
	if name == "" {
		return nil, errors.New("name query parameter is required")
	}
	return a.findServer(name)
}

func (a *App) findServer(name string) (*lb.Server, error) {
	for _, server := range a.servers {
		if server.Name == name {
			return server, nil
		}
	}
	return nil, fmt.Errorf("server %q was not found", name)
}

func viewServer(server *lb.Server) serverView {
	metrics := server.Metrics()
	return serverView{
		Name:           server.Name,
		URL:            server.URL.String(),
		Weight:         server.Weight,
		Healthy:        server.IsHealthy(),
		ActiveConns:    atomic.LoadInt64(&server.ActiveConns),
		TotalRequests:  atomic.LoadInt64(&server.TotalRequests),
		FailedRequests: atomic.LoadInt64(&server.FailedRequests),
		ResponseTimeMs: metrics.ResponseTimeMs,
		CPUPct:         metrics.CPUPct,
		MemoryPct:      metrics.MemoryPct,
		ErrorRate:      metrics.ErrorRate,
	}
}

func parseFloat(value string, fallback float64) (float64, error) {
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseFloat(value, 64)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
