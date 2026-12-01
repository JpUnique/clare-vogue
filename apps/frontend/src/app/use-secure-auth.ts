import { useCallback, useEffect, useState } from "react";
import { getApiBaseUrl } from "./api-base-url";

export type SecureAuthState = {
  status: "checking" | "unauthenticated" | "authenticated";
  user: { id: string; username: string; email: string } | null;
  error: string | null;
  loading: boolean;
};

export type SecureAuthActions = {
  signin: (username: string, password: string) => Promise<void>;
  signup: (data: {
    username: string;
    email: string;
    password: string;
    passwordConfirm: string;
    fullName: string;
    phone: string;
  }) => Promise<void>;
  forgotPassword: (username: string) => Promise<void>;
  resetPassword: (email: string, token: string, newPassword: string, confirmPassword: string) => Promise<void>;
  logout: () => Promise<void>;
  checkSession: () => Promise<void>;
  clearError: () => void;
};

type SecureAuthContextValue = SecureAuthState & SecureAuthActions;

/**
 * Secure Authentication Hook
 *
 * Features:
 * - Tokens stored in httpOnly cookies (not accessible by JavaScript)
 * - Automatic session validation
 * - Token refresh mechanism
 * - Session timeout handling
 */
export function useSecureAuth(): SecureAuthContextValue {
  const [state, setState] = useState<SecureAuthState>({
    status: "checking",
    user: null,
    error: null,
    loading: true,
  });

  const checkSession = useCallback(async () => {
    try {
      const apiBaseUrl = await getApiBaseUrl();
      const sessionUrl = `${apiBaseUrl}/api/v1/auth/session`;
      const sessionOptions: RequestInit = {
        method: "POST",
        credentials: "include", // Include cookies
        headers: { "Content-Type": "application/json" },
      };
      let response = await fetch(sessionUrl, sessionOptions);

      if (!response.ok) {
        setState({
          status: "unauthenticated",
          user: null,
          error: null,
          loading: false,
        });
        return;
      }

      let data = await response.json();

      if (!data.authenticated) {
        const refreshed = await fetch(`${apiBaseUrl}/api/v1/auth/refresh`, {
          method: "POST",
          credentials: "include",
        });
        if (refreshed.ok) {
          response = await fetch(sessionUrl, sessionOptions);
          if (response.ok) data = await response.json();
        }
      }

      if (data.authenticated && data.user) {
        setState({
          status: "authenticated",
          user: data.user,
          error: null,
          loading: false,
        });
      } else {
        setState({
          status: "unauthenticated",
          user: null,
          error: null,
          loading: false,
        });
      }
    } catch (err) {
      const message = err instanceof Error ? err.message : "Session check failed";
      setState({
        status: "unauthenticated",
        user: null,
        error: message,
        loading: false,
      });
    }
  }, []);

  // Check the session when this hook mounts.
  useEffect(() => {
    const timeout = window.setTimeout(() => void checkSession(), 0);
    return () => window.clearTimeout(timeout);
  }, [checkSession]);

  const signin = useCallback(
    async (username: string, password: string) => {
      setState((s) => ({ ...s, error: null, loading: true }));
      try {
        const response = await fetch(`${await getApiBaseUrl()}/api/v1/auth/sign-in`, {
          method: "POST",
          credentials: "include", // Include cookies
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ emailOrUsername: username, password }),
        });

        if (!response.ok) {
          const error = await response.json().catch(() => ({}));
          throw new Error(error.message || "Sign in failed");
        }

        const data = await response.json();
        setState({
          status: "authenticated",
          user: data.user,
          error: null,
          loading: false,
        });
      } catch (err) {
        const message = err instanceof Error ? err.message : "Sign in failed";
        setState((s) => ({
          ...s,
          status: "unauthenticated",
          user: null,
          error: message,
          loading: false,
        }));
        throw err;
      }
    },
    []
  );

  const signup = useCallback(
    async (data: {
      username: string;
      email: string;
      password: string;
      passwordConfirm: string;
      fullName: string;
      phone: string;
    }) => {
      setState((s) => ({ ...s, error: null, loading: true }));
      try {
        const response = await fetch(`${await getApiBaseUrl()}/api/v1/auth/sign-up`, {
          method: "POST",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        });

        if (!response.ok) {
          const error = await response.json().catch(() => ({}));
          throw new Error(error.message || "Sign up failed");
        }

        const result = await response.json();
        if (result.confirmationRequired) {
          setState((s) => ({
            ...s,
            error:
              "Please verify your email to complete signup",
            loading: false,
          }));
          throw new Error("Email verification required");
        }

        setState({
          status: "authenticated",
          user: result.user,
          error: null,
          loading: false,
        });
      } catch (err) {
        const message = err instanceof Error ? err.message : "Sign up failed";
        setState((s) => ({
          ...s,
          status: "unauthenticated",
          user: null,
          error: message,
          loading: false,
        }));
        throw err;
      }
    },
    []
  );

  const forgotPassword = useCallback(async (username: string) => {
    setState((s) => ({ ...s, error: null, loading: true }));
    try {
      const response = await fetch(`${await getApiBaseUrl()}/api/v1/auth/forgot-password`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username }),
      });

      if (!response.ok) {
        const error = await response.json().catch(() => ({}));
        throw new Error(error.message || "Password reset request failed");
      }

      setState((s) => ({
        ...s,
        error: null,
        loading: false,
      }));
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Password reset request failed";
      setState((s) => ({
        ...s,
        error: message,
        loading: false,
      }));
      throw err;
    }
  }, []);

  const resetPassword = useCallback(
    async (email: string, token: string, newPassword: string, confirmPassword: string) => {
      setState((s) => ({ ...s, error: null, loading: true }));
      try {
        const response = await fetch(`${await getApiBaseUrl()}/api/v1/auth/reset-password`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email, token, newPassword, confirmPassword }),
        });

        if (!response.ok) {
          const error = await response.json().catch(() => ({}));
          throw new Error(error.message || "Password reset failed");
        }

        setState((s) => ({
          ...s,
          error: null,
          loading: false,
        }));
      } catch (err) {
        const message = err instanceof Error ? err.message : "Password reset failed";
        setState((s) => ({
          ...s,
          error: message,
          loading: false,
        }));
        throw err;
      }
    },
    []
  );

  const logout = useCallback(async () => {
    setState((s) => ({ ...s, loading: true }));
    try {
      await fetch(`${await getApiBaseUrl()}/api/v1/auth/logout`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });

      setState({
        status: "unauthenticated",
        user: null,
        error: null,
        loading: false,
      });
    } catch (err) {
      // Even if logout fails, clear local state
      setState({
        status: "unauthenticated",
        user: null,
        error: null,
        loading: false,
      });
    }
  }, []);

  const clearError = useCallback(() => {
    setState((s) => ({ ...s, error: null }));
  }, []);

  return {
    ...state,
    signin,
    signup,
    forgotPassword,
    resetPassword,
    logout,
    checkSession,
    clearError,
  };
}
