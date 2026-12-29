"use client";

import { useCallback, useEffect, useState } from "react";
import { Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ApiError, apiFetch } from "@/lib/api";
import type { OAuthProvider, OAuthProviders } from "@/lib/oauth";

export const providerNames = { google: "Google", github: "GitHub" };
export const providerOrder: OAuthProvider[] = ["google", "github"];

export function ProviderIcon({ provider }: { provider: OAuthProvider }) {
  return provider === "google" ? (
    <svg viewBox="0 0 24 24" className="size-5" aria-hidden="true">
      <path
        fill="#4285F4"
        d="M21.6 12.23c0-.71-.06-1.39-.18-2.05H12v3.88h5.38a4.6 4.6 0 0 1-2 3.02v2.52h3.24c1.89-1.74 2.98-4.3 2.98-7.37Z"
      />
      <path
        fill="#34A853"
        d="M12 22c2.7 0 4.96-.9 6.62-2.4l-3.24-2.52c-.9.6-2.04.96-3.38.96-2.6 0-4.8-1.76-5.59-4.12H3.07v2.6A10 10 0 0 0 12 22Z"
      />
      <path
        fill="#FBBC05"
        d="M6.41 13.92a6 6 0 0 1 0-3.84v-2.6H3.07a10 10 0 0 0 0 9.04l3.34-2.6Z"
      />
      <path
        fill="#EA4335"
        d="M12 5.96c1.47 0 2.79.5 3.82 1.49l2.86-2.87A9.6 9.6 0 0 0 12 2a10 10 0 0 0-8.93 5.48l3.34 2.6A5.99 5.99 0 0 1 12 5.96Z"
      />
    </svg>
  ) : (
    <svg
      viewBox="0 0 24 24"
      fill="currentColor"
      className="size-5"
      aria-hidden="true"
    >
      <path d="M12 .8a11.2 11.2 0 0 0-3.54 21.82c.56.1.77-.24.77-.54v-2.09c-3.13.68-3.79-1.33-3.79-1.33-.51-1.3-1.25-1.65-1.25-1.65-1.02-.7.08-.69.08-.69 1.13.08 1.72 1.16 1.72 1.16 1 1.71 2.63 1.21 3.27.93.1-.72.39-1.21.71-1.49-2.5-.28-5.12-1.25-5.12-5.55 0-1.23.44-2.23 1.16-3.02-.12-.29-.5-1.43.11-2.98 0 0 .95-.3 3.08 1.15a10.7 10.7 0 0 1 5.6 0c2.14-1.45 3.08-1.15 3.08-1.15.61 1.55.23 2.69.11 2.98.72.79 1.16 1.79 1.16 3.02 0 4.31-2.63 5.26-5.13 5.54.4.35.76 1.03.76 2.08v3.09c0 .3.2.65.77.54A11.2 11.2 0 0 0 12 .8Z" />
    </svg>
  );
}

export function SocialSignIn({
  next,
  disabled = false,
}: {
  next: string;
  disabled?: boolean;
}) {
  const [providers, setProviders] = useState<OAuthProviders | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState<OAuthProvider | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      setProviders(await apiFetch<OAuthProviders>("/api/v1/auth/providers"));
    } catch {
      setError(
        "Sign-in options could not be loaded. You can retry or use email and password.",
      );
    } finally {
      setLoading(false);
    }
  }, []);
  useEffect(() => {
    void load();
  }, [load]);

  async function start(provider: OAuthProvider) {
    setPending(provider);
    setError(null);
    try {
      const data = await apiFetch<{ authorization_url: string }>(
        `/api/v1/auth/oauth/${provider}/start`,
        { method: "POST", body: { next } },
      );
      window.location.assign(data.authorization_url);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Sign-in could not start. Please try again.",
      );
      setPending(null);
    }
  }

  return (
    <div className="mb-6 space-y-3">
      <div className="grid gap-3">
        {providerOrder.map((provider) => (
          <Button
            key={provider}
            type="button"
            variant="outline"
            className="h-12 w-full gap-3 rounded-full bg-card text-sm font-medium"
            disabled={
              disabled || loading || !providers?.[provider] || pending !== null
            }
            onClick={() => void start(provider)}
            aria-describedby={
              !loading && providers !== null && !providers[provider]
                ? "social-availability"
                : undefined
            }
          >
            {pending === provider ? (
              <Loader2
                className="size-5 animate-spin motion-reduce:animate-none"
                aria-hidden
              />
            ) : (
              <ProviderIcon provider={provider} />
            )}
            {pending === provider
              ? `Opening ${providerNames[provider]}…`
              : `Continue with ${providerNames[provider]}`}
          </Button>
        ))}
      </div>
      {loading && (
        <p role="status" className="text-center text-xs text-muted-foreground">
          Loading sign-in options…
        </p>
      )}
      {!loading && providers && (!providers.google || !providers.github) && (
        <p
          id="social-availability"
          className="text-center text-xs leading-5 text-muted-foreground"
        >
          {!providers.google && !providers.github
            ? "Google and GitHub sign-in are being set up. You can use email and password below."
            : `${!providers.google ? "Google" : "GitHub"} sign-in is being set up.`}
        </p>
      )}
      {error && (
        <div
          role="alert"
          className="rounded-xl border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
        >
          {error}{" "}
          {!providers && (
            <Button
              type="button"
              variant="link"
              className="text-inherit underline"
              onClick={() => void load()}
            >
              Retry
            </Button>
          )}
        </div>
      )}
      <div className="flex items-center gap-3 pt-2 text-xs text-muted-foreground">
        <span className="h-px flex-1 bg-border" aria-hidden />
        <span>or continue with email</span>
        <span className="h-px flex-1 bg-border" aria-hidden />
      </div>
    </div>
  );
}
