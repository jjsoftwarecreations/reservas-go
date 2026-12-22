// Reservas: API y panel para administrar las reservas de un alojamiento.
//
// Sin configurar nada arranca con datos de ejemplo guardados en memoria.
// Si existe la variable SQLSERVER_DSN, guarda las reservas en SQL Server.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jjsoftwarecreations/reservas-go/internal/almacen"
	"github.com/jjsoftwarecreations/reservas-go/internal/api"
	"github.com/jjsoftwarecreations/reservas-go/internal/demo"
	"github.com/jjsoftwarecreations/reservas-go/web"
)

func main() {
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt)
	defer detener()

	datos, cerrar, err := abrirAlmacen(ctx)
	if err != nil {
		log.Fatalf("no se pudo abrir el almacén: %v", err)
	}
	defer cerrar()

	direccion := valorDe("DIRECCION", "127.0.0.1:8080")
	servidor := &http.Server{
		Addr:              direccion,
		Handler:           api.Nueva(datos, web.Archivos()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	go func() {
		<-ctx.Done()
		espera, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		_ = servidor.Shutdown(espera)
	}()

	log.Printf("Panel listo en http://%s", direccion)
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// abrirAlmacen elige dónde se guardan las reservas según la configuración.
func abrirAlmacen(ctx context.Context) (almacen.Almacen, func(), error) {
	if dsn := os.Getenv("SQLSERVER_DSN"); dsn != "" {
		bd, err := almacen.NuevoSQLServer(ctx, dsn)
		if err != nil {
			return nil, nil, err
		}
		log.Print("Guardando en SQL Server")
		return bd, func() { _ = bd.Cerrar() }, nil
	}

	memoria := almacen.NuevaMemoria()
	if err := demo.Cargar(ctx, memoria, time.Now()); err != nil {
		return nil, nil, err
	}
	log.Print("Modo de demostración: datos inventados, en memoria")
	return memoria, func() {}, nil
}

func valorDe(nombre, porDefecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return porDefecto
}
