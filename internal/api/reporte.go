package api

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

const maximoReportes = 20

// reportes guarda los últimos archivos generados. Cada uno se prepara en su
// propia goroutine para no hacer esperar a quien lo pide.
type reportes struct {
	candado sync.Mutex
	listos  map[string][]byte // nil mientras se prepara
	orden   []string
}

func nuevosReportes() *reportes { return &reportes{listos: map[string][]byte{}} }

func (r *reportes) reservar() string {
	r.candado.Lock()
	defer r.candado.Unlock()
	id := uuid.NewString()
	r.listos[id] = nil
	r.orden = append(r.orden, id)
	if len(r.orden) > maximoReportes {
		delete(r.listos, r.orden[0])
		r.orden = r.orden[1:]
	}
	return id
}

func (r *reportes) guardar(id string, contenido []byte) {
	r.candado.Lock()
	defer r.candado.Unlock()
	if _, sigue := r.listos[id]; sigue {
		r.listos[id] = contenido
	}
}

func (r *reportes) descartar(id string) {
	r.candado.Lock()
	defer r.candado.Unlock()
	delete(r.listos, id)
}

func (r *reportes) buscar(id string) (contenido []byte, existe bool) {
	r.candado.Lock()
	defer r.candado.Unlock()
	contenido, existe = r.listos[id]
	return contenido, existe
}

func (s *servidor) pedirReporte(w http.ResponseWriter, r *http.Request) {
	id := s.reportes.reservar()
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(r.Context()), time.Minute)
	go func() {
		defer cancelar()
		lista, err := s.datos.Listar(ctx)
		if err == nil {
			var csv []byte
			if csv, err = generarCSV(lista); err == nil {
				s.reportes.guardar(id, csv)
				return
			}
		}
		log.Printf("reporte %s: %v", id, err)
		s.reportes.descartar(id)
	}()
	w.Header().Set("Location", "/api/reportes/"+id)
	responder(w, http.StatusAccepted, map[string]string{"id": id})
}

func (s *servidor) descargarReporte(w http.ResponseWriter, r *http.Request) {
	contenido, existe := s.reportes.buscar(r.PathValue("id"))
	switch {
	case !existe:
		responder(w, http.StatusNotFound, mensajeError("ese reporte no existe o no se pudo generar"))
	case contenido == nil:
		responder(w, http.StatusAccepted, map[string]string{"estado": "preparando"})
	default:
		nombre := "reservas_" + time.Now().Format(formatoFecha) + ".csv"
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
		_, _ = w.Write(contenido)
	}
}

// generarCSV usa BOM y punto y coma: así Excel en español abre bien los
// acentos y separa las columnas.
func generarCSV(lista []reservas.Reserva) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("\xEF\xBB\xBF")
	c := csv.NewWriter(&b)
	c.Comma = ';'

	filas := [][]string{{"Huésped", "Email", "Ingreso", "Salida", "Canal", "Precio", "Ganancia neta"}}
	var bruto, neto int64
	for _, r := range lista {
		filas = append(filas, []string{
			seguro(r.Huesped), seguro(r.Email), r.Ingreso.Format(formatoFecha), r.Salida.Format(formatoFecha),
			r.Canal, monto(r.Precio), monto(r.Ganancia),
		})
		bruto += r.Precio
		neto += r.Ganancia
	}
	filas = append(filas, []string{"", "", "", "", "TOTAL", monto(bruto), monto(neto)})
	err := c.WriteAll(filas)
	return b.Bytes(), err
}

// monto escribe con coma decimal, como lo espera Excel en español.
func monto(centavos int64) string { return fmt.Sprintf("%d,%02d", centavos/100, centavos%100) }

// seguro evita que Excel ejecute como fórmula un texto escrito por un tercero.
func seguro(texto string) string {
	if strings.HasPrefix(texto, "=") || strings.HasPrefix(texto, "+") || strings.HasPrefix(texto, "-") || strings.HasPrefix(texto, "@") {
		return "'" + texto
	}
	return texto
}
