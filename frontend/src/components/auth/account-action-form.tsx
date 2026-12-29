"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import Link from "next/link";
import { AuthShell } from "@/components/auth/auth-shell";
import { useAuth } from "@/components/auth/auth-provider";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError, apiFetch, validationFields } from "@/lib/api";

type Mode = "forgot" | "reset" | "verify";
const copy = {
  forgot: {
    title: "Get back to your grind.",
    subtitle: "Enter your account email to request a password reset link.",
  },
  reset: {
    title: "A fresh password.",
    subtitle:
      "Choose a new password. After resetting, sign in again on each device.",
  },
  verify: {
    title: "Make it official.",
    subtitle:
      "Confirm your email address to finish setting up your CS Grind account.",
  },
};
export function AccountActionForm({ mode }: { mode: Mode }) {
  const { refresh } = useAuth();
  const [token, setToken] = useState<string | null>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [pending, setPending] = useState(false);
  const [done, setDone] = useState(false);
  const [error, setError] = useState("");
  const errorRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (error) errorRef.current?.focus();
  }, [error]);
  const [fields, setFields] = useState<Record<string, string>>({});
  useEffect(() => {
    setToken(
      new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "",
    );
  }, []);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setFields({});
    if (mode === "reset" && password !== confirm) {
      setFields({ confirm: "Passwords do not match." });
      return;
    }
    setPending(true);
    try {
      await apiFetch(
        `/api/v1/auth/${mode === "forgot" ? "forgot-password" : mode === "reset" ? "reset-password" : "verify-email"}`,
        {
          method: "POST",
          body:
            mode === "forgot"
              ? { email }
              : mode === "reset"
                ? { token, password }
                : { token },
        },
      );
      setDone(true);
      setPassword("");
      setConfirm("");
      if (mode !== "forgot")
        window.history.replaceState(null, "", window.location.pathname);
      if (mode === "verify" || mode === "reset")
        await refresh().catch(() => undefined);
    } catch (err) {
      setFields(validationFields(err));
      setError(
        err instanceof ApiError
          ? err.message
          : "Could not complete your request. Please try again.",
      );
    } finally {
      setPending(false);
    }
  }
  const missing = mode !== "forgot" && token === "";
  return (
    <AuthShell
      {...copy[mode]}
      footer={
        <Link href="/login" className="underline underline-offset-4">
          Back to sign in
        </Link>
      }
    >
      {done ? (
        <div
          role="status"
          className="space-y-4 rounded-xl border border-border bg-muted/40 p-5 text-sm leading-6"
        >
          <h2 className="text-lg font-semibold">
            {mode === "forgot"
              ? "Check your inbox"
              : mode === "reset"
                ? "Password reset"
                : "Email verified"}
          </h2>
          <p>
            {mode === "forgot"
              ? "If this email belongs to an active account with a password, a reset link will arrive shortly. Check spam too. Accounts created with Google or GitHub should sign in with that provider."
              : mode === "reset"
                ? "Your new password is ready. Your previous sessions have been signed out."
                : "Your email address is confirmed. You can continue studying."}
          </p>
          {mode === "forgot" ? (
            <Button variant="outline" onClick={() => setDone(false)}>
              Request another link
            </Button>
          ) : (
            <Link
              href={mode === "verify" ? "/dashboard" : "/login"}
              className="font-semibold text-primary underline underline-offset-4"
            >
              {mode === "verify"
                ? "Continue to dashboard"
                : "Sign in with your new password"}
            </Link>
          )}
        </div>
      ) : missing ? (
        <div
          role="alert"
          className="space-y-3 rounded-xl border border-border p-5 text-sm leading-6"
        >
          <p>Open the full link from your email to continue.</p>
          <Link
            className="text-primary underline underline-offset-4"
            href={mode === "reset" ? "/forgot-password" : "/settings"}
          >
            Request a new {mode === "reset" ? "reset" : "verification"} link
          </Link>
        </div>
      ) : (
        <form onSubmit={submit} className="space-y-5" aria-busy={pending}>
          {error && (
            <div
              role="alert"
              tabIndex={-1}
              ref={errorRef}
              className="rounded-xl border border-destructive/30 bg-destructive/10 p-4 text-sm text-destructive"
            >
              {error}
              {mode !== "forgot" && (
                <p className="mt-2">
                  <Link
                    className="underline underline-offset-4"
                    href={mode === "reset" ? "/forgot-password" : "/settings"}
                  >
                    Request a fresh link
                  </Link>
                </p>
              )}
            </div>
          )}
          {mode === "forgot" && (
            <div className="space-y-2">
              <Label htmlFor="recovery-email">Email</Label>
              <Input
                id="recovery-email"
                name="email"
                type="email"
                autoComplete="email"
                required
                maxLength={254}
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                disabled={pending}
                aria-invalid={!!fields.email}
                aria-describedby={fields.email ? "email-error" : undefined}
                className="h-11"
              />
              {fields.email && (
                <p id="email-error" className="text-sm text-destructive">
                  {fields.email}
                </p>
              )}
            </div>
          )}
          {mode === "reset" && (
            <>
              <div className="space-y-2">
                <Label htmlFor="new-password">New password</Label>
                <Input
                  id="new-password"
                  name="new-password"
                  type="password"
                  autoComplete="new-password"
                  required
                  minLength={12}
                  maxLength={128}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  disabled={pending}
                  aria-invalid={!!fields.password}
                  aria-describedby="password-help"
                  className="h-11"
                />
                <p id="password-help" className="text-xs text-muted-foreground">
                  {fields.password ??
                    "Use 12–128 characters. A long, unique passphrase works well."}
                </p>
              </div>
              <div className="space-y-2">
                <Label htmlFor="confirm-password">Confirm new password</Label>
                <Input
                  id="confirm-password"
                  name="confirm-password"
                  type="password"
                  autoComplete="new-password"
                  required
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  disabled={pending}
                  aria-invalid={!!fields.confirm}
                  aria-describedby={
                    fields.confirm ? "confirm-error" : undefined
                  }
                  className="h-11"
                />
                {fields.confirm && (
                  <p
                    id="confirm-error"
                    role="alert"
                    className="text-sm text-destructive"
                  >
                    {fields.confirm}
                  </p>
                )}
              </div>
            </>
          )}
          {mode === "verify" && (
            <p className="text-sm leading-6 text-muted-foreground">
              Select Verify email to confirm ownership. This link can be used
              once and expires after 24 hours.
            </p>
          )}
          <Button
            type="submit"
            disabled={pending || (mode !== "forgot" && token === null)}
            className="h-12 w-full rounded-full"
          >
            {pending
              ? "Please wait…"
              : mode === "forgot"
                ? "Send reset link"
                : mode === "reset"
                  ? "Reset password"
                  : "Verify email"}
          </Button>
        </form>
      )}
    </AuthShell>
  );
}
