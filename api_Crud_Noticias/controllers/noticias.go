package controllers

import (
	"API_CRUD_NOTICIAS/models"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

// NoticiasController operations for Noticias
type NoticiasController struct {
	beego.Controller
}

// URLMapping ...
func (c *NoticiasController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// Post ...
// @Title Post
// @Description create Noticias
// @Param	body		body 	models.Noticias	true		"body for Noticias content"
// @Success 201 {int} models.Noticias
// @Failure 403 body is empty
// @router / [post]
func (c *NoticiasController) Post() {
	var v models.Noticias
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if _, err := models.AddNoticias(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"success": true, "status":201, "Message": "Peticion exitosa Post", "data": v}
		} else {
			c.Data["json"] = map[string]interface{}{"success": false, "status":400, "Message": "Error en el servidor Post: La solicitud contiene un parametro incorrecto o no existe el recurso solicitado"}
		}
	} else {
		c.Data["json"] = map[string]interface{}{"success": false, "status":400, "Message": "Error en el servidor Post: La solicitud contiene un parametro incorrecto o no existe el recurso solicitado"}
	}
	c.ServeJSON()
}

// GetOne ...
// @Title Get One
// @Description get Noticias by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.Noticias
// @Failure 403 :id is empty
// @router /:id [get]
func (c *NoticiasController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v, err := models.GetNoticiasById(id)
	if err != nil {
		logs.Error(err)
		c.Data["json"] = map[string]interface{}{"success": true, "status":400, "Message": "Error en el servidor GetOne: La solicitud contiene un parametro incorrecto o no existe el recurso solicitado"}//Se agrega como mejora a la api, para crear una interfas mejor con el map
	} else {
		c.Data["json"] = map[string]interface{}{"success": true, "status":200, "Message": "Peticion exitosa GetOne", "data": v}
	}
	c.ServeJSON()
}

// GetAll ...
// @Title Get All
// @Description get Noticias
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.Noticias
// @Failure 403
// @router / [get]
func (c *NoticiasController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = 10
	var offset int64

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit: 10 (default is 10)
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	// offset: 0 (default is 0)
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Data["json"] = map[string]interface{}{"success": false, "status":400, "Message": "Error: invalid query key/value pair"}
				c.ServeJSON()
				return
			}
			k, v := kv[0], kv[1]
			query[k] = v
		}
	}

	l, err := models.GetAllNoticias(query, fields, sortby, order, offset, limit)
	if err != nil {
		c.Data["json"] = err.Error()
	} else {
		if l==nil{
			c.Data["json"] = map[string]interface{}{"success": true, "status":400, "Message": "Peticion exitosa GetAll: No se encontraron registros"}
		} else {
			c.Data["json"] = map[string]interface{}{"success": true, "status":200, "Message": "Peticion exitosa GetAll", "data": l}
		}
	}
	c.ServeJSON()
}

// Put ...
// @Title Put
// @Description update the Noticias
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.Noticias	true		"body for Noticias content"
// @Success 200 {object} models.Noticias
// @Failure 403 :id is not int
// @router /:id [put]
func (c *NoticiasController) Put() {
	if !c.autorizarGestionInterna() {
		return
	}
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v := models.Noticias{Id: id}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if err := models.UpdateNoticiasById(&v); err == nil {
			c.Data["json"] = map[string]interface{}{"success": true, "status":200, "Message": "Peticion exitosa Put"}
		} else {
			c.Data["json"] = map[string]interface{}{"success": false, "status":400, "Message": "Error en el servidor Put: La solicitud contiene un parametro incorrecto o no existe el recurso solicitado"}
		}
	} else {
		c.Data["json"] = map[string]interface{}{"success": false, "status":400, "Message": "Error en el servidor Put: La solicitud contiene un parametro incorrecto o no existe el recurso solicitado"}
	}
	c.ServeJSON()
}

// Delete ...
// @Title Delete
// @Description delete the Noticias
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 403 id is empty
// @router /:id [delete]
func (c *NoticiasController) Delete() {
	if !c.autorizarGestionInterna() {
		return
	}
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.responderGestion(http.StatusBadRequest, "ID de noticia inválido", nil)
		return
	}
	switch err := models.DeleteNoticias(id); {
	case errors.Is(err, orm.ErrNoRows):
		c.responderGestion(http.StatusNotFound, "Noticia no encontrada", nil)
	case err != nil:
		logs.Error(err)
		c.responderGestion(http.StatusInternalServerError, "No fue posible eliminar la noticia", nil)
	default:
		c.Data["json"] = map[string]interface{}{"success": true, "status": 200, "Message": "Peticion exitosa Delete", "id": id}
		c.ServeJSON()
	}
}
