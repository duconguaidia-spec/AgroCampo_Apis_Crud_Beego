package sincronizacion

import (
	"strings"
	"testing"
)

func TestLeerFuente(t *testing.T) {
	const encabezado = `<tr><th>Fecha Subasta</th><th>Cant</th><th>Vr. Promedio</th><th>Vr. Maximo</th></tr>`
	const fila = `<tr><td>2012 : 2026-11-26 <small>(jueves)</small></td><td>18</td><td>$&nbsp;7.644,50</td><td>$ 8.500</td></tr>`
	documento := `<div><div><h1>Historico de precios.</h1></div><table><tr><th>Hembra de levante</th></tr>` + encabezado + fila +
		`<tr></tr><tr><th><svg><text>7.644,50</text></svg></th></tr><tr><th>Macho gordo</th></tr>` + encabezado + `</table></div>`
	categorias, err := leerFuente(strings.NewReader(documento), "2026-11-27")
	if err != nil {
		t.Fatal(err)
	}
	if len(categorias) != 2 || categorias[0].nombre != "HEMBRA DE LEVANTE" || len(categorias[0].filas) != 1 || len(categorias[1].filas) != 0 {
		t.Fatalf("categorías inesperadas: %+v", categorias)
	}
	if got := categorias[0].filas[0]; got != (cotizacion{2012, "2026-11-26", "7644.50"}) {
		t.Errorf("cotización inesperada: %+v", got)
	}

	for _, caso := range []struct{ nombre, original, sustituto string }{
		{"encabezado cambiado", "Vr. Promedio", "Valor total"},
		{"separador inválido", "7.644,50", "7,644.50"},
		{"fecha inválida", "2026-11-26", "2026-11-31"},
		{"fila repetida", fila, fila + fila},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := leerFuente(strings.NewReader(strings.Replace(documento, caso.original, caso.sustituto, 1)), "2026-11-27"); err == nil {
				t.Fatal("se aceptó un documento inválido")
			}
		})
	}
}
