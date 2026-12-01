-- Acceso: usuarios con roles, sesiones revocables y auditoría de solo anexar.

CREATE TABLE usuarios (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario           citext NOT NULL UNIQUE,
    nombre            text NOT NULL,
    rol               text NOT NULL CHECK (rol IN ('analista', 'jefa_tesoreria', 'gerente', 'administrador')),
    hash_clave        text NOT NULL,
    activo            boolean NOT NULL DEFAULT true,
    intentos_fallidos integer NOT NULL DEFAULT 0,
    bloqueado_hasta   timestamptz,
    creado_en         timestamptz NOT NULL DEFAULT now(),
    actualizado_en    timestamptz NOT NULL DEFAULT now()
);

-- El token de sesión nunca se guarda: solo su huella SHA-256.
CREATE TABLE sesiones (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id  uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    token_hash  bytea NOT NULL UNIQUE,
    creada_en   timestamptz NOT NULL DEFAULT now(),
    ultimo_uso  timestamptz NOT NULL DEFAULT now(),
    expira_en   timestamptz NOT NULL,
    ip          text,
    user_agent  text
);
CREATE INDEX sesiones_usuario_idx ON sesiones (usuario_id);

CREATE TABLE auditoria (
    id          bigserial PRIMARY KEY,
    ocurrido_en timestamptz NOT NULL DEFAULT now(),
    usuario_id  uuid REFERENCES usuarios (id),
    accion      text NOT NULL,
    entidad     text NOT NULL,
    entidad_id  text,
    antes       jsonb,
    despues     jsonb,
    ip          text
);
CREATE INDEX auditoria_entidad_idx ON auditoria (entidad, entidad_id, ocurrido_en DESC);
CREATE INDEX auditoria_usuario_idx ON auditoria (usuario_id, ocurrido_en DESC);

-- Solo se pueden agregar registros: se bloquea UPDATE, DELETE y TRUNCATE para cualquier rol.
CREATE FUNCTION auditoria_inmutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'La tabla de auditoría solo permite agregar registros';
END;
$$;

CREATE TRIGGER auditoria_sin_cambios
    BEFORE UPDATE OR DELETE ON auditoria
    FOR EACH ROW EXECUTE FUNCTION auditoria_inmutable();

CREATE TRIGGER auditoria_sin_vaciar
    BEFORE TRUNCATE ON auditoria
    FOR EACH STATEMENT EXECUTE FUNCTION auditoria_inmutable();
