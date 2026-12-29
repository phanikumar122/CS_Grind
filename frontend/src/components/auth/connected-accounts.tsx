"use client";

import { useCallback, useEffect, useState } from "react";
import { Check, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  ProviderIcon,
  providerNames,
  providerOrder,
} from "@/components/auth/social-sign-in";
import { ApiError, apiFetch } from "@/lib/api";
import {
  oauthErrorMessage,
  type OAuthProvider,
  type OAuthProviders,
} from "@/lib/oauth";

interface Connections {
  providers: OAuthProvider[];
  has_password: boolean;
}

export function ConnectedAccounts({
  onPasswordStatus,
}: {
  onPasswordStatus: (hasPassword: boolean) => void;
}) {
  const [connections, setConnections] = useState<Connections | null>(null);
  const [providers, setProviders] = useState<OAuthProviders | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [callbackError, setCallbackError] = useState<string | null>(null);
  const [connected, setConnected] = useState(false);
  const [pending, setPending] = useState<OAuthProvider | null>(null);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [status, available] = await Promise.all([
        apiFetch<Connections>("/api/v1/auth/connections"),
        apiFetch<OAuthProviders>("/api/v1/auth/providers"),
      ]);
      setConnections(status);
      setProviders(available);
      onPasswordStatus(status.has_password);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Connected accounts could not be loaded.",
      );
    } finally {
      setLoading(false);
    }
  }, [onPasswordStatus]);
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    setCallbackError(oauthErrorMessage(params.get("oauth_error")));
    setConnected(params.get("oauth_connected") === "1");
    void load();
  }, [load]);

  async function link(provider: OAuthProvider) {
    setPending(provider);
    setError(null);
    setCallbackError(null);
    try {
      const data = await apiFetch<{ authorization_url: string }>(
        `/api/v1/auth/oauth/${provider}/link`,
        { method: "POST", body: { next: "/settings" } },
      );
      window.location.assign(data.authorization_url);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Could not connect this account.",
      );
      setPending(null);
    }
  }

  return (
    <section
      aria-labelledby="connections-heading"
      className="space-y-4 rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 lg:col-span-2"
    >
      <div>
        <h2
          id="connections-heading"
          className="text-lg font-semibold tracking-tight"
        >
          Connected accounts
        </h2>
        <p className="mt-1 text-sm leading-6 text-muted-foreground">
          Sign in with Google or GitHub and keep the same progress, streaks, and
          boards.
        </p>
      </div>
      {connected && !callbackError && (
        <p role="status" className="flex items-center gap-2 text-sm">
          <Check className="size-4 text-primary" aria-hidden />
          Account connected successfully.
        </p>
      )}
      {(error || callbackError) && (
        <div
          role="alert"
          className="rounded-xl border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
        >
          {error || callbackError}
          {!connections && (
            <Button
              type="button"
              variant="link"
              onClick={() => void load()}
              className="text-inherit underline"
            >
              Retry
            </Button>
          )}
        </div>
      )}
      {loading ? (
        <p role="status" className="text-sm text-muted-foreground">
          Loading connected accounts…
        </p>
      ) : (
        connections && (
          <div className="grid gap-3 sm:grid-cols-2">
            {providerOrder.map((provider) => {
              const linked = connections.providers.includes(provider);
              return (
                <div
                  key={provider}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border p-4"
                >
                  <div className="flex items-center gap-3">
                    <ProviderIcon provider={provider} />
                    <span className="text-sm font-medium">
                      {providerNames[provider]}
                    </span>
                  </div>
                  {linked ? (
                    <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
                      <Check className="size-4" aria-hidden />
                      Connected
                    </span>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      className="h-10 rounded-full px-4"
                      disabled={!providers?.[provider] || pending !== null}
                      onClick={() => void link(provider)}
                    >
                      {pending === provider && (
                        <Loader2
                          className="size-4 animate-spin motion-reduce:animate-none"
                          aria-hidden
                        />
                      )}
                      {!providers?.[provider]
                        ? "Coming soon"
                        : pending === provider
                          ? "Opening…"
                          : `Connect ${providerNames[provider]}`}
                    </Button>
                  )}
                </div>
              );
            })}
          </div>
        )
      )}
    </section>
  );
}
