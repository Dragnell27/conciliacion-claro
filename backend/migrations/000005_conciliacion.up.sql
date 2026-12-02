-- Conciliación diaria (F4).

-- Calendario de feriados de Ecuador. Un día sin ventas pagadas se agrupa hasta el siguiente hábil.
CREATE TABLE feriados (
    fecha   date PRIMARY KEY,
    nombre  text NOT NULL
);
-- Solo se siembran fechas fijas o calculables sin ambigüedad. El resto se completa desde el decreto
-- oficial de cada año en la pantalla de Bancos (los feriados de Ecuador pueden trasladarse).
INSERT INTO feriados (fecha, nombre) VALUES
    ('2026-11-02', 'Día de los Difuntos'),
    ('2026-11-03', 'Independencia de Cuenca'),
    ('2026-12-25', 'Navidad'),
    ('2027-01-01', 'Año Nuevo'),
    ('2027-02-08', 'Carnaval'),
    ('2027-02-09', 'Carnaval'),
    ('2027-03-26', 'Viernes Santo');

-- Tasas por banco (por confirmar con Claro si varían). Valores del documento de alcance.
ALTER TABLE bancos
    ADD COLUMN iva_pct        numeric(5, 2) NOT NULL DEFAULT 15.00 CHECK (iva_pct BETWEEN 0 AND 100),
    ADD COLUMN ret_renta_pct  numeric(5, 2) NOT NULL DEFAULT 2.75  CHECK (ret_renta_pct BETWEEN 0 AND 100),
    ADD COLUMN ret_iva_pct    numeric(5, 2) NOT NULL DEFAULT 20.00 CHECK (ret_iva_pct BETWEEN 0 AND 100);

-- Comprobantes de retención (hoy por carga manual o CSV; la lectura del PDF llega con las muestras).
CREATE TABLE retenciones (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    banco_id      uuid NOT NULL REFERENCES bancos (id),
    numero        text NOT NULL,
    fecha         date NOT NULL,
    producto      text CHECK (producto IN ('tiempo_aire', 'paquetes')),
    base          numeric(14, 2),
    valor         numeric(14, 2) NOT NULL CHECK (valor > 0),
    registrado_por uuid NOT NULL REFERENCES usuarios (id),
    registrado_en timestamptz NOT NULL DEFAULT now(),
    UNIQUE (banco_id, numero)
);
CREATE INDEX retenciones_fecha_idx ON retenciones (banco_id, fecha);

-- Cada ejecución guarda una foto: los números no cambian aunque después se carguen más archivos.
CREATE TABLE conciliaciones (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    banco_id       uuid NOT NULL REFERENCES bancos (id),
    mes            date NOT NULL CHECK (extract(day FROM mes) = 1),
    parametros     jsonb NOT NULL,
    lotes          jsonb NOT NULL,
    sin_asignar    jsonb NOT NULL, -- créditos y retenciones que no corresponden a ningún día de pago
    ejecutada_por  uuid NOT NULL REFERENCES usuarios (id),
    ejecutada_en   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX conciliaciones_mes_idx ON conciliaciones (banco_id, mes, ejecutada_en DESC);

CREATE TABLE conciliacion_dias (
    conciliacion_id      uuid NOT NULL REFERENCES conciliaciones (id) ON DELETE CASCADE,
    fecha_pago           date NOT NULL,
    producto             text NOT NULL CHECK (producto IN ('tiempo_aire', 'paquetes')),
    dias_venta           date[] NOT NULL,
    ventas               integer NOT NULL,
    total                numeric(14, 2) NOT NULL,
    base                 numeric(14, 2) NOT NULL,
    iva                  numeric(14, 2) NOT NULL,
    ret_renta            numeric(14, 2) NOT NULL,
    ret_iva              numeric(14, 2) NOT NULL,
    esperado_credito     numeric(14, 2) NOT NULL,
    esperado_retencion   numeric(14, 2) NOT NULL,
    credito              numeric(14, 2) NOT NULL,
    retencion            numeric(14, 2) NOT NULL,
    diferencia           numeric(14, 2) NOT NULL,
    creditos             jsonb NOT NULL,
    retenciones          jsonb NOT NULL,
    escenarios           text[] NOT NULL,
    estado               text NOT NULL CHECK (estado IN ('ok', 'excepcion', 'pendiente')),
    motivo               text,
    PRIMARY KEY (conciliacion_id, fecha_pago, producto)
);

-- Una excepción por banco, día de pago y producto. Sobrevive entre ejecuciones con su historial.
CREATE TABLE excepciones (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    banco_id            uuid NOT NULL REFERENCES bancos (id),
    fecha_pago          date NOT NULL,
    producto            text NOT NULL,
    motivo              text NOT NULL,
    diferencia          numeric(14, 2) NOT NULL,
    estado              text NOT NULL DEFAULT 'abierta' CHECK (estado IN ('abierta', 'resuelta')),
    responsable         uuid REFERENCES usuarios (id),
    creada_en           timestamptz NOT NULL DEFAULT now(),
    resuelta_por        uuid REFERENCES usuarios (id),
    resuelta_en         timestamptz,
    UNIQUE (banco_id, fecha_pago, producto)
);
CREATE INDEX excepciones_estado_idx ON excepciones (banco_id, estado, fecha_pago);

CREATE TABLE excepcion_comentarios (
    id            bigserial PRIMARY KEY,
    excepcion_id  uuid NOT NULL REFERENCES excepciones (id) ON DELETE CASCADE,
    usuario_id    uuid REFERENCES usuarios (id), -- nulo cuando lo escribe el sistema
    texto         text NOT NULL,
    creado_en     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX excepcion_comentarios_idx ON excepcion_comentarios (excepcion_id, creado_en);
