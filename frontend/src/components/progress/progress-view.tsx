"use client";

import { useCallback, useEffect, useState } from "react";
import { useDayRefresh } from "@/lib/use-day-refresh";
import {
  CalendarCheck2,
  CalendarDays,
  Flame,
  RefreshCw,
  Target,
  TrendingUp,
  Trophy,
} from "lucide-react";
import { StreakHeatmap } from "@/components/progress/streak-heatmap";
import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch } from "@/lib/api";
import { formatFullDate, percentLabel } from "@/lib/format";
import type { ProgressView as ProgressData } from "@/lib/types";

function ProgressSkeleton() {
  return (
    <div className="space-y-6" aria-busy="true" aria-label="Loading progress">
      <div className="space-y-3">
        <Skeleton className="h-4 w-40" />
        <Skeleton className="h-12 w-80" />
      </div>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, index) => (
          <Skeleton key={index} className="h-32 rounded-2xl" />
        ))}
      </div>
      <Skeleton className="h-48 rounded-2xl" />
      <Skeleton className="h-72 rounded-2xl" />
    </div>
  );
}

export function ProgressView() {
  const dayRevision = useDayRefresh();
  const [data, setData] = useState<ProgressData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setError(null);
    try {
      setData(await apiFetch<ProgressData>("/api/v1/progress"));
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Your progress could not be loaded.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    setLoading(true);
    void load();
  }, [load, dayRevision]);

  if (loading) return <ProgressSkeleton />;

  if (error || !data) {
    return (
      <div className="mx-auto max-w-lg rounded-2xl border border-border bg-card p-8 text-center shadow-sm">
        <span className="mx-auto flex size-12 items-center justify-center rounded-xl bg-muted text-foreground">
          <RefreshCw className="size-5" aria-hidden />
        </span>
        <h1 className="mt-5 text-xl font-semibold">
          Couldn&apos;t load your progress
        </h1>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          {error ?? "Please try again."}
        </p>
        <Button
          type="button"
          onClick={() => {
            setLoading(true);
            void load();
          }}
          className="mt-5 h-10 rounded-full px-5"
        >
          <RefreshCw className="size-4" aria-hidden /> Try again
        </Button>
      </div>
    );
  }

  const { progress, streak, calendar, program } = data;
  const stats = [
    {
      label: "Current streak",
      value: streak.current,
      unit: streak.current === 1 ? "day" : "days",
      hint:
        streak.current > 0
          ? "Keep both tasks coming today to extend it."
          : "Complete both tasks on an active day to start.",
      icon: Flame,
    },
    {
      label: "Longest streak",
      value: streak.longest,
      unit: streak.longest === 1 ? "day" : "days",
      hint: "Your best consecutive run across all years.",
      icon: Trophy,
    },
    {
      label: "Completed days",
      value: progress.completed_days,
      unit: `/ ${progress.total_days} days`,
      hint: "Days where both DSA and Core CS were finished.",
      icon: CalendarCheck2,
    },
    {
      label: "Overall progress",
      value: percentLabel(progress.overall_pct),
      unit: "",
      hint: `${progress.dsa_completed_days + progress.core_cs_completed_days} of ${progress.total_days * 2} task units.`,
      icon: Target,
    },
  ];

  return (
    <div className="space-y-6">
      <header>
        <p className="font-mono text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">
          Progress · {formatFullDate(data.today_ist)}
        </p>
        <h1 className="mt-2 font-display text-4xl leading-[1.05] tracking-tight sm:text-5xl">
          Your year, in days.
        </h1>
        <p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">
          {program.phase === "BEFORE_START"
            ? "The first day hasn't started yet. Everything below is ready and waiting."
            : program.phase === "AFTER_END"
              ? "The year is complete. This is your final record."
              : "Every square is a real calendar day in IST. Completed days feed your streak; partial days still count toward DSA or Core CS progress."}
        </p>
      </header>

      <section
        className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4"
        aria-label="Key statistics"
      >
        {stats.map((stat) => (
          <article
            key={stat.label}
            className="rounded-2xl border border-border bg-card p-5 shadow-sm"
          >
            <div className="flex items-center justify-between">
              <h2 className="font-mono text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">
                {stat.label}
              </h2>
              <span className="flex size-9 items-center justify-center rounded-lg bg-muted text-foreground">
                <stat.icon className="size-4" aria-hidden />
              </span>
            </div>
            <p className="mt-4 flex items-baseline gap-1.5">
              <span className="font-display text-5xl leading-none tracking-tight text-foreground">
                {stat.value}
              </span>
              {stat.unit && (
                <span className="text-sm text-muted-foreground">
                  {stat.unit}
                </span>
              )}
            </p>
            <p className="mt-3 text-xs leading-5 text-muted-foreground">
              {stat.hint}
            </p>
          </article>
        ))}
      </section>

      <section
        className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6"
        aria-labelledby="calendar-heading"
      >
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h2
              id="calendar-heading"
              className="text-lg font-semibold tracking-tight"
            >
              Streak heatmap
            </h2>
            <p className="mt-1 text-sm text-muted-foreground">
              {program.total_days} days of {program.year}, Monday to Sunday.
              Darker squares mean more tasks finished.
            </p>
          </div>
          <span className="inline-flex items-center gap-2 rounded-full border border-border bg-background px-3 py-1.5 font-mono text-xs text-muted-foreground">
            <CalendarDays className="size-3.5" aria-hidden />
            {progress.completed_days} completed days this year
          </span>
        </div>
        <div className="mt-5">
          <StreakHeatmap year={program.year} days={calendar} />
        </div>
      </section>

      <section
        className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6"
        aria-labelledby="breakdown-heading"
      >
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h2
              id="breakdown-heading"
              className="flex items-center gap-2 text-lg font-semibold tracking-tight"
            >
              <TrendingUp
                className="size-4 text-muted-foreground"
                aria-hidden
              />{" "}
              Preparation breakdown
            </h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Overall progress averages the two tracks: each finished task is
              one of {program.total_days * 2} task units this year.
            </p>
          </div>
          <span className="inline-flex items-center gap-2 rounded-full border border-border bg-background px-3.5 py-1.5 font-mono text-sm font-semibold">
            <CalendarDays
              className="size-3.5 text-muted-foreground"
              aria-hidden
            />
            {percentLabel(progress.overall_pct)} overall
          </span>
        </div>

        <div className="mt-5 grid gap-4 lg:grid-cols-[1.2fr_1fr_1fr]">
          <div className="rounded-xl border border-border bg-background/60 p-4">
            <p className="font-mono text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">
              Overall
            </p>
            <p className="mt-2 font-display text-4xl leading-none">
              {percentLabel(progress.overall_pct)}
            </p>
            <Progress
              value={progress.overall_pct}
              className="mt-4 h-2 bg-secondary [&_[data-slot=progress-indicator]]:bg-primary"
              aria-label="Overall preparation progress"
            />
            <p className="mt-2 text-xs text-muted-foreground">
              {progress.dsa_completed_days + progress.core_cs_completed_days} /{" "}
              {progress.total_days * 2} task units
            </p>
          </div>

          <div className="rounded-xl border border-border bg-background/60 p-4">
            <div className="flex items-center justify-between">
              <p className="font-mono text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">
                DSA
              </p>
              <span className="font-mono text-sm font-semibold text-foreground">
                {percentLabel(progress.dsa_pct)}
              </span>
            </div>
            <p className="mt-2 text-sm text-muted-foreground">
              {progress.dsa_completed_days} of {progress.total_days} days
              completed
            </p>
            <Progress
              value={progress.dsa_pct}
              className="mt-4 h-2 bg-secondary [&_[data-slot=progress-indicator]]:bg-primary"
              aria-label="DSA progress"
            />
          </div>

          <div className="rounded-xl border border-border bg-background/60 p-4">
            <div className="flex items-center justify-between">
              <p className="font-mono text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">
                Core CS
              </p>
              <span className="font-mono text-sm font-semibold text-foreground">
                {percentLabel(progress.core_cs_pct)}
              </span>
            </div>
            <p className="mt-2 text-sm text-muted-foreground">
              {progress.core_cs_completed_days} of {progress.total_days} days
              completed
            </p>
            <Progress
              value={progress.core_cs_pct}
              className="mt-4 h-2 bg-secondary [&_[data-slot=progress-indicator]]:bg-mauve"
              aria-label="Core CS progress"
            />
          </div>
        </div>

        {progress.completed_days === 0 && program.phase !== "BEFORE_START" && (
          <p className="mt-5 rounded-xl border border-dashed border-border bg-background/50 px-4 py-3 text-sm leading-6 text-muted-foreground">
            No completed days yet. Finish both tasks on any day and it will fill
            a square on the heatmap — and start your streak.
          </p>
        )}
      </section>
    </div>
  );
}
