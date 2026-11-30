package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/joho/godotenv"
)

// Postgres configura el CRUD y el comando con el mismo app.conf y .env.
func Postgres() (string, error) {
	if err := loadProjectEnv(); err != nil {
		return "", err
	}
	if err := beego.LoadAppConfig("ini", "conf/app.conf"); err != nil {
		return "", err
	}

	usuario, _ := beego.AppConfig.String("PGuser")
	clave, _ := beego.AppConfig.String("PGpass")
	host, _ := beego.AppConfig.String("PGhost")
	puerto, _ := beego.AppConfig.String("PGport")
	base, _ := beego.AppConfig.String("PGdb")
	esquema, _ := beego.AppConfig.String("PGsschema")
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(usuario, clave),
		Host:     net.JoinHostPort(host, puerto),
		Path:     "/" + base,
		RawQuery: url.Values{"sslmode": {"disable"}, "search_path": {esquema}}.Encode(),
	}
	return dsn.String(), nil
}

// loadProjectEnv permite ejecutar este CRUD desde su carpeta y reutilizar el .env de la raíz.
func loadProjectEnv() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			return godotenv.Load(envPath)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return errors.New("no se encontró el archivo .env en la carpeta del proyecto ni en sus carpetas superiores")
		}
		dir = parent
	}
}
