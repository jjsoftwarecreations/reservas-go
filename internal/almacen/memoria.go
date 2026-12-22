package almacen

import (
	"context"
	"sort"
	"sync"

	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

// Memoria sirve para la demostración y para las pruebas.
type Memoria struct {
	candado sync.RWMutex
	datos   map[string]reservas.Reserva
}

func NuevaMemoria() *Memoria {
	return &Memoria{datos: make(map[string]reservas.Reserva)}
}

func (m *Memoria) Crear(_ context.Context, r reservas.Reserva) error {
	m.candado.Lock()
	defer m.candado.Unlock()
	for _, otra := range m.datos {
		if otra.SeCruza(r.Ingreso, r.Salida) {
			return reservas.ErrFechasOcupadas
		}
	}
	m.datos[r.ID] = r
	return nil
}

func (m *Memoria) Listar(context.Context) ([]reservas.Reserva, error) {
	m.candado.RLock()
	defer m.candado.RUnlock()
	lista := make([]reservas.Reserva, 0, len(m.datos))
	for _, r := range m.datos {
		lista = append(lista, r)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Ingreso.After(lista[j].Ingreso) })
	return lista, nil
}

func (m *Memoria) Obtener(_ context.Context, id string) (reservas.Reserva, error) {
	m.candado.RLock()
	defer m.candado.RUnlock()
	r, ok := m.datos[id]
	if !ok {
		return reservas.Reserva{}, reservas.ErrNoExiste
	}
	return r, nil
}

func (m *Memoria) Eliminar(_ context.Context, id string) error {
	m.candado.Lock()
	defer m.candado.Unlock()
	if _, ok := m.datos[id]; !ok {
		return reservas.ErrNoExiste
	}
	delete(m.datos, id)
	return nil
}
