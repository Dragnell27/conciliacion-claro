package auth

import (
	"sync"
	"time"
)

// Limiter cuenta eventos por clave en una ventana deslizante, en memoria.
// Alcanza para un solo proceso; con varias réplicas habría que moverlo a la base.
type Limiter struct {
	mu      sync.Mutex
	max     int
	ventana time.Duration
	eventos map[string][]time.Time
}

// NewLimiter permite hasta max eventos por clave dentro de la ventana.
func NewLimiter(max int, ventana time.Duration) *Limiter {
	return &Limiter{max: max, ventana: ventana, eventos: map[string][]time.Time{}}
}

// Permitir registra un evento y dice si todavía está dentro del límite.
func (l *Limiter) Permitir(clave string, ahora time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	corte := ahora.Add(-l.ventana)
	vivos := l.eventos[clave][:0]
	for _, t := range l.eventos[clave] {
		if t.After(corte) {
			vivos = append(vivos, t)
		}
	}
	if len(vivos) >= l.max {
		l.eventos[clave] = vivos
		return false
	}
	l.eventos[clave] = append(vivos, ahora)
	return true
}
