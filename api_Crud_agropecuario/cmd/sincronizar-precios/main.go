package main

import (
	"API_CRUD_AGROPECUARIO/config"
	"API_CRUD_AGROPECUARIO/internal/sincronizacion"
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	archivo := flag.String("archivo", "", "HTML guardado para pruebas de desarrollo")
	verificar := flag.Bool("verificar", false, "validar el HTML sin conectarse a PostgreSQL")
	programada := flag.Bool("programada", false, "exigir una subasta publicada para la fecha de Colombia")
	rutaLog := flag.String("log", "", "archivo de registro de la ejecución")
	flag.Parse()
	log.SetFlags(log.Ldate | log.Ltime | log.LUTC)
	log.SetOutput(os.Stdout)
	if *rutaLog != "" {
		registro, err := os.OpenFile(*rutaLog, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
		if err != nil {
			log.Fatal(err)
		}
		defer registro.Close()
		log.SetOutput(registro)
	}

	mensaje, err := ejecutar(*archivo, *verificar, *programada)
	if errors.Is(err, sincronizacion.ErrEnCurso) {
		log.Print("pendiente: " + err.Error())
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	log.Print(mensaje)
}

func ejecutar(archivo string, verificar, programada bool) (string, error) {
	ctx := context.Background()
	if verificar {
		return sincronizacion.Verificar(ctx, archivo)
	}

	dsn, err := config.Postgres()
	if err != nil {
		return "", err
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return "", err
	}
	defer db.Close()
	return sincronizacion.Ejecutar(ctx, db, archivo, programada)
}
