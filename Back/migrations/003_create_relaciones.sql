-- Migración 003: Seguimientos, guardados, puntuaciones y comentarios

-- Seguimientos entre usuarios
CREATE TABLE IF NOT EXISTS seguimientos (
    seguidor_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    seguido_id  UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (seguidor_id, seguido_id),
    CHECK (seguidor_id <> seguido_id)
);

CREATE INDEX idx_seguimientos_seguido ON seguimientos(seguido_id);

-- Platos guardados por usuario
CREATE TABLE IF NOT EXISTS guardados (
    usuario_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    plato_id   UUID NOT NULL REFERENCES platos(id)   ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (usuario_id, plato_id)
);

-- Puntuaciones (sabor, facilidad, costo, tiempo — escala 1-5)
CREATE TABLE IF NOT EXISTS puntuaciones (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plato_id   UUID NOT NULL REFERENCES platos(id)   ON DELETE CASCADE,
    usuario_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    sabor      SMALLINT NOT NULL CHECK (sabor BETWEEN 1 AND 5),
    facilidad  SMALLINT NOT NULL CHECK (facilidad BETWEEN 1 AND 5),
    costo      SMALLINT NOT NULL CHECK (costo BETWEEN 1 AND 5),
    tiempo     SMALLINT NOT NULL CHECK (tiempo BETWEEN 1 AND 5),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (plato_id, usuario_id)  -- un usuario, una puntuación por plato
);

-- Comentarios
CREATE TABLE IF NOT EXISTS comentarios (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plato_id   UUID NOT NULL REFERENCES platos(id)   ON DELETE CASCADE,
    usuario_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    texto      VARCHAR(1000) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_comentarios_plato ON comentarios(plato_id, created_at DESC);
