-- Disable RLS on auth_account_profiles table
-- Rationale: auth_account_profiles is a public auth table accessed by the application,
-- not by individual database users. Access control happens at the API layer.
-- RLS adds no security value here and blocks auth operations.

ALTER TABLE "auth_account_profiles" DISABLE ROW LEVEL SECURITY;
--> statement-breakpoint

-- Drop the unnecessary SELECT policy since RLS is now disabled
DROP POLICY IF EXISTS "auth_account_profiles_self_select" ON "auth_account_profiles";
