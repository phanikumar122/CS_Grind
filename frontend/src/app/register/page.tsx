"use client";

import { Suspense, useEffect, useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { BellRing, Loader2, UserPlus } from "lucide-react";
import { AuthFormSkeleton, AuthShell } from "@/components/auth/auth-shell";
import { useAuth } from "@/components/auth/auth-provider";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { SocialSignIn } from "@/components/auth/social-sign-in";
import { oauthErrorMessage } from "@/lib/oauth";
import { ApiError, validationFields } from "@/lib/api";

import { safeNext } from "@/lib/navigation";

function RegisterContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = safeNext(searchParams.get("next"));
  const { user, loading, register } = useAuth();

  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [remindersEnabled, setRemindersEnabled] = useState(true);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!loading && user) {
      router.replace(next);
    }
  }, [loading, user, next, router]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    const localErrors: Record<string, string> = {};
    if (!displayName.trim())
      localErrors.display_name = "Tell us what to call you.";
    if (!email.trim()) localErrors.email = "Email is required.";
    if (password.length < 12)
      localErrors.password = "Use at least 12 characters.";
    if (confirmPassword !== password)
      localErrors.confirm_password = "Passwords do not match.";
    setFieldErrors(localErrors);
    if (Object.keys(localErrors).length > 0) return;

    setSubmitting(true);
    try {
      await register({
        display_name: displayName.trim(),
        email: email.trim(),
        password,
        reminders_enabled: remindersEnabled,
      });
      router.replace(next);
    } catch (err) {
      if (err instanceof ApiError) {
        const fields = validationFields(err);
        if (Object.keys(fields).length > 0) {
          setFieldErrors(fields);
        } else {
          setError(err.message);
        }
      } else {
        setError("Could not create your account. Please try again.");
      }
    } finally {
      setSubmitting(false);
    }
  }

  const fieldError = (name: string) =>
    fieldErrors[name] ? (
      <p
        id={`${name}-error`}
        className="text-xs leading-5 text-destructive"
        role="alert"
      >
        {fieldErrors[name]}
      </p>
    ) : null;

  return (
    <AuthShell
      title="Start the grind."
      subtitle="Create your account, enable the evening nudge if you want it, and make today count."
      footer={
        <>
          Already have an account?{" "}
          <Link
            href={`/login${next !== "/dashboard" ? `?next=${encodeURIComponent(next)}` : ""}`}
            className="font-medium text-foreground underline decoration-primary/40 underline-offset-4 hover:decoration-primary"
          >
            Sign in
          </Link>
        </>
      }
    >
      {oauthErrorMessage(searchParams.get("oauth_error")) && (
        <div
          role="alert"
          className="mb-4 rounded-xl border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm leading-6 text-destructive"
        >
          {oauthErrorMessage(searchParams.get("oauth_error"))}
        </div>
      )}
      <SocialSignIn next={next} disabled={submitting} />
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && (
          <div
            role="alert"
            className="rounded-xl border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm leading-6 text-destructive"
          >
            {error}
          </div>
        )}

        <div className="space-y-2">
          <Label htmlFor="display_name">Name</Label>
          <Input
            id="display_name"
            name="display_name"
            autoComplete="name"
            maxLength={100}
            required
            placeholder="Asha Rao"
            value={displayName}
            onChange={(event) => setDisplayName(event.target.value)}
            aria-invalid={Boolean(fieldErrors.display_name)}
            aria-describedby={
              fieldErrors.display_name ? "display_name-error" : undefined
            }
            disabled={submitting}
            className="h-11 bg-card text-base"
          />
          {fieldError("display_name")}
        </div>

        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <Input
            id="email"
            name="email"
            type="email"
            autoComplete="email"
            required
            inputMode="email"
            placeholder="you@example.com"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            aria-invalid={Boolean(fieldErrors.email)}
            aria-describedby={fieldErrors.email ? "email-error" : undefined}
            disabled={submitting}
            className="h-11 bg-card text-base"
          />
          {fieldError("email")}
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="password">Password</Label>
            <Input
              id="password"
              name="password"
              type="password"
              autoComplete="new-password"
              minLength={12}
              maxLength={128}
              required
              placeholder="At least 12 characters"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              aria-invalid={Boolean(fieldErrors.password)}
              aria-describedby={
                fieldErrors.password ? "password-error" : undefined
              }
              disabled={submitting}
              className="h-11 bg-card text-base"
            />
            {fieldError("password")}
          </div>
          <div className="space-y-2">
            <Label htmlFor="confirm_password">Confirm password</Label>
            <Input
              id="confirm_password"
              name="confirm_password"
              type="password"
              autoComplete="new-password"
              minLength={12}
              maxLength={128}
              required
              placeholder="Type it again"
              value={confirmPassword}
              onChange={(event) => setConfirmPassword(event.target.value)}
              aria-invalid={Boolean(fieldErrors.confirm_password)}
              aria-describedby={
                fieldErrors.confirm_password
                  ? "confirm_password-error"
                  : undefined
              }
              disabled={submitting}
              className="h-11 bg-card text-base"
            />
            {fieldError("confirm_password")}
          </div>
        </div>
        <p className="text-xs leading-5 text-muted-foreground">
          Use 12–128 characters. A passphrase you can remember is stronger than
          a short puzzle.
        </p>

        <div className="flex items-start justify-between gap-4 rounded-2xl border border-border bg-card p-4">
          <div className="flex gap-3">
            <span className="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-xl bg-muted text-foreground">
              <BellRing className="size-4" aria-hidden />
            </span>
            <div>
              <Label
                htmlFor="reminders_enabled"
                className="cursor-pointer text-sm font-medium"
              >
                Daily reminder at 8:30 PM IST
              </Label>
              <p className="mt-1 text-xs leading-5 text-muted-foreground">
                A short email with today&apos;s focus and a link to your
                dashboard, only while a task is still open. You can turn it off
                anytime.
              </p>
            </div>
          </div>
          <Switch
            id="reminders_enabled"
            checked={remindersEnabled}
            onCheckedChange={setRemindersEnabled}
            disabled={submitting}
            aria-label="Enable daily reminder emails"
          />
        </div>

        <Button
          type="submit"
          size="lg"
          disabled={submitting}
          className="h-12 w-full rounded-full bg-primary text-base font-semibold text-primary-foreground hover:bg-primary/90"
        >
          {submitting ? (
            <>
              <Loader2 className="size-4 animate-spin" aria-hidden /> Creating
              account…
            </>
          ) : (
            <>
              <UserPlus className="size-4" aria-hidden /> Create account
            </>
          )}
        </Button>
        <p className="text-center text-xs leading-5 text-muted-foreground">
          The switch above applies to email sign-up. Google and GitHub accounts
          start with reminders off; you can enable them in Settings.
        </p>
      </form>
    </AuthShell>
  );
}

export default function RegisterPage() {
  return (
    <Suspense fallback={<AuthFormSkeleton />}>
      <RegisterContent />
    </Suspense>
  );
}
