"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  CalendarDays,
  CheckCircle2,
  Flame,
  Loader2,
  PartyPopper,
  RefreshCw,
  Sparkles,
  Trophy,
} from "lucide-react";
import { toast } from "sonner";
import { TrackCard } from "@/components/dashboard/track-card";
import { DailyQuote } from "@/components/dashboard/daily-quote";
import { StreakHeatmap } from "@/components/progress/streak-heatmap";
import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch } from "@/lib/api";
import {
  formatFullDate,
  formatMediumDate,
  percentLabel,
  trackLabel,
} from "@/lib/format";
import type {
  CalendarDay,
  ProgressView,
  TodayView,
  TrackCode,
  TrackDay,
} from "@/lib/types";
import { cn } from "@/lib/utils";
import { useDayRefresh } from "@/lib/use-day-refresh";

function DashboardSkeleton() {
  return (
    <div
      className="space-y-6"
      aria-busy="true"
      aria-label="Loading today's dashboard"
    >
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-3">
          <Skeleton className="h-4 w-44" />
          <Skeleton className="h-11 w-72" />
        </div>
        <Skeleton className="h-9 w-36 rounded-full" />
      </div>
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_19rem]">
        <div className="space-y-5">
          <Skeleton className="h-72 rounded-3xl" />
          <Skeleton className="h-72 rounded-3xl" />
        </div>
        <div className="space-y-5">
          <Skeleton className="h-48 rounded-3xl" />
          <Skeleton className="h-60 rounded-3xl" />
        </div>
      </div>
    </div>
  );
}

function emptyTrack(track: TrackCode): TrackDay {
  return { track, schedule: null, resources: [] };
}

