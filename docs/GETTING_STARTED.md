# Getting Started - Clare's Vogue

## ✅ Everything is Ready!

### What's Configured:
- ✅ Backend on port 5000
- ✅ Frontend on port 5001
- ✅ 15 SQL migration files in `/migration` folder
- ✅ 30+ API endpoints registered
- ✅ All documentation in `/docs` folder

### What You Need:
- ✅ PostgreSQL installed (you have this)
- ⚠️ PostgreSQL database created (next step)

---

## 🚀 Quick Start (3 Steps)

### Step 1: Create the Database

Open your terminal and run:

```bash
psql -U postgres
```

You'll be in the PostgreSQL prompt. Paste this:

```sql
CREATE DATABASE clare_vogue;
CREATE USER clare_vogue_migration WITH PASSWORD 'clare_vogue_local_admin';
ALTER USER clare_vogue_migration CREATEDB SUPERUSER;
GRANT ALL PRIVILEGES ON DATABASE clare_vogue TO clare_vogue_migration;
\q
```

**That's it!** The database is set up with the credentials in your `.env` file.

### Step 2: Run the Test Script

```bash
bash test-backend.sh
```

This will:
- ✅ Verify database connection
- ✅ Start backend on port 5000
- ✅ Run migrations automatically
- ✅ Test the health endpoint
- ✅ Test the signup endpoint

### Step 3: Open the Frontend

```
http://localhost:5001
```

---

## 📊 What Happens When Backend Starts

```
[1] Load environment variables from .env
[2] Initialize database connection
[3] Create __drizzle_migrations tracking table (if not exists)
[4] Check which migrations have run
[5] Execute pending migrations:
    ✓ 0000_needy_bloodaxe.sql (creates tables)
    ✓ 0001_cynical_rattler.sql
    ✓ ...
    ✓ 0014_add_password_reset_tokens.sql
[6] Register all 30+ API endpoints
[7] Server ready on http://localhost:5000
```

---

## 🔧 Alternative: Manual Setup

If you prefer to run commands manually:

### Option A: Using the Setup Script
```bash
bash apps/backend/scripts/setup-db.sh
```
(This runs the same SQL commands)

### Option B: Start Backend Directly
```bash
cd apps/backend
npm run start:dev
```

Backend will:
- Attempt to connect to database
- Run migrations automatically
- Show all endpoints when ready

---

## ✅ What Gets Created

### Tables:
- `users` - User accounts
- `businesses` - Workspace/business
- `business_memberships` - User roles
- `customers` - Client management  
- `orders` - Order tracking
- `garments` - Garment details
- `media` - Image/video storage
- `password_reset_tokens` - Password reset flow
- `__drizzle_migrations` - Migration tracking

### API Endpoints:
- `POST /api/v1/auth/sign-up` - Register account
- `POST /api/v1/auth/sign-in` - Sign in
- `POST /api/v1/auth/username-availability` - Check username
- `POST /api/v1/auth/password-reset` - Request reset
- `POST /api/v1/auth/reset-password` - Complete reset
- `GET /api/v1/health` - Health check
- **+ 24 more endpoints**

---

## 🐛 Troubleshooting

### Database Connection Error
```
Error: Database is not configured
```
**Fix:** Make sure you created the database with the SQL commands above.

### Port Already in Use
```
Error: listen EADDRINUSE: address already in use :::5000
```
**Fix:** Kill the process or use a different port in `.env`

### psql: command not found
**Fix:** PostgreSQL CLI isn't installed. Install it:
```bash
# macOS
brew install postgresql

# Linux
sudo apt-get install postgresql-client
```

### Authentication Failed
```
psql: error: password authentication failed
```
**Fix:** This means postgres user has a password set. Try:
```bash
psql -U postgres -h localhost
```

---

## 📚 Documentation

- **QUICK_START.md** - Setup instructions
- **MIGRATION_SAFETY.md** - How migrations work
- **PROJECT_STRUCTURE.md** - Project layout
- **SETUP_COMPLETE.md** - Complete guide
- **docs/** - All 16 documentation files

---

## 🎉 You're Ready!

```
1. Create database (Step 1 above)
2. Run test script (Step 2 above)
3. Open frontend (Step 3 above)
4. Test signup flow!
```

**Everything is automatic from there!** ✨
