# Quick Start - Database Setup

## ✅ What's Done
- Backend on port 5000 (configured)
- Frontend on port 5001 (configured)
- Migration folder set up with 15 SQL files
- All 30+ endpoints registered and ready

## ⚠️ What's Needed

### Create PostgreSQL Database

**You need your postgres admin password.** Run:

```bash
psql -U postgres
```

Then in the psql prompt, paste this:

```sql
CREATE DATABASE clare_vogue;
CREATE USER clare_vogue_migration WITH PASSWORD 'clare_vogue_local_admin';
ALTER USER clare_vogue_migration CREATEDB SUPERUSER;
GRANT ALL PRIVILEGES ON DATABASE clare_vogue TO clare_vogue_migration;
\q
```

## Then Test

```bash
# Kill any process on port 5000
lsof -i :5000 | tail -1 | awk '{print $2}' | xargs kill -9

# Start backend (from backend folder)
npm run start:dev
```

**You should see:**
```
✓ All migrations completed successfully
✓ Nest application successfully started on 0.0.0.0:5000
✓ All endpoints alive
```

Then open:
```
http://localhost:5001
```

## Endpoints Available

- POST   /api/v1/auth/sign-up
- POST   /api/v1/auth/sign-in
- POST   /api/v1/auth/username-availability
- POST   /api/v1/auth/password-reset
- POST   /api/v1/auth/reset-password
- GET    /api/v1/health
- + 25 more endpoints

## Done! 🎉

Once database is set up, everything runs automatically!
