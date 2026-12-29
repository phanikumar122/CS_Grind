"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Code2,
  BookOpen,
  RefreshCw,
  Search,
  X,
} from "lucide-react";
import { RoadmapResources } from "@/components/roadmap/roadmap-resources";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch } from "@/lib/api";
import { formatDayMonth } from "@/lib/format";
import type {
  Resource,
  RoadmapData,
  RoadmapDay,
  RoadmapEntry,
} from "@/lib/types";
import { cn } from "@/lib/utils";
import { useDayRefresh } from "@/lib/use-day-refresh";

const months = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December",
];
const AI_SUBJECTS = new Set([
  "AI_FOUNDATIONS",
  "AGENTIC_AI",
  "AI_PRODUCTION",
  "AI_PROJECTS",
]);
const PAGE_SIZE = 14;
const selectClass =
  "h-11 max-w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring";

function weekNumber(day: RoadmapDay) {
  return Math.ceil(day.day_number / 7);
}
function weekday(date: string) {
  return new Intl.DateTimeFormat("en-IN", {
    weekday: "short",
    timeZone: "Asia/Kolkata",
  }).format(new Date(`${date}T12:00:00+05:30`));
}

function RoadmapSkeleton() {
  return (
    <div
      aria-busy="true"
      aria-label="Loading your roadmap"
      className="space-y-7"
    >
      <div className="space-y-3">
        <Skeleton className="h-9 w-52" />
        <Skeleton className="h-5 w-full max-w-sm" />
      </div>
      <Skeleton className="h-40 rounded-2xl" />
      {[1, 2, 3].map((i) => (
        <Skeleton key={i} className="h-40 rounded-xl" />
      ))}
    </div>
  );
}

function StudyTopic({
  entry,
  track,
  resourceByID,
  day,
}: {
  entry: RoadmapEntry | null;
  track: "dsa" | "core";
  resourceByID: Map<string, Resource>;
  day: number;
}) {
  const Icon = track === "dsa" ? Code2 : BookOpen;
  const label = track === "dsa" ? "DSA" : "Core study";
  const resources = (entry?.resource_ids ?? []).flatMap((id) =>
    resourceByID.has(id) ? [resourceByID.get(id)!] : [],
  );
  return (
    <div className="min-w-0">
      <p className="mb-2 flex items-center gap-2 text-[11px] font-medium text-muted-foreground">
        <Icon className="size-3.5" aria-hidden />
        <span>{label}</span>
        {entry?.estimated_minutes != null && (
          <span className="ml-auto font-normal tabular-nums">
            {entry.estimated_minutes} min
          </span>
        )}
      </p>
      <h3 className="text-sm font-medium leading-6 text-foreground">
        {entry?.subtopic_title ?? "Your study topic will appear here."}
      </h3>
      {entry && (
        <>
          <p className="mt-1 text-xs leading-5 text-muted-foreground">
            {entry.topic_title}
          </p>
          <RoadmapResources entry={entry} resources={resources} day={day} />
        </>
      )}
    </div>
  );
}

