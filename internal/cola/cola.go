package cola

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// Publicar inserta un mensaje en la tabla de pendientes
func Publicar(ctx context.Context, db *sql.DB, tema, cuerpo string) error {
	_, err := db.ExecContext(ctx,
		"INSERT INTO cola.mensajes (tema, cuerpo) VALUES ($1, $2)",
		tema, cuerpo,
	)
	return err
}

// Escuchar revisa periódicamente la cola y atiende los mensajes de un tema
func Escuchar(ctx context.Context, db *sql.DB, tema string, intervalo time.Duration, atender func(ctx context.Context, cuerpo []byte) error) {
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for procesarUno(ctx, db, tema, atender) {
			}
		}
	}
}

func procesarUno(ctx context.Context, db *sql.DB, tema string, atender func(ctx context.Context, cuerpo []byte) error) bool {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		slog.Error("cola: error iniciando transacción", "tema", tema, "err", err)
		return false
	}
	defer tx.Rollback()

	var id int64
	var cuerpo []byte
	err = tx.QueryRowContext(ctx, `
		SELECT id, cuerpo FROM cola.mensajes
		WHERE tema = $1 AND procesado_en IS NULL
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED
	`, tema).Scan(&id, &cuerpo)

	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		slog.Error("cola: error leyendo mensaje", "tema", tema, "err", err)
		return false
	}

	if err := atender(ctx, cuerpo); err != nil {
		slog.Error("cola: error atendiendo mensaje, se reintentará", "id", id, "tema", tema, "err", err)
		return false
	}

	if _, err := tx.ExecContext(ctx, "UPDATE cola.mensajes SET procesado_en = now() WHERE id = $1", id); err != nil {
		slog.Error("cola: error marcando procesado", "id", id, "err", err)
		return false
	}

	return tx.Commit() == nil
}