-- ==========================================
-- 1. USUARIOS Y MÍNIMO PRIVILEGIO (API Y COLA)
-- ==========================================
CREATE ROLE equiprent_api LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '********';
CREATE ROLE pagos_cola LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '********';

-- ==========================================
-- 2. TABLAS DE LA API PRINCIPAL (neondb)
-- ==========================================
CREATE TABLE IF NOT EXISTS cuentas (
    id bigserial PRIMARY KEY,
    usuario text UNIQUE NOT NULL,
    nombre text NOT NULL,
    rol text NOT NULL,
    clave_hash text NOT NULL
);

CREATE TABLE IF NOT EXISTS usuarios (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL,
    correo text UNIQUE NOT NULL,
    telefono text,
    origen text DEFAULT 'directo',
    creado_en timestamptz DEFAULT now()
);

CREATE TABLE IF NOT EXISTS eventos (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL,
    fecha_inicio timestamptz NOT NULL,
    fecha_fin timestamptz NOT NULL,
    lugar text NOT NULL
);

CREATE TABLE IF NOT EXISTS equipos (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL,
    categoria text NOT NULL,
    tarifa_diaria numeric(10,2) NOT NULL,
    deposito numeric(10,2) NOT NULL
);

CREATE TABLE IF NOT EXISTS unidads (
    id bigserial PRIMARY KEY,
    equipo_id bigint REFERENCES equipos(id),
    codigo_serie text UNIQUE NOT NULL,
    estado text NOT NULL
);

CREATE TABLE IF NOT EXISTS alquilers (
    id bigserial PRIMARY KEY,
    usuario_id bigint REFERENCES usuarios(id),
    evento_id bigint REFERENCES eventos(id),
    fecha_inicio timestamptz NOT NULL,
    fecha_fin timestamptz NOT NULL,
    estado text NOT NULL,
    total numeric(10,2) NOT NULL
);

CREATE TABLE IF NOT EXISTS detalles (
    id bigserial PRIMARY KEY,
    alquiler_id bigint REFERENCES alquilers(id),
    equipo_id bigint REFERENCES equipos(id),
    cantidad int NOT NULL,
    subtotal numeric(10,2) NOT NULL
);

CREATE TABLE IF NOT EXISTS solicitud_pagos (
    id bigserial PRIMARY KEY,
    alquiler_id bigint NOT NULL,
    clave text UNIQUE NOT NULL,
    monto int NOT NULL,
    cupon text NOT NULL DEFAULT '',
    monto_cobrado int NOT NULL DEFAULT 0,
    estado text NOT NULL,
    motivo text NOT NULL DEFAULT '',
    creado_en timestamptz NOT NULL DEFAULT now()
);

-- ==========================================
-- 3. ESQUEMA DE COLA DE MENSAJES (neondb)
-- ==========================================
CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE IF NOT EXISTS cola.mensajes (
    id bigserial PRIMARY KEY,
    tema text NOT NULL,
    cuerpo text NOT NULL,
    creado_en timestamptz NOT NULL DEFAULT now(),
    procesado_en timestamptz
);

-- ==========================================
-- 4. TABLAS DEL MICROSERVICIO DE PAGOS (pagos)
-- ==========================================
CREATE TABLE IF NOT EXISTS cobros (
    clave text PRIMARY KEY,
    alquiler_id bigint NOT NULL,
    monto int NOT NULL CHECK (monto > 0),
    cupon text NOT NULL DEFAULT '',
    monto_cobrado int NOT NULL,
    tarjeta_final text NOT NULL,
    estado text NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo text NOT NULL DEFAULT '',
    creado_en timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cupones (
    codigo text PRIMARY KEY,
    descuento int NOT NULL CHECK (descuento BETWEEN 1 AND 100),
    activo boolean NOT NULL DEFAULT true
);

-- ==========================================
-- 5. PERMISOS DE MÍNIMO PRIVILEGIO
-- ==========================================
GRANT USAGE ON SCHEMA public TO equiprent_api;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM equiprent_api;
GRANT SELECT ON TABLE cuentas, usuarios, eventos, equipos TO equiprent_api;
GRANT SELECT, UPDATE ON TABLE unidads TO equiprent_api;
GRANT SELECT, INSERT, UPDATE ON TABLE alquilers, solicitud_pagos TO equiprent_api;
GRANT SELECT, INSERT ON TABLE detalles TO equiprent_api;
GRANT USAGE, SELECT ON SEQUENCE alquilers_id_seq, detalles_id_seq, solicitud_pagos_id_seq TO equiprent_api;

GRANT USAGE ON SCHEMA cola TO equiprent_api, pagos_cola;
GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO equiprent_api, pagos_cola;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO equiprent_api, pagos_cola;