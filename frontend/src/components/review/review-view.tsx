"use client";

import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
} from "react";
import {
  CalendarDays,
  Check,
  ChevronLeft,
  ChevronRight,
  ListRestart,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch } from "@/lib/api";
import { formatFullDate } from "@/lib/format";
import { useDayRefresh } from "@/lib/use-day-refresh";
import type { TrackCode } from "@/lib/types";

type Session = {
  date: string;
  track: TrackCode;
  title: string;
  topic: string;
  minutes: number | null;
  status: string;
  resources: { title: string; url: string }[];
};
type Review = {
  today: string;
  account_start: string;
  week_start: string;
  week_end: string;
  previous_week: string | null;
  next_week: string | null;
  reflection: string;
  sessions: Session[];
  backlog: Session[];
  upcoming: Session[];
  completed: number;
  missed: number;
  caught_up: number;
  scheduled: number;
  upcoming_minutes: number;
};
const statusLabels: Record<string, string> = {
  completed: "Completed on time",
  missed: "Missed",
  caught_up: "Caught up",
  today: "Today",
  upcoming: "Upcoming",
};
function trackName(track: TrackCode) {
  return track === "DSA" ? "DSA" : "Core CS";
}
const panel = "rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6";

export function ReviewView() {
  const revision = useDayRefresh();
  const [data, setData] = useState<Review | null>(null);
  const [week, setWeek] = useState("");
  const [tab, setTab] = useState<"weekly" | "backlog">("weekly");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [reflection, setReflection] = useState("");
  const [saved, setSaved] = useState(false);
  const [saving, setSaving] = useState(false);
  const [dirty, setDirty] = useState(false);
  const [mutation, setMutation] = useState("");
  const [notice, setNotice] = useState("");
  const [query, setQuery] = useState("");
  const [track, setTrack] = useState("all");
  const [status, setStatus] = useState("missed");
  const [page, setPage] = useState(1);
  const requestID = useRef(0);
  const load = useCallback(
    async (signal?: AbortSignal) => {
      const id = ++requestID.current;
      setLoading(true);
      setError("");
      try {
        const next = await apiFetch<Review>(
          `/api/v1/review${week ? `?week=${week}` : ""}`,
          { signal },
        );
        if (id === requestID.current) {
          setData(next);
        }
      } catch (err) {
        if (signal?.aborted) return;
        if (id === requestID.current)
          setError(
            err instanceof ApiError
              ? err.message
              : "Could not load your review.",
          );
      } finally {
        if (id === requestID.current && !signal?.aborted) setLoading(false);
      }
    },
    [week],
  );
  useEffect(() => {
    const controller = new AbortController();
    void load(controller.signal);
    return () => controller.abort();
  }, [load, revision]);
  useEffect(() => {
    if (!dirty) return;
    function warn(event: BeforeUnloadEvent) {
      event.preventDefault();
    }
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);
  // Keep a draft through refetches and midnight refreshes. Replace it only when the user selects a different week.
  const reflectionText = dirty ? reflection : (data?.reflection ?? "");
  async function save(event: FormEvent) {
    event.preventDefault();
    if (!data) return;
    setSaving(true);
    setError("");
    setSaved(false);
    const text = reflectionText;
    try {
      await apiFetch("/api/v1/review/reflection", {
        method: "PUT",
        body: { week_start: data.week_start, reflection: text },
      });
      setData((current) =>
        current ? { ...current, reflection: text } : current,
      );
      setDirty(false);
      setSaved(true);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Could not save your reflection. Your draft is still here.",
      );
    } finally {
      setSaving(false);
    }
  }
  async function toggle(item: Session) {
    const key = item.date + item.track;
    setMutation(key);
    setError("");
    setNotice("");
    const completed = item.status !== "caught_up";
    try {
      await apiFetch("/api/v1/review/catchup", {
        method: "PUT",
        body: { date: item.date, track: item.track, completed },
      });
      setData((current) => {
        if (!current) return current;
        const update = (session: Session) =>
          session.date === item.date && session.track === item.track
            ? { ...session, status: completed ? "caught_up" : "missed" }
            : session;
        const inWeek =
          item.date >= current.week_start && item.date <= current.week_end;
        return {
          ...current,
          backlog: current.backlog.map(update),
          sessions: current.sessions.map(update),
          caught_up: current.caught_up + (inWeek ? (completed ? 1 : -1) : 0),
          missed: current.missed + (inWeek ? (completed ? -1 : 1) : 0),
        };
      });
      setNotice(
        `${trackName(item.track)} session for ${formatFullDate(item.date)} ${completed ? "marked caught up" : "returned to backlog"}.`,
      );
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Could not update this session. Please try again.",
      );
    } finally {
      setMutation("");
    }
  }
  function changeWeek(value: string) {
    if (
      dirty &&
      !window.confirm("Discard your unsaved reflection and change weeks?")
    )
      return;
    setDirty(false);
    setSaved(false);
    setWeek(value);
  }
  if (loading && !data)
    return (
      <div className="space-y-5" role="status" aria-label="Loading review">
        <Skeleton className="h-24 w-full" />
        <Skeleton className="h-80 w-full" />
        <span className="sr-only">Loading review…</span>
      </div>
    );
  const backlog = data?.backlog ?? [];
  const remaining = backlog.filter((item) => item.status === "missed").length;
  const filtered = backlog.filter(
    (item) =>
      (track === "all" || item.track === track) &&
      (status === "all" || item.status === status) &&
      `${item.title} ${item.topic} ${item.date}`
        .toLowerCase()
        .includes(query.toLowerCase()),
  );
  const totalPages = Math.max(1, Math.ceil(filtered.length / 20));
  const currentPage = Math.min(page, totalPages);
  return (
    <div className="space-y-6 [&_button]:min-h-10 [&_button]:min-w-10">
      <header>
        <p className="font-mono text-xs uppercase tracking-[0.18em] text-muted-foreground">
          Review · Asia/Kolkata
        </p>
        <h1 className="mt-2 font-display text-4xl tracking-tight sm:text-5xl">
          Reflect. Recover. Keep going.
        </h1>
        <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">
          Look back on your week and pick up missed sessions. Catch-up work is
          recorded separately from your daily streak and annual progress.
        </p>
      </header>
      <nav aria-label="Review sections" className="flex flex-wrap gap-2">
        <Button
          variant={tab === "weekly" ? "default" : "outline"}
          onClick={() => setTab("weekly")}
          aria-pressed={tab === "weekly"}
        >
          <CalendarDays className="size-4" aria-hidden />
          Weekly review
        </Button>
        <Button
          variant={tab === "backlog" ? "default" : "outline"}
          onClick={() => setTab("backlog")}
          aria-pressed={tab === "backlog"}
        >
          <ListRestart className="size-4" aria-hidden />
          Backlog{data ? ` · ${remaining}` : ""}
        </Button>
      </nav>
      {error && (
        <div
          role="alert"
          className="rounded-xl border border-destructive/30 bg-destructive/10 p-4 text-sm text-destructive"
        >
          {error}
          {!saving && (
            <Button
              variant="outline"
              onClick={() => void load()}
              className="ml-3"
            >
              Reload review
            </Button>
          )}
        </div>
      )}
      <p role="status" className="sr-only">
        {notice}
        {loading ? " Loading review…" : ""}
      </p>
      {data && tab === "weekly" && (
        <>
          <section
            className={panel}
            aria-labelledby="week-heading"
            aria-busy={loading}
          >
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <h2 id="week-heading" className="text-lg font-semibold">
                  {formatFullDate(data.week_start)} –{" "}
                  {formatFullDate(data.week_end)}
                </h2>
                <p className="mt-1 text-sm text-muted-foreground">
                  Monday–Sunday ·{" "}
                  {data.week_start <= data.today && data.week_end >= data.today
                    ? "Current week · totals so far"
                    : "Past week"}
                </p>
              </div>
              <div className="flex gap-2">
                <Button
                  size="icon"
                  variant="outline"
                  aria-label="Previous week"
                  disabled={!data.previous_week || loading || saving}
                  onClick={() =>
                    data.previous_week && changeWeek(data.previous_week)
                  }
                >
                  <ChevronLeft className="size-4" aria-hidden />
                </Button>
                <Button
                  variant="outline"
                  disabled={!data.next_week || loading || saving}
                  onClick={() => changeWeek("")}
                >
                  This week
                </Button>
                <Button
                  size="icon"
                  variant="outline"
                  aria-label="Next week"
                  disabled={!data.next_week || loading || saving}
                  onClick={() => data.next_week && changeWeek(data.next_week)}
                >
                  <ChevronRight className="size-4" aria-hidden />
                </Button>
              </div>
            </div>
            <dl className="mt-6 grid grid-cols-2 gap-5 border-t border-border pt-5 sm:grid-cols-4">
              {[
                ["Completed on time", data.completed],
                ["Missed sessions", data.missed],
                ["Caught up", data.caught_up],
                ["Scheduled sessions", data.scheduled],
              ].map(([label, value]) => (
                <div key={label}>
                  <dt className="text-xs text-muted-foreground">{label}</dt>
                  <dd className="mt-2 font-display text-4xl tabular-nums">
                    {value}
                  </dd>
                </div>
              ))}
            </dl>
            <p className="mt-4 text-xs leading-5 text-muted-foreground">
              Counts include scheduled sessions since you joined. Today’s
              unfinished tasks and future sessions are not counted as missed.
            </p>
          </section>
          <div className="grid items-start gap-5 lg:grid-cols-[1.2fr_1fr]">
            <section className={panel} aria-labelledby="week-sessions-heading">
              <h2 id="week-sessions-heading" className="text-lg font-semibold">
                This week’s sessions
              </h2>
              {data.sessions.length === 0 ? (
                <p className="mt-4 text-sm text-muted-foreground">
                  No sessions scheduled for this week yet.
                </p>
              ) : (
                <ul className="mt-3 divide-y divide-border">
                  {data.sessions.map((item) => (
                    <li key={item.date + item.track} className="py-3">
                      <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
                        <span>
                          {item.date} · {trackName(item.track)}
                        </span>
                        <span
                          className={
                            item.status === "completed" ||
                            item.status === "caught_up"
                              ? "font-medium text-primary"
                              : ""
                          }
                        >
                          {statusLabels[item.status]}
                        </span>
                      </div>
                      <p className="mt-1 text-sm font-medium leading-6">
                        {item.title}
                      </p>
                    </li>
                  ))}
                </ul>
              )}
            </section>
            <div className="space-y-5">
              <section className={panel} aria-labelledby="reflection-heading">
                <h2 id="reflection-heading" className="text-lg font-semibold">
                  Your weekly reflection
                </h2>
                <p className="mt-2 text-sm leading-6 text-muted-foreground">
                  What clicked? Where did you get stuck? Choose one thing to
                  improve next week.
                </p>
                <form onSubmit={save} className="mt-4 space-y-3">
                  <Label htmlFor="reflection">
                    Private notes for this week
                  </Label>
                  <Textarea
                    id="reflection"
                    value={reflectionText}
                    onChange={(e) => {
                      setReflection(e.target.value);
                      setDirty(true);
                      setSaved(false);
                    }}
                    maxLength={4000}
                    rows={7}
                    disabled={saving || loading}
                    className="min-h-40 resize-y"
                  />
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <p className="text-xs text-muted-foreground">
                      {Array.from(reflectionText).length}/4,000 characters
                    </p>
                    <Button
                      type="submit"
                      disabled={saving || loading || !dirty}
                    >
                      {saving ? "Saving…" : "Save reflection"}
                    </Button>
                  </div>
                  <p role="status" className="text-sm text-muted-foreground">
                    {saved
                      ? "Reflection saved."
                      : dirty
                        ? "Unsaved changes"
                        : ""}
                  </p>
                </form>
              </section>
              <section className={panel} aria-labelledby="upcoming-heading">
                <h2 id="upcoming-heading" className="text-lg font-semibold">
                  The following week
                </h2>
                <p className="mt-2 text-sm leading-6 text-muted-foreground">
                  {data.upcoming.length} sessions
                  {data.upcoming_minutes > 0
                    ? ` · ${data.upcoming_minutes} estimated minutes`
                    : ""}
                </p>
                <ul className="mt-4 space-y-3">
                  {Array.from(
                    new Set(
                      data.upcoming.map(
                        (item) => `${trackName(item.track)} · ${item.topic}`,
                      ),
                    ),
                  ).map((topic) => (
                    <li
                      key={topic}
                      className="border-l-2 border-primary/40 pl-3 text-sm leading-6"
                    >
                      {topic}
                    </li>
                  ))}
                </ul>
                {data.upcoming.length === 0 && (
                  <p className="mt-3 text-sm text-muted-foreground">
                    No upcoming sessions are available yet.
                  </p>
                )}
              </section>
            </div>
          </div>
        </>
      )}
      {data && tab === "backlog" && (
        <section className={panel} aria-labelledby="backlog-heading">
          <h2 id="backlog-heading" className="text-lg font-semibold">
            Your missed-topic backlog
          </h2>
          <p className="mt-2 text-sm leading-6 text-muted-foreground">
            {remaining} sessions to revisit since{" "}
            {formatFullDate(data.account_start)}. Work through them at your own
            pace.
          </p>
          <div className="mt-5 space-y-4">
            <div className="space-y-2">
              <Label htmlFor="backlog-search">Search topics or dates</Label>
              <Input
                id="backlog-search"
                type="search"
                placeholder="Arrays, processes, 2027-01-04…"
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value);
                  setPage(1);
                }}
              />
            </div>
            <div
              className="flex flex-wrap gap-2"
              role="group"
              aria-label="Filter by track"
            >
              {[
                ["all", "All tracks"],
                ["DSA", "DSA"],
                ["CORE_CS", "Core CS"],
              ].map(([value, label]) => (
                <Button
                  key={value}
                  size="sm"
                  variant={track === value ? "default" : "outline"}
                  aria-pressed={track === value}
                  onClick={() => {
                    setTrack(value);
                    setPage(1);
                  }}
                >
                  {label}
                </Button>
              ))}
            </div>
            <div
              className="flex flex-wrap gap-2"
              role="group"
              aria-label="Filter by completion"
            >
              {[
                ["missed", "To catch up"],
                ["caught_up", "Caught up"],
                ["all", "All sessions"],
              ].map(([value, label]) => (
                <Button
                  key={value}
                  size="sm"
                  variant={status === value ? "secondary" : "outline"}
                  aria-pressed={status === value}
                  onClick={() => {
                    setStatus(value);
                    setPage(1);
                  }}
                >
                  {label}
                </Button>
              ))}
            </div>
          </div>
          <p role="status" className="mt-5 text-xs text-muted-foreground">
            {filtered.length} matching sessions
          </p>
          {filtered.length === 0 ? (
            <div className="py-12 text-center">
              <Check className="mx-auto size-8 text-primary" aria-hidden />
              <h3 className="mt-3 font-semibold">
                {backlog.length === 0
                  ? "A clear slate."
                  : remaining === 0 && status === "missed"
                    ? "You’re all caught up."
                    : "No matching sessions."}
              </h3>
              <p className="mt-2 text-sm text-muted-foreground">
                {backlog.length === 0
                  ? "Missed sessions will appear here after their scheduled IST day ends."
                  : "Try a different filter or return after your next study session."}
              </p>
            </div>
          ) : (
            <ul className="mt-2 divide-y divide-border">
              {filtered
                .slice((currentPage - 1) * 20, currentPage * 20)
                .map((item) => (
                  <li key={item.date + item.track} className="py-5">
                    <div className="flex flex-col items-start justify-between gap-4 sm:flex-row">
                      <div className="min-w-0">
                        <p className="font-mono text-xs text-muted-foreground">
                          {item.date} · {trackName(item.track)}
                          {item.minutes ? ` · ${item.minutes} min` : ""} ·{" "}
                          {statusLabels[item.status]}
                        </p>
                        <h3 className="mt-2 font-semibold leading-6">
                          {item.title}
                        </h3>
                        <p className="mt-1 text-sm text-muted-foreground">
                          {item.topic}
                        </p>
                      </div>
                      <Button
                        variant={
                          item.status === "caught_up" ? "outline" : "default"
                        }
                        disabled={!!mutation || loading}
                        onClick={() => void toggle(item)}
                        aria-label={`${item.status === "caught_up" ? "Undo catch-up" : "Mark caught up"}: ${item.title}, ${trackName(item.track)}, ${item.date}`}
                        className="shrink-0"
                      >
                        {mutation === item.date + item.track
                          ? "Saving…"
                          : item.status === "caught_up"
                            ? "Undo catch-up"
                            : "Mark caught up"}
                      </Button>
                    </div>
                    {item.resources.length > 0 && (
                      <details className="mt-3">
                        <summary className="w-fit cursor-pointer py-2 text-sm font-medium text-primary">
                          Learning resources ({item.resources.length})
                        </summary>
                        <ul className="mt-2 space-y-3 border-l border-border pl-4">
                          {item.resources.map((r) => (
                            <li key={r.url}>
                              <a
                                href={r.url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="break-words text-sm underline decoration-primary/40 underline-offset-4"
                              >
                                {r.title}
                                <span className="sr-only">
                                  {" "}
                                  (opens in new tab)
                                </span>
                              </a>
                            </li>
                          ))}
                        </ul>
                      </details>
                    )}
                  </li>
                ))}
            </ul>
          )}
          {totalPages > 1 && (
            <nav
              aria-label="Backlog pages"
              className="mt-4 flex items-center justify-between gap-3"
            >
              <Button
                variant="outline"
                disabled={currentPage === 1}
                onClick={() => setPage(currentPage - 1)}
              >
                Previous
              </Button>
              <span className="text-sm tabular-nums">
                {currentPage} / {totalPages}
              </span>
              <Button
                variant="outline"
                disabled={currentPage === totalPages}
                onClick={() => setPage(currentPage + 1)}
              >
                Next
              </Button>
            </nav>
          )}
        </section>
      )}
    </div>
  );
}
