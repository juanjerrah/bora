package sources

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// pacer espaça os pedidos a cada servidor. As APIs da Wikimedia pedem um pedido por vez e
// respondem 429 a quem dispara vários juntos.
type pacer struct {
	interval time.Duration

	mu   sync.Mutex
	next map[string]time.Time
}

// wait reserva a próxima vez no servidor e espera por ela.
func (p *pacer) wait(ctx context.Context, host string) error {
	p.mu.Lock()
	at := time.Now()
	if p.next[host].After(at) {
		at = p.next[host]
	}
	p.reserve(host, at.Add(p.interval))
	p.mu.Unlock()

	t := time.NewTimer(time.Until(at))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// pause segura todos os pedidos ao servidor por d.
func (p *pacer) pause(host string, d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if until := time.Now().Add(d); until.After(p.next[host]) {
		p.reserve(host, until)
	}
}

func (p *pacer) reserve(host string, at time.Time) {
	if p.next == nil {
		p.next = map[string]time.Time{}
	}
	p.next[host] = at
}

// busy diz se o servidor pediu calma, e por quanto tempo.
func busy(res *http.Response, fallback time.Duration) (time.Duration, bool) {
	if res.StatusCode != http.StatusTooManyRequests && res.StatusCode != http.StatusServiceUnavailable {
		return 0, false
	}
	if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s >= 0 {
		return min(time.Duration(s)*time.Second, 2*time.Minute), true
	}
	return fallback, true
}
