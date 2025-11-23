 "use client";

import React, { createContext, useContext, useEffect, useState } from "react";

type User = {
  id: number;
  firstName: string;
  isPremium: boolean;
  subscriptionStatus?: string;
  email?: string;
  gender?: string;
  lookingFor?: string;
  age?: number;
  countryCode?: string;
  region?: string | null;
} | null;

type AuthContextType = {
  user: User;
  token: string | null;
  setAuth: (user: User, token: string | null) => void;
};

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User>(null);
  const [token, setToken] = useState<string | null>(null);

  const setAuth = (u: User, t: string | null) => {
    setUser(u);
    setToken(t);
    if (t) {
      localStorage.setItem("pc_token", t);
    } else {
      localStorage.removeItem("pc_token");
    }
  };

  useEffect(() => {
    const stored = typeof window !== "undefined" ? localStorage.getItem("pc_token") : null;
    if (stored) {
      setToken(stored);
    }
  }, []);

  return (
    <AuthContext.Provider value={{ user, token, setAuth }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
