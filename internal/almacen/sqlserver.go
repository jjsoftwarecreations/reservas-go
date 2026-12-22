package almacen

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/microsoft/go-mssqldb" // controlador de SQL Server

	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

const crearTabla = `
IF OBJECT_ID('dbo.Reservas', 'U') IS NULL
BEGIN
CREATE TABLE dbo.Reservas (
	ID            NVARCHAR(50)  NOT NULL PRIMARY KEY,
	Huesped       NVARCHAR(100) NOT NULL,
	Email         NVARCHAR(100) NOT NULL,
	Personas      INT           NOT NULL CHECK (Personas > 0),
	Mascotas      BIT           NOT NULL,
	FechaIngreso  DATE          NOT NULL,
	FechaSalida   DATE          NOT NULL,
	PrecioCents   BIGINT        NOT NULL CHECK (PrecioCents >= 0),
	GananciaCents BIGINT        NOT NULL,
	CanalVenta    NVARCHAR(50)  NOT NULL,
	CONSTRAINT CK_Reservas_Fechas CHECK (FechaSalida > FechaIngreso)
);
CREATE INDEX IX_Reservas_Fechas ON dbo.Reservas (FechaIngreso, FechaSalida);
END`

const columnas = `ID, Huesped, Email, Personas, Mascotas, FechaIngreso, FechaSalida, PrecioCents, GananciaCents, CanalVenta`

// SQLServer mantiene un solo grupo de conexiones durante toda la ejecución.
type SQLServer struct{ bd *sql.DB }

func NuevoSQLServer(ctx context.Context, dsn string) (*SQLServer, error) {
	bd, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := bd.ExecContext(ctx, crearTabla); err != nil {
		_ = bd.Close()
		return nil, fmt.Errorf("preparar la tabla: %w", err)
	}
	return &SQLServer{bd: bd}, nil
}

func (s *SQLServer) Cerrar() error { return s.bd.Close() }

func (s *SQLServer) Crear(ctx context.Context, r reservas.Reserva) error {
	tx, err := s.bd.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// UPDLOCK y HOLDLOCK apartan ese rango de fechas hasta el final de la
	// transacción. Quien pida las mismas fechas espera su turno, y nadie puede
	// colarse entre la revisión y el guardado.
	var cruces int
	err = tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM dbo.Reservas WITH (UPDLOCK, HOLDLOCK)
		 WHERE FechaIngreso < @p1 AND FechaSalida > @p2`,
		r.Salida, r.Ingreso).Scan(&cruces)
	if err != nil {
		return err
	}
	if cruces > 0 {
		return reservas.ErrFechasOcupadas
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO dbo.Reservas (`+columnas+`) VALUES (@p1,@p2,@p3,@p4,@p5,@p6,@p7,@p8,@p9,@p10)`,
		r.ID, r.Huesped, r.Email, r.Personas, r.Mascotas, r.Ingreso, r.Salida, r.Precio, r.Ganancia, r.Canal)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLServer) Listar(ctx context.Context) ([]reservas.Reserva, error) {
	filas, err := s.bd.QueryContext(ctx, `SELECT `+columnas+` FROM dbo.Reservas ORDER BY FechaIngreso DESC`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	lista := []reservas.Reserva{}
	for filas.Next() {
		r, err := leer(filas)
		if err != nil {
			return nil, err
		}
		lista = append(lista, r)
	}
	return lista, filas.Err()
}

func (s *SQLServer) Obtener(ctx context.Context, id string) (reservas.Reserva, error) {
	r, err := leer(s.bd.QueryRowContext(ctx, `SELECT `+columnas+` FROM dbo.Reservas WHERE ID = @p1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return reservas.Reserva{}, reservas.ErrNoExiste
	}
	return r, err
}

func (s *SQLServer) Eliminar(ctx context.Context, id string) error {
	res, err := s.bd.ExecContext(ctx, `DELETE FROM dbo.Reservas WHERE ID = @p1`, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return reservas.ErrNoExiste
	}
	return nil
}

func leer(fila interface{ Scan(...any) error }) (r reservas.Reserva, err error) {
	err = fila.Scan(&r.ID, &r.Huesped, &r.Email, &r.Personas, &r.Mascotas,
		&r.Ingreso, &r.Salida, &r.Precio, &r.Ganancia, &r.Canal)
	return r, err
}
