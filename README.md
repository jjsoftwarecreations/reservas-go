# Reservas

[![pruebas](https://github.com/jjsoftwarecreations/reservas-go/actions/workflows/pruebas.yml/badge.svg)](https://github.com/jjsoftwarecreations/reservas-go/actions/workflows/pruebas.yml)

API y panel web para administrar las reservas de un alojamiento que se vende por Airbnb, Booking y de forma directa. Está hecho en Go y se entrega como un solo ejecutable.

**Booking API and dashboard in Go, shipped as a single executable.** [More in English](#in-english)

![Demostración: se registra una reserva, el programa rechaza las fechas ocupadas, y al corregirlas aparece en el calendario con su ganancia](docs/demo.gif)

## Qué hace

- Registra reservas y rechaza las que se cruzan con otra, incluso si dos personas piden las mismas fechas a la vez.
- Calcula la comisión de cada canal y la ganancia neta.
- Muestra la ocupación en un calendario y los totales del negocio.
- Prepara un reporte CSV en segundo plano, listo para abrir en Excel.

## Pruébalo

Necesitas [Go 1.25](https://go.dev/dl/) o una versión posterior.

```bash
git clone https://github.com/jjsoftwarecreations/reservas-go
cd reservas-go
go run .
```

Abre <http://127.0.0.1:8080>. Arranca con reservas inventadas que se guardan en memoria: al cerrar el programa, se borran.

Para guardar en SQL Server, crea una base vacía y define la conexión antes de iniciar. La tabla se crea sola si no existe. En Windows, sin usuario en la dirección, entra con tu propia sesión:

```powershell
$env:SQLSERVER_DSN = "sqlserver://localhost?database=Reservas"
go run .
```

| Variable | Para qué sirve | Si no la defines |
|---|---|---|
| `SQLSERVER_DSN` | Conexión a SQL Server | Guarda en memoria |
| `DIRECCION` | Dirección y puerto del panel | `127.0.0.1:8080` |

El programa no pide usuario ni contraseña, por eso solo atiende a tu propia computadora. Antes de publicarlo en internet hay que agregarle un inicio de sesión.

## La API

| Método y ruta | Qué hace |
|---|---|
| `GET /api/reservas` | Lista las reservas |
| `POST /api/reservas` | Crea una reserva. Responde 409 si las fechas están ocupadas |
| `GET /api/reservas/{id}` | Devuelve una reserva |
| `DELETE /api/reservas/{id}` | Elimina una reserva |
| `GET /api/kpis` | Total de reservas, ingreso bruto y ganancia neta |
| `GET /api/canales` | Canales de venta disponibles |
| `POST /api/reportes` | Pide un reporte y devuelve su identificador |
| `GET /api/reportes/{id}` | Descarga el reporte. Responde 202 mientras se prepara |
| `GET /api/ping` | Confirma que el servicio está activo |

```bash
curl -X POST http://127.0.0.1:8080/api/reservas \
  -H "Content-Type: application/json" \
  -d '{"huesped":"Ana Prueba","email":"ana@example.com","personas":2,"mascotas":false,
       "fecha_ingreso":"2027-07-01","fecha_salida":"2027-07-04","precio":180.50,"canal":"Airbnb"}'
```

## Cómo está organizado

```
main.go              Configuración y arranque
internal/reservas    Reglas del negocio, sin HTTP ni base de datos
internal/almacen     Dónde se guarda: memoria o SQL Server
internal/api         Rutas, validación de entradas y reporte
internal/demo        Reservas inventadas
web                  Panel, incluido dentro del ejecutable
```

- El dinero se guarda en centavos enteros, así las sumas son exactas.
- La revisión de fechas y el guardado ocurren en la misma transacción.
- Lo que escribe un huésped se muestra como texto y nunca se ejecuta, ni en el panel ni en Excel.

## Pruebas

```bash
go test ./...
```

Las pruebas del almacén son las mismas para la memoria y para SQL Server. Las de SQL Server se omiten si no defines `SQLSERVER_DSN_PRUEBAS`; en GitHub corren contra un servidor real en cada cambio.

## In English

REST API and web dashboard for managing bookings of a rental property sold through Airbnb, Booking and direct sales. Written in Go, shipped as a single executable, with SQL Server or in-memory storage. It blocks overlapping stays under concurrent requests, computes channel fees and builds CSV reports in the background. All sample data is made up.

---

© 2026 JJ Software Creations. Código publicado como muestra de trabajo. Todos los derechos reservados.
