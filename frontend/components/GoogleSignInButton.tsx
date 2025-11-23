"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";

declare global {
  interface Window {
    google?: any;
  }
}

type Props = {
  redirectOnSuccess: string;
};

const apiBase = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080/api";
const clientId = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;

export function GoogleSignInButton({ redirectOnSuccess }: Props) {
  const { setAuth } = useAuth();
  const router = useRouter();
  const btnRef = useRef<HTMLDivElement>(null);
  const initializedRef = useRef(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!clientId) {
      setError("Google client ID not configured");
      return;
    }
    if (initializedRef.current) return;

    const tryInit = () => {
      if (!window.google || !window.google.accounts || !btnRef.current) return false;
      window.google.accounts.id.initialize({
        client_id: clientId,
        callback: async (resp: any) => {
          try {
            const credential = resp?.credential;
            if (!credential) {
              setError("Google sign-in failed. No credential received.");
              return;
            }
            const res = await fetch(`${apiBase}/auth/oauth/google`, {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({ idToken: credential })
            });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) {
              setError(data?.message || "Google sign-in failed.");
              return;
            }
            setAuth(data.user, data.token);
            router.push(redirectOnSuccess);
          } catch (err) {
            setError("Network error. Please try again.");
          }
        }
      });
      window.google.accounts.id.renderButton(btnRef.current, {
        theme: "outline",
        size: "large",
        shape: "pill",
        text: "continue_with"
      });
      initializedRef.current = true;
      return true;
    };

    if (!tryInit()) {
      const interval = setInterval(() => {
        if (tryInit()) {
          clearInterval(interval);
        }
      }, 300);
      return () => clearInterval(interval);
    }
  }, [router, redirectOnSuccess, setAuth]);

  return (
    <div className="space-y-2">
      <div ref={btnRef} />
      {error && <p className="text-xs text-red-300">{error}</p>}
      {!clientId && (
        <p className="text-xs text-red-300">Set NEXT_PUBLIC_GOOGLE_CLIENT_ID</p>
      )}
    </div>
  );
}
