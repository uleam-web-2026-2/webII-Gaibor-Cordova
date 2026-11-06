package repositorio

import (
    "context"
    "database/sql"
    "errors"

    "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
    "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/repositorio/filas"
)

// AlquilerSqlc incrusta el de GORM y añade sqlc
type AlquilerSqlc struct {
    *AlquilerGormRepo // <-- Con A mayúscula
    Conexion *sql.DB
    q        *filas.Queries
}

// Verificamos que cumple la interfaz
var _ AlquilerRepository = (*AlquilerSqlc)(nil)

func NuevoAlquilerSqlc(g *AlquilerGormRepo, c *sql.DB) *AlquilerSqlc { // <-- Con A mayúscula
    return &AlquilerSqlc{AlquilerGormRepo: g, Conexion: c, q: filas.New(c)} // <-- Con A mayúscula
}

func (a *AlquilerSqlc) ObtenerPorID(id int) (*alquileres.Alquiler, error) {
    f, err := a.q.BuscarAlquiler(context.Background(), int64(id))
    if errors.Is(err, sql.ErrNoRows) {
        return nil, errors.New("no_encontrado") // Tu error de dominio para 404
    }
    if err != nil {
        return nil, err
    }

    return &alquileres.Alquiler{
        ID:          uint(f.ID),
        UsuarioID:   uint(f.UsuarioID),
        EventoID:    uint(f.EventoID),
        Estado:      f.Estado,
        FechaInicio: f.FechaInicio,
        FechaFin:    f.FechaFin,
        Total:       f.Total, // Asumiendo que cambiaste el schema.sql a float8 como te sugerí
    }, nil
}

func (a *AlquilerSqlc) Guardar(alq *alquileres.Alquiler) error {
    n, err := a.q.GuardarAlquiler(context.Background(), filas.GuardarAlquilerParams{
        ID:          int64(alq.ID),
        UsuarioID:   int64(alq.UsuarioID),
        EventoID:    int64(alq.EventoID),
        Estado:      alq.Estado,
        FechaInicio: alq.FechaInicio,
        FechaFin:    alq.FechaFin,
        Total:       alq.Total,
    })
    
    // Si no hubo error pero ninguna fila fue afectada, el registro no existe
    if err == nil && n == 0 {
        return errors.New("no_encontrado")
    }
    return err
}