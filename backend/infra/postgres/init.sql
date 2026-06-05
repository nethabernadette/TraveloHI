-- TraveloHI cluster bootstrap. Runs exactly once via the official Postgres
-- image's /docker-entrypoint-initdb.d/ hook the first time the data volume
-- is initialized. Each service then connects to its own database and runs
-- GORM `AutoMigrate` + extension setup (pgcrypto / citext) at its own boot.
--
-- Only `CREATE DATABASE` lives here because GORM can't create databases from
-- inside an existing connection. Everything else (extensions, tables, seed
-- rows) is the service's job — keeps the single source of truth on the Go
-- side and avoids drift between this file and the running services.

CREATE DATABASE auth_db;
CREATE DATABASE user_db;
CREATE DATABASE flight_db;
CREATE DATABASE hotel_db;
CREATE DATABASE order_db;
CREATE DATABASE wallet_db;
CREATE DATABASE search_db;
CREATE DATABASE chat_db;
CREATE DATABASE game_db;
CREATE DATABASE admin_db;
