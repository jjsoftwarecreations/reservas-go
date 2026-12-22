package reservas

import (
	"errors"
	"testing"
	"time"
)

func dia(d int) time.Time { return time.Date(2026, time.March, d, 0, 0, 0, 0, time.UTC) }

func canalDe(t *testing.T, nombre string) Canal {
	t.Helper()
	c, err := NuevoCanal(nombre)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNuevaRechazaDatosInvalidos(t *testing.T) {
	base := Datos{Huesped: "Ana Prueba", Personas: 2, Ingreso: dia(1), Salida: dia(3), Precio: 10000, Canal: canalDe(t, "Airbnb")}
	casos := []struct {
		nombre string
		cambio func(*Datos)
		quiero error
	}{
		{"sin nombre", func(d *Datos) { d.Huesped = "   " }, ErrHuesped},
		{"sale antes de entrar", func(d *Datos) { d.Salida = dia(1).Add(-24 * time.Hour) }, ErrFechas},
		{"entra y sale el mismo día", func(d *Datos) { d.Salida = dia(1) }, ErrFechas},
		{"cero personas", func(d *Datos) { d.Personas = 0 }, ErrPersonas},
		{"precio negativo", func(d *Datos) { d.Precio = -1 }, ErrPrecio},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := base
			c.cambio(&d)
			if _, err := Nueva(d); !errors.Is(err, c.quiero) {
				t.Fatalf("quería %v, obtuve %v", c.quiero, err)
			}
		})
	}
}

func TestGananciaPorCanal(t *testing.T) {
	casos := []struct {
		canal          string
		precio, quiero int64
	}{
		{"Airbnb", 10000, 8500},
		{"Booking", 9999, 8499}, // 1499,85 de comisión se redondea a 1500
		{"Directo", 10000, 10000},
	}
	for _, c := range casos {
		r, err := Nueva(Datos{Huesped: "Ana", Personas: 1, Ingreso: dia(1), Salida: dia(2), Precio: c.precio, Canal: canalDe(t, c.canal)})
		if err != nil {
			t.Fatal(err)
		}
		if r.Ganancia != c.quiero {
			t.Errorf("%s: quería %d, obtuve %d", c.canal, c.quiero, r.Ganancia)
		}
	}
}

func TestCanalDesconocidoEsError(t *testing.T) {
	if _, err := NuevoCanal("Otro"); err == nil {
		t.Fatal("un canal desconocido debería ser un error")
	}
}

func TestSeCruza(t *testing.T) {
	r := Reserva{Ingreso: dia(10), Salida: dia(15)}
	casos := []struct {
		nombre          string
		ingreso, salida time.Time
		quiero          bool
	}{
		{"antes", dia(1), dia(9), false},
		{"sale el día en que entra la otra", dia(5), dia(10), false},
		{"entra el día en que sale la otra", dia(15), dia(18), false},
		{"empieza antes y termina dentro", dia(8), dia(11), true},
		{"dentro", dia(11), dia(12), true},
		{"la cubre entera", dia(1), dia(30), true},
	}
	for _, c := range casos {
		if got := r.SeCruza(c.ingreso, c.salida); got != c.quiero {
			t.Errorf("%s: quería %v, obtuve %v", c.nombre, c.quiero, got)
		}
	}
}
