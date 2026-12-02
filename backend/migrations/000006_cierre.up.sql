-- Cierre del mes (F5): aprobaciones, mayor de SAP, layout IOU, liquidación, factura y formulario FI.

-- Datos contables fijos por banco (por confirmar con Contabilidad de Claro).
ALTER TABLE bancos
    ADD COLUMN cuenta_contable   text,
    ADD COLUMN centro_costo      text,
    ADD COLUMN numero_anexo      text,
    ADD COLUMN cuenta_ajuste     text,
    ADD COLUMN tolerancia_iou    numeric(8, 2) NOT NULL DEFAULT 0.10 CHECK (tolerancia_iou BETWEEN 0 AND 100);

-- Mayor de cuentas por cobrar del deudor, exportado de SAP. Se carga como una fuente más.
ALTER TABLE lotes DROP CONSTRAINT lotes_fuente_check;
ALTER TABLE lotes ADD CONSTRAINT lotes_fuente_check CHECK (fuente IN ('rcc', 'extracto', 'mayor'));

CREATE TABLE mayor_filas (
    lote_id         uuid NOT NULL REFERENCES lotes (id) ON DELETE CASCADE,
    fila            integer NOT NULL,
    num_documento   text NOT NULL,
    fecha           date NOT NULL,
    asignacion      text,
    referencia      text,
    texto           text,
    importe         numeric(14, 2) NOT NULL,
    PRIMARY KEY (lote_id, fila)
);
CREATE INDEX mayor_fecha_idx ON mayor_filas (lote_id, fecha);

-- Documento de una etapa del cierre. El contenido es una foto: lo que se aprueba es exactamente esto.
CREATE TABLE documentos (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    banco_id        uuid NOT NULL REFERENCES bancos (id),
    mes             date NOT NULL CHECK (extract(day FROM mes) = 1),
    etapa           text NOT NULL CHECK (etapa IN ('conciliacion', 'iou', 'liquidacion', 'fi')),
    producto        text CHECK (producto IN ('tiempo_aire', 'paquetes')),
    conciliacion_id uuid REFERENCES conciliaciones (id),
    contenido       jsonb NOT NULL,
    archivo         bytea,
    formato         text CHECK (formato IN ('xlsx', 'pdf')),
    sha256          bytea NOT NULL,
    estado          text NOT NULL DEFAULT 'en_revision' CHECK (estado IN ('en_revision', 'aprobado', 'anulado')),
    preparado_por   uuid NOT NULL REFERENCES usuarios (id),
    preparado_en    timestamptz NOT NULL DEFAULT now(),
    anulado_por     uuid REFERENCES usuarios (id),
    anulado_en      timestamptz,
    motivo_anulacion text
);
-- Un solo documento vigente (no anulado) por banco, mes, etapa y producto.
CREATE UNIQUE INDEX documentos_vigente ON documentos (banco_id, mes, etapa, coalesce(producto, '')) WHERE estado <> 'anulado';
CREATE INDEX documentos_mes_idx ON documentos (banco_id, mes);

-- Cada aprobación queda ligada a la huella del contenido que se vio.
CREATE TABLE aprobaciones (
    documento_id  uuid NOT NULL REFERENCES documentos (id),
    rol           text NOT NULL,
    usuario_id    uuid NOT NULL REFERENCES usuarios (id),
    sha256        bytea NOT NULL,
    aprobado_en   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (documento_id, rol)
);

-- Factura de comisión que emite el banco, para validarla contra la liquidación aprobada.
CREATE TABLE facturas (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    banco_id       uuid NOT NULL REFERENCES bancos (id),
    mes            date NOT NULL CHECK (extract(day FROM mes) = 1),
    numero         text NOT NULL,
    fecha          date NOT NULL,
    subtotal       numeric(14, 2) NOT NULL,
    iva            numeric(14, 2) NOT NULL,
    total          numeric(14, 2) NOT NULL,
    registrada_por uuid NOT NULL REFERENCES usuarios (id),
    registrada_en  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (banco_id, numero)
);
CREATE INDEX facturas_mes_idx ON facturas (banco_id, mes);
