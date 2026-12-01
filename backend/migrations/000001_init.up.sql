-- Extensiones base. gen_random_uuid() viene en Postgres 16 sin extensión;
-- pgcrypto se usa para huellas y citext para correos y usuarios sin distinguir mayúsculas.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;
