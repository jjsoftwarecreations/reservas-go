// Package almacen guarda las reservas. La API solo conoce la interfaz Almacen,
// así que cambiar de memoria a SQL Server no toca el resto del programa.
package almacen

import (
	"context"

	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

// Almacen es lo que la aplicación necesita de una base de datos.
type Almacen interface {
	// Crear guarda la reserva o devuelve reservas.ErrFechasOcupadas. La revisión
	// y el guardado ocurren juntos: dos pedidos a la vez no pueden cruzarse.
	Crear(ctx context.Context, r reservas.Reserva) error
	Listar(ctx context.Context) ([]reservas.Reserva, error)
	Obtener(ctx context.Context, id string) (reservas.Reserva, error)
	Eliminar(ctx context.Context, id string) error
}
