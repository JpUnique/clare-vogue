# Migration Safety & Idempotency

## ✅ Migrations Are Safe

### Why They're Safe:

1. **Tracking Table**
   - Every migration is recorded in `__drizzle_migrations` table
   - Backend only runs migrations NOT in this table
   - Each migration runs exactly once

2. **Migration Runner Flow**
   ```
   Start Backend
   ↓
   Initialize __drizzle_migrations table (if not exists)
   ↓
   Get list of executed migrations
   ↓
   Get list of migration files in /migration folder
   ↓
   Filter: Only run migrations NOT already executed
   ↓
   Execute pending migrations in alphabetical order
   ↓
   Record each migration as executed
   ↓
   Backend ready with all tables created
   ```

### SQL File Safety

**15 Migration Files:**
- ✅ **1 file** has `IF NOT EXISTS` checks (0000_needy_bloodaxe.sql)
- ✅ **14 files** are ALTER/DROP/INDEX operations (safe to run once)

**Why this is safe:**
- Drizzle ORM generates sequential migrations
- They depend on previous migrations
- Our tracking system ensures they only run once
- Even if re-run, the tracking prevents duplicate execution

### Tracking Table

```sql
CREATE TABLE "__drizzle_migrations" (
  id SERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE,
  executed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Example content after first run:**
```
 id |           name           |        executed_at
----+--------------------------+----------------------------
  1 | 0000_needy_bloodaxe.sql  | 2026-11-22 18:30:00+00
  2 | 0001_cynical_rattler.sql | 2026-11-22 18:30:01+00
  3 | 0002_wise_tag.sql        | 2026-11-22 18:30:02+00
  ...
 15 | 0014_add_password_reset  | 2026-11-22 18:30:14+00
```

## Safe to Restart Backend

You can restart the backend **infinite times** safely:

```bash
npm run start:dev
```

**Result:**
- ✅ Checks migrations table
- ✅ Sees all 15 migrations already executed
- ✅ Skips them and starts immediately
- ✅ All endpoints available

## Migration Files Structure

Each `.sql` file contains statements separated by `statement-breakpoint`:

```sql
CREATE TYPE "public"."membership_role" AS ENUM('owner', 'staff');--> statement-breakpoint
CREATE TABLE "business_memberships" (...)
--> statement-breakpoint
ALTER TABLE "business_memberships" ADD CONSTRAINT ...
--> statement-breakpoint
CREATE INDEX ...
--> statement-breakpoint
CREATE POLICY ...
```

The migration runner splits by `statement-breakpoint` and executes each statement.

## What Gets Created

### Types (ENUMs)
- `membership_role` (owner, staff)
- `membership_status` (active, suspended, revoked)

### Tables
- `users` - User accounts
- `businesses` - Workspace/business
- `business_memberships` - User roles
- `customers` - Client management
- `orders` - Order tracking
- `garments` - Garment details
- `media` - Image/video storage
- `password_reset_tokens` - Password reset flow
- And more...

### Security
- Row Level Security (RLS) enabled on all tables
- Policies for data isolation
- Role-based access control via `clare_vogue_runtime` user

## Conclusion

✅ **Migrations are production-safe**
- Idempotent via tracking system
- Safe to restart backend multiple times
- No duplicate table creation issues
- Clear migration history in database
