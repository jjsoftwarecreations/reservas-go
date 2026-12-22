package reservas

import "fmt"

// Canal es el medio por el que llegó una reserva. Cada uno cobra su comisión.
type Canal interface {
	Nombre() string
	// ComisionPorMil evita decimales: 150 significa 15 %.
	ComisionPorMil() int64
}

type canal struct {
	nombre string
	porMil int64
}

func (c canal) Nombre() string        { return c.nombre }
func (c canal) ComisionPorMil() int64 { return c.porMil }

var canales = []canal{
	{"Airbnb", 150},
	{"Booking", 150},
	{"Directo", 0},
}

// NuevoCanal construye el canal a partir de su nombre. A diferencia de asumir
// uno por defecto, un nombre desconocido es un error: cambiaría la ganancia.
func NuevoCanal(nombre string) (Canal, error) {
	for _, c := range canales {
		if c.nombre == nombre {
			return c, nil
		}
	}
	return nil, fmt.Errorf("canal desconocido: %q", nombre)
}

// NombresDeCanales devuelve los canales disponibles, en orden.
func NombresDeCanales() []string {
	nombres := make([]string, len(canales))
	for i, c := range canales {
		nombres[i] = c.nombre
	}
	return nombres
}
