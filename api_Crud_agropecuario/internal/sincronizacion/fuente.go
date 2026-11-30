package sincronizacion

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

const fuente = "https://www.subacasanare.com/Precios"
const origen = "subacasanare"

var (
	subastaPublicada = regexp.MustCompile(`^([1-9][0-9]*)\s*:\s*(\d{4}-\d{2}-\d{2})(?:\s*\([[:alpha:]áéíóúÁÉÍÓÚ]+\))?$`)
	precioColombiano = regexp.MustCompile(`^\$\s*((?:[0-9]+|[0-9]{1,3}(?:\.[0-9]{3})+)(?:,[0-9]{1,2})?)$`)
)

type cotizacion struct {
	numero int64
	fecha  string
	precio string
}

type categoria struct {
	nombre string
	filas  []cotizacion
}

func texto(n *html.Node) string {
	var b strings.Builder
	for hijo := range n.Descendants() {
		if hijo.Type == html.TextNode {
			b.WriteString(hijo.Data)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func leerFuente(r io.Reader, hoy string) ([]categoria, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	var tablas []*html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "h1" {
			continue
		}
		titulo := strings.ToLower(texto(n))
		if titulo != "historico de precios." && titulo != "histórico de precios." {
			continue
		}
		for seccion := n.Parent; seccion != nil && seccion.Data != "body"; seccion = seccion.Parent {
			for hijo := range seccion.ChildNodes() {
				if hijo.Type == html.ElementNode && hijo.Data == "table" {
					tablas = append(tablas, hijo)
				}
			}
			if len(tablas) > 0 {
				break
			}
		}
		break
	}
	if len(tablas) == 0 {
		return nil, fmt.Errorf("no se encontraron las tablas del histórico")
	}
	categorias := make([]categoria, 0, len(tablas))
	nombres := map[string]bool{}
	fechas := map[int64]string{}
	for _, tabla := range tablas {
		for _, filas := range filasPorCategoria(tabla) {
			cat, err := leerCategoria(filas, hoy, fechas)
			if err != nil {
				return nil, err
			}
			if nombres[cat.nombre] {
				return nil, fmt.Errorf("categoría repetida: %s", cat.nombre)
			}
			nombres[cat.nombre] = true
			categorias = append(categorias, cat)
		}
	}
	if len(fechas) == 0 {
		return nil, fmt.Errorf("el histórico no contiene cotizaciones")
	}
	return categorias, nil
}

func filasPorCategoria(tabla *html.Node) [][][]string {
	var grupos [][][]string
	var grupo [][]string
	for n := range tabla.Descendants() {
		if n.Type != html.ElementNode || n.Data != "tr" {
			continue
		}
		var celdas []string
		cabecera := false
		grafica := false
		for celda := range n.ChildNodes() {
			if celda.Type == html.ElementNode && (celda.Data == "th" || celda.Data == "td") {
				celdas = append(celdas, texto(celda))
				cabecera = celda.Data == "th"
				for elemento := range celda.Descendants() {
					if elemento.Type == html.ElementNode && elemento.Data == "svg" {
						grafica = true
						break
					}
				}
			}
		}
		if len(celdas) == 0 || (len(celdas) == 1 && cabecera && grafica) {
			continue
		}
		if len(celdas) == 1 && cabecera && len(grupo) > 0 {
			grupos = append(grupos, grupo)
			grupo = nil
		}
		grupo = append(grupo, celdas)
	}
	return append(grupos, grupo)
}

func leerCategoria(filas [][]string, hoy string, fechas map[int64]string) (categoria, error) {
	if len(filas) < 2 || len(filas[0]) != 1 || filas[0][0] == "" || utf8.RuneCountInString(filas[0][0]) > 120 {
		return categoria{}, fmt.Errorf("no se reconoció el encabezado de una categoría")
	}
	cat := categoria{nombre: norm.NFC.String(strings.ToUpper(filas[0][0]))}
	encabezados := filas[1]
	fechaCol := slices.Index(encabezados, "Fecha Subasta")
	precioCol := slices.Index(encabezados, "Vr. Promedio")
	maximoCol := slices.Index(encabezados, "Vr. Maximo")
	if fechaCol < 0 || precioCol < 0 || maximoCol < 0 {
		return categoria{}, fmt.Errorf("%s: no se reconocieron las columnas publicadas", cat.nombre)
	}
	vistas := map[int64]bool{}
	for _, fila := range filas[2:] {
		if len(fila) <= max(fechaCol, precioCol, maximoCol) {
			return categoria{}, fmt.Errorf("%s: fila incompleta", cat.nombre)
		}
		m := subastaPublicada.FindStringSubmatch(fila[fechaCol])
		if m == nil {
			return categoria{}, fmt.Errorf("%s: número o fecha de subasta inválidos", cat.nombre)
		}
		numero, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || vistas[numero] {
			return categoria{}, fmt.Errorf("%s: subasta inválida o repetida: %s", cat.nombre, m[1])
		}
		fecha := m[2]
		if _, err := time.Parse(time.DateOnly, fecha); err != nil || fecha > hoy || (fechas[numero] != "" && fechas[numero] != fecha) {
			return categoria{}, fmt.Errorf("%s: fecha inválida o inconsistente para la subasta %d", cat.nombre, numero)
		}
		precio, err := leerPrecio(fila[precioCol])
		maximo, errMax := leerPrecio(fila[maximoCol])
		valor, _ := strconv.ParseFloat(precio, 64)
		tope, _ := strconv.ParseFloat(maximo, 64)
		if err != nil || errMax != nil || valor > tope {
			return categoria{}, fmt.Errorf("%s: precio inválido para la subasta %d", cat.nombre, numero)
		}
		vistas[numero] = true
		fechas[numero] = fecha
		cat.filas = append(cat.filas, cotizacion{numero: numero, fecha: fecha, precio: precio})
	}
	return cat, nil
}

func leerPrecio(celda string) (string, error) {
	m := precioColombiano.FindStringSubmatch(celda)
	if m != nil {
		decimal := strings.NewReplacer(".", "", ",", ".").Replace(m[1])
		if valor, err := strconv.ParseFloat(decimal, 64); err == nil && valor > 0 && valor < 1e10 {
			return decimal, nil
		}
	}
	return "", fmt.Errorf("precio colombiano inválido")
}
