"use client";

import { useState, useEffect, useRef } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import Script from "next/script";
import { useAuth } from "@/lib/auth";
import { GoogleSignInButton } from "@/components/GoogleSignInButton";

type ValidationErrors = Record<string, string>;

const apiBase = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080/api";

const detectCountryCode = () => {
  try {
    const locale = Intl.DateTimeFormat().resolvedOptions().locale || "";
    const parts = locale.split("-");
    if (parts.length > 1 && parts[1].length === 2) {
      return parts[1].toUpperCase();
    }
  } catch (_) {
    // ignore
  }
  return "US";
};

export default function SignupPage() {
  const router = useRouter();
  const { setAuth } = useAuth();
  const [form, setForm] = useState({
    firstName: "",
    gender: "male",
    lookingFor: "female",
    age: 18,
    email: "",
    password: "",
    countryCode: detectCountryCode(),
    region: "",
    termsAccepted: false
  });
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState<ValidationErrors>({});
  const [apiError, setApiError] = useState<string | null>(null);
  const [ageOpen, setAgeOpen] = useState(false);
  const ageListRef = useRef<HTMLDivElement>(null);

  const updateField = (key: string, value: any) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  };

  const handleGenderChange = (value: string) => {
    const newLookingFor = value === "male" ? "female" : "male";
    setForm((prev) => ({ ...prev, gender: value, lookingFor: newLookingFor }));
  };

  const handleAgeSelect = (value: number) => {
    updateField("age", value);
    setAgeOpen(false);
    setTimeout(() => setAgeOpen(false), 0);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setErrors({});
    setApiError(null);
    try {
      const res = await fetch(`${apiBase}/auth/signup`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(form)
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        if (data?.error === "validation_error" && data.details) {
          setErrors(data.details as ValidationErrors);
        } else {
          setApiError(data?.message || "Signup failed. Please try again.");
        }
        return;
      }
      setAuth(data.user, data.token);
      router.push("/signup/photo");
    } catch (err) {
      setApiError("Network error. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (ageListRef.current && !ageListRef.current.contains(e.target as Node)) {
        setAgeOpen(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  // Close age dropdown when selection changes
  useEffect(() => {
    setAgeOpen(false);
  }, [form.age]);

  return (
    <div className="min-h-screen bg-slate-950 px-6 py-12 text-white">
      <Script src="https://accounts.google.com/gsi/client" async defer />
      <div className="mx-auto max-w-2xl space-y-6 rounded-3xl bg-slate-900/70 p-10 ring-1 ring-white/10">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Step 1 of 2
            </p>
            <h1 className="text-3xl font-semibold">Create your profile</h1>
            <p className="mt-1 text-sm text-slate-300">
              Enter your info to start browsing. You&apos;ll add photos next.
            </p>
          </div>
          <Link
            href="/login"
            className="text-sm font-semibold text-brand-200 hover:text-brand-100"
          >
            Already have an account?
          </Link>
        </div>

        <form
          onSubmit={handleSubmit}
          className="space-y-4 rounded-2xl bg-slate-800/70 p-5 text-sm text-slate-200 ring-1 ring-white/5"
        >
          <div className="grid gap-4 md:grid-cols-2">
            <label className="space-y-1">
              <span className="text-xs uppercase tracking-wide text-slate-300">
                First name
              </span>
              <input
                required
                className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
                value={form.firstName}
                onChange={(e) => updateField("firstName", e.target.value)}
              />
              {errors.firstName && (
                <p className="text-xs text-red-300">{errors.firstName}</p>
              )}
            </label>
            <label className="space-y-1">
              <span className="text-xs uppercase tracking-wide text-slate-300">
                Email
              </span>
              <input
                required
                type="email"
                className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
                value={form.email}
                onChange={(e) => updateField("email", e.target.value)}
              />
              {errors.email && (
                <p className="text-xs text-red-300">{errors.email}</p>
              )}
            </label>
            <label className="space-y-1">
              <span className="text-xs uppercase tracking-wide text-slate-300">
                Password
              </span>
              <input
                required
                type="password"
                minLength={8}
                className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
                value={form.password}
                onChange={(e) => updateField("password", e.target.value)}
              />
              {errors.password && (
                <p className="text-xs text-red-300">{errors.password}</p>
              )}
            </label>
            <label className="space-y-1">
              <span className="text-xs uppercase tracking-wide text-slate-300">
                Age
              </span>
              <div className="relative" ref={ageListRef}>
                <button
                  type="button"
                  onClick={() => setAgeOpen((o) => !o)}
                  className="flex w-full items-center justify-between rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 transition focus:outline-none focus:ring-2 focus:ring-brand-400"
                >
                  <span>{form.age}</span>
                  <span className="text-xs text-slate-300">▼</span>
                </button>
                {ageOpen && (
                  <div className="absolute z-20 mt-1 max-h-40 w-full overflow-y-auto rounded-lg bg-slate-800/95 p-1 ring-1 ring-white/10">
                    {Array.from({ length: 83 - 18 }, (_, idx) => 18 + idx).map((age) => (
                      <button
                        type="button"
                        key={age}
                        className={`w-full rounded-md px-2 py-1 text-left text-sm text-white hover:bg-slate-700 ${
                          age === form.age ? "bg-slate-700" : ""
                        }`}
                        onClick={() => handleAgeSelect(age)}
                      >
                        {age}
                      </button>
                    ))}
                  </div>
                )}
              </div>
              {errors.age && (
                <p className="text-xs text-red-300">{errors.age}</p>
              )}
            </label>
            <label className="space-y-1">
              <span className="text-xs uppercase tracking-wide text-slate-300">
                Gender
              </span>
              <select
                className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
                value={form.gender}
                onChange={(e) => handleGenderChange(e.target.value)}
              >
                <option value="male">Male</option>
                <option value="female">Female</option>
              </select>
              {errors.gender && (
                <p className="text-xs text-red-300">{errors.gender}</p>
              )}
            </label>
            <label className="space-y-1">
              <span className="text-xs uppercase tracking-wide text-slate-300">
                Looking for
              </span>
              <select
                className="w-full rounded-lg bg-slate-900/60 px-3 py-2 text-white ring-1 ring-white/10 focus:outline-none focus:ring-brand-400"
                value={form.lookingFor}
                onChange={(e) => updateField("lookingFor", e.target.value)}
              >
                <option value="male">Male</option>
                <option value="female">Female</option>
              </select>
              {errors.lookingFor && (
                <p className="text-xs text-red-300">{errors.lookingFor}</p>
              )}
            </label>
          </div>

          <label className="flex items-center gap-3">
            <input
              type="checkbox"
              checked={form.termsAccepted}
              onChange={(e) => updateField("termsAccepted", e.target.checked)}
              className="h-4 w-4 rounded border-slate-500 bg-slate-900/60 text-brand-500 focus:ring-brand-400"
            />
            <span className="text-sm text-slate-200">
              I accept the Terms of Service
            </span>
          </label>
          {errors.termsAccepted && (
            <p className="text-xs text-red-300">{errors.termsAccepted}</p>
          )}

          {apiError && (
            <div className="rounded-lg bg-red-900/50 px-3 py-2 text-xs text-red-100 ring-1 ring-red-700/50">
              {apiError}
            </div>
          )}

          <div className="flex items-center justify-end gap-3">
            <button
              type="submit"
              disabled={loading}
              className="rounded-full bg-brand-500 px-5 py-2 text-sm font-semibold text-white shadow-md shadow-brand-500/30 transition hover:-translate-y-0.5 hover:bg-brand-400 disabled:opacity-60"
            >
              {loading ? "Signing up..." : "Continue to photos"}
            </button>
          </div>
        </form>
        <div className="border-t border-white/10 pt-5">
          <p className="text-sm text-slate-300">Or continue with</p>
          <div className="mt-3">
            <GoogleSignInButton redirectOnSuccess="/signup/photo" />
          </div>
        </div>
      </div>
    </div>
  );
}
