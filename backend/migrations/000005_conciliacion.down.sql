DROP TABLE IF EXISTS excepcion_comentarios;
DROP TABLE IF EXISTS excepciones;
DROP TABLE IF EXISTS conciliacion_dias;
DROP TABLE IF EXISTS conciliaciones;
DROP TABLE IF EXISTS retenciones;
ALTER TABLE bancos DROP COLUMN IF EXISTS ret_iva_pct, DROP COLUMN IF EXISTS ret_renta_pct, DROP COLUMN IF EXISTS iva_pct;
DROP TABLE IF EXISTS feriados;
