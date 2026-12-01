-- Parametrización de banco (RF-01). Los valores nulos son datos por confirmar con Claro.
CREATE TABLE bancos (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre              text NOT NULL,
    codigo_axis         text NOT NULL UNIQUE CHECK (codigo_axis ~ '^[A-Z0-9_]{2,30}$'),
    banco_pagador       text,
    cuenta_receptora    text,
    texto_extracto      text,
    comision_pct        numeric(5, 2) CHECK (comision_pct BETWEEN 0 AND 100),
    tolerancia_usd      numeric(8, 2) NOT NULL DEFAULT 0.05 CHECK (tolerancia_usd BETWEEN 0 AND 1000),
    regla_dos_creditos  text NOT NULL DEFAULT 'menor_tiempo_aire' CHECK (regla_dos_creditos IN ('menor_tiempo_aire', 'texto_extracto')),
    entrega_linea       text NOT NULL DEFAULT 'manual' CHECK (entrega_linea IN ('manual', 'sftp')),
    divisor_13_digitos  numeric(12, 4) CHECK (divisor_13_digitos > 0),
    divisor_14_digitos  numeric(12, 4) CHECK (divisor_14_digitos > 0),
    correo_liquidacion  text,
    correo_retenciones  text,
    activo              boolean NOT NULL DEFAULT true,
    creado_en           timestamptz NOT NULL DEFAULT now(),
    actualizado_en      timestamptz NOT NULL DEFAULT now()
);

-- Piloto. Solo se siembra lo que el documento de Claro confirma: código Axis de ejemplo,
-- pago por Banco Guayaquil y comisión del 7 %. Cuenta, texto del extracto, divisores y
-- correos quedan por confirmar. La tolerancia de USD 0,05 es un valor inicial configurable.
INSERT INTO bancos (nombre, codigo_axis, banco_pagador, comision_pct)
VALUES ('Cooperativa JEP', 'COOPJEP', 'Banco Guayaquil', 7.00);
