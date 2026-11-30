package sincronizacion

import (
	"context"
	"database/sql"
	"fmt"
)

const registrar = `INSERT INTO agropecuario.importaciones_precios (origen, resultado, detalle) VALUES ($1, $2, $3)`

func guardar(ctx context.Context, conn *sql.Conn, categorias []categoria, ultima, detalle string) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var anterior string
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(to_char(max(fecha_subasta), 'YYYY-MM-DD'), '')
		FROM agropecuario.subastas WHERE origen = $1`, origen).Scan(&anterior); err != nil {
		return err
	}
	if ultima < anterior {
		return fmt.Errorf("el histórico recibido termina en %s y ya se importó %s", ultima, anterior)
	}

	subastas := map[int64]int64{}
	for _, cat := range categorias {
		var categoriaID int64
		err := tx.QueryRowContext(ctx, `
			WITH insertada AS (
				INSERT INTO agropecuario.categorias_ganado AS c (origen, nombre)
				VALUES ($1, $2)
				ON CONFLICT (origen, nombre) DO UPDATE SET activo = true WHERE NOT c.activo
				RETURNING id
			)
			SELECT id FROM insertada UNION ALL
			SELECT id FROM agropecuario.categorias_ganado WHERE origen = $1 AND nombre = $2
				AND NOT EXISTS (SELECT 1 FROM insertada)`, origen, cat.nombre).Scan(&categoriaID)
		if err != nil {
			return fmt.Errorf("guardar categoría %s: %w", cat.nombre, err)
		}
		for _, fila := range cat.filas {
			subastaID, existe := subastas[fila.numero]
			if !existe {
				err = tx.QueryRowContext(ctx, `
					WITH guardada AS (
						INSERT INTO agropecuario.subastas AS s (origen, numero_externo, fecha_subasta, nombre, ubicacion)
						VALUES ($1, $2, $3::date, 'Subacasanare #' || $2::bigint, 'Yopal, Casanare')
						ON CONFLICT (origen, numero_externo) DO UPDATE
							SET fecha_subasta = EXCLUDED.fecha_subasta, activo = true
							WHERE s.fecha_subasta IS DISTINCT FROM EXCLUDED.fecha_subasta OR NOT s.activo
						RETURNING id
					)
					SELECT id FROM guardada UNION ALL
					SELECT id FROM agropecuario.subastas WHERE origen = $1 AND numero_externo = $2
						AND NOT EXISTS (SELECT 1 FROM guardada)`, origen, fila.numero, fila.fecha).Scan(&subastaID)
				if err != nil {
					return fmt.Errorf("guardar subasta %d: %w", fila.numero, err)
				}
				subastas[fila.numero] = subastaID
			}
			_, err := tx.ExecContext(ctx, `
				INSERT INTO agropecuario.precios_subasta_ganado AS p
					(subasta_id, categoria_ganado_id, precio_por_kg, unidad)
				VALUES ($1, $2, $3, 'COP/kg')
				ON CONFLICT (subasta_id, categoria_ganado_id) DO UPDATE
					SET precio_por_kg = EXCLUDED.precio_por_kg, unidad = EXCLUDED.unidad, activo = true
					WHERE (p.precio_por_kg, p.unidad, p.activo)
						IS DISTINCT FROM (EXCLUDED.precio_por_kg, EXCLUDED.unidad, true)`, subastaID, categoriaID, fila.precio)
			if err != nil {
				return fmt.Errorf("guardar precio %s de la subasta %d: %w", cat.nombre, fila.numero, err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx, registrar, origen, "exitosa", detalle); err != nil {
		return err
	}
	return tx.Commit()
}
