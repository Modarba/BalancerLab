package lb

import "log"

type JoinIdleQueue struct {
	idleQueue chan *Server
}

func NewJIQ(capacity int) *JoinIdleQueue {
	return &JoinIdleQueue{idleQueue: make(chan *Server, capacity)}
}

func (jiq *JoinIdleQueue) RegisterIdle(s *Server) {
	if s == nil {
		return
	}
	select {
	case jiq.idleQueue <- s:
		log.Printf("[JIQ] Server %s registered as IDLE", s.Name)
	default:
	}
}

func (jiq *JoinIdleQueue) Select() *Server {
	for {
		select {
		case s := <-jiq.idleQueue:
			if s != nil && s.IsHealthy() {
				return s
			}
		default:
			return nil
		}
	}
}

func (jiq *JoinIdleQueue) QueueSize() int { return len(jiq.idleQueue) }
func (jiq *JoinIdleQueue) Name() string   { return "Join-Idle-Queue (JIQ)" }
