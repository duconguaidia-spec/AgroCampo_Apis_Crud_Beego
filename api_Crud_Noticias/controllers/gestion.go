package controllers

import (
	"API_CRUD_NOTICIAS/models"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/beego/beego/v2/core/logs"
	"github.com/lib/pq"
)

func (c *NoticiasController) autorizarGestionInterna() bool {
	clave := os.Getenv("AGROCAMPO_CLAVE_INTERNA")
	if len(clave) >= 32 && subtle.ConstantTimeCompare([]byte(clave), []byte(c.Ctx.Input.Header("X-Agrocampo-Interno"))) == 1 {
		return true
	}
	c.responderGestion(http.StatusForbidden, "La gestión de noticias requiere acceso interno", nil)
	return false
}

func (c *NoticiasController) Editar() {
	if !c.autorizarGestionInterna() {
		return
	}
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.responderGestion(http.StatusBadRequest, "ID de noticia inválido", nil)
		return
	}
	var datos models.EdicionNoticia
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &datos); err != nil {
		c.responderGestion(http.StatusBadRequest, "Envía un objeto JSON válido", nil)
		return
	}
	datos.Titulo = strings.TrimSpace(datos.Titulo)
	datos.Resumen = strings.TrimSpace(datos.Resumen)
	if datos.Titulo == "" || datos.Resumen == "" {
		c.responderGestion(http.StatusBadRequest, "Completa el título y la descripción", nil)
		return
	}
	if utf8.RuneCountInString(datos.Titulo) > 240 || (datos.Fuente != nil && utf8.RuneCountInString(*datos.Fuente) > 240) {
		c.responderGestion(http.StatusBadRequest, "El título y la fuente admiten hasta 240 caracteres cada uno", nil)
		return
	}

	noticia, err := models.EditarNoticia(c.Ctx.Request.Context(), id, datos)
	var errorBD *pq.Error
	switch {
	case errors.Is(err, sql.ErrNoRows):
		c.responderGestion(http.StatusNotFound, "Noticia no encontrada", nil)
	case errors.As(err, &errorBD) && errorBD.Code == "23503":
		c.responderGestion(http.StatusBadRequest, "Selecciona una categoría disponible", nil)
	case err != nil:
		logs.Error(err)
		c.responderGestion(http.StatusInternalServerError, "No fue posible guardar la noticia", nil)
	default:
		c.responderGestion(http.StatusOK, "", noticia)
	}
}

func (c *NoticiasController) responderGestion(status int, mensaje string, datos any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = map[string]any{"success": status < 400, "message": mensaje, "data": datos}
	c.ServeJSON()
}
