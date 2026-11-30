package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/beego/beego/v2/client/orm"
)

func (c *SectorController) estadisticasGanado() {
	db, err := orm.GetDB()
	var datos []byte
	if err == nil {
		err = db.QueryRowContext(c.Ctx.Request.Context(), consultaEstadisticasGanado, "subacasanare").Scan(&datos)
	}
	if err != nil {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		c.Data["json"] = map[string]any{"success": false, "message": "No fue posible consultar las estadísticas de ganado"}
	} else {
		c.Data["json"] = map[string]any{"success": true, "data": json.RawMessage(datos)}
	}
	c.ServeJSON()
}

const consultaEstadisticasGanado = `
	WITH carga AS (
		SELECT max(finalizada_en) AS fecha FROM agropecuario.importaciones_precios
		WHERE origen = $1 AND resultado = 'exitosa'
	), subastas AS (
		SELECT id, fecha_subasta, numero_externo, nombre
		FROM agropecuario.subastas
		WHERE activo AND origen = CASE WHEN (SELECT fecha FROM carga) IS NULL THEN '' ELSE $1 END
		ORDER BY fecha_subasta DESC, numero_externo DESC NULLS LAST, id DESC
		LIMIT 4
	), categorias AS (
		SELECT id, nombre FROM agropecuario.categorias_ganado
		WHERE activo AND origen = CASE WHEN (SELECT fecha FROM carga) IS NULL THEN '' ELSE $1 END
	), cotizaciones AS (
		SELECT coalesce(json_agg(json_build_object(
			'subasta_id', s.id, 'categoria_id', c.id, 'fecha', s.fecha_subasta,
			'numero_externo', s.numero_externo, 'categoria', c.nombre, 'precio', p.precio_por_kg
		) ORDER BY s.fecha_subasta DESC, s.numero_externo DESC NULLS LAST, s.id DESC, c.nombre, c.id), '[]'::json) AS filas
		FROM subastas s CROSS JOIN categorias c
		LEFT JOIN agropecuario.precios_subasta_ganado p
			ON p.subasta_id = s.id AND p.categoria_ganado_id = c.id AND p.activo
	)
	SELECT json_build_object(
		'ultima_carga', (SELECT fecha FROM carga),
		'revision', md5(cotizaciones.filas::text),
		'cotizaciones', cotizaciones.filas,
		'subastas', (SELECT coalesce(json_agg(s ORDER BY fecha_subasta DESC, numero_externo DESC NULLS LAST, id DESC), '[]'::json) FROM subastas s),
		'categorias', (SELECT coalesce(json_agg(c ORDER BY nombre, id), '[]'::json) FROM categorias c),
		'subastas_propias', (
			SELECT coalesce(json_agg(json_build_object('id', id, 'nombre', nombre, 'fecha_subasta', fecha_subasta)
				ORDER BY fecha_subasta DESC, id DESC), '[]'::json)
			FROM agropecuario.subastas WHERE activo AND origen = ''
		),
		'categorias_propias', (
			SELECT coalesce(json_agg(json_build_object('id', id, 'nombre', nombre)
				ORDER BY nombre, id), '[]'::json)
			FROM agropecuario.categorias_ganado WHERE activo AND origen = ''
		)
	) FROM cotizaciones
`
