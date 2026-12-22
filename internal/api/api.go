// Package api expone las reservas por HTTP con respuestas JSON.
package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"math"
	"mime"
	"net/http"
	"time"

	"github.com/jjsoftwarecreations/reservas-go/internal/almacen"
	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

const formatoFecha = "2006-01-02"

type servidor struct {
	datos    almacen.Almacen
	reportes *reportes
}

type entrada struct {
	Huesped      string  `json:"huesped"`
	Email        string  `json:"email"`
	Personas     int     `json:"personas"`
	Mascotas     bool    `json:"mascotas"`
	FechaIngreso string  `json:"fecha_ingreso"`
	FechaSalida  string  `json:"fecha_salida"`
	Precio       float64 `json:"precio"`
	Canal        string  `json:"canal"`
}

type salida struct {
	ID           string  `json:"id"`
	Huesped      string  `json:"huesped"`
	Email        string  `json:"email"`
	Personas     int     `json:"personas"`
	Mascotas     bool    `json:"mascotas"`
	FechaIngreso string  `json:"fecha_ingreso"`
	FechaSalida  string  `json:"fecha_salida"`
	Precio       float64 `json:"precio"`
	GananciaNeta float64 `json:"ganancia_neta"`
	Canal        string  `json:"canal"`
}

// Nueva arma las rutas de la API y sirve la página del panel.
func Nueva(datos almacen.Almacen, pagina fs.FS) http.Handler {
	s := &servidor{datos: datos, reportes: nuevosReportes()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", s.ping)
	mux.HandleFunc("GET /api/canales", s.canales)
	mux.HandleFunc("GET /api/kpis", s.kpis)
	mux.HandleFunc("GET /api/reservas", s.listar)
	mux.HandleFunc("POST /api/reservas", s.crear)
	mux.HandleFunc("GET /api/reservas/{id}", s.obtener)
	mux.HandleFunc("DELETE /api/reservas/{id}", s.eliminar)
	mux.HandleFunc("POST /api/reportes", s.pedirReporte)
	mux.HandleFunc("GET /api/reportes/{id}", s.descargarReporte)
	mux.Handle("GET /", http.FileServerFS(pagina))
	return mux
}

func (s *servidor) ping(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, map[string]string{"estado": "activo"})
}

func (s *servidor) canales(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, reservas.NombresDeCanales())
}

func (s *servidor) kpis(w http.ResponseWriter, r *http.Request) {
	lista, err := s.datos.Listar(r.Context())
	if err != nil {
		fallar(w, err)
		return
	}
	var bruto, neto int64
	for _, x := range lista {
		bruto += x.Precio
		neto += x.Ganancia
	}
	responder(w, http.StatusOK, map[string]any{
		"total_reservas": len(lista),
		"ingreso_bruto":  aDolares(bruto),
		"ganancia_neta":  aDolares(neto),
	})
}

func (s *servidor) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := s.datos.Listar(r.Context())
	if err != nil {
		fallar(w, err)
		return
	}
	respuesta := make([]salida, len(lista))
	for i, x := range lista {
		respuesta[i] = aSalida(x)
	}
	responder(w, http.StatusOK, respuesta)
}

func (s *servidor) obtener(w http.ResponseWriter, r *http.Request) {
	x, err := s.datos.Obtener(r.Context(), r.PathValue("id"))
	if err != nil {
		fallar(w, err)
		return
	}
	responder(w, http.StatusOK, aSalida(x))
}

func (s *servidor) crear(w http.ResponseWriter, r *http.Request) {
	// Exigir JSON obliga al navegador a pedir permiso antes de enviar datos
	// desde otra página: así un sitio ajeno no puede crear reservas.
	if tipo, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); tipo != "application/json" {
		responder(w, http.StatusUnsupportedMediaType, mensajeError("se espera application/json"))
		return
	}
	var e entrada
	lector := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	lector.DisallowUnknownFields()
	if err := lector.Decode(&e); err != nil {
		responder(w, http.StatusBadRequest, mensajeError("JSON inválido"))
		return
	}

	nueva, err := e.aReserva()
	if err != nil {
		responder(w, http.StatusBadRequest, mensajeError(err.Error()))
		return
	}
	if err := s.datos.Crear(r.Context(), nueva); err != nil {
		fallar(w, err)
		return
	}
	w.Header().Set("Location", "/api/reservas/"+nueva.ID)
	responder(w, http.StatusCreated, aSalida(nueva))
}

func (s *servidor) eliminar(w http.ResponseWriter, r *http.Request) {
	if err := s.datos.Eliminar(r.Context(), r.PathValue("id")); err != nil {
		fallar(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (e entrada) aReserva() (reservas.Reserva, error) {
	ingreso, err1 := time.Parse(formatoFecha, e.FechaIngreso)
	fin, err2 := time.Parse(formatoFecha, e.FechaSalida)
	if err1 != nil || err2 != nil {
		return reservas.Reserva{}, errors.New("las fechas deben tener el formato AAAA-MM-DD")
	}
	canal, err := reservas.NuevoCanal(e.Canal)
	if err != nil {
		return reservas.Reserva{}, err
	}
	return reservas.Nueva(reservas.Datos{
		Huesped: e.Huesped, Email: e.Email, Personas: e.Personas, Mascotas: e.Mascotas,
		Ingreso: ingreso, Salida: fin, Precio: int64(math.Round(e.Precio * 100)), Canal: canal,
	})
}

func aSalida(r reservas.Reserva) salida {
	return salida{
		ID: r.ID, Huesped: r.Huesped, Email: r.Email, Personas: r.Personas, Mascotas: r.Mascotas,
		FechaIngreso: r.Ingreso.Format(formatoFecha), FechaSalida: r.Salida.Format(formatoFecha),
		Precio: aDolares(r.Precio), GananciaNeta: aDolares(r.Ganancia), Canal: r.Canal,
	}
}

func aDolares(centavos int64) float64 { return float64(centavos) / 100 }

func mensajeError(texto string) map[string]string { return map[string]string{"error": texto} }

// fallar traduce los errores conocidos. Los demás se registran y no se muestran.
func fallar(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, reservas.ErrFechasOcupadas):
		responder(w, http.StatusConflict, mensajeError(err.Error()))
	case errors.Is(err, reservas.ErrNoExiste):
		responder(w, http.StatusNotFound, mensajeError(err.Error()))
	default:
		log.Printf("error interno: %v", err)
		responder(w, http.StatusInternalServerError, mensajeError("no se pudo completar la operación"))
	}
}

func responder(w http.ResponseWriter, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		log.Printf("al responder: %v", err)
	}
}
