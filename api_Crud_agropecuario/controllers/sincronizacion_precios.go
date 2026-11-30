package controllers

import (
	"API_CRUD_AGROPECUARIO/internal/sincronizacion"
	"crypto/subtle"
	"errors"
	"net/http"

	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

func (c *SectorController) SincronizarPrecios() {
	clave := beego.AppConfig.DefaultString("clave_interna", "")
	recibida := c.Ctx.Request.Header.Get("X-Agrocampo-Interno")
	if len(clave) < 32 || subtle.ConstantTimeCompare([]byte(clave), []byte(recibida)) != 1 {
		c.responderSincronizacion(http.StatusForbidden, "La sincronización requiere acceso interno.")
		return
	}

	db, err := orm.GetDB()
	if err != nil {
		logs.Error("Sincronización de precios: %v", err)
		c.responderSincronizacion(http.StatusInternalServerError, "No fue posible iniciar la sincronización.")
		return
	}
	resultado, err := sincronizacion.Ejecutar(c.Ctx.Request.Context(), db, "", false)
	switch {
	case errors.Is(err, sincronizacion.ErrEnCurso):
		c.responderSincronizacion(http.StatusConflict, err.Error())
	case err != nil:
		logs.Error("Sincronización de precios: %v", err)
		c.responderSincronizacion(http.StatusBadGateway, "No fue posible importar los precios de Subacasanare.")
	default:
		c.responderSincronizacion(http.StatusOK, resultado)
	}
}

func (c *SectorController) responderSincronizacion(status int, mensaje string) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = map[string]any{
		"success": status == http.StatusOK,
		"message": mensaje,
	}
	c.ServeJSON()
}
