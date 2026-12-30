"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { countdownParts, LAUNCH_AT } from "@/lib/launch";

export function LaunchCountdown({ serverNow }: { serverNow: number }) {
  const router = useRouter();
  const [now, setNow] = useState(serverNow);

  useEffect(() => {
    // Elapsed time keeps the countdown independent of the device's clock.
    const startedAt = performance.now();
    let lastRefresh = -Infinity;
    const tick = () => {
      const current = serverNow + performance.now() - startedAt;
      setNow(current);
      if (current >= LAUNCH_AT && current - lastRefresh >= 5000) {
        lastRefresh = current;
        router.refresh();
      }
    };
    const resume = () => {
      if (document.visibilityState === "visible") router.refresh();
    };
    tick();
    const interval = window.setInterval(tick, 1000);
    window.addEventListener("pageshow", resume);
    document.addEventListener("visibilitychange", resume);
    return () => {
      window.clearInterval(interval);
      window.removeEventListener("pageshow", resume);
      document.removeEventListener("visibilitychange", resume);
    };
  }, [serverNow, router]);

  return (
    <section
      aria-labelledby="launch-title"
      className="mx-auto flex min-h-[calc(100svh-8rem)] w-full max-w-5xl flex-col items-center justify-center py-12 text-center sm:py-20"
    >
      <p className="mb-5 rounded-full border border-border bg-card px-4 py-2 text-sm font-medium text-muted-foreground">
        Your 2027 grind starts here
      </p>
      <h1
        id="launch-title"
        className="font-display text-4xl font-bold tracking-tight sm:text-6xl"
      >
        One year. Every day. Let&apos;s go.
      </h1>
      <p className="mt-5 max-w-lg text-base leading-7 text-muted-foreground sm:text-lg">
        Your dashboard and all pages unlock together at midnight.
        Until then, the countdown is on.
      </p>

      <div
        role="timer"
        aria-label="Time until all pages unlock"
        aria-live="off"
        className="my-10 grid w-full grid-cols-2 gap-x-4 gap-y-8 rounded-3xl border border-border bg-card px-4 py-8 sm:my-14 sm:grid-cols-4 sm:gap-0 sm:py-12"
      >
        {countdownParts(now).map(({ label, value }) => (
          <div key={label} className="flex min-w-0 flex-col gap-3">
            <span className="font-display text-6xl leading-none font-bold tracking-tight text-primary tabular-nums sm:text-7xl lg:text-8xl">
              {String(value).padStart(2, "0")}
            </span>
            <span className="text-sm font-medium text-muted-foreground">
              {label}
            </span>
          </div>
        ))}
      </div>

      <p className="text-base font-semibold sm:text-lg">
        <time dateTime="2027-01-01T00:00:00+05:30">
          January 1, 2027 · 12:00 AM IST
        </time>
      </p>
      <p role="status" className="mt-3 max-w-md text-sm leading-6 text-muted-foreground">
        {now >= LAUNCH_AT
          ? "Opening your dashboard… Reconnecting automatically."
          : "Everything opens automatically. Keep this page open and be ready for day one."}
      </p>
    </section>
  );
}
