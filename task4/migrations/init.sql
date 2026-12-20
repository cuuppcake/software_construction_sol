CREATE USER orders PASSWORD 'local_orders';
CREATE USER payments PASSWORD 'local_payments';
CREATE DATABASE orders_db OWNER orders;
CREATE DATABASE payments_db OWNER payments;
REVOKE CONNECT ON DATABASE orders_db, payments_db FROM PUBLIC;
GRANT CONNECT ON DATABASE orders_db TO orders;
GRANT CONNECT ON DATABASE payments_db TO payments;

\connect orders_db
SET ROLE orders;
\ir orders/001_init.sql
\ir shared/outbox.sql

\connect payments_db
SET ROLE payments;
\ir payments/001_init.sql
\ir shared/outbox.sql
