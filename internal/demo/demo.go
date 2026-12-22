// Package demo carga reservas inventadas para que el panel no arranque vacío.
package demo

import (
	"context"
	"time"

	"github.com/jjsoftwarecreations/reservas-go/internal/almacen"
	"github.com/jjsoftwarecreations/reservas-go/internal/reservas"
)

// Los nombres son inventados y los correos usan example.com, un dominio
// reservado para ejemplos.
var ejemplos = []struct {
	desde, noches, personas int
	huesped, email, canal   string
	mascotas                bool
	precio                  int64
}{
	{-24, 3, 2, "Lucía Andrade", "lucia@example.com", "Airbnb", false, 19500},
	{-17, 5, 4, "Mateo Villalba", "mateo@example.com", "Booking", false, 34000},
	{-9, 2, 2, "Sara Montes", "sara@example.com", "Directo", true, 12000},
	{-3, 5, 3, "Tomás Rivadeneira", "tomas@example.com", "Airbnb", false, 32500},
	{4, 3, 5, "Elena Cárdenas", "elena@example.com", "Airbnb", true, 21600},
	{9, 7, 2, "Bruno Salvatierra", "bruno@example.com", "Directo", false, 42000},
	{18, 4, 4, "Camila Ibarra", "camila@example.com", "Booking", false, 28800},
	{25, 2, 2, "Iván Peñafiel", "ivan@example.com", "Airbnb", false, 13900},
	{30, 6, 6, "Valeria Quintero", "valeria@example.com", "Airbnb", true, 45000},
	{41, 3, 2, "Nicolás Arteaga", "nicolas@example.com", "Directo", false, 18000},
}

// Cargar reparte las reservas alrededor de la fecha que recibe.
func Cargar(ctx context.Context, datos almacen.Almacen, hoy time.Time) error {
	base := time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, time.UTC)
	for _, e := range ejemplos {
		canal, err := reservas.NuevoCanal(e.canal)
		if err != nil {
			return err
		}
		r, err := reservas.Nueva(reservas.Datos{
			Huesped: e.huesped, Email: e.email, Personas: e.personas, Mascotas: e.mascotas,
			Ingreso: base.AddDate(0, 0, e.desde), Salida: base.AddDate(0, 0, e.desde+e.noches),
			Precio: e.precio, Canal: canal,
		})
		if err != nil {
			return err
		}
		if err := datos.Crear(ctx, r); err != nil {
			return err
		}
	}
	return nil
}
