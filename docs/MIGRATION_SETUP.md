# Database Migration Setup Guide

## Overview

The backend now has an automated migration system that:
- ✅ Tracks which migrations have been executed
- ✅ Runs pending migrations in order
- ✅ Only executes each migration once (idempotent)
- ✅ Creates tables only if they don't exist
- ✅ Runs automatically on backend startup

## Ports Configuration

```
Backend:  port 5000
Frontend: port 5001
Database: port 5432 (PostgreSQL)
```

## Quick Setup (One Command)

```bash
# From the backend directory
bash scripts/setup-db.sh
```

This script will:
1. Create PostgreSQL database (if not exists)
2. Create database user (if not exists)
3. Grant all necessary privileges

## Manual Setup (If Script Fails)

If you need to set up PostgreSQL manually:

```bash
# Connect to PostgreSQL as admin
psql -U postgres

# In psql shell, run:
CREATE DATABASE clare_vogue;
CREATE USER clare_vogue_migration WITH PASSWORD 'clare_vogue_local_admin';
ALTER USER clare_vogue_migration CREATEDB SUPERUSER;
GRANT ALL PRIVILEGES ON DATABASE clare_vogue TO clare_vogue_migration;

# Then exit
\q
```

## How Migrations Work

### Migration Files Location
```
apps/backend/drizzle/
├── 0000_needy_bloodaxe.sql
├── 0001_cynical_rattler.sql
├── 0002_wise_tag.sql
├── ...
└── 0014_add_password_reset_tokens.sql
```

### Migration Tracking
Migrations are tracked in a special table:
```sql
CREATE TABLE "__drizzle_migrations" (
  id SERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE,
  executed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### Execution Flow
1. **Backend starts** → Initializes migration tracker table
2. **Checks executed migrations** → Reads `__drizzle_migrations` table
3. **Finds pending migrations** → Compares executed vs. available files
4. **Runs pending migrations** → Executes in alphabetical order
5. **Records execution** → Updates tracking table
6. **Backend ready** → All endpoints available

## Verifying Migrations

After backend starts, check if migrations ran:

```bash
# Connect to database
psql -U clare_vogue_migration -d clare_vogue

# Check tables created
\dt

# Check migration history
SELECT * FROM "__drizzle_migrations";

# Exit
\q
```

## Starting the Backend

The backend will automatically run migrations on startup:

```bash
# Backend automatically:
# 1. Connects to PostgreSQL
# 2. Runs pending migrations
# 3. Creates all tables
# 4. Shows all endpoints

npm run start:dev
```

**Expected output:**
```
Database migrations started...
✓ 0000_needy_bloodaxe.sql
✓ 0001_cynical_rattler.sql
✓ 0002_wise_tag.sql
...
✓ All migrations completed successfully
Nest application successfully started
API endpoints ready at http://localhost:5000
```

## Available Endpoints

After migrations complete, all endpoints are available:

```
POST   /api/v1/auth/sign-up           - Register new account
POST   /api/v1/auth/sign-in           - Sign in
POST   /api/v1/auth/username-availability - Check username
POST   /api/v1/auth/password-reset    - Request password reset
POST   /api/v1/auth/reset-password    - Complete password reset
GET    /api/v1/health                 - Health check
```

## Connection String

```
postgresql://clare_vogue_migration:clare_vogue_local_admin@localhost:5432/clare_vogue
```

## Troubleshooting

### Database Connection Error
```
Error: Database is not configured
```
**Solution:** Run the setup script or create database manually

### Migration Failed
```
✗ Migration failed: 0001_cynical_rattler.sql
```
**Solution:** 
1. Check PostgreSQL is running: `psql -U postgres`
2. Check database exists: `psql -U postgres -l`
3. Check permissions: Run setup script again

### Port Already in Use
```
Error: listen EADDRINUSE: address already in use :::5000
```
**Solution:** Kill the process or change PORT in .env

## Environment Variables

```
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=clare_vogue_migration
DATABASE_PASSWORD=clare_vogue_local_admin
DATABASE_NAME=clare_vogue
PORT=5000
```

## Summary

✅ **Automated migrations** - Runs on backend startup
✅ **Tracked migrations** - Only runs once per file
✅ **Idempotent** - Safe to restart backend
✅ **Tables created automatically** - No manual SQL needed
✅ **All endpoints ready** - API available after migrations complete
