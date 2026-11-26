# Clare's Vogue - Complete Setup Guide

## ✅ What's Been Configured

### 1. **Port Configuration**
- **Backend:** Port 5000 (configured in `apps/backend/.env`)
- **Frontend:** Port 5001 (configured in `apps/frontend/.env`)
- **Database:** PostgreSQL on port 5432

### 2. **Frontend Configuration**
- ✅ Points to backend at `http://localhost:5000`
- ✅ Runs on `http://localhost:5001`
- ✅ Country code selector for phone numbers
- ✅ Proper form spacing and styling

### 3. **Backend Configuration**
- ✅ Database credentials in `.env`
- ✅ Automatic migration system
- ✅ All auth endpoints configured
- ✅ Ready to connect to PostgreSQL

### 4. **Migration System**
- ✅ Automatic migration tracking
- ✅ Idempotent migrations (safe to restart)
- ✅ SQL files in `drizzle/` folder
- ✅ Migration runner in `src/database/migrations.ts`

## 🚀 Quick Start (3 Steps)

### Step 1: Create Database & User
```bash
bash apps/backend/scripts/setup-db.sh
```
(Enter your postgres password when prompted)

**OR** manually:
```bash
psql -U postgres
```
Then run:
```sql
CREATE DATABASE clare_vogue;
CREATE USER clare_vogue_migration WITH PASSWORD 'clare_vogue_local_admin';
ALTER USER clare_vogue_migration CREATEDB SUPERUSER;
GRANT ALL PRIVILEGES ON DATABASE clare_vogue TO clare_vogue_migration;
\q
```

### Step 2: Restart Backend
```bash
# Kill existing backend
pkill -f "nest start --watch"

# Start backend
cd apps/backend && npm run start:dev
```

**Expected output:**
```
Database migrations started...
✓ 0000_needy_bloodaxe.sql
✓ 0001_cynical_rattler.sql
...
✓ All migrations completed successfully
Nest application successfully started
```

### Step 3: Access Frontend
Open your browser: **http://localhost:5001**

## 📋 Database Tables Created

The migrations create these tables:
- `users` - User accounts
- `businesses` - Business/workspace data
- `business_memberships` - User roles in businesses
- `customers` - Client management
- `orders` - Order tracking
- `garments` - Garment details
- `media` - Image/video storage
- `password_reset_tokens` - Password reset flow

## 🔑 Database Credentials

```
Host:     localhost
Port:     5432
Database: clare_vogue
User:     clare_vogue_migration
Password: clare_vogue_local_admin
```

## 🌐 API Endpoints

After migrations complete:

```
Auth Endpoints:
  POST   /api/v1/auth/sign-up           Register account
  POST   /api/v1/auth/sign-in           Sign in
  POST   /api/v1/auth/username-availability Check username
  POST   /api/v1/auth/password-reset    Request reset
  POST   /api/v1/auth/reset-password    Complete reset

Health Checks:
  GET    /api/v1/health                 Service health
```

## 📁 Project Structure

```
apps/
├── backend/
│   ├── .env                    ✅ Database credentials configured
│   ├── drizzle/               ✅ SQL migration files
│   ├── scripts/
│   │   └── setup-db.sh        ✅ Database setup script
│   └── src/
│       └── database/
│           └── migrations.ts   ✅ Migration runner
│
└── frontend/
    ├── .env.local             ✅ Points to backend:5000
    └── src/
        └── app/
            └── api/config/
                └── route.ts   ✅ Configured to localhost:5000
```

## ✨ Features Implemented

✅ **Phone Number Input**
- Country code selector with flags
- Auto-combines country code with number
- Cleaner form layout

✅ **Fixed Signup Form**
- Proper spacing between fields
- Removed unnecessary text
- Professional alignment

✅ **Backend Connection**
- Frontend → Backend on port 5000
- Correct endpoint: `/api/v1/auth/sign-up`

✅ **Database Migration System**
- Automatic migration execution
- Tracks executed migrations
- Idempotent (safe to restart)
- Shows progress on startup

## 🔍 Verification

### Check Backend is Running
```bash
curl http://localhost:5000/api/v1/health
```

Should return:
```json
{"status":"ok","timestamp":"2026-11-22T...", "uptime":...}
```

### Check Database Connection
```bash
psql -U clare_vogue_migration -d clare_vogue
# Check tables:
\dt
# Exit:
\q
```

### Check Frontend is Running
Open browser: **http://localhost:5001**

Should show signup form with:
- Country code selector
- Proper form spacing
- Working phone number input

## 🐛 Troubleshooting

**Backend won't connect to database:**
```
Error: Database is not configured
```
→ Run: `bash apps/backend/scripts/setup-db.sh`

**Port already in use:**
```
Error: listen EADDRINUSE: address already in use :::5000
```
→ Kill process: `pkill -f "nest start --watch"`

**psql password prompt:**
→ Enter your postgres admin password

## 📚 More Information

For detailed migration information, see:
- `apps/backend/MIGRATION_SETUP.md`

## ✅ You're All Set!

Your Clare's Vogue application is configured and ready to test signup!

```
Frontend:  http://localhost:5001
Backend:   http://localhost:5000
Database:  localhost:5432
```

Try signing up with test credentials and watch the data flow through!
