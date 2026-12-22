// Package reservas contiene las reglas del negocio. No sabe nada de HTTP ni de
// bases de datos, por eso se puede probar solo.
package reservas

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Errores que la API traduce a respuestas claras.
var (
	ErrFechas         = errors.New("la fecha de salida debe ser posterior a la de ingreso")
	ErrHuesped        = errors.New("el nombre del huésped es obligatorio")
	ErrPersonas       = errors.New("debe haber al menos 1 huésped")
	ErrPrecio         = errors.New("el precio no puede ser negativo")
	ErrFechasOcupadas = errors.New("las fechas seleccionadas ya están ocupadas por otra reserva")
	ErrNoExiste       = errors.New("no existe una reserva con ese identificador")
)

// Reserva guarda el dinero en centavos, para que las sumas sean exactas.
type Reserva struct {
	ID       string
	Huesped  string
	Email    string
	Personas int
	Mascotas bool
	Ingreso  time.Time
	Salida   time.Time
	Precio   int64 // centavos
	Ganancia int64 // centavos, ya sin la comisión del canal
	Canal    string
}

// Datos es lo que se necesita para crear una reserva.
type Datos struct {
	Huesped  string
	Email    string
	Personas int
	Mascotas bool
	Ingreso  time.Time
	Salida   time.Time
	Precio   int64
	Canal    Canal
}

// Nueva valida los datos y calcula la ganancia.
func Nueva(d Datos) (Reserva, error) {
	huesped := strings.TrimSpace(d.Huesped)
	switch {
	case huesped == "":
		return Reserva{}, ErrHuesped
	case !d.Salida.After(d.Ingreso):
		return Reserva{}, ErrFechas
	case d.Personas <= 0:
		return Reserva{}, ErrPersonas
	case d.Precio < 0:
		return Reserva{}, ErrPrecio
	}

	return Reserva{
		ID:       uuid.NewString(),
		Huesped:  huesped,
		Email:    strings.TrimSpace(d.Email),
		Personas: d.Personas,
		Mascotas: d.Mascotas,
		Ingreso:  d.Ingreso,
		Salida:   d.Salida,
		Precio:   d.Precio,
		Ganancia: d.Precio - Comision(d.Precio, d.Canal),
		Canal:    d.Canal.Nombre(),
	}, nil
}

// Comision redondea al centavo más cercano.
func Comision(precio int64, c Canal) int64 {
	return (precio*c.ComisionPorMil() + 500) / 1000
}

// SeCruza indica si dos estadías comparten al menos una noche. Salir el mismo
// día en que otra persona entra no es un cruce.
func (r Reserva) SeCruza(ingreso, salida time.Time) bool {
	return r.Ingreso.Before(salida) && r.Salida.After(ingreso)
}
