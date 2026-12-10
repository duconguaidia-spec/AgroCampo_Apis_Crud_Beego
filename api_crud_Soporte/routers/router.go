// @APIVersion 1.0.0
// @Title beego Test API
// @Description beego has a very cool tools to autogenerate documents for your API
// @Contact astaxie@gmail.com
// @TermsOfServiceUrl http://beego.me/
// @License Apache 2.0
// @LicenseUrl http://www.apache.org/licenses/LICENSE-2.0.html
package routers

import (
	"api_crud_soporte/controllers"
	_ "api_crud_soporte/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	beego.Router("/v1/tickets/", &controllers.TicketsController{}, "get:Get;post:Post")
	ns := beego.NewNamespace("/v1",

		beego.NSNamespace("/categoriapreguntas",
			beego.NSInclude(
				&controllers.CategoriapreguntasController{},
			),
		),

		beego.NSNamespace("/preguntafrecuente",
			beego.NSInclude(
				&controllers.PreguntafrecuenteController{},
			),
		),
	)
	beego.AddNamespace(ns)
}
