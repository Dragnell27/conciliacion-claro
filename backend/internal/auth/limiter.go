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

// NewLimiter bloquea una clave cuando acumula max eventos dentro de la ventana.
func NewLimiter(max int, ventana time.Duration) *Limiter {
	return &Limiter{max: max, ventana: ventana, eventos: map[string][]time.Time{}}
}

// vigentes descarta los eventos fuera de la ventana. Se llama con el candado tomado.
func (l *Limiter) vigentes(clave string, ahora time.Time) []time.Time {
	corte := ahora.Add(-l.ventana)
	vivos := l.eventos[clave][:0]
	for _, t := range l.eventos[clave] {
		if t.After(corte) {
			vivos = append(vivos, t)
		}
	}
	if len(vivos) == 0 {
		delete(l.eventos, clave)
		return nil
	}
	l.eventos[clave] = vivos
	return vivos
}

// Excedido indica si la clave ya alcanzó el máximo dentro de la ventana.
func (l *Limiter) Excedido(clave string, ahora time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.vigentes(clave, ahora)) >= l.max
}

// Registrar anota un evento para la clave.
func (l *Limiter) Registrar(clave string, ahora time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.eventos[clave] = append(l.vigentes(clave, ahora), ahora)
}
