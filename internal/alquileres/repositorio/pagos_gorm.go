package repositorio

import (
	"encoding/json"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

type PagosGorm struct {
	DB *gorm.DB
}

func (p *PagosGorm) PedirCobro(s *alquileres.SolicitudPago, m alquileres.PedidoCobro) error {
	cuerpo, err := json.Marshal(m)
	if err != nil {
		return err
	}

	return p.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		return tx.Exec(
			"INSERT INTO cola.mensajes (tema, cuerpo) VALUES (?, ?)",
			alquileres.TemaCobroPedido, string(cuerpo),
		).Error
	})
}

func (p *PagosGorm) UltimoPago(alquilerID uint) (*alquileres.SolicitudPago, error) {
	var sol alquileres.SolicitudPago
	err := p.DB.Where("alquiler_id = ?", alquilerID).Order("id desc").First(&sol).Error
	if err != nil {
		return nil, err
	}
	return &sol, nil
}

func (p *PagosGorm) ResolverSolicitud(clave, estado string, montoCobrado int, motivo string) (bool, error) {
	res := p.DB.Model(&alquileres.SolicitudPago{}).
		Where("clave = ? AND estado = ?", clave, alquileres.PagoPendiente).
		Updates(map[string]any{
			"estado":        estado,
			"monto_cobrado": montoCobrado,
			"motivo":        motivo,
		})
	return res.RowsAffected > 0, res.Error
}

func (p *PagosGorm) RegistrarPagoLocal(s *alquileres.SolicitudPago) error {
	return p.DB.Create(s).Error
}

func (p *PagosGorm) ConfirmarSolicitud(alquilerID uint, comprobante string, montoCobrado int) (*alquileres.SolicitudPago, error) {
	var sol alquileres.SolicitudPago
	if err := p.DB.Where("alquiler_id = ? AND estado = ?", alquilerID, alquileres.PagoPorConfirmar).
		Order("id desc").First(&sol).Error; err != nil {
		return nil, err
	}
	sol.Estado = alquileres.PagoAprobado
	sol.Comprobante = comprobante
	sol.MontoCobrado = montoCobrado
	if err := p.DB.Save(&sol).Error; err != nil {
		return nil, err
	}
	return &sol, nil
}

func (p *PagosGorm) MarcarVencido(id uint) error {
	return p.DB.Model(&alquileres.SolicitudPago{}).
		Where("id = ? AND estado = ?", id, alquileres.PagoPorConfirmar).
		Update("estado", alquileres.PagoVencido).Error
}

func (p *PagosGorm) AnularPorConfirmar(alquilerID uint) error {
	return p.DB.Model(&alquileres.SolicitudPago{}).
		Where("alquiler_id = ? AND estado = ?", alquilerID, alquileres.PagoPorConfirmar).
		Update("estado", alquileres.PagoAnulado).Error
}