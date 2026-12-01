DROP TRIGGER IF EXISTS auditoria_sin_vaciar ON auditoria;
DROP TRIGGER IF EXISTS auditoria_sin_cambios ON auditoria;
DROP FUNCTION IF EXISTS auditoria_inmutable();
DROP TABLE IF EXISTS auditoria;
DROP TABLE IF EXISTS sesiones;
DROP TABLE IF EXISTS usuarios;
