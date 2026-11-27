-- Add INSERT permission for auth_account_profiles table
GRANT INSERT ON TABLE "auth_account_profiles" TO clare_vogue_runtime;--> statement-breakpoint
-- Add INSERT policy to allow signup (backend is trusted to validate)
CREATE POLICY "auth_account_profiles_insert_allow" ON "auth_account_profiles" AS PERMISSIVE FOR INSERT TO public WITH CHECK (TRUE);
