"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";
import {
  BellRing,
  Check,
  KeyRound,
  Loader2,
  Mail,
  ShieldCheck,
  UserRound,
} from "lucide-react";
import { toast } from "sonner";
import { EmailVerification } from "@/components/auth/email-verification";
import { ConnectedAccounts } from "@/components/auth/connected-accounts";
import { useAuth } from "@/components/auth/auth-provider";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { ApiError, apiFetch, validationFields } from "@/lib/api";
import { formatTimestamp, initials } from "@/lib/format";
import type { ReminderPreference } from "@/lib/types";

export function SettingsView() {
  const { user, refresh } = useAuth();
  const [hasPassword, setHasPassword] = useState<boolean | null>(null);

  const [displayName, setDisplayName] = useState(user?.display_name ?? "");
  const [profileErrors, setProfileErrors] = useState<Record<string, string>>(
    {},
  );
  const [profileError, setProfileError] = useState<string | null>(null);
  const [savingProfile, setSavingProfile] = useState(false);
  const [profileSaved, setProfileSaved] = useState(false);

  const [pref, setPref] = useState<ReminderPreference | null>(null);
  const [prefLoading, setPrefLoading] = useState(true);
  const [prefError, setPrefError] = useState<string | null>(null);
  const [prefSaving, setPrefSaving] = useState(false);

  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [passwordErrors, setPasswordErrors] = useState<Record<string, string>>(
    {},
  );
  const [passwordError, setPasswordError] = useState<string | null>(null);
  const [savingPassword, setSavingPassword] = useState(false);

  useEffect(() => {
    if (user) setDisplayName(user.display_name);
  }, [user]);

  const loadPreference = useCallback(async () => {
    setPrefLoading(true);
    setPrefError(null);
    try {
      setPref(
        await apiFetch<ReminderPreference>("/api/v1/reminders/preferences"),
      );
    } catch (error) {
      setPrefError(
        error instanceof ApiError
          ? error.message
          : "Reminder settings could not be loaded.",
      );
    } finally {
      setPrefLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadPreference();
  }, [loadPreference]);

  async function handleProfileSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setProfileError(null);
    setProfileErrors({});
    setProfileSaved(false);
    if (!displayName.trim()) {
      setProfileErrors({ display_name: "Name is required." });
      return;
    }
    setSavingProfile(true);
    try {
      await apiFetch("/api/v1/users/me", {
        method: "PATCH",
        body: { display_name: displayName },
      });
      await refresh();
      setProfileSaved(true);
      toast.success("Profile updated.");
    } catch (error) {
      if (error instanceof ApiError) {
        const fields = validationFields(error);
        if (Object.keys(fields).length > 0) setProfileErrors(fields);
        else setProfileError(error.message);
      } else {
        setProfileError("Your profile could not be updated. Please try again.");
      }
    } finally {
      setSavingProfile(false);
    }
  }

  async function handleReminderToggle(enabled: boolean) {
    if (!pref || prefSaving) return;
    setPrefSaving(true);
    try {
      const updated = await apiFetch<ReminderPreference>(
        "/api/v1/reminders/preferences",
        {
          method: "PUT",
          body: { enabled },
        },
      );
      setPref(updated);
      toast.success(
        updated.enabled
          ? "Daily reminders enabled. Look for one at 8:30 PM IST."
          : "Daily reminders turned off.",
      );
    } catch (error) {
      toast.error(
        error instanceof ApiError
          ? error.message
          : "Could not update reminders.",
      );
    } finally {
      setPrefSaving(false);
    }
  }

  async function handlePasswordSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPasswordError(null);
    setPasswordErrors({});
    const localErrors: Record<string, string> = {};
    if (!currentPassword)
      localErrors.current_password = "Enter your current password.";
    if (newPassword.length < 12)
      localErrors.new_password = "Use at least 12 characters.";
    if (newPassword !== confirmPassword)
      localErrors.confirm_password = "Passwords do not match.";
    setPasswordErrors(localErrors);
    if (Object.keys(localErrors).length > 0) return;

    setSavingPassword(true);
    try {
      await apiFetch<void>("/api/v1/users/me/password", {
        method: "PUT",
        body: { current_password: currentPassword, new_password: newPassword },
      });
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      toast.success(
        "Password updated. Every other session has been signed out.",
      );
    } catch (error) {
      if (error instanceof ApiError) {
        const fields = validationFields(error);
        if (Object.keys(fields).length > 0) setPasswordErrors(fields);
        else setPasswordError(error.message);
      } else {
        setPasswordError(
          "Your password could not be changed. Please try again.",
        );
      }
    } finally {
      setSavingPassword(false);
    }
  }

  if (!user) return null;

  return (
    <div className="space-y-6">
      <header>
        <p className="font-mono text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">
          Settings
        </p>
        <h1 className="mt-2 font-display text-4xl leading-[1.05] tracking-tight sm:text-5xl">
          Make it yours.
        </h1>
        <p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">
          Your profile, your evening reminder, and your password. Nothing here
          affects your streak or completed days.
        </p>
      </header>

      <div className="grid gap-5 lg:grid-cols-2">
        <section
          className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6"
          aria-labelledby="profile-heading"
        >
          <div className="flex items-center gap-3">
            <span className="flex size-10 items-center justify-center rounded-xl bg-muted text-foreground">
              <UserRound className="size-5" aria-hidden />
            </span>
            <div>
              <h2
                id="profile-heading"
                className="text-lg font-semibold tracking-tight"
              >
                Profile
              </h2>
              <p className="text-sm text-muted-foreground">
                How we greet you in the app and emails.
              </p>
            </div>
          </div>

          <form
            onSubmit={handleProfileSubmit}
            className="mt-5 space-y-4"
            noValidate
          >
            {profileError && (
              <div
                role="alert"
                className="rounded-xl border border-destructive/30 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive"
              >
                {profileError}
              </div>
            )}
            <div className="space-y-2">
              <Label htmlFor="profile-name">Display name</Label>
              <Input
                id="profile-name"
                value={displayName}
                onChange={(event) => {
                  setDisplayName(event.target.value);
                  setProfileSaved(false);
                }}
                autoComplete="name"
                maxLength={100}
                disabled={savingProfile}
                aria-invalid={Boolean(profileErrors.display_name)}
                className="h-11 bg-background text-base"
              />
              {profileErrors.display_name && (
                <p className="text-xs text-destructive">
                  {profileErrors.display_name}
                </p>
              )}
            </div>
            <div className="space-y-2">
              <Label htmlFor="profile-email">Email</Label>
              <Input
                id="profile-email"
                value={user.email}
                readOnly
                disabled
                className="h-11 bg-secondary/60 text-base"
              />
              <p className="text-xs text-muted-foreground">
                Email changes are not available in this version.
              </p>
            </div>
            <Button
              type="submit"
              disabled={savingProfile}
              className="h-10 rounded-full px-5 font-semibold"
            >
              {savingProfile ? (
                <>
                  <Loader2 className="size-4 animate-spin" aria-hidden />{" "}
                  Saving…
                </>
              ) : profileSaved ? (
                <>
                  <Check className="size-4" aria-hidden /> Saved
                </>
              ) : (
                "Save profile"
              )}
            </Button>
          </form>
        </section>

        <section
          className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6"
          aria-labelledby="reminder-heading"
        >
          <div className="flex items-center gap-3">
            <span className="flex size-10 items-center justify-center rounded-xl bg-muted text-foreground">
              <BellRing className="size-5" aria-hidden />
            </span>
            <div>
              <h2
                id="reminder-heading"
                className="text-lg font-semibold tracking-tight"
              >
                Daily reminder
              </h2>
              <p className="text-sm text-muted-foreground">
                One email at 8:30 PM IST, only when needed.
              </p>
            </div>
          </div>

          <div className="mt-5 rounded-2xl border border-border bg-background/60 p-4">
            {prefLoading ? (
              <div className="flex items-center justify-between gap-4">
                <div className="space-y-2">
                  <Skeleton className="h-5 w-44" />
                  <Skeleton className="h-4 w-full max-w-64" />
                </div>
                <Skeleton className="h-6 w-11 rounded-full" />
              </div>
            ) : prefError || !pref ? (
              <div role="alert" className="space-y-3">
                <p className="text-sm text-destructive">
                  {prefError ?? "Reminder settings could not be loaded."}
                </p>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => void loadPreference()}
                >
                  Try again
                </Button>
              </div>
            ) : (
              <div className="flex items-start justify-between gap-4">
                <div>
                  <Label
                    htmlFor="reminder-toggle"
                    className="cursor-pointer text-base font-medium"
                  >
                    {pref.enabled ? "Reminders are on" : "Reminders are off"}
                  </Label>
                  <p className="mt-1.5 text-sm leading-6 text-muted-foreground">
                    {pref.enabled
                      ? "On days you have not completed both tasks, we send today's focus and a dashboard link at 8:30 PM IST. Completed days are skipped."
                      : "Turn this on to get a short evening nudge with today's focus and a direct link to your dashboard."}
                  </p>
                  {pref.updated_at && (
                    <p className="mt-2 text-xs text-muted-foreground">
                      Last changed {formatTimestamp(pref.updated_at)}
                    </p>
                  )}
                </div>
                <Switch
                  id="reminder-toggle"
                  checked={pref.enabled}
                  onCheckedChange={(checked) =>
                    void handleReminderToggle(checked)
                  }
                  disabled={prefSaving}
                  aria-label="Enable daily reminder emails"
                />
              </div>
            )}
          </div>

          <ul className="mt-4 space-y-2.5 text-sm text-muted-foreground">
            <li className="flex gap-2.5">
              <Check
                className="mt-1 size-3.5 shrink-0 text-primary"
                aria-hidden
              />
              Receive today&apos;s study topics and a link back to your
              dashboard.
            </li>
            <li className="flex gap-2.5">
              <Check
                className="mt-1 size-3.5 shrink-0 text-primary"
                aria-hidden
              />
              At most one reminder per day. Completed days are skipped.
            </li>
            <li className="flex gap-2.5">
              <Check
                className="mt-1 size-3.5 shrink-0 text-primary"
                aria-hidden
              />
              Reminders run every year, after 20:30 IST, with catch-up until
              22:00 IST.
            </li>
          </ul>
        </section>

        <EmailVerification />
        <ConnectedAccounts onPasswordStatus={setHasPassword} />

        <section
          className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 lg:col-span-2"
          aria-labelledby="password-heading"
        >
          <div className="flex items-center gap-3">
            <span className="flex size-10 items-center justify-center rounded-xl bg-muted text-foreground">
              <KeyRound className="size-5" aria-hidden />
            </span>
            <div>
              <h2
                id="password-heading"
                className="text-lg font-semibold tracking-tight"
              >
                Password
              </h2>
              <p className="text-sm text-muted-foreground">
                {hasPassword === false
                  ? "You sign in with a connected account. Manage your password with Google or GitHub."
                  : "Changing your password signs out every other session, but keeps you signed in here."}
              </p>
            </div>
          </div>

          {hasPassword === null && (
            <p role="status" className="mt-5 text-sm text-muted-foreground">
              Loading sign-in settings…
            </p>
          )}
          {hasPassword === true && (
            <form
              onSubmit={handlePasswordSubmit}
              className="mt-5 space-y-4"
              noValidate
            >
              {passwordError && (
                <div
                  role="alert"
                  className="rounded-xl border border-destructive/30 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive"
                >
                  {passwordError}
                </div>
              )}
              <div className="grid gap-4 md:grid-cols-3">
                <div className="space-y-2">
                  <Label htmlFor="current-password">Current password</Label>
                  <Input
                    id="current-password"
                    type="password"
                    autoComplete="current-password"
                    value={currentPassword}
                    onChange={(event) => setCurrentPassword(event.target.value)}
                    disabled={savingPassword}
                    aria-invalid={Boolean(passwordErrors.current_password)}
                    className="h-11 bg-background text-base"
                  />
                  {passwordErrors.current_password && (
                    <p className="text-xs text-destructive">
                      {passwordErrors.current_password}
                    </p>
                  )}
                </div>
                <div className="space-y-2">
                  <Label htmlFor="new-password">New password</Label>
                  <Input
                    id="new-password"
                    type="password"
                    autoComplete="new-password"
                    value={newPassword}
                    onChange={(event) => setNewPassword(event.target.value)}
                    disabled={savingPassword}
                    aria-invalid={Boolean(passwordErrors.new_password)}
                    className="h-11 bg-background text-base"
                  />
                  {passwordErrors.new_password && (
                    <p className="text-xs text-destructive">
                      {passwordErrors.new_password}
                    </p>
                  )}
                </div>
                <div className="space-y-2">
                  <Label htmlFor="confirm-new-password">
                    Confirm new password
                  </Label>
                  <Input
                    id="confirm-new-password"
                    type="password"
                    autoComplete="new-password"
                    value={confirmPassword}
                    onChange={(event) => setConfirmPassword(event.target.value)}
                    disabled={savingPassword}
                    aria-invalid={Boolean(passwordErrors.confirm_password)}
                    className="h-11 bg-background text-base"
                  />
                  {passwordErrors.confirm_password && (
                    <p className="text-xs text-destructive">
                      {passwordErrors.confirm_password}
                    </p>
                  )}
                </div>
              </div>
              <p className="text-xs leading-5 text-muted-foreground">
                Use 12–128 characters. No forced symbols or number rules —
                length and uniqueness matter more.
              </p>
              <Button
                type="submit"
                disabled={savingPassword}
                className="h-10 rounded-full px-5 font-semibold"
              >
                {savingPassword ? (
                  <>
                    <Loader2 className="size-4 animate-spin" aria-hidden />{" "}
                    Updating password…
                  </>
                ) : (
                  <>
                    <ShieldCheck className="size-4" aria-hidden /> Update
                    password
                  </>
                )}
              </Button>
            </form>
          )}
        </section>

        <section
          className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 lg:col-span-2"
          aria-labelledby="account-heading"
        >
          <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex items-center gap-3">
              <span
                className="flex size-11 items-center justify-center rounded-full bg-primary text-sm font-semibold text-primary-foreground"
                aria-hidden
              >
                {initials(user.display_name)}
              </span>
              <div>
                <h2 id="account-heading" className="text-base font-semibold">
                  {user.display_name}
                </h2>
                <p className="inline-flex items-center gap-1.5 text-sm text-muted-foreground">
                  <Mail className="size-3.5" aria-hidden /> {user.email}
                </p>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <span className="rounded-full border border-border bg-background px-3 py-1.5 font-medium">
                {user.role === "ADMIN" ? "Administrator" : "Member"}
              </span>
              <span className="rounded-full border border-border bg-background px-3 py-1.5">
                Joined {formatTimestamp(user.created_at)}
              </span>
            </div>
          </div>
        </section>
      </div>
    </div>
  );
}
