package controllers

import (
	"context"
	"database/sql"
	"errors"
)

var errCodigoCorreo = errors.New("código inválido, expirado o sin intentos")

func guardarCodigoCorreo(ctx context.Context, db *sql.DB, correo, proposito, hash string) (bool, error) {
	res, err := db.ExecContext(ctx, `
		INSERT INTO usuarios.codigos_correo (correo, proposito, codigo_hash, enviado_en, expira_en, intentos_restantes)
		SELECT $1, $2, $3, now(), now() + interval '15 minutes', 5
		WHERE $2 = 'registro' OR EXISTS (
			SELECT 1 FROM usuarios.usuarios WHERE correo = $1 AND activo
		)
		ON CONFLICT (correo, proposito) DO UPDATE
		SET codigo_hash = excluded.codigo_hash, enviado_en = excluded.enviado_en,
		    expira_en = excluded.expira_en, intentos_restantes = excluded.intentos_restantes
		WHERE codigos_correo.enviado_en <= now() - interval '1 minute'`, correo, proposito, hash)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func validarCodigoCorreo(ctx context.Context, tx *sql.Tx, correo, proposito, hash string) error {
	var coincide bool
	err := tx.QueryRowContext(ctx, `
		UPDATE usuarios.codigos_correo
		SET intentos_restantes = CASE WHEN codigo_hash = $3 THEN 0 ELSE intentos_restantes - 1 END
		WHERE correo = $1 AND proposito = $2 AND expira_en > now() AND intentos_restantes > 0
		RETURNING codigo_hash = $3`, correo, proposito, hash).Scan(&coincide)
	if errors.Is(err, sql.ErrNoRows) {
		return errCodigoCorreo
	}
	if err != nil {
		return err
	}
	if !coincide {
		// Conserva el intento fallido aunque no se complete la operación de cuenta.
		if err := tx.Commit(); err != nil {
			return err
		}
		return errCodigoCorreo
	}
	return nil
}
