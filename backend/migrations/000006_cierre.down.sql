DROP TABLE IF EXISTS facturas;
DROP TABLE IF EXISTS aprobaciones;
DROP TABLE IF EXISTS documentos;
DROP TABLE IF EXISTS mayor_filas;
DELETE FROM lotes WHERE fuente = 'mayor';
ALTER TABLE lotes DROP CONSTRAINT lotes_fuente_check;
ALTER TABLE lotes ADD CONSTRAINT lotes_fuente_check CHECK (fuente IN ('rcc', 'extracto'));
ALTER TABLE bancos
    DROP COLUMN IF EXISTS tolerancia_iou,
    DROP COLUMN IF EXISTS cuenta_ajuste,
    DROP COLUMN IF EXISTS numero_anexo,
    DROP COLUMN IF EXISTS centro_costo,
    DROP COLUMN IF EXISTS cuenta_contable;
