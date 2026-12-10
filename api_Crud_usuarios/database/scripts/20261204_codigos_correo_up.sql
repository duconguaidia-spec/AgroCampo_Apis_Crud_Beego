ALTER TABLE usuarios.usuarios ADD COLUMN IF NOT EXISTS verificado boolean NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS usuarios.codigos_correo (
    correo text NOT NULL,
    proposito text NOT NULL CHECK (proposito IN ('registro', 'recuperacion')),
    codigo_hash text NOT NULL,
    enviado_en timestamptz NOT NULL,
    expira_en timestamptz NOT NULL,
    intentos_restantes integer NOT NULL CHECK (intentos_restantes BETWEEN 0 AND 5),
    PRIMARY KEY (correo, proposito)
);