export function RoadmapView() {
  const dayRevision = useDayRefresh();
  const [data, setData] = useState<RoadmapData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [week, setWeek] = useState(1);
  const [month, setMonth] = useState("01");
  const [query, setQuery] = useState("");
  const [track, setTrack] = useState("all");
  const [page, setPage] = useState(0);

  const load = useCallback(async () => {
    setError(null);
    try {
      const roadmap = await apiFetch<RoadmapData>("/api/v1/roadmap");
      setData(roadmap);
      setWeek(Math.ceil((roadmap.program.day_number ?? 1) / 7));
      setMonth(roadmap.today_ist.slice(5, 7));
      setPage(0);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "The roadmap could not be loaded.",
      );
    } finally {
      setLoading(false);
    }
  }, []);
  useEffect(() => {
    setLoading(true);
    void load();
  }, [load, dayRevision]);

  const resources = useMemo(
    () =>
      new Map(
        (data?.resources ?? []).map((resource) => [resource.id, resource]),
      ),
    [data],
  );
  const weeks = useMemo(() => {
    const groups = new Map<number, RoadmapDay[]>();
    for (const day of data?.days ?? []) {
      const key = weekNumber(day);
      groups.set(key, [...(groups.get(key) ?? []), day]);
    }
    return [...groups]
      .sort(([a], [b]) => a - b)
      .map(([number, days]) => ({
        number,
        days: days.sort((a, b) => a.day_number - b.day_number),
      }));
  }, [data]);
  const selected = weeks.find((item) => item.number === week);
  const monthWeeks = weeks.filter((item) =>
    item.days.some((day) => day.date.slice(5, 7) === month),
  );
  const searching = query.trim() !== "" || track !== "all";
  const matches = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return (data?.days ?? []).filter((day) => {
      if (
        track === "ai" &&
        (!day.core || !AI_SUBJECTS.has(day.core.subject_code))
      )
        return false;
      const entries =
        track === "dsa"
          ? [day.dsa]
          : track === "core" || track === "ai"
            ? [day.core]
            : [day.dsa, day.core];
      return (
        !needle ||
        entries.some(
          (entry) =>
            entry &&
            [entry.subtopic_title, entry.topic_title, entry.subject_name]
              .join(" ")
              .toLowerCase()
              .includes(needle),
        )
      );
    });
  }, [data, query, track]);
  const pageCount = Math.ceil(matches.length / PAGE_SIZE);
  const safePage = Math.min(page, Math.max(pageCount - 1, 0));
  const visibleDays = searching
    ? matches.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE)
    : (selected?.days ?? []);

  function resetSearch() {
    setQuery("");
    setTrack("all");
    setPage(0);
  }
  function goToWeek(number: number) {
    const next = weeks.find((item) => item.number === number);
    if (!next) return;
    setWeek(number);
    setMonth(next.days[0].date.slice(5, 7));
  }
  function goToday() {
    resetSearch();
    setWeek(Math.ceil((data?.program.day_number ?? 1) / 7));
    setMonth(data?.today_ist.slice(5, 7) ?? "01");
  }
  function changeMonth(value: string) {
    resetSearch();
    setMonth(value);
    const first = weeks.find((item) =>
      item.days.some((day) => day.date.slice(5, 7) === value),
    );
    if (first) setWeek(first.number);
  }

  if (loading) return <RoadmapSkeleton />;
  if (error || !data)
    return (
      <div className="rounded-2xl border border-border bg-card px-6 py-12 text-center">
        <h1 className="font-display text-2xl font-semibold">
          Couldn&apos;t load your roadmap
        </h1>
        <p className="mt-3 text-sm text-muted-foreground">
          {error ?? "Please try again."}
        </p>
        <Button
          className="mt-6 h-11 px-5"
          onClick={() => {
            setLoading(true);
            void load();
          }}
        >
          <RefreshCw className="size-4" aria-hidden />
          Try again
        </Button>
      </div>
    );

  const currentWeek = Math.ceil((data.program.day_number ?? 1) / 7);
  const first = selected?.days[0];
  const last = selected?.days.at(-1);
  const coreTitle = selected?.days.find((day) => day.core)?.core?.topic_title;
  const range =
    first && last
      ? `${formatDayMonth(first.date)} – ${formatDayMonth(last.date)}`
      : "";

  return (
    <div className="mx-auto max-w-5xl space-y-6 sm:space-y-8">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="mb-2 flex items-center gap-2 text-xs font-medium text-muted-foreground">
            <CalendarDays className="size-3.5" aria-hidden />
            Your study plan · {data.program.year}
          </p>
          <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
            Your roadmap
          </h1>
          <p className="mt-2 max-w-lg text-sm leading-6 text-muted-foreground">
            One week at a time. Two things to learn each day.
          </p>
        </div>
        <Button asChild className="h-11 gap-2 rounded-full px-5">
          <Link href="/dashboard">
            Study today
            <ArrowRight className="size-4" aria-hidden />
          </Link>
        </Button>
      </header>

      <section
        aria-label="Browse the roadmap"
        className="space-y-5 rounded-2xl border border-border bg-card p-4 sm:p-5"
      >
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex min-w-0 items-center gap-2">
            <label htmlFor="roadmap-month" className="sr-only">
              Choose month
            </label>
            <select
              id="roadmap-month"
              value={month}
              onChange={(e) => changeMonth(e.target.value)}
              className={cn(
                selectClass,
                "border-transparent bg-muted/60 font-medium",
              )}
            >
              {months.map((name, index) => (
                <option key={name} value={String(index + 1).padStart(2, "0")}>
                  {name}
                </option>
              ))}
            </select>
            <span className="text-sm text-muted-foreground">
              {data.program.year}
            </span>
          </div>
          <Button
            type="button"
            variant="outline"
            onClick={goToday}
            className="h-10 gap-2 rounded-full px-4 text-xs"
          >
            <CalendarDays className="size-3.5" aria-hidden />
            Today
          </Button>
        </div>
        <nav
          aria-label="Choose a study week"
          className="gap-2 sm:flex sm:flex-wrap"
        >
          <label
            htmlFor="roadmap-week"
            className="mb-1.5 block text-xs text-muted-foreground sm:hidden"
          >
            Study week
          </label>
          <select
            id="roadmap-week"
            value={week}
            onChange={(event) => {
              resetSearch();
              setWeek(Number(event.target.value));
            }}
            className={cn(selectClass, "w-full sm:hidden")}
          >
            {monthWeeks.map((item) => (
              <option key={item.number} value={item.number}>
                Week {item.number} · {formatDayMonth(item.days[0].date)} –{" "}
                {formatDayMonth(item.days.at(-1)!.date)}
              </option>
            ))}
          </select>
          {monthWeeks.map((item) => (
            <button
              key={item.number}
              type="button"
              onClick={() => {
                resetSearch();
                setWeek(item.number);
              }}
              aria-current={
                !searching && item.number === week ? "date" : undefined
              }
              className={cn(
                "hidden min-h-16 flex-col items-start justify-center rounded-xl sm:flex border px-3 py-2.5 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:min-w-32 sm:flex-1",
                !searching && item.number === week
                  ? "border-primary bg-primary text-primary-foreground"
                  : "border-border bg-background/40 text-foreground hover:bg-muted",
              )}
            >
              <span className="flex w-full items-center justify-between gap-2 text-sm font-medium">
                Week {item.number}
                {item.number === currentWeek && (
                  <span
                    className={cn(
                      "size-1.5 rounded-full",
                      !searching && item.number === week
                        ? "bg-primary-foreground"
                        : "bg-primary",
                    )}
                    aria-label="Current week"
                  />
                )}
              </span>
              <span
                className={cn(
                  "mt-1 text-[11px] tabular-nums",
                  !searching && item.number === week
                    ? "text-primary-foreground/90"
                    : "text-muted-foreground",
                )}
              >
                {formatDayMonth(item.days[0].date)} –{" "}
                {formatDayMonth(item.days.at(-1)!.date)}
              </span>
            </button>
          ))}
        </nav>
        <div className="flex flex-col gap-2 border-t border-border pt-4 sm:flex-row">
          <div className="relative min-w-0 flex-1">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden
            />
            <Input
              type="search"
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setPage(0);
              }}
              placeholder="Find a topic in the year…"
              aria-label="Search the full roadmap"
              className="h-11 border-transparent bg-muted/60 pl-9 text-sm shadow-none"
            />
          </div>
          <label htmlFor="roadmap-track" className="sr-only">
            Filter study track
          </label>
          <select
            id="roadmap-track"
            value={track}
            onChange={(e) => {
              setTrack(e.target.value);
              setPage(0);
            }}
            className={cn(selectClass, "sm:w-40")}
          >
            <option value="all">All tracks</option>
            <option value="dsa">DSA</option>
            <option value="core">Core study</option>
            <option value="ai">AI &amp; agents</option>
          </select>
        </div>
      </section>

      <section aria-labelledby="week-heading" className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div aria-live="polite">
            <p className="mb-1 text-xs text-muted-foreground">
              {searching
                ? `Across the full year · ${matches.length} ${matches.length === 1 ? "day" : "days"} found`
                : `Week ${week} of ${weeks.length} · ${range}`}
            </p>
            <h2
              id="week-heading"
              className="font-display text-xl font-semibold tracking-tight sm:text-2xl"
            >
              {searching
                ? query.trim()
                  ? `Results for “${query.trim()}”`
                  : track === "ai"
                    ? "AI & agents"
                    : track === "dsa"
                      ? "DSA study days"
                      : "Core study days"
                : (coreTitle ?? "Your weekly plan")}
            </h2>
          </div>
          {searching ? (
            <Button
              type="button"
              variant="ghost"
              className="h-10 gap-1.5 px-3 text-xs"
              onClick={resetSearch}
            >
              <X className="size-3.5" aria-hidden />
              Back to week {week}
            </Button>
          ) : (
            <div className="flex gap-1">
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="size-10 rounded-full"
                aria-label="Previous week"
                disabled={!weeks.some((item) => item.number === week - 1)}
                onClick={() => goToWeek(week - 1)}
              >
                <ChevronLeft className="size-4" aria-hidden />
              </Button>
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="size-10 rounded-full"
                aria-label="Next week"
                disabled={!weeks.some((item) => item.number === week + 1)}
                onClick={() => goToWeek(week + 1)}
              >
                <ChevronRight className="size-4" aria-hidden />
              </Button>
            </div>
          )}
        </div>
        {visibleDays.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border px-6 py-12 text-center">
            <Search
              className="mx-auto size-6 text-muted-foreground"
              aria-hidden
            />
            <h3 className="mt-4 text-base font-medium">No topics found</h3>
            <p className="mt-2 text-sm text-muted-foreground">
              Try a shorter search or choose another study track.
            </p>
            <Button
              type="button"
              variant="outline"
              onClick={resetSearch}
              className="mt-5 h-11 px-4"
            >
              Clear search and filters
            </Button>
          </div>
        ) : (
          <ol
            className="space-y-3"
            aria-label={
              searching ? "Matching study days" : `Study days for week ${week}`
            }
          >
            {visibleDays.map((day) => {
              const today = day.date === data.today_ist;
              return (
                <li key={day.date}>
                  <article
                    aria-label={`Day ${day.day_number}, ${formatDayMonth(day.date)}${today ? ", today" : ""}`}
                    className={cn(
                      "grid rounded-xl border bg-card md:grid-cols-[112px_1fr]",
                      today ? "border-primary/50" : "border-border",
                    )}
                  >
                    <div
                      className={cn(
                        "flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-border/70 px-4 py-3 md:flex-col md:items-start md:justify-start md:gap-0 md:border-b-0 md:border-r md:px-5 md:py-5",
                        today &&
                          "rounded-t-xl bg-primary/[0.05] md:rounded-l-xl md:rounded-tr-none",
                      )}
                    >
                      <p className="text-xs font-medium text-muted-foreground">
                        {weekday(day.date)}
                      </p>
                      <p className="text-sm font-semibold md:mt-1">
                        {formatDayMonth(day.date)}
                      </p>
                      <p className="text-[11px] text-muted-foreground md:mt-1">
                        Day {day.day_number}
                      </p>
                      {today && (
                        <span className="ml-auto rounded-full bg-primary/10 px-2 py-0.5 text-[10px] font-semibold text-primary md:ml-0 md:mt-3">
                          Today
                        </span>
                      )}
                    </div>
                    <div
                      className={cn(
                        "grid min-w-0 gap-5 p-4 sm:p-5",
                        track === "all" && "sm:grid-cols-2 sm:gap-6",
                      )}
                    >
                      {(track === "all" || track === "dsa") && (
                        <StudyTopic
                          entry={day.dsa}
                          track="dsa"
                          resourceByID={resources}
                          day={day.day_number}
                        />
                      )}
                      {track !== "dsa" && (
                        <div
                          className={cn(
                            "min-w-0",
                            track === "all" &&
                              "border-t border-border/70 pt-4 sm:border-t-0 sm:border-l sm:pl-6 sm:pt-0",
                          )}
                        >
                          <StudyTopic
                            entry={day.core}
                            track="core"
                            resourceByID={resources}
                            day={day.day_number}
                          />
                        </div>
                      )}
                    </div>
                  </article>
                </li>
              );
            })}
          </ol>
        )}
        {searching && pageCount > 1 && (
          <nav
            aria-label="Search result pages"
            className="flex items-center justify-between gap-3 py-2"
          >
            <Button
              type="button"
              variant="outline"
              className="h-11 px-3"
              disabled={safePage === 0}
              onClick={() => setPage((value) => value - 1)}
            >
              <ChevronLeft className="size-4" aria-hidden />
              Previous
            </Button>
            <span className="text-xs text-muted-foreground">
              Page {safePage + 1} of {pageCount}
            </span>
            <Button
              type="button"
              variant="outline"
              className="h-11 px-3"
              disabled={safePage + 1 >= pageCount}
              onClick={() => setPage((value) => value + 1)}
            >
              Next
              <ChevronRight className="size-4" aria-hidden />
            </Button>
          </nav>
        )}
        {!searching && visibleDays.length > 0 && (
          <div className="flex items-center justify-between gap-3 pt-2">
            <p className="text-xs text-muted-foreground">
              {selected?.days.length} study{" "}
              {selected?.days.length === 1 ? "day" : "days"} · resources beside
              each topic
            </p>
            <Button
              type="button"
              variant="ghost"
              disabled={!weeks.some((item) => item.number === week + 1)}
              className="h-11 gap-1.5 px-2 text-xs"
              onClick={() => goToWeek(week + 1)}
            >
              Next week
              <ArrowRight className="size-3.5" aria-hidden />
            </Button>
          </div>
        )}
      </section>
    </div>
  );
}
