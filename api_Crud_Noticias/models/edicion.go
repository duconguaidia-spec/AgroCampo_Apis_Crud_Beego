package models

import (
	"context"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type EdicionNoticia struct {
	Titulo      string     `json:"titulo"`
	Resumen     string     `json:"resumen"`
	Cuerpo      *string    `json:"cuerpo"`
	CategoriaID *int       `json:"categoria_id"`
	Fuente      *string    `json:"fuente"`
	ImagenURL   *string    `json:"imagen_url"`
	PublicadaEn *time.Time `json:"publicada_en"`
}

func EditarNoticia(ctx context.Context, id int, datos EdicionNoticia) (Noticias, error) {
	var noticia Noticias
	db, err := orm.GetDB()
	if err != nil {
		return noticia, err
	}
	err = db.QueryRowContext(ctx, `
		UPDATE noticias.noticias
		SET titulo = $2, resumen = $3, categoria_id = COALESCE($4, categoria_id),
		    fuente = CASE WHEN $5::text IS NULL THEN fuente ELSE NULLIF($5, '') END,
		    imagen_url = COALESCE($6, imagen_url), publicada_en = COALESCE($7, publicada_en),
		    cuerpo = CASE WHEN $8::text IS NULL THEN cuerpo ELSE NULLIF($8, '') END,
		    fecha_modificacion = now()
		WHERE id = $1
		RETURNING id, categoria_id, autor_id, titulo, resumen, COALESCE(cuerpo, ''),
		          COALESCE(fuente, ''), COALESCE(imagen_url, ''), COALESCE(url_video, ''),
		          estado, acceso_limitado, publicada_en, fecha_creacion, fecha_modificacion`,
		id, datos.Titulo, datos.Resumen, datos.CategoriaID, datos.Fuente, datos.ImagenURL, datos.PublicadaEn, datos.Cuerpo,
	).Scan(&noticia.Id, &noticia.CategoriaId, &noticia.IdUsuario, &noticia.Titulo, &noticia.Resumen,
		&noticia.Cuerpo, &noticia.Fuente, &noticia.ImagenDestacada, &noticia.UrlVideo, &noticia.Estado,
		&noticia.AccesoLimitado, &noticia.FechaNoticia, &noticia.FechaCreacion, &noticia.FechaModificacion)
	return noticia, err
}
