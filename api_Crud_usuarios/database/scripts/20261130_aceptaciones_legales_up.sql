CREATE TABLE IF NOT EXISTS usuarios.aceptaciones_legales (
    usuario_id bigint NOT NULL REFERENCES usuarios.usuarios (id) ON DELETE CASCADE,
    documento text NOT NULL CHECK (documento IN ('terminos', 'privacidad')),
    version text NOT NULL CHECK (btrim(version) <> ''),
    aceptado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (usuario_id, documento, version)
);
