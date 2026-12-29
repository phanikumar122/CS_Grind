"use client";
import { useEffect, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { Button } from "@/components/ui/button";
import { ApiError, apiFetch } from "@/lib/api";

export function EmailVerification() {
  const { user, refresh } = useAuth();
  const [available, setAvailable] = useState<boolean | null>(null);
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [cooldown, setCooldown] = useState(0);
  useEffect(() => {
    apiFetch<{ available: boolean }>("/api/v1/auth/email-status")
      .then((data) => setAvailable(data.available))
      .catch(() => setAvailable(null));
  }, []);
  useEffect(() => {
    if (!cooldown) return;
    const timer = setTimeout(() => setCooldown(cooldown - 1), 1000);
    return () => clearTimeout(timer);
  }, [cooldown]);
  async function resend() {
    setPending(true);
    setError("");
    setMessage("");
    try {
      await apiFetch("/api/v1/auth/resend-verification", { method: "POST" });
      setMessage(
        "Verification email requested. Check your inbox and spam folder. Links expire in 24 hours.",
      );
      setCooldown(60);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Could not send email. Please try again.",
      );
    } finally {
      setPending(false);
    }
  }
  return (
    <section
      aria-labelledby="verification-heading"
      className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6"
    >
      <h2 id="verification-heading" className="text-lg font-semibold">
        Email verification
      </h2>
      <p className="mt-2 break-all text-sm text-muted-foreground">
        {user?.email}
      </p>
      <p className="mt-3 text-sm">
        {user?.email_verified
          ? "Verified · your email address is confirmed."
          : "Not verified · confirm that this email belongs to you."}
      </p>
      {!user?.email_verified && (
        <>
          {available === false && (
            <p className="mt-3 text-sm text-muted-foreground">
              Email delivery is being set up. You can continue studying and
              return here later.
            </p>
          )}
          <div className="mt-4 flex flex-wrap gap-2">
            <Button
              className="min-h-11"
              onClick={resend}
              disabled={pending || cooldown > 0 || available === false}
            >
              {pending
                ? "Sending…"
                : cooldown
                  ? `Resend in ${cooldown}s`
                  : "Send verification email"}
            </Button>
            <Button
              variant="outline"
              className="min-h-11"
              disabled={pending}
              onClick={async () => {
                setError("");
                try {
                  const updated = await refresh();
                  setMessage(
                    updated?.email_verified
                      ? "Email verified."
                      : "Your email has not been verified yet. Open the link in your inbox.",
                  );
                } catch {
                  setError("Could not check verification. Try again.");
                }
              }}
            >
              Check status
            </Button>
          </div>
        </>
      )}
      {message && (
        <p role="status" className="mt-3 text-sm leading-6">
          {message}
        </p>
      )}
      {error && (
        <p role="alert" className="mt-3 text-sm text-destructive">
          {error}
        </p>
      )}
    </section>
  );
}
