-- Get auth account by email (bypasses RLS with SECURITY DEFINER)
CREATE OR REPLACE FUNCTION public.get_auth_account_by_email(p_email text)
RETURNS TABLE(
  user_id uuid,
  username varchar(32),
  email varchar(320),
  full_name varchar(200),
  phone varchar(40),
  password_hash varchar(60),
  created_at timestamp with time zone
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
  SELECT
    auth_account_profiles.user_id,
    auth_account_profiles.username,
    auth_account_profiles.email,
    auth_account_profiles.full_name,
    auth_account_profiles.phone,
    auth_account_profiles.password_hash,
    auth_account_profiles.created_at
  FROM public.auth_account_profiles
  WHERE btrim(lower(email)) = lower(btrim(p_email))
  LIMIT 1
$$;

--> statement-breakpoint

REVOKE ALL ON FUNCTION public.get_auth_account_by_email(text) FROM PUBLIC;

--> statement-breakpoint

GRANT EXECUTE ON FUNCTION public.get_auth_account_by_email(text) TO clare_vogue_runtime;

--> statement-breakpoint

-- Create auth account with password (bypasses RLS with SECURITY DEFINER)
CREATE OR REPLACE FUNCTION public.create_auth_account_with_password(
  p_user_id uuid,
  p_username text,
  p_email text,
  p_full_name text,
  p_phone text,
  p_password_hash text
)
RETURNS void
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
  INSERT INTO public.auth_account_profiles (
    user_id,
    username,
    email,
    full_name,
    phone,
    password_hash,
    created_at
  )
  VALUES (
    p_user_id,
    lower(btrim(p_username)),
    btrim(p_email),
    btrim(p_full_name),
    btrim(p_phone),
    p_password_hash,
    NOW()
  )
  ON CONFLICT (user_id) DO NOTHING
$$;

--> statement-breakpoint

REVOKE ALL ON FUNCTION public.create_auth_account_with_password(uuid, text, text, text, text, text) FROM PUBLIC;

--> statement-breakpoint

GRANT EXECUTE ON FUNCTION public.create_auth_account_with_password(uuid, text, text, text, text, text) TO clare_vogue_runtime;
