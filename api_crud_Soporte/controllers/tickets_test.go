package controllers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	beecontext "github.com/beego/beego/v2/server/web/context"
)

func TestConsultaDeTicketsRequiereClaveInterna(t *testing.T) {
	const clave = "clave-interna-de-prueba-para-soporte"
	casos := []struct {
		nombre, configurada, recibida string
		estado                        int
	}{
		{"sin credencial", clave, "", http.StatusForbidden},
		{"credencial incorrecta", clave, "clave-distinta", http.StatusForbidden},
		{"sin configurar", "", "", http.StatusForbidden},
		{"credencial valida y cursor invalido", clave, clave, http.StatusBadRequest},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			t.Setenv("AGROCAMPO_CLAVE_INTERNA", caso.configurada)
			r := httptest.NewRequest(http.MethodGet, "/v1/tickets/?antes_de=-1", nil)
			r.Header.Set("X-Agrocampo-Interno", caso.recibida)
			w := httptest.NewRecorder()
			ctx := beecontext.NewContext()
			ctx.Reset(w, r)
			c := &TicketsController{}
			c.Init(ctx, "TicketsController", "Get", c)
			c.Get()
			if w.Code != caso.estado {
				t.Fatalf("esperaba %d, recibió %d: %s", caso.estado, w.Code, w.Body)
			}
		})
	}
}
