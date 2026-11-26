#!/bin/bash

# Database setup script
# Creates database, user, and runs migrations

set -e

DB_HOST="${DATABASE_HOST:-localhost}"
DB_PORT="${DATABASE_PORT:-5432}"
DB_NAME="${DATABASE_NAME:-clare_vogue}"
DB_USER="${DATABASE_USER:-clare_vogue_migration}"
DB_PASSWORD="${DATABASE_PASSWORD:-clare_vogue_local_admin}"

echo "Setting up database..."
echo "Host: $DB_HOST"
echo "Port: $DB_PORT"
echo "Database: $DB_NAME"
echo "User: $DB_USER"

# Create database
echo "Creating database..."
psql -h $DB_HOST -U postgres -c "SELECT 1 FROM pg_database WHERE datname = '$DB_NAME'" | grep -q 1 || \
psql -h $DB_HOST -U postgres -c "CREATE DATABASE $DB_NAME;"

# Create user
echo "Creating user..."
psql -h $DB_HOST -U postgres -c "SELECT 1 FROM pg_roles WHERE rolname = '$DB_USER'" | grep -q 1 || \
psql -h $DB_HOST -U postgres -c "CREATE USER $DB_USER WITH PASSWORD '$DB_PASSWORD';"

# Grant privileges
echo "Granting privileges..."
psql -h $DB_HOST -U postgres -c "ALTER USER $DB_USER CREATEDB SUPERUSER;"
psql -h $DB_HOST -U postgres -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $DB_USER;"

echo "✓ Database setup complete!"
echo ""
echo "Connection string:"
echo "postgresql://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME"
