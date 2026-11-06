CREATE TABLE alquilers (
    id bigserial PRIMARY KEY,
    usuario_id bigint NOT NULL,
    evento_id bigint NOT NULL,
    estado text NOT NULL,
    fecha_inicio timestamptz NOT NULL,
    fecha_fin timestamptz NOT NULL,
    total float8 NOT NULL,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz
);