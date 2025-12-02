-- Initialize PostgreSQL database
-- This file will be executed when PostgreSQL container starts for the first time

-- Create database if not exists (already created by POSTGRES_DB env var)
-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE test TO postgres;

-- Connect to test database and create extensions if needed
\c test

-- Create any additional schemas or extensions here
-- Example: CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