export function DashboardView() {
  const dayRevision = useDayRefresh();
  const [data, setData] = useState<TodayView | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [pendingTrack, setPendingTrack] = useState<TrackCode | null>(null);
  const [calendar, setCalendar] = useState<CalendarDay[] | null>(null);

  const load = useCallback(async () => {
    setLoadError(null);
    try {
      const view = await apiFetch<TodayView>("/api/v1/dashboard/today");
      setData(view);
    } catch (error) {
      setLoadError(
        error instanceof ApiError
          ? error.message
          : "Today's dashboard could not be loaded.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    setLoading(true);
    void load();
  }, [load, dayRevision]);

  useEffect(() => {
    let cancelled = false;
    setCalendar(null);
    apiFetch<ProgressView>("/api/v1/progress")
      .then((view) => {
        if (!cancelled) setCalendar(view.calendar);
      })
      .catch(() => {
        // The compact heatmap is optional; the dashboard still works without it.
      });
    return () => {
      cancelled = true;
    };
  }, [dayRevision]);

  async function toggleCompletion(track: TrackCode) {
    if (!data || !data.program.day_number) return;
    const isDSA = track === "DSA";
    const nextValue = isDSA
      ? !data.completion.dsa_completed
      : !data.completion.core_completed;
    setPendingTrack(track);
    try {
      const updated = await apiFetch<TodayView>(
        `/api/v1/completions/${data.program.day_number}`,
        {
          method: "PUT",
          body: isDSA
            ? { dsa_completed: nextValue }
            : { core_completed: nextValue },
        },
      );
      setData(updated);
      setCalendar(
        (days) =>
          days?.map((day) =>
            day.date === updated.today_ist
              ? {
                  ...day,
                  dsa_completed: updated.completion.dsa_completed,
                  core_completed: updated.completion.core_completed,
                  day_completed: updated.completion.day_completed,
                }
              : day,
          ) ?? null,
      );
      if (updated.completion.day_completed && !data.completion.day_completed) {
        toast.success(
          `Day ${updated.program.day_number} complete. Streak extended.`,
          {
            description: `Current streak: ${updated.streak.current} ${updated.streak.current === 1 ? "day" : "days"}.`,
          },
        );
      } else if (nextValue) {
        toast.success(`${trackLabel(track)} marked complete.`);
      } else {
        toast.message(`${trackLabel(track)} completion removed.`);
      }
    } catch (error) {
      if (error instanceof ApiError) {
        toast.error(error.message);
        if (
          error.code === "COMPLETION_WINDOW_CLOSED" ||
          error.code === "SCHEDULE_UNAVAILABLE"
        ) {
          void load();
        }
      } else {
        toast.error("Could not save your progress. Please try again.");
      }
    } finally {
      setPendingTrack(null);
    }
  }

  if (loading) return <DashboardSkeleton />;

  if (loadError || !data) {
    return (
      <div className="mx-auto max-w-lg rounded-3xl border border-border bg-card p-8 text-center shadow-sm">
        <span className="mx-auto flex size-12 items-center justify-center rounded-xl bg-muted text-foreground">
          <RefreshCw className="size-5" aria-hidden />
        </span>
        <h1 className="mt-5 text-xl font-semibold">
          Couldn&apos;t load today&apos;s grind
        </h1>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          {loadError ?? "Please try again."}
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

  const { program, completion, streak, progress, tracks } = data;
  const dsaTrack =
    tracks.find((track) => track.track === "DSA") ?? emptyTrack("DSA");
  const coreTrack =
    tracks.find((track) => track.track === "CORE_CS") ?? emptyTrack("CORE_CS");
  const isActive = program.phase === "ACTIVE";

  return (
    <div className="space-y-6">
      <header className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="font-mono text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">
            {formatFullDate(data.today_ist)}
          </p>
          <h1 className="mt-2 font-display text-4xl leading-[1.05] tracking-tight text-foreground sm:text-5xl">
            {program.phase === "BEFORE_START"
              ? "The grind starts soon."
              : program.phase === "AFTER_END"
                ? "You made it through the year."
                : completion.day_completed
                  ? "Today is in the books."
                  : "Today's grind."}
          </h1>
          <p className="mt-2 text-sm text-muted-foreground">
            {program.phase === "BEFORE_START"
              ? `Day 1 opens in ${program.days_until_start} ${program.days_until_start === 1 ? "day" : "days"}. Here's a preview of the first day.`
              : program.phase === "AFTER_END"
                ? "The program is complete. Review your final streak and calendar."
                : "Two tasks. One finished day. Open a task, do the work, mark it done."}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <span className="inline-flex h-9 items-center gap-2 rounded-full border border-border bg-card px-3.5 text-sm font-medium text-foreground shadow-sm">
            <CalendarDays
              className="size-4 text-muted-foreground"
              aria-hidden
            />
            {program.phase === "BEFORE_START"
              ? `Preview · Day ${program.display_day_number}`
              : program.phase === "AFTER_END"
                ? `Day ${program.total_days} · Review`
                : `Day ${program.day_number} of ${program.total_days}`}
          </span>
          <span className="inline-flex h-9 items-center gap-1.5 rounded-full border border-border bg-card px-3.5 text-sm font-semibold text-foreground">
            <Flame className="size-4 text-primary" aria-hidden />
            {streak.current} {streak.current === 1 ? "day" : "days"} streak
          </span>
        </div>
      </header>

      {program.phase === "BEFORE_START" && (
        <div className="flex items-start gap-3 rounded-2xl border border-border bg-card px-4 py-3.5 text-sm leading-6 text-foreground">
          <Sparkles
            className="mt-0.5 size-4 shrink-0 text-muted-foreground"
            aria-hidden
          />
          <p>
            You&apos;re early — and that&apos;s a good thing. Preview Day{" "}
            {program.display_day_number} below. Completion and streaks unlock on
            January 1 at 12:00 AM IST.
          </p>
        </div>
      )}

      {program.phase === "AFTER_END" && (
        <div className="flex items-start gap-3 rounded-2xl border border-border bg-card px-4 py-3.5 text-sm leading-6 text-muted-foreground">
          <Trophy
            className="mt-0.5 size-4 shrink-0 text-muted-foreground"
            aria-hidden
          />
          <p>
            The year has ended. {progress.completed_days} of{" "}
            {progress.total_days} days were completed. This dashboard is now
            read-only; your calendar remains on the progress page.
          </p>
        </div>
      )}

      {isActive && completion.day_completed && (
        <div className="relative overflow-hidden rounded-2xl border border-border bg-card px-4 py-4 sm:px-5">
          <div className="flex items-start gap-3">
            <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary text-primary-foreground">
              <PartyPopper className="size-5" aria-hidden />
            </span>
            <div>
              <p className="text-base font-semibold text-foreground">
                Day {program.day_number} is complete.
              </p>
              <p className="mt-0.5 text-sm leading-6 text-muted-foreground">
                Both tasks are done. Your current streak is {streak.current}{" "}
                {streak.current === 1 ? "day" : "days"}. Close the laptop — you
                earned it.
              </p>
            </div>
          </div>
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_19rem]">
        <div className="space-y-5">
          <TrackCard
            trackDay={dsaTrack}
            completed={completion.dsa_completed}
            completedAt={completion.dsa_completed_at}
            canComplete={program.can_complete}
            phase={program.phase}
            pending={pendingTrack === "DSA"}
            onToggle={() => void toggleCompletion("DSA")}
          />
          <TrackCard
            trackDay={coreTrack}
            completed={completion.core_completed}
            completedAt={completion.core_completed_at}
            canComplete={program.can_complete}
            phase={program.phase}
            pending={pendingTrack === "CORE_CS"}
            onToggle={() => void toggleCompletion("CORE_CS")}
          />
        </div>

        <aside className="space-y-5">
          <DailyQuote />
          <section
            className="rounded-2xl border border-border bg-card p-5 shadow-sm"
            aria-labelledby="streak-heading"
          >
            <div className="flex items-center justify-between">
              <h2
                id="streak-heading"
                className="text-sm font-semibold text-foreground"
              >
                Streak
              </h2>
              <span className="flex size-9 items-center justify-center rounded-lg bg-muted text-foreground">
                <Flame className="size-4" aria-hidden />
              </span>
            </div>
            <div className="mt-4 flex items-end gap-2">
              <span className="font-display text-6xl leading-none tracking-tight text-foreground">
                {streak.current}
              </span>
              <span className="pb-1.5 text-sm text-muted-foreground">
                {streak.current === 1 ? "day" : "days"} in a row
              </span>
            </div>
            <p className="mt-3 text-sm leading-6 text-muted-foreground">
              {streak.current === 0
                ? isActive
                  ? "Complete both tasks today to start your streak."
                  : "Your streak begins on Day 1."
                : "Finish both tasks today to keep it alive."}
            </p>
            <dl className="mt-5 grid grid-cols-2 gap-3 border-t border-border/80 pt-4">
              <div className="rounded-2xl bg-background/70 px-3 py-2.5">
                <dt className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                  Longest
                </dt>
                <dd className="mt-0.5 text-xl font-semibold text-foreground">
                  {streak.longest}{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    days
                  </span>
                </dd>
              </div>
              <div className="rounded-2xl bg-background/70 px-3 py-2.5">
                <dt className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                  Total
                </dt>
                <dd className="mt-0.5 text-xl font-semibold text-foreground">
                  {streak.total_completed_days}{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    days
                  </span>
                </dd>
              </div>
            </dl>
            {calendar && (
              <div className="mt-4 border-t border-border/80 pt-4">
                <div className="flex items-center justify-between">
                  <p className="font-mono text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">
                    Recent activity
                  </p>
                  <Link
                    href="/progress"
                    className="inline-flex items-center gap-1 text-[11px] font-medium text-muted-foreground transition hover:text-foreground"
                  >
                    Full heatmap <ArrowRight className="size-3" aria-hidden />
                  </Link>
                </div>
                <div className="mt-2.5">
                  <StreakHeatmap
                    year={program.year}
                    days={calendar}
                    compact
                    windowWeeks={20}
                  />
                </div>
              </div>
            )}
            {streak.last_completed_date && (
              <p className="mt-4 text-xs text-muted-foreground">
                Last completed day:{" "}
                {formatMediumDate(streak.last_completed_date)}
              </p>
            )}
          </section>

          <section
            className="rounded-2xl border border-border bg-card p-5 shadow-sm"
            aria-labelledby="progress-heading"
          >
            <div className="flex items-center justify-between">
              <h2
                id="progress-heading"
                className="text-sm font-semibold text-foreground"
              >
                Preparation progress
              </h2>
              <span className="font-mono text-sm font-semibold text-foreground">
                {percentLabel(progress.overall_pct)}
              </span>
            </div>
            <Progress
              value={progress.overall_pct}
              className="mt-3 h-2 bg-secondary [&_[data-slot=progress-indicator]]:bg-primary"
              aria-label="Overall preparation progress"
            />
            <p className="mt-2 text-xs text-muted-foreground">
              {progress.dsa_completed_days + progress.core_cs_completed_days} of{" "}
              {progress.total_days * 2} task units completed
            </p>

            <div className="mt-5 space-y-4">
              {[
                {
                  label: "DSA",
                  done: progress.dsa_completed_days,
                  pct: progress.dsa_pct,
                  bar: "[&_[data-slot=progress-indicator]]:bg-primary",
                },
                {
                  label: "Core CS",
                  done: progress.core_cs_completed_days,
                  pct: progress.core_cs_pct,
                  bar: "[&_[data-slot=progress-indicator]]:bg-mauve",
                },
              ].map((row) => (
                <div key={row.label}>
                  <div className="flex items-center justify-between text-xs">
                    <span className="font-medium text-foreground">
                      {row.label}
                    </span>
                    <span className="font-mono text-muted-foreground">
                      {row.done}/{progress.total_days} · {percentLabel(row.pct)}
                    </span>
                  </div>
                  <Progress
                    value={row.pct}
                    className={cn("mt-2 h-1.5 bg-secondary", row.bar)}
                    aria-label={`${row.label} progress`}
                  />
                </div>
              ))}
            </div>

            <div className="mt-5 flex items-center justify-between border-t border-border/80 pt-4">
              <span className="inline-flex items-center gap-1.5 text-sm font-medium text-foreground">
                <CheckCircle2 className="size-4 text-primary" aria-hidden />
                {progress.completed_days} full{" "}
                {progress.completed_days === 1 ? "day" : "days"}
              </span>
              <Button
                asChild
                variant="ghost"
                size="sm"
                className="h-8 rounded-full px-3 text-xs"
              >
                <Link href="/progress">
                  Calendar <ArrowRight className="size-3.5" aria-hidden />
                </Link>
              </Button>
            </div>
          </section>

          <section className="rounded-2xl border border-dashed border-border p-5">
            <p className="flex items-center gap-2 text-xs font-semibold tracking-[0.12em] text-muted-foreground uppercase">
              <CheckCircle2 className="size-3.5" aria-hidden /> How a day counts
            </p>
            <p className="mt-2.5 text-sm leading-6 text-muted-foreground">
              A day is complete only when both DSA and Core CS are marked done.
              Tasks can be changed only on the current IST day.
            </p>
          </section>
        </aside>
      </div>

      {pendingTrack && (
        <div className="pointer-events-none fixed inset-x-0 bottom-24 z-50 flex justify-center md:bottom-8">
          <span className="inline-flex items-center gap-2 rounded-full bg-primary px-4 py-2 text-xs font-medium text-primary-foreground shadow-lg">
            <Loader2 className="size-3.5 animate-spin" aria-hidden /> Updating{" "}
            {trackLabel(pendingTrack)}…
          </span>
        </div>
      )}
    </div>
  );
}
