package main

import (
	"context"
	"database/sql"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	dbPagosURL := os.Getenv("DATABASE_URL")
	dbColaURL := os.Getenv("COLA_DATABASE_URL")
	if dbPagosURL == "" || dbColaURL == "" {
		log.Fatal("faltan DATABASE_URL o COLA_DATABASE_URL en pagos")
	}

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = os.Getenv("PUERTO")
	}
	if puerto == "" {
		puerto = "3001"
	}

	dbPagos, err := sql.Open("pgx", dbPagosURL)
	if err != nil {
		log.Fatal("error abriendo db pagos: ", err)
	}
	defer dbPagos.Close()

	if err := migrarPagos(dbPagos); err != nil {
		log.Fatal("error migrando db pagos: ", err)
	}

	dbCola, err := sql.Open("pgx", dbColaURL)
	if err != nil {
		log.Fatal("error abriendo db cola: ", err)
	}
	defer dbCola.Close()

	go escucharCola(context.Background(), dbPagos, dbCola, 2*time.Second)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	slog.Info("microservicio de pagos escuchando", "puerto", puerto)
	log.Fatal(http.ListenAndServe(":"+puerto, mux))
}

func migrarPagos(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS cobros (
			clave text PRIMARY KEY,
			alquiler_id bigint NOT NULL,
			monto_cobrado integer NOT NULL,
			estado text NOT NULL,
			motivo text NOT NULL DEFAULT '',
			creado_en timestamptz NOT NULL DEFAULT now()
		)
	`)
	return err
}

func escucharCola(ctx context.Context, dbPagos, dbCola *sql.DB, intervalo time.Duration) {
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for procesarUno(ctx, dbPagos, dbCola) {
			}
		}
	}
}

func procesarUno(ctx context.Context, dbPagos, dbCola *sql.DB) bool {
	tx, err := dbCola.BeginTx(ctx, nil)
	if err != nil {
		slog.Error("pagos: error iniciando tx cola", "err", err)
		return false
	}
	defer tx.Rollback()

	var id int64
	var cuerpo []byte
	err = tx.QueryRowContext(ctx, `
		SELECT id, cuerpo FROM cola.mensajes
		WHERE tema = 'cobro_pedido' AND procesado_en IS NULL
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED
	`).Scan(&id, &cuerpo)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		slog.Error("pagos: error leyendo cola", "err", err)
		return false
	}

	if err := atenderMensaje(ctx, dbPagos, tx, cuerpo); err != nil {
		slog.Error("pagos: error procesando cobro", "id", id, "err", err)
		return false
	}

	if _, err := tx.ExecContext(ctx, "UPDATE cola.mensajes SET procesado_en = now() WHERE id = $1", id); err != nil {
		slog.Error("pagos: error marcando mensaje", "id", id, "err", err)
		return false
	}

	return tx.Commit() == nil
}