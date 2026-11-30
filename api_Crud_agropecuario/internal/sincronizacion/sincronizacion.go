package sincronizacion

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"
)

var ErrEnCurso = errors.New("Ya hay una sincronización de precios en curso.")

const bloqueoPrecios = "agrocampo:precios:" + origen

func Verificar(ctx context.Context, archivo string) (string, error) {
	hoy, err := fechaColombia()
	if err != nil {
		return "", err
	}
	categorias, err := descargar(ctx, archivo, hoy)
	if err != nil {
		return "", err
	}
	total, ultima := resumen(categorias)
	return fmt.Sprintf("HTML válido: %d categorías, %d cotizaciones, última subasta %s", len(categorias), total, ultima), nil
}

// Ejecutar importa una publicación y registra su resultado. El mismo bloqueo
// coordina el CRUD, la tarea de Windows y el comando manual.
func Ejecutar(ctx context.Context, db *sql.DB, archivo string, programada bool) (string, error) {
	hoy, err := fechaColombia()
	if err != nil {
		return "", err
	}
	ctx, cancelar := context.WithTimeout(ctx, 75*time.Second)
	defer cancelar()

	conn, err := db.Conn(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	var bloqueo bool
	if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(hashtext($1))", bloqueoPrecios).Scan(&bloqueo); err != nil {
		// Se desconoce si PostgreSQL alcanzó a adquirir el bloqueo.
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		return "", err
	}
	if !bloqueo {
		_, err := conn.ExecContext(ctx, registrar, origen, "pendiente", ErrEnCurso.Error())
		if err != nil {
			return "", err
		}
		return "", ErrEnCurso
	}
	defer func() {
		ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancelar()
		var liberado bool
		if err := conn.QueryRowContext(ctx, "SELECT pg_advisory_unlock(hashtext($1))", bloqueoPrecios).Scan(&liberado); err != nil || !liberado {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()

	detalle, resultado, err := importar(ctx, conn, archivo, hoy, programada)
	if resultado != "exitosa" {
		auditoria, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		_, errRegistro := conn.ExecContext(auditoria, registrar, origen, resultado, detalle)
		err = errors.Join(err, errRegistro)
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", resultado, err)
	}
	if resultado == "exitosa" {
		return "Carga completada. " + detalle, nil
	}
	return resultado + ": " + detalle, nil
}

func fechaColombia() (string, error) {
	bogota, err := time.LoadLocation("America/Bogota")
	if err != nil {
		return "", err
	}
	return time.Now().In(bogota).Format(time.DateOnly), nil
}

func importar(ctx context.Context, conn *sql.Conn, archivo, hoy string, programada bool) (detalle string, resultado string, err error) {
	categorias, err := descargar(ctx, archivo, hoy)
	if err != nil {
		return err.Error(), "error", err
	}
	total, ultima := resumen(categorias)
	if programada && ultima != hoy {
		return "resultados de " + hoy + " aún sin publicar; última fecha visible: " + ultima, "pendiente", nil
	}
	detalle = fmt.Sprintf("%d categorías, %d cotizaciones, última subasta %s", len(categorias), total, ultima)
	if err := guardar(ctx, conn, categorias, ultima, detalle); err != nil {
		return err.Error(), "error", err
	}
	return detalle, "exitosa", nil
}
func descargar(ctx context.Context, archivo, hoy string) ([]categoria, error) {
	var contenido io.ReadCloser
	if archivo != "" {
		f, err := os.Open(archivo)
		if err != nil {
			return nil, err
		}
		contenido = f
	} else {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fuente, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "AgroCampo/1.0 (sincronización de precios)")
		cliente := &http.Client{Timeout: 30 * time.Second}
		resp, err := cliente.Do(req)
		if err != nil {
			return nil, err
		}
		contenido = resp.Body
		if resp.StatusCode != http.StatusOK {
			contenido.Close()
			return nil, fmt.Errorf("Subacasanare respondió HTTP %d", resp.StatusCode)
		}
	}
	defer contenido.Close()
	const maxBytes = 8 << 20
	cuerpo, err := io.ReadAll(io.LimitReader(contenido, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(cuerpo) > maxBytes {
		return nil, fmt.Errorf("el HTML supera el tamaño máximo")
	}
	return leerFuente(bytes.NewReader(cuerpo), hoy)
}

func resumen(categorias []categoria) (int, string) {
	var total int
	var ultima string
	for _, categoria := range categorias {
		total += len(categoria.filas)
		for _, fila := range categoria.filas {
			ultima = max(ultima, fila.fecha)
		}
	}
	return total, ultima
}
