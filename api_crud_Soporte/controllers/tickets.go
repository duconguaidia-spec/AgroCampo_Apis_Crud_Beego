package controllers

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type TicketsController struct{ beego.Controller }

type ticketSoporte struct {
	ID            int    `json:"id"`
	UsuarioID     int    `json:"usuario_id"`
	Nombre        string `json:"nombre"`
	Rol           string `json:"rol"`
	Asunto        string `json:"asunto"`
	Descripcion   string `json:"descripcion"`
	FechaCreacion string `json:"fecha_creacion,omitempty"`
}

const ticketsPorPagina = 20

func (c *TicketsController) Get() {
	c.Ctx.Output.Header("Cache-Control", "private, no-store")
	clave := os.Getenv("AGROCAMPO_CLAVE_INTERNA")
	if len(clave) < 32 || subtle.ConstantTimeCompare([]byte(clave), []byte(c.Ctx.Input.Header("X-Agrocampo-Interno"))) != 1 {
		c.responderConsulta(http.StatusForbidden, nil, "La consulta de reportes requiere acceso interno")
		return
	}

	var antesDe sql.NullInt64
	if cursor := c.GetString("antes_de"); cursor != "" {
		id, err := strconv.ParseInt(cursor, 10, 64)
		if err != nil || id <= 0 {
			c.responderConsulta(http.StatusBadRequest, nil, "El cursor de reportes no es válido")
			return
		}
		antesDe = sql.NullInt64{Int64: id, Valid: true}
	}

	db, err := orm.GetDB()
	if err != nil {
		c.responderConsulta(http.StatusInternalServerError, nil, "No fue posible consultar los reportes")
		return
	}
	rows, err := db.QueryContext(c.Ctx.Request.Context(), `
		SELECT t.id, COALESCE(t.usuario_id, 0), concat_ws(' ', u.nombre, u.apellido),
		       COALESCE(r.nombre, ''), COALESCE(t.asunto, ''), COALESCE(t.descripcion, ''),
		       COALESCE(to_jsonb(t)->>'fecha_creacion', '')
		FROM soporte.tickets_soporte t
		LEFT JOIN usuarios.usuarios u ON u.id = t.usuario_id
		LEFT JOIN usuarios.roles r ON r.id = u.rol_id
		WHERE ($1::bigint IS NULL OR t.id < $1)
		ORDER BY t.id DESC
		LIMIT $2`, antesDe, ticketsPorPagina+1)
	if err != nil {
		c.responderConsulta(http.StatusInternalServerError, nil, "No fue posible consultar los reportes")
		return
	}
	defer rows.Close()

	tickets := make([]ticketSoporte, 0, ticketsPorPagina+1)
	for rows.Next() {
		var ticket ticketSoporte
		if err := rows.Scan(&ticket.ID, &ticket.UsuarioID, &ticket.Nombre, &ticket.Rol, &ticket.Asunto, &ticket.Descripcion, &ticket.FechaCreacion); err != nil {
			c.responderConsulta(http.StatusInternalServerError, nil, "No fue posible leer los reportes")
			return
		}
		tickets = append(tickets, ticket)
	}
	if rows.Err() != nil {
		c.responderConsulta(http.StatusInternalServerError, nil, "No fue posible leer todos los reportes")
		return
	}

	var siguiente *int
	if len(tickets) > ticketsPorPagina {
		tickets = tickets[:ticketsPorPagina]
		siguiente = &tickets[ticketsPorPagina-1].ID
	}
	c.responderConsulta(http.StatusOK, map[string]any{"tickets": tickets, "siguiente_antes_de": siguiente}, "")
}

func (c *TicketsController) responderConsulta(estado int, datos any, mensaje string) {
	c.Ctx.Output.SetStatus(estado)
	c.Data["json"] = map[string]any{"success": estado < 400, "data": datos, "message": mensaje}
	c.ServeJSON()
}

func (c *TicketsController) Post() {
	var datos struct {
		Usuario     int `json:"usuario_id"`
		Asunto      string
		Descripcion string
	}
	if json.Unmarshal(c.Ctx.Input.RequestBody, &datos) != nil || datos.Usuario <= 0 || strings.TrimSpace(datos.Descripcion) == "" || utf8.RuneCountInString(datos.Descripcion) > 10000 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]any{"success": false, "message": "Describe la solicitud (máximo 10 000 caracteres)"}
		c.ServeJSON()
		return
	}
	db, err := orm.GetDB()
	var id int
	if err == nil {
		err = db.QueryRowContext(c.Ctx.Request.Context(), `INSERT INTO soporte.tickets_soporte(usuario_id,asunto,descripcion) VALUES($1,$2,$3) RETURNING id`, datos.Usuario, datos.Asunto, datos.Descripcion).Scan(&id)
	}
	if err != nil {
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]any{"success": false}
	} else {
		c.Ctx.Output.SetStatus(201)
		c.Data["json"] = map[string]any{"success": true, "data": map[string]int{"id": id}}
	}
	c.ServeJSON()
}
