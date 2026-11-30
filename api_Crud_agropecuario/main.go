package main

import (
	"API_CRUD_AGROPECUARIO/config"
	_ "API_CRUD_AGROPECUARIO/routers"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/filter/cors"
	_ "github.com/lib/pq"
)

func main() {
	dsn, err := config.Postgres()
	if err != nil {
		panic(err)
	}
	if err := orm.RegisterDataBase("default", "postgres", dsn); err != nil {
		panic(err)
	}

	// Swagger en modo dev
	if beego.BConfig.RunMode == "dev" {
		beego.BConfig.WebConfig.DirectoryIndex = true
		beego.BConfig.WebConfig.StaticDir["/swagger"] = "swagger"
	}

	// Configuración CORS
	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			"PUT",
			"PATCH",
			"GET",
			"POST",
			"OPTIONS",
			"DELETE",
		},
		AllowHeaders: []string{
			"Origin",
			"x-requested-with",
			"content-type",
			"accept",
			"origin",
			"authorization",
			"x-csrftoken",
		},
		ExposeHeaders:    []string{"content-length"},
		AllowCredentials: false,
	}))

	// Ejecutar servidor
	beego.Run()
}
