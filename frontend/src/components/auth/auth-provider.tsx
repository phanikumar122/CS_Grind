"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { ApiError, apiFetch } from "@/lib/api";
import type { User } from "@/lib/types";

export interface LoginInput {
  email: string;
  password: string;
}

export interface RegisterInput {
  display_name: string;
  email: string;
  password: string;
  reminders_enabled: boolean;
}

interface AuthContextValue {
  user: User | null;
  loading: boolean;
  error: string | null;
  refresh: () => Promise<User | null>;
  login: (input: LoginInput) => Promise<User>;
  register: (input: RegisterInput) => Promise<User>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async (): Promise<User | null> => {
    try {
      const data = await apiFetch<{ user: User }>("/api/v1/auth/me");
      setUser(data.user);
      setError(null);
      return data.user;
    } catch (error) {
      if (
        error instanceof ApiError &&
        (error.status === 401 || error.status === 403)
      ) {
        setUser(null);
        setError(null);
        return null;
      }
      setError(
        error instanceof ApiError
          ? error.message
          : "Could not load your session. Please try again.",
      );
      throw error;
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh().catch(() => {
      setLoading(false);
    });
  }, [refresh]);

  const login = useCallback(async (input: LoginInput): Promise<User> => {
    const data = await apiFetch<{ user: User }>("/api/v1/auth/login", {
      method: "POST",
      body: input,
    });
    setUser(data.user);
    setError(null);
    return data.user;
  }, []);

  const register = useCallback(async (input: RegisterInput): Promise<User> => {
    const data = await apiFetch<{ user: User }>("/api/v1/auth/register", {
      method: "POST",
      body: input,
    });
    setUser(data.user);
    setError(null);
    return data.user;
  }, []);

  const logout = useCallback(async (): Promise<void> => {
    try {
      await apiFetch<void>("/api/v1/auth/logout", { method: "POST" });
    } catch (error) {
      if (!(error instanceof ApiError) || error.status !== 401) throw error;
    }
    setUser(null);
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ user, loading, error, refresh, login, register, logout }),
    [user, loading, error, refresh, login, register, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return context;
}
