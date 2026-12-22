package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jjsoftwarecreations/reservas-go/internal/almacen"
)

func nuevoServidor(t *testing.T) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(Nueva(almacen.NuevaMemoria(), fstest.MapFS{"index.html": {Data: []byte("panel")}}))
	t.Cleanup(s.Close)
	return s
}

func pedir(t *testing.T, metodo, url, cuerpo string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(metodo, url, strings.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

const valida = `{"huesped":"Ana Prueba","email":"ana@example.com","personas":2,"mascotas":true,
	"fecha_ingreso":"2026-07-01","fecha_salida":"2026-07-04","precio":180.55,"canal":"Airbnb"}`

func TestRecorridoCompleto(t *testing.T) {
	s := nuevoServidor(t)

	estado, cuerpo := pedir(t, "POST", s.URL+"/api/reservas", valida)
	if estado != http.StatusCreated {
		t.Fatalf("crear: %d %s", estado, cuerpo)
	}
	var creada salida
	if err := json.Unmarshal([]byte(cuerpo), &creada); err != nil {
		t.Fatal(err)
	}
	if creada.GananciaNeta != 153.47 { // 180,55 menos 27,08 de comisión
		t.Errorf("ganancia: %v", creada.GananciaNeta)
	}

	if estado, _ := pedir(t, "POST", s.URL+"/api/reservas", valida); estado != http.StatusConflict {
		t.Errorf("las mismas fechas deberían dar 409, dio %d", estado)
	}
	if estado, _ := pedir(t, "GET", s.URL+"/api/reservas/"+creada.ID, ""); estado != http.StatusOK {
		t.Errorf("detalle: %d", estado)
	}
	if _, cuerpo := pedir(t, "GET", s.URL+"/api/kpis", ""); !strings.Contains(cuerpo, `"total_reservas":1`) {
		t.Errorf("kpis: %s", cuerpo)
	}
	if estado, _ := pedir(t, "DELETE", s.URL+"/api/reservas/"+creada.ID, ""); estado != http.StatusNoContent {
		t.Errorf("eliminar: %d", estado)
	}
	if estado, _ := pedir(t, "GET", s.URL+"/api/reservas/"+creada.ID, ""); estado != http.StatusNotFound {
		t.Errorf("después de eliminar debería dar 404, dio %d", estado)
	}
}

func TestEntradasInvalidas(t *testing.T) {
	s := nuevoServidor(t)
	casos := map[string]string{
		"json roto":         `{"huesped":`,
		"fecha imposible":   strings.Replace(valida, "2026-07-01", "2026-02-31", 1),
		"fechas al revés":   strings.Replace(valida, "2026-07-04", "2026-06-30", 1),
		"canal desconocido": strings.Replace(valida, "Airbnb", "Otro", 1),
		"campo inesperado":  strings.Replace(valida, `"personas"`, `"admin":true,"personas"`, 1),
	}
	for nombre, cuerpo := range casos {
		if estado, r := pedir(t, "POST", s.URL+"/api/reservas", cuerpo); estado != http.StatusBadRequest {
			t.Errorf("%s: %d %s", nombre, estado, r)
		}
	}
}

func TestSoloAceptaJSON(t *testing.T) {
	s := nuevoServidor(t)
	res, err := http.Post(s.URL+"/api/reservas", "text/plain", strings.NewReader(valida))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("quería 415, obtuve %d", res.StatusCode)
	}
}

func TestReporteEnSegundoPlano(t *testing.T) {
	s := nuevoServidor(t)
	pedir(t, "POST", s.URL+"/api/reservas", strings.Replace(valida, "Ana Prueba", "=SUMA(A1)", 1))

	estado, cuerpo := pedir(t, "POST", s.URL+"/api/reportes", "")
	if estado != http.StatusAccepted {
		t.Fatalf("pedir: %d", estado)
	}
	var r struct{ ID string }
	_ = json.Unmarshal([]byte(cuerpo), &r)

	for limite := time.Now().Add(3 * time.Second); time.Now().Before(limite); time.Sleep(10 * time.Millisecond) {
		if estado, cuerpo = pedir(t, "GET", s.URL+"/api/reportes/"+r.ID, ""); estado == http.StatusOK {
			break
		}
	}
	if !strings.HasPrefix(cuerpo, "\xEF\xBB\xBFHuésped;") {
		t.Errorf("encabezado: %q", cuerpo)
	}
	if !strings.Contains(cuerpo, "'=SUMA(A1)") {
		t.Error("una fórmula escrita por el huésped debe quedar como texto")
	}
	if !strings.Contains(cuerpo, "TOTAL;180,55;153,47") {
		t.Errorf("totales: %q", cuerpo)
	}
}
