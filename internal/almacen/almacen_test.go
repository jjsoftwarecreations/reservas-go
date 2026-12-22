package almacen

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

// Las mismas pruebas corren sobre los dos almacenes: si ambos las pasan, la
// aplicación se comporta igual con cualquiera de ellos.
func TestAlmacenes(t *testing.T) {
	t.Run("memoria", func(t *testing.T) { probar(t, NuevaMemoria()) })
	t.Run("sqlserver", func(t *testing.T) { probar(t, conectar(t)) })
}

func conectar(t *testing.T) *SQLServer {
	t.Helper()
	dsn := os.Getenv("SQLSERVER_DSN_PRUEBAS")
	if dsn == "" {
		t.Skip("define SQLSERVER_DSN_PRUEBAS para probar también con SQL Server")
	}
	// Un SQL Server recién iniciado tarda en aceptar conexiones.
	var ultimo error
	for limite := time.Now().Add(90 * time.Second); time.Now().Before(limite); time.Sleep(2 * time.Second) {
		bd, err := NuevoSQLServer(context.Background(), dsn)
		if err == nil {
			t.Cleanup(func() { _ = bd.Cerrar() })
			return bd
		}
		ultimo = err
	}
	t.Fatalf("no se pudo conectar: %v", ultimo)
	return nil
}

// Las pruebas usan fechas de 2099 y borran lo que crean, así no tocan otros datos.
func dia(d int) time.Time { return time.Date(2099, time.May, d, 0, 0, 0, 0, time.UTC) }

func ejemplo(desde, hasta int) reservas.Reserva {
	return reservas.Reserva{
		ID: uuid.NewString(), Huesped: "Íñigo Muñoz", Email: "inigo@example.com", Personas: 2, Mascotas: true,
		Ingreso: dia(desde), Salida: dia(hasta), Precio: 18055, Ganancia: 15347, Canal: "Airbnb",
	}
}

func crear(t *testing.T, a Almacen, r reservas.Reserva) error {
	t.Helper()
	err := a.Crear(t.Context(), r)
	if err == nil {
		t.Cleanup(func() { _ = a.Eliminar(context.Background(), r.ID) })
	}
	return err
}

func probar(t *testing.T, a Almacen) {
	t.Run("guarda y devuelve lo mismo", func(t *testing.T) {
		r := ejemplo(1, 4)
		if err := crear(t, a, r); err != nil {
			t.Fatal(err)
		}
		leida, err := a.Obtener(t.Context(), r.ID)
		if err != nil {
			t.Fatal(err)
		}
		if leida.Huesped != r.Huesped || leida.Precio != r.Precio || leida.Ganancia != r.Ganancia ||
			!leida.Mascotas || !leida.Ingreso.Equal(r.Ingreso) || !leida.Salida.Equal(r.Salida) {
			t.Errorf("guardé %+v y leí %+v", r, leida)
		}
	})

	t.Run("impide cruces", func(t *testing.T) {
		if err := crear(t, a, ejemplo(1, 5)); err != nil {
			t.Fatal(err)
		}
		if err := crear(t, a, ejemplo(4, 6)); !errors.Is(err, reservas.ErrFechasOcupadas) {
			t.Errorf("quería ErrFechasOcupadas, obtuve %v", err)
		}
		if err := crear(t, a, ejemplo(5, 6)); err != nil {
			t.Errorf("entrar el día en que otro sale es válido: %v", err)
		}
	})

	t.Run("veinte pedidos a la vez por las mismas fechas", func(t *testing.T) {
		var grupo sync.WaitGroup
		resultados := make(chan error, 20)
		for range 20 {
			grupo.Go(func() { resultados <- crear(t, a, ejemplo(10, 12)) })
		}
		grupo.Wait()
		close(resultados)
		aciertos := 0
		for err := range resultados {
			switch {
			case err == nil:
				aciertos++
			case !errors.Is(err, reservas.ErrFechasOcupadas):
				t.Errorf("error inesperado: %v", err)
			}
		}
		if aciertos != 1 {
			t.Errorf("se guardaron %d reservas para las mismas fechas", aciertos)
		}
	})

	t.Run("lista de la más reciente a la más antigua", func(t *testing.T) {
		vieja, nueva := ejemplo(20, 21), ejemplo(25, 26)
		_ = crear(t, a, vieja)
		_ = crear(t, a, nueva)
		lista, err := a.Listar(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		posicion := map[string]int{}
		for i, r := range lista {
			posicion[r.ID] = i + 1
		}
		if posicion[nueva.ID] == 0 || posicion[nueva.ID] >= posicion[vieja.ID] {
			t.Errorf("orden inesperado: %v", posicion)
		}
	})

	t.Run("elimina una sola vez", func(t *testing.T) {
		r := ejemplo(28, 29)
		_ = crear(t, a, r)
		if err := a.Eliminar(t.Context(), r.ID); err != nil {
			t.Fatal(err)
		}
		if err := a.Eliminar(t.Context(), r.ID); !errors.Is(err, reservas.ErrNoExiste) {
			t.Errorf("quería ErrNoExiste, obtuve %v", err)
		}
		if _, err := a.Obtener(t.Context(), r.ID); !errors.Is(err, reservas.ErrNoExiste) {
			t.Errorf("quería ErrNoExiste, obtuve %v", err)
		}
	})
}
