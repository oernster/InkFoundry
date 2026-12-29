package window

import "context"

// This file lets the tablet sleep when nobody is there.

// rested is the key of a page nobody touched for long.
const rested = "rested"

type resting struct {
	over chan struct{}
	stop context.CancelFunc
}

// rest watches that somebody is there while a tablet is held awake: an open connection keeps it
// from sleeping, which costs its battery.
func (s *Session) rest(ctx context.Context) resting {
	ctx, stop := context.WithCancel(ctx)
	r := resting{over: make(chan struct{}), stop: stop}
	if s.link == nil {
		return r
	}
	before := s.touches()
	go func() {
		for s.Idle(ctx) == nil {
			now := s.touches()
			if now == before {
				close(r.over)
				return
			}
			before = now
		}
	}()
	return r
}

func (s *Session) touches() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.touched
}

func (s *Session) asleep(ctx context.Context) screen {
	s.drop()
	return s.offer(ctx, Scene{
		Screen: screenPlain, Title: "The tablet may sleep now",
		Lead: "Nothing happened here for a while, so InkFoundry closed the connection to spare the tablet's battery.",
	}, s.quit(), way{goAhead("on", "Go on"), s.opening})
}
