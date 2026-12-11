package handlers

import (
	"sync"
	"time"

	"github.com/wojtek534/linkwy/app/ent"
)

type failureWindow struct {
	count int
	at    time.Time
}

func (w failureWindow) wait(now time.Time) time.Duration {
	if w.count < 5 {
		return 0
	}
	// Wait one second after the fifth failure, doubling to a five-minute ceiling.
	delay := min(5*time.Minute, time.Second<<min(w.count-5, 9))
	return max(0, w.at.Add(delay).Sub(now))
}

func accountDelayed(owner *ent.User, now time.Time) bool {
	return owner.FailedSignIns >= 100 || (owner.LastFailedSignInAt != nil && (failureWindow{owner.FailedSignIns, *owner.LastFailedSignInAt}).wait(now) > 0)
}

// sourceFailures counts each sender's failed sign-ins for 15 minutes from the last. A success clears nothing:
// one sender may stand for many people behind a proxy, and an account of one's own must not buy more guesses
// at another's (decision 17).
type sourceFailures struct {
	mu    sync.Mutex
	byIP  map[string]failureWindow
	sweep time.Time
}

func (s *sourceFailures) allowed(ip string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !now.Before(s.sweep) {
		for key, w := range s.byIP {
			if !now.Before(w.at.Add(15 * time.Minute)) {
				delete(s.byIP, key)
			}
		}
		s.sweep = now.Add(time.Minute)
	}
	w, ok := s.byIP[ip]
	if !ok {
		return len(s.byIP) < 8192
	}
	if !now.Before(w.at.Add(15 * time.Minute)) {
		delete(s.byIP, ip)
		return true
	}
	return w.count < 100 && w.wait(now) == 0
}

func (s *sourceFailures) retrySeconds(ip string, now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.byIP[ip]
	wait := w.wait(now)
	if w.count >= 100 {
		wait = max(0, w.at.Add(15*time.Minute).Sub(now))
	}
	return int((wait + time.Second - 1) / time.Second)
}

func (s *sourceFailures) fail(ip string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.byIP[ip]
	if w.count == 0 && len(s.byIP) >= 8192 {
		return
	}
	s.byIP[ip] = failureWindow{min(w.count+1, 100), now}
}

func (h *Auth) failed(x *authExchange, reply authReply) (authReply, error) {
	h.sources.fail(x.ip, x.now)
	if x.owner != nil && x.owner.IsActive && !accountDelayed(x.owner, x.now) {
		if err := x.client.User.UpdateOneID(x.owner.ID).AddFailedSignIns(1).SetLastFailedSignInAt(x.now).Exec(x.ctx); err != nil {
			return authReply{}, err
		}
	}
	return reply, nil
}
