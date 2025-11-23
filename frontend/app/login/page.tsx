"use client";

import { useState } from "react";
import Link from "next/link";
import Script from "next/script";
import { useRouter } from "next/navigation";
import { GoogleSignInButton } from "@/components/GoogleSignInButton";
import { useAuth } from "@/lib/auth";

const apiBase = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080/api";

export default function LoginPage() {
  const router = useRouter();
  const { setAuth } = useAuth();
  const [form, setForm] = useState({ email: "", password: "" });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const res = await fetch(`${apiBase}/auth/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(form)
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        setError(data?.message || "Invalid email or password.");
        return;
      }
      setAuth(data.user, data.token);
      router.push("/signup/photo");
    } catch (_) {
      setError("Network error. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 px-6 py-12 text-white">
      <Script src="https://accounts.google.com/gsi/client" async defer />
      <div className="mx-auto flex max-w-xl flex-col gap-8 rounded-3xl bg-slate-900/70 p-10 ring-1 ring-white/10">
        <div className="space-y-2">
          <h1 className="text-3xl font-semibold">Welcome back</h1>
          <p className="text-sm text-slate-300">
            Sign in with Google or your email/password.
          </p>
        </div>
        <form
          onSubmit={handleSubmit}
          className="space-y-4 rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5"
        >
          <label className="space-y-1">
            <span className="text-xs uppercase tracking-wide text-slate-300">
              Email
            </span>
            <input
              required
              type="email"
              className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
              value={form.email}
              onChange={(e) => setForm((p) => ({ ...p, email: e.target.value }))}
            />
          </label>
          <label className="space-y-1">
            <span className="text-xs uppercase tracking-wide text-slate-300">
              Password
            </span>
            <input
              required
              type="password"
              className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
              value={form.password}
              onChange={(e) => setForm((p) => ({ ...p, password: e.target.value }))}
            />
          </label>
          {error && (
            <div className="rounded-lg bg-red-900/50 px-3 py-2 text-xs text-red-100 ring-1 ring-red-700/50">
              {error}
            </div>
          )}
          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-full bg-brand-500 px-4 py-2 text-sm font-semibold text-white shadow-md shadow-brand-500/30 transition hover:-translate-y-0.5 hover:bg-brand-400 disabled:opacity-60"
          >
            {loading ? "Signing in..." : "Sign in"}
          </button>
        </form>
        <GoogleSignInButton redirectOnSuccess="/signup/photo" />
        <div className="flex items-center justify-between text-sm text-slate-300">
          <Link href="/signup" className="text-brand-200 hover:text-brand-100">
            Create an account
          </Link>
          <Link
            href="/forgot-password"
            className="text-brand-200 hover:text-brand-100"
          >
            Forgot password
          </Link>
        </div>
      </div>
    </div>
  );
}
