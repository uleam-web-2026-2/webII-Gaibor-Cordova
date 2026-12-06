package http

import (
    "time"
    "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

type AlquilerPeticion struct {
    UsuarioID   uint      `json:"usuario_id"`
    EventoID    uint      `json:"evento_id"`
    FechaInicio time.Time `json:"fecha_inicio"`
    FechaFin    time.Time `json:"fecha_fin"`
    Total       float64   `json:"total"`
}

func (p AlquilerPeticion) aEntidad() alquileres.Alquiler {
    return alquileres.Alquiler{
        UsuarioID:   p.UsuarioID,
        EventoID:    p.EventoID,
        FechaInicio: p.FechaInicio,
        FechaFin:    p.FechaFin,
        Total:       p.Total,
    }
}

type AlquilerRespuesta struct {
    ID          uint      `json:"id"`
    UsuarioID   uint      `json:"usuario_id"`
    EventoID    uint      `json:"evento_id"`
    Estado      string    `json:"estado"`
    FechaInicio time.Time `json:"fecha_inicio"`
    FechaFin    time.Time `json:"fecha_fin"`
    Total       float64   `json:"total"`
}

func nuevaRespuesta(a alquileres.Alquiler) AlquilerRespuesta {
    return AlquilerRespuesta{
        ID:          a.ID,
        UsuarioID:   a.UsuarioID,
        EventoID:    a.EventoID,
        Estado:      a.Estado,
        FechaInicio: a.FechaInicio,
        FechaFin:    a.FechaFin,
        Total:       a.Total,
    }
}