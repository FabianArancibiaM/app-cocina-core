-- Migración 002: Tablas de platos, ingredientes y tags

CREATE TABLE IF NOT EXISTS platos (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id     UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    nombre         VARCHAR(150) NOT NULL,
    descripcion    VARCHAR(500),
    foto_url       TEXT,
    tiempo_minutos INT NOT NULL DEFAULT 0,
    pasos          TEXT NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_platos_usuario_id  ON platos(usuario_id);
CREATE INDEX idx_platos_created_at  ON platos(created_at DESC);

-- Ingredientes (catálogo global)
CREATE TABLE IF NOT EXISTS ingredientes (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre  VARCHAR(100) NOT NULL UNIQUE,
    unidad  VARCHAR(30)
);

CREATE INDEX idx_ingredientes_nombre ON ingredientes(nombre);

-- Relación plato ↔ ingrediente
CREATE TABLE IF NOT EXISTS plato_ingredientes (
    plato_id       UUID NOT NULL REFERENCES platos(id) ON DELETE CASCADE,
    ingrediente_id UUID NOT NULL REFERENCES ingredientes(id) ON DELETE CASCADE,
    cantidad       NUMERIC(8,2) DEFAULT 0,
    PRIMARY KEY (plato_id, ingrediente_id)
);

-- Tags (catálogo global)
CREATE TABLE IF NOT EXISTS tags (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre    VARCHAR(60) NOT NULL UNIQUE,
    categoria VARCHAR(60)
);

-- Relación plato ↔ tag
CREATE TABLE IF NOT EXISTS plato_tags (
    plato_id UUID NOT NULL REFERENCES platos(id) ON DELETE CASCADE,
    tag_id   UUID NOT NULL REFERENCES tags(id)   ON DELETE CASCADE,
    PRIMARY KEY (plato_id, tag_id)
);
