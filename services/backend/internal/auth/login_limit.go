package auth

import (
	"sync"
	"time"
)

const (
	loginMaxFailures = 10
	loginWindow      = time.Minute
)

// loginLimiter trava a adivinhacao da senha do painel. O limite e global, e
// nao por IP: o painel tem um unico administrador e o X-Forwarded-For pode ser
// forjado por quem faz o pedido. As sessoes ja abertas nao sao afetadas.
type loginLimiter struct {
	mu       sync.Mutex
	started  time.Time
	attempts int
}

// reserve conta a tentativa antes de conferir a senha, para pedidos
// simultaneos nao passarem do limite. Devolve quanto falta esperar se recusar.
func (l *loginLimiter) reserve(now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.started) >= loginWindow {
		l.started, l.attempts = now, 0
	}
	if l.attempts >= loginMaxFailures {
		return loginWindow - now.Sub(l.started), false
	}
	l.attempts++
	return 0, true
}

// reset limpa a contagem depois de um login correto.
func (l *loginLimiter) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.attempts = 0
}
