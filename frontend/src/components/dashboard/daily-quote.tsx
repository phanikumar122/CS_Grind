"use client";

import { useEffect, useState } from "react";
import { Quote as QuoteIcon } from "lucide-react";
import { apiFetch } from "@/lib/api";
import type { LandingData, Quote } from "@/lib/types";
import { useDayRefresh } from "@/lib/use-day-refresh";

export function DailyQuote() {
  const dayRevision = useDayRefresh();
  const [quote, setQuote] = useState<Quote | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    setQuote(null);
    apiFetch<LandingData>("/api/v1/public/landing", {
      signal: controller.signal,
    })
      .then((data) => {
        if (!controller.signal.aborted) setQuote(data.quote);
      })
      .catch(() => {
        // A missing daily quote should never interrupt the study dashboard.
      });
    return () => controller.abort();
  }, [dayRevision]);

  return (
    <section
      aria-labelledby="daily-quote-heading"
      className="rounded-2xl border border-border bg-accent/40 p-5"
    >
      <h2
        id="daily-quote-heading"
        className="flex items-center gap-2 text-sm font-semibold text-foreground"
      >
        <QuoteIcon className="size-4 text-primary" aria-hidden />A little
        motivation
      </h2>
      <blockquote className="mt-4">
        <p className="font-display text-xl leading-relaxed wrap-break-word tracking-tight text-foreground">
          “
          {quote?.text ??
            "Give one problem your full attention. That is progress you can build on."}
          ”
        </p>
        {quote?.author && (
          <footer className="mt-3 text-sm wrap-break-word text-muted-foreground">
            — {quote.author}
          </footer>
        )}
      </blockquote>
    </section>
  );
}
