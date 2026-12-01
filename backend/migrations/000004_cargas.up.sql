-- Cargas por fuente (F3). Un lote es un archivo subido para un banco y una fuente.
-- Queda en borrador hasta que la analista revisa "qué se cargó" y lo confirma.
CREATE TABLE lotes (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    banco_id        uuid NOT NULL REFERENCES bancos (id),
    fuente          text NOT NULL CHECK (fuente IN ('rcc', 'extracto')),
    nombre_archivo  text NOT NULL,
    formato         text NOT NULL,
    sha256          bytea NOT NULL,
    tamano_bytes    bigint NOT NULL,
    filas_leidas    integer NOT NULL,
    filas_validas   integer NOT NULL,
    filas_error     integer NOT NULL,
    omitidas        jsonb NOT NULL DEFAULT '{}',
    totales         jsonb NOT NULL DEFAULT '{}',
    fecha_desde     date,
    fecha_hasta     date,
    estado          text NOT NULL DEFAULT 'borrador' CHECK (estado IN ('borrador', 'confirmado', 'descartado')),
    cargado_por     uuid NOT NULL REFERENCES usuarios (id),
    cargado_en      timestamptz NOT NULL DEFAULT now(),
    resuelto_por    uuid REFERENCES usuarios (id),
    resuelto_en     timestamptz
);
-- El mismo archivo no se puede cargar dos veces para el mismo banco y fuente, salvo que se haya descartado.
CREATE UNIQUE INDEX lotes_archivo_unico ON lotes (banco_id, fuente, sha256) WHERE estado <> 'descartado';
CREATE INDEX lotes_banco_idx ON lotes (banco_id, fuente, cargado_en DESC);

-- Ventas del RCC de Axis. El teléfono se guarda enmascarado: no hace falta completo para conciliar.
CREATE TABLE rcc_filas (
    lote_id             uuid NOT NULL REFERENCES lotes (id) ON DELETE CASCADE,
    fila                integer NOT NULL,
    fecha               date NOT NULL,
    hora                time,
    autorizacion_banco  text NOT NULL,
    autorizacion_claro  text,
    valor               numeric(14, 2) NOT NULL,
    telefono            text,
    origen              text,
    factura             text,
    producto            text NOT NULL CHECK (producto IN ('tiempo_aire', 'paquetes')),
    PRIMARY KEY (lote_id, fila)
);
CREATE INDEX rcc_fecha_idx ON rcc_filas (lote_id, fecha, producto);
CREATE INDEX rcc_autorizacion_idx ON rcc_filas (autorizacion_banco);

-- Créditos del extracto del banco receptor, ya filtrados por el texto del banco.
CREATE TABLE extracto_filas (
    lote_id         uuid NOT NULL REFERENCES lotes (id) ON DELETE CASCADE,
    fila            integer NOT NULL,
    cuenta          text,
    fecha_valor     date NOT NULL,
    num_documento   text,
    info_adicional  text NOT NULL,
    regla_contable  text,
    asignacion      text NOT NULL,
    importe         numeric(14, 2) NOT NULL,
    PRIMARY KEY (lote_id, fila)
);
CREATE INDEX extracto_fecha_idx ON extracto_filas (lote_id, fecha_valor);

CREATE TABLE lote_errores (
    lote_id  uuid NOT NULL REFERENCES lotes (id) ON DELETE CASCADE,
    fila     integer NOT NULL,
    columna  text NOT NULL,
    mensaje  text NOT NULL
);
CREATE INDEX lote_errores_idx ON lote_errores (lote_id, fila);
