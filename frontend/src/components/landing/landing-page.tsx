"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  ArrowUpRight,
  BellRing,
  CheckCircle2,
  Clock3,
  Flame,
  PenLine,
  Quote as QuoteIcon,
  TimerReset,
} from "lucide-react";
import { useAuth } from "@/components/auth/auth-provider";
import { Brand } from "@/components/brand";
import { ThemeToggle } from "@/components/theme-toggle";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch } from "@/lib/api";
import { formatFullDate, percentLabel } from "@/lib/format";
import type { LandingData, Program, ProgressView } from "@/lib/types";
import { cn } from "@/lib/utils";
import { useDayRefresh } from "@/lib/use-day-refresh";

/* ------------------------------------------------------------------ */
/* Year map data: 52 weeks, ending with day 365                        */
/* ------------------------------------------------------------------ */

interface PhaseBand {
  id: string;
  name: string;
  start: number;
  end: number;
  tileClass: string;
  summary: string;
}

const PHASES: PhaseBand[] = [
  {
    id: "foundations",
    name: "Foundations & tooling",
    start: 1,
    end: 7,
    tileClass: "bg-primary/10 text-foreground dark:bg-primary/15",
    summary:
      "Java, OOP, collections, modern tooling, Git, and Linux. The base layer for every later week.",
  },
  {
    id: "data",
    name: "Data & networks",
    start: 8,
    end: 10,
    tileClass: "bg-primary/15 text-foreground dark:bg-primary/20",
    summary:
      "SQL, database depth, networking, and HTTP: from a query to a request crossing the wire.",
  },
  {
    id: "backend",
    name: "Backend engineering",
    start: 11,
    end: 14,
    tileClass: "bg-primary/20 text-foreground dark:bg-primary/25",
    summary:
      "Spring, REST, JPA, security, testing, and observability. Build and defend a real API.",
  },
  {
    id: "frontend",
    name: "Frontend engineering",
    start: 15,
    end: 21,
    tileClass: "bg-primary/20 text-foreground dark:bg-primary/25",
    summary:
      "HTML, CSS, JavaScript, TypeScript, React, and Next.js. Ship interfaces that hold up.",
  },
  {
    id: "devops",
    name: "DevOps & cloud",
    start: 22,
    end: 24,
    tileClass: "bg-primary/15 text-foreground dark:bg-primary/20",
    summary:
      "Docker, CI/CD, cloud deployment, and Nginx. Get the app out of your laptop safely.",
  },
  {
    id: "architecture",
    name: "System design",
    start: 25,
    end: 26,
    tileClass: "bg-primary/20 text-foreground dark:bg-primary/25",
    summary:
      "Requirements, scaling, caching, queues, design walkthroughs, SOLID, and patterns.",
  },
  {
    id: "advanced-backend",
    name: "Reliability",
    start: 27,
    end: 28,
    tileClass: "bg-primary/25 text-foreground dark:bg-primary/30",
    summary:
      "Concurrency, caching layers, idempotency, retries, queues, and performance under load.",
  },
  {
    id: "ai-foundations",
    name: "AI foundations",
    start: 29,
    end: 31,
    tileClass: "bg-mauve text-ink",
    summary:
      "How LLMs work, prompting, structured outputs, embeddings, retrieval, and RAG.",
  },
  {
    id: "agentic-ai",
    name: "Agentic AI",
    start: 32,
    end: 36,
    tileClass: "bg-mauve text-ink",
    summary:
      "Agent loops, tool calling, Model Context Protocol, planning, memory, and multi-agent patterns.",
  },
  {
    id: "production-ai",
    name: "Production AI & safety",
    start: 37,
    end: 39,
    tileClass: "bg-mauve text-ink",
    summary:
      "Evaluation, prompt-injection defence, tool safety, tracing, budgets, and incident playbooks.",
  },
  {
    id: "ai-projects",
    name: "Applied AI projects",
    start: 40,
    end: 42,
    tileClass: "bg-mauve text-ink",
    summary:
      "Ship a RAG study assistant, a tool-using personal agent, and a multi-agent workflow.",
  },
  {
    id: "distributed",
    name: "Distributed systems",
    start: 43,
    end: 44,
    tileClass: "bg-primary/25 text-foreground dark:bg-primary/30",
    summary:
      "Consistency, sagas, outbox, SLOs, and eight-minute design walkthroughs.",
  },
  {
    id: "cloud-platform",
    name: "Cloud & platform",
    start: 45,
    end: 46,
    tileClass: "bg-primary/20 text-foreground dark:bg-primary/25",
    summary:
      "Kubernetes, infrastructure as code, progressive delivery, and incident response.",
  },
  {
    id: "career",
    name: "Interview & career",
    start: 47,
    end: 48,
    tileClass: "bg-primary/15 text-foreground dark:bg-primary/20",
    summary:
      "Behavioural stories, project deep-dives, and AI engineer interview loops.",
  },
  {
    id: "capstone",
    name: "Capstone & revision",
    start: 49,
    end: 52,
    tileClass: "bg-primary/30 text-foreground dark:bg-primary/35",
    summary:
      "A two-week capstone, spaced revision of the whole stack, and full mock loops before the end of the year.",
  },
];

const weeks = Array.from({ length: 52 }, (_, index) => {
  const week = index + 1;
  const phase = PHASES.find((item) => week >= item.start && week <= item.end);
  return { week, phase: phase ?? PHASES[0] };
});

const SOURCE_PHASE =
  PHASES.find((item) => item.id === "agentic-ai") ?? PHASES[0];

/* ------------------------------------------------------------------ */
/* Supporting content                                                  */
/* ------------------------------------------------------------------ */

const ticker = [
  { label: "Java", ai: false },
  { label: "OOP", ai: false },
  { label: "Collections", ai: false },
  { label: "SQL", ai: false },
  { label: "HTTP", ai: false },
  { label: "Spring", ai: false },
  { label: "REST", ai: false },
  { label: "JPA", ai: false },
  { label: "Spring Security", ai: false },
  { label: "JavaScript", ai: false },
  { label: "TypeScript", ai: false },
  { label: "React", ai: false },
  { label: "Next.js", ai: false },
  { label: "Docker", ai: false },
  { label: "CI/CD", ai: false },
  { label: "Kubernetes", ai: false },
  { label: "System design", ai: false },
  { label: "LLM foundations", ai: true },
  { label: "Prompting", ai: true },
  { label: "Embeddings", ai: true },
  { label: "RAG", ai: true },
  { label: "Agent loops", ai: true },
  { label: "Tool calling", ai: true },
  { label: "MCP", ai: true },
  { label: "Memory", ai: true },
  { label: "Multi-agent", ai: true },
  { label: "Evals", ai: true },
  { label: "AI safety", ai: true },
  { label: "Capstone", ai: false },
];

const passes = [
  {
    minutes: "60",
    label: "min",
    title: "DSA",
    copy: "One focused problem set from the roadmap. Pattern first, then speed, then a written complexity note.",
    marker: "bg-primary text-primary-foreground",
    kicker: "Every day · 60 min",
  },
  {
    minutes: "100",
    label: "min",
    title: "Core",
    copy: "Java to backend, frontend, delivery, system design, and Agentic AI. One concept at a time, with a reason.",
    marker: "bg-primary text-primary-foreground",
    kicker: "Every day · 100 min",
  },
  {
    minutes: "20",
    label: "min",
    title: "Revision",
    copy: "Explain it aloud, write short notes, and re-solve what tripped you up yesterday. Memory needs a second pass.",
    marker: "bg-primary text-primary-foreground",
    kicker: "Every day · 20 min",
  },
];

const chapters = [
  {
    range: "Jan — Apr",
    weeks: "Weeks 1–14",
    title: "Foundations to backend",
    copy: "Start with how code runs and write daily DSA. Move through OOP, collections, SQL, HTTP, Spring, persistence, security, and backend quality.",
    tags: [
      "Java",
      "OOP",
      "Collections",
      "SQL",
      "HTTP",
      "Spring",
      "JPA",
      "Security",
      "Testing",
    ],
    highlight: false,
  },
  {
    range: "Apr — Jun",
    weeks: "Weeks 15–24",
    title: "Frontend to delivery",
    copy: "Build accessible interfaces with JavaScript, TypeScript, React, and Next.js, then ship them with Docker, CI/CD, cloud basics, and Nginx.",
    tags: [
      "HTML & CSS",
      "JavaScript",
      "TypeScript",
      "React",
      "Next.js",
      "Docker",
      "CI/CD",
      "Nginx",
    ],
    highlight: false,
  },
  {
    range: "Jun — Jul",
    weeks: "Weeks 25–28",
    title: "Design to reliability",
    copy: "System design and clean-code foundations land first. Later you deepen them with concurrency, caching, queues, idempotency, and retries.",
    tags: [
      "System design",
      "SOLID",
      "Design patterns",
      "Concurrency",
      "Caching",
      "Queues",
    ],
    highlight: false,
  },
  {
    range: "Jul — Oct",
    weeks: "Weeks 29–42",
    title: "AI foundations to Agentic AI",
    copy: "LLMs, prompting, embeddings, and RAG, then the agentic stack: tool calling, MCP, planning, memory, multi-agent patterns, evals, security, and three shipped projects.",
    tags: [
      "LLMs",
      "Prompting",
      "RAG",
      "Agents",
      "Tool calling",
      "MCP",
      "Memory",
      "Multi-agent",
      "Evals",
      "AI safety",
      "3 projects",
    ],
    highlight: true,
  },
  {
    range: "Oct — Dec",
    weeks: "Weeks 43–52 + year-end review",
    title: "Scale to capstone to finale",
    copy: "Distributed systems, Kubernetes, infrastructure as code, AI engineer interviews, a two-week capstone, spaced revision, and a final day to set up the following year.",
    tags: [
      "Distributed systems",
      "Kubernetes",
      "IaC",
      "Interviews",
      "Capstone",
      "Revision",
    ],
    highlight: false,
  },
];

/* ------------------------------------------------------------------ */
/* Small components                                                    */
/* ------------------------------------------------------------------ */

function StatusPill({
  program,
  unavailable = false,
}: {
  program?: Program;
  unavailable?: boolean;
}) {
  if (!program) {
    return (
      <span className="inline-flex items-center gap-2 rounded-full border border-border bg-muted/70 px-3.5 py-1.5 font-mono text-[11px] text-muted-foreground">
        <span
          className={cn(
            "size-1.5 rounded-full bg-mauve",
            !unavailable && "animate-pulse",
          )}
          aria-hidden
        />
        {unavailable ? "Year · Daily update unavailable" : "Loading your year…"}
      </span>
    );
  }
  const text =
    program.phase === "BEFORE_START"
      ? `Day 1 opens in ${program.days_until_start} ${program.days_until_start === 1 ? "day" : "days"}`
      : program.phase === "AFTER_END"
        ? `${program.total_days} days complete`
        : `Day ${program.day_number} of ${program.total_days}`;
  return (
    <span className="inline-flex flex-wrap items-center gap-x-2.5 gap-y-1 rounded-full border border-border bg-muted/70 px-3.5 py-1.5 font-mono text-[11px] text-muted-foreground">
      <span className="inline-flex items-center gap-1.5">
        <span className="size-1.5 rounded-full bg-mauve" aria-hidden />
        Jan 1 — Dec 31, {program.year}
      </span>
      <span className="text-muted-foreground" aria-hidden>
        /
      </span>
      <span className="text-foreground">{text}</span>
    </span>
  );
}

function YearMap({ program }: { program?: Program }) {
  const [selectedId, setSelectedId] = useState(SOURCE_PHASE.id);
  const selected =
    PHASES.find((phase) => phase.id === selectedId) ?? SOURCE_PHASE;

  const currentWeek = useMemo(() => {
    if (!program || program.phase !== "ACTIVE" || !program.day_number)
      return null;
    return Math.min(52, Math.ceil(program.day_number / 7));
  }, [program]);

  const finaleActive = selected.id === "capstone";

  return (
    <div
      id="year"
      className="relative scroll-mt-24 overflow-hidden rounded-[28px] border border-border bg-card/95 p-5 shadow-[0_40px_120px_-40px_rgba(0,0,0,0.16)] backdrop-blur-sm sm:p-6"
    >
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="font-mono text-[11px] font-medium text-muted-foreground">
            Your yearly blueprint
          </p>
          <h2 className="mt-1.5 font-display text-2xl font-semibold tracking-tight text-foreground">
            52 weeks. One square each.
          </h2>
        </div>
        <span className="rounded-lg border border-border bg-muted/70 px-2.5 py-1 font-mono text-[11px] text-muted-foreground">
          + year-end review
        </span>
      </div>

      <div
        className="mt-5 grid grid-cols-[repeat(13,minmax(0,1fr))] gap-1.5"
        role="img"
        aria-label={`Roadmap map of 52 weeks. Selected phase: ${selected.name}, weeks ${selected.start} to ${selected.end}.`}
      >
        {weeks.map(({ week, phase }) => {
          const active = phase.id === selected.id;
          return (
            <div
              key={week}
              title={`Week ${week} · ${phase.name}`}
              className={cn(
                "flex aspect-square items-center justify-center rounded-[7px] font-mono text-[10px] font-bold transition duration-200 sm:text-[11px]",
                phase.tileClass,
                !active && "opacity-25 saturate-50",
                currentWeek === week &&
                  "ring-2 ring-ring ring-offset-2 ring-offset-card",
              )}
            >
              {week}
            </div>
          );
        })}
      </div>

      <div
        className={cn(
          "mt-2 flex items-center justify-between gap-3 rounded-xl border border-border px-3.5 py-2.5 font-mono text-[11px] transition duration-200",
          finaleActive
            ? "bg-mauve text-ink"
            : "bg-muted/50 text-muted-foreground",
        )}
      >
        <span className="font-semibold">
          Day {program?.total_days ?? "365 / 366"} · Year finale
        </span>
        <span
          className={finaleActive ? "text-ink/70" : "text-muted-foreground"}
        >
          Dec 31
        </span>
      </div>

      <div className="mt-5 rounded-2xl border border-border bg-muted/60 p-4">
        <div className="flex flex-wrap items-center gap-2.5">
          <span
            className={cn(
              "rounded-md px-2 py-1 font-mono text-[11px] font-bold",
              selected.tileClass,
            )}
          >
            W{selected.start}–{selected.end}
          </span>
          <p className="font-display text-lg font-semibold tracking-tight text-foreground">
            {selected.name}
          </p>
        </div>
        <p className="mt-2 min-h-[3rem] text-sm leading-6 text-muted-foreground">
          {selected.summary}
        </p>
      </div>

      <div
        className="mt-4 flex flex-wrap gap-1.5"
        role="group"
        aria-label="Roadmap phases"
      >
        {PHASES.map((phase) => {
          const active = phase.id === selectedId;
          return (
            <button
              key={phase.id}
              type="button"
              aria-pressed={active}
              onClick={() => setSelectedId(phase.id)}
              onMouseEnter={() => setSelectedId(phase.id)}
              className={cn(
                "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary",
                active
                  ? "border-primary bg-primary text-primary-foreground"
                  : "border-border text-muted-foreground hover:border-ring hover:bg-secondary hover:text-foreground",
              )}
            >
              <span
                className={cn("size-2 rounded-full", phase.tileClass)}
                aria-hidden
              />
              {phase.name}
            </button>
          );
        })}
      </div>
    </div>
  );
}

function Ticker() {
  return (
    <div className="marquee-group relative overflow-hidden border-y border-border bg-card/95 py-3.5">
      <div className="animate-marquee marquee-track flex w-max">
        {[0, 1].map((copy) => (
          <div
            key={copy}
            className="marquee-copy flex shrink-0 items-center gap-7 px-4"
            aria-hidden={copy === 1}
            data-duplicate={copy === 1 ? "true" : undefined}
          >
            {ticker.map((item) => (
              <span key={item.label} className="inline-flex items-center gap-7">
                <span
                  className={cn(
                    "font-mono text-xs font-medium whitespace-nowrap",
                    item.ai ? "text-foreground/80" : "text-muted-foreground",
                  )}
                >
                  {item.label}
                </span>
                <span className="size-1 rotate-45 bg-mauve/80" aria-hidden />
              </span>
            ))}
          </div>
        ))}
      </div>
    </div>
  );
}

function WhiteboardDoodle() {
  return (
    <div className="relative h-32 overflow-hidden rounded-2xl border border-border bg-muted">
      <div
        className="blueprint-grid absolute inset-0 opacity-30 [background-image:linear-gradient(rgba(0,0,0,0.08)_1px,transparent_1px),linear-gradient(90deg,rgba(0,0,0,0.08)_1px,transparent_1px)]"
        aria-hidden
      />
      <svg viewBox="0 0 360 128" className="relative h-full w-full" aria-hidden>
        <path
          d="M78 66 C110 66 118 38 152 38"
          fill="none"
          stroke="var(--primary)"
          strokeWidth="2"
          strokeDasharray="5 5"
        />
        <path
          d="M224 38 C256 38 266 66 292 64"
          fill="none"
          stroke="var(--primary)"
          strokeWidth="2"
          strokeDasharray="5 5"
        />
        <rect
          x="24"
          y="42"
          width="80"
          height="48"
          rx="12"
          fill="var(--card)"
          stroke="#020402"
          strokeWidth="2"
        />
        <rect
          x="152"
          y="16"
          width="94"
          height="44"
          rx="12"
          fill="#7209b7"
          stroke="#020402"
          strokeWidth="2"
        />
        <rect
          x="276"
          y="42"
          width="60"
          height="48"
          rx="12"
          fill="#d972ff"
          stroke="#020402"
          strokeWidth="2"
        />
        <path
          d="M42 58 H82 M42 70 H70"
          stroke="var(--primary)"
          strokeWidth="3"
          strokeLinecap="round"
        />
        <path
          d="M170 32 H226 M170 45 H206"
          stroke="#ffffff"
          strokeWidth="3"
          strokeLinecap="round"
        />
        <path
          d="M292 58 H318 M292 70 H310"
          stroke="#020402"
          strokeWidth="3"
          strokeLinecap="round"
        />
        <path
          d="M48 104 C108 92 120 112 170 100 C220 88 250 110 314 98"
          fill="none"
          stroke="#d972ff"
          strokeWidth="2.5"
          strokeLinecap="round"
        />
        <circle
          cx="322"
          cy="22"
          r="7"
          fill="#7209b7"
          stroke="#ffffff"
          strokeWidth="2"
        />
      </svg>
    </div>
  );
}

function StreakDots() {
  const filled = new Set([
    1, 2, 3, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 17, 18, 19,
  ]);
  return (
    <div className="flex h-32 flex-col justify-between rounded-2xl border border-border bg-card p-4">
      <div className="flex items-center justify-between">
        <span className="font-mono text-[11px] text-muted-foreground">
          IST · Every year
        </span>
        <span className="inline-flex items-center gap-1.5 font-mono text-[11px] text-foreground/80">
          <Flame className="size-3.5" aria-hidden /> 9 day streak
        </span>
      </div>
      <div
        className="grid grid-cols-[repeat(14,minmax(0,1fr))] gap-1.5"
        aria-hidden
      >
        {Array.from({ length: 28 }, (_, index) => (
          <span
            key={index}
            className={cn(
              "aspect-square rounded-[4px]",
              filled.has(index) ? "bg-mauve" : "bg-secondary",
              index === 19 &&
                "ring-2 ring-mauve ring-offset-2 ring-offset-card",
            )}
          />
        ))}
      </div>
      <div className="flex items-center justify-between font-mono text-[10px] text-muted-foreground">
        <span>4 weeks at a glance</span>
        <span>A full year</span>
      </div>
    </div>
  );
}

function ReminderVisual() {
  return (
    <div className="flex h-32 flex-col justify-between rounded-2xl border border-border bg-primary/10 p-4">
      <div className="flex items-start justify-between">
        <div>
          <p className="font-mono text-[11px] font-medium text-foreground/70">
            Daily reminder
          </p>
          <p className="mt-1 font-display text-4xl font-bold leading-none tracking-tight text-foreground">
            20:30
            <span className="ml-1.5 font-mono text-xs font-medium text-foreground/70">
              IST
            </span>
          </p>
        </div>
        <span className="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground">
          <BellRing className="size-4" aria-hidden />
        </span>
      </div>
      <div className="rounded-xl border border-border bg-card/80 px-3 py-2">
        <p className="text-[11px] font-semibold text-foreground">
          Day 73 is still open
        </p>
        <p className="mt-0.5 font-mono text-[10px] text-muted-foreground">
          DSA: Traversal · Core: MCP tools
        </p>
      </div>
    </div>
  );
}

const toolkit = [
  {
    icon: PenLine,
    title: "A whiteboard that keeps up",
    copy: "Sketch pointers, graphs, and agent loops in the open-source Excalidraw editor. Boards save automatically, live in your own database, and can be tied to a subject or topic.",
    note: "Excalidraw · MIT · private by default",
    visual: <WhiteboardDoodle />,
  },
  {
    icon: Flame,
    title: "A streak that tells the truth",
    copy: "A day counts only when both tracks are done. Streaks follow real IST calendar days, survive logouts, and show up on a full-year activity calendar.",
    note: "One row per day · recomputed on every change",
    visual: <StreakDots />,
  },
  {
    icon: BellRing,
    title: "One nudge at 20:30",
    copy: "If a task is still open, a short email lands at 8:30 PM IST with today's focus and a link straight back to the dashboard. Finished days are skipped.",
    note: "Resend · duplicate-safe delivery log",
    visual: <ReminderVisual />,
  },
];

/* ------------------------------------------------------------------ */
/* Page                                                                */
/* ------------------------------------------------------------------ */

export function LandingPage() {
  const dayRevision = useDayRefresh();
  const { user, loading: authLoading } = useAuth();
  const [landing, setLanding] = useState<LandingData | null>(null);
  const [landingError, setLandingError] = useState<string | null>(null);
  const [landingAttempt, setLandingAttempt] = useState(0);
  const [personal, setPersonal] = useState<ProgressView | null>(null);

  useEffect(() => {
    let cancelled = false;
    apiFetch<LandingData>("/api/v1/public/landing")
      .then((data) => {
        if (!cancelled) setLanding(data);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setLandingError(
          error instanceof ApiError
            ? error.message
            : "Today's page could not be loaded.",
        );
      });
    return () => {
      cancelled = true;
    };
  }, [landingAttempt, dayRevision]);

  useEffect(() => {
    if (!user) {
      setPersonal(null);
      return;
    }
    let cancelled = false;
    apiFetch<ProgressView>("/api/v1/progress")
      .then((data) => {
        if (!cancelled) setPersonal(data);
      })
      .catch(() => {
        if (!cancelled) setPersonal(null);
      });
    return () => {
      cancelled = true;
    };
  }, [user, dayRevision]);

  const program = landing?.program;
  const quote = landing?.quote;
  const primaryHref = user ? "/dashboard" : "/login?next=/dashboard";
  const primaryLabel = user ? "Open today's grind" : "Start the grind";
  const todayLabel = landing ? formatFullDate(landing.today_ist) : null;
  const closingTitle =
    program?.phase === "AFTER_END"
      ? "Keep what you built."
      : program?.phase === "ACTIVE"
        ? "Make today count."
        : program?.phase === "BEFORE_START"
          ? "Day 1 is waiting."
          : "One day at a time.";

  return (
    <div id="top" className="min-h-dvh bg-background text-foreground">
      <main>
        {/* ------------------------------------------------------------ */}
        {/* Hero                                                          */}
        {/* ------------------------------------------------------------ */}
        <div className="landing-surface text-foreground">
          <div className="mx-auto w-full max-w-[1240px] px-5 sm:px-8">
            <header className="flex items-center justify-between gap-4 py-5">
              <Brand />
              <nav
                className="hidden items-center gap-6 text-sm text-muted-foreground lg:flex"
                aria-label="On this page"
              >
                <a href="#year" className="transition hover:text-foreground">
                  The year
                </a>
                <a href="#day" className="transition hover:text-foreground">
                  A day
                </a>
                <a href="#route" className="transition hover:text-foreground">
                  The route
                </a>
                <a href="#toolkit" className="transition hover:text-foreground">
                  Toolkit
                </a>
              </nav>
              <div className="flex items-center gap-2">
                <ThemeToggle />
                {authLoading ? (
                  <Skeleton className="h-10 w-28 bg-secondary sm:w-36" />
                ) : user ? (
                  <Link
                    href="/dashboard"
                    className="inline-flex h-10 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground transition hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    <span className="hidden sm:inline">Open dashboard</span>
                    <span className="sm:hidden">Today</span>{" "}
                    <ArrowUpRight className="size-4" aria-hidden />
                  </Link>
                ) : (
                  <>
                    <Link
                      href="/login"
                      className="hidden h-10 items-center rounded-xl px-4 text-sm font-medium text-muted-foreground transition hover:bg-secondary hover:text-foreground sm:inline-flex"
                    >
                      Log in
                    </Link>
                    <Link
                      href="/register"
                      className="inline-flex h-10 items-center gap-1.5 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground transition hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      Create account
                    </Link>
                  </>
                )}
              </div>
            </header>

            <section className="grid items-center gap-12 pb-14 pt-8 lg:grid-cols-[1.04fr_0.96fr] lg:gap-10 lg:pb-20 lg:pt-12">
              <div>
                <StatusPill
                  program={program}
                  unavailable={Boolean(landingError)}
                />

                <h1 className="mt-6 font-display text-[3.15rem] font-bold leading-[0.93] tracking-[-0.045em] text-foreground sm:text-7xl xl:text-[5.15rem]">
                  Your whole year,
                  <span className="relative mt-1 block w-fit text-primary">
                    planned to the day.
                    <svg
                      viewBox="0 0 520 18"
                      className="absolute -bottom-3 left-0 h-3 w-full text-primary"
                      preserveAspectRatio="none"
                      aria-hidden
                    >
                      <path
                        d="M4 12 C110 4 188 15 282 8 C364 2 438 12 516 5"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="6"
                        strokeLinecap="round"
                      />
                    </svg>
                  </span>
                </h1>

                <p className="mt-9 max-w-xl text-base leading-7 text-muted-foreground sm:text-lg sm:leading-8">
                  DSA every day. A software-engineering core from Java and
                  Spring to React, Docker, and system design. Plus a full
                  Agentic AI track — LLMs, RAG, MCP, tool-using agents, evals,
                  and safety — all the way through December.
                </p>

                <div className="mt-8 flex flex-wrap items-center gap-3">
                  <Link
                    href={primaryHref}
                    className="inline-flex h-12 items-center gap-2 rounded-xl bg-primary px-6 text-base font-semibold text-primary-foreground shadow-[0_18px_50px_-18px_rgba(114,9,183,0.55)] transition hover:-translate-y-0.5 hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    {primaryLabel} <ArrowRight className="size-4" aria-hidden />
                  </Link>
                  <a
                    href="#route"
                    className="inline-flex h-12 items-center gap-2 rounded-xl border border-border bg-muted/60 px-6 text-base font-medium text-foreground transition hover:border-ring hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                  >
                    See the full route
                  </a>
                </div>

                <dl className="mt-10 grid max-w-xl grid-cols-3 gap-4 border-t border-border pt-6">
                  <div>
                    <dt className="font-mono text-[11px] text-muted-foreground">
                      Days
                    </dt>
                    <dd className="mt-1 font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
                      {program?.total_days ?? "365 / 366"}
                    </dd>
                    <dd className="mt-0.5 text-xs text-muted-foreground">
                      Jan 1 to Dec 31
                    </dd>
                  </div>
                  <div>
                    <dt className="font-mono text-[11px] text-muted-foreground">
                      Tracks
                    </dt>
                    <dd className="mt-1 font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
                      2
                    </dd>
                    <dd className="mt-0.5 text-xs text-muted-foreground">
                      DSA + Core, daily
                    </dd>
                  </div>
                  <div>
                    <dt className="font-mono text-[11px] text-muted-foreground">
                      AI &amp; agents
                    </dt>
                    <dd className="mt-1 font-display text-3xl font-semibold tracking-tight text-foreground/80 sm:text-4xl">
                      14 wks
                    </dd>
                    <dd className="mt-0.5 text-xs text-muted-foreground">
                      Weeks 29 to 42
                    </dd>
                  </div>
                </dl>

                {user && personal && (
                  <div className="mt-6 max-w-xl rounded-2xl border border-border bg-muted/60 p-4">
                    <div className="flex items-center justify-between gap-3">
                      <span className="text-sm font-medium text-foreground">
                        Your preparation
                      </span>
                      <span className="font-mono text-sm font-semibold text-foreground/80">
                        {percentLabel(personal.progress.overall_pct)}
                      </span>
                    </div>
                    <div
                      className="mt-3 h-1.5 overflow-hidden rounded-full bg-secondary"
                      aria-hidden
                    >
                      <div
                        className="h-full rounded-full bg-mauve transition-[width] duration-700"
                        style={{
                          width: `${Math.min(100, Math.max(0, personal.progress.overall_pct))}%`,
                        }}
                      />
                    </div>
                    <p className="mt-2.5 font-mono text-[11px] text-muted-foreground">
                      {personal.progress.completed_days} full days /{" "}
                      {personal.streak.current} day streak
                    </p>
                  </div>
                )}
              </div>

              <div className="space-y-5">
                <YearMap program={program} />

                <figure className="rounded-[24px] border border-border bg-card/90 p-5 backdrop-blur-sm sm:p-6">
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex items-center gap-2.5">
                      <span className="flex size-8 items-center justify-center rounded-lg bg-mauve text-ink">
                        <QuoteIcon className="size-3.5" aria-hidden />
                      </span>
                      <figcaption className="font-mono text-[11px] text-muted-foreground">
                        {todayLabel ? `Today · ${todayLabel}` : "Today in IST"}
                      </figcaption>
                    </div>
                    {program && (
                      <span className="hidden shrink-0 font-mono text-[11px] text-muted-foreground sm:block">
                        {program.phase === "BEFORE_START"
                          ? `Day 1 in ${program.days_until_start}d`
                          : program.phase === "ACTIVE"
                            ? `Day ${program.day_number}`
                            : "Complete"}
                      </span>
                    )}
                  </div>
                  <div className="mt-4 min-h-[4.5rem]">
                    {!landing && !landingError ? (
                      <div className="space-y-2.5">
                        <Skeleton className="h-4 w-full bg-secondary" />
                        <Skeleton className="h-4 w-10/12 bg-secondary" />
                      </div>
                    ) : landingError ? (
                      <div role="alert" className="space-y-3">
                        <p className="text-sm leading-6 text-muted-foreground">
                          {landingError}
                        </p>
                        <button
                          type="button"
                          className="inline-flex min-h-11 items-center rounded-lg border border-border bg-background px-4 text-sm font-medium text-foreground transition-colors hover:bg-secondary"
                          onClick={() => {
                            setLandingError(null);
                            setLandingAttempt((attempt) => attempt + 1);
                          }}
                        >
                          Try again
                        </button>
                      </div>
                    ) : quote ? (
                      <>
                        <blockquote className="font-display text-xl leading-snug tracking-tight text-foreground sm:text-[1.4rem]">
                          “{quote.text}”
                        </blockquote>
                        {quote.author && (
                          <p className="mt-2 font-mono text-[11px] text-muted-foreground">
                            — {quote.author}
                          </p>
                        )}
                      </>
                    ) : (
                      <blockquote className="font-display text-xl leading-snug tracking-tight text-foreground">
                        Keep showing up. The reps will speak for themselves.
                      </blockquote>
                    )}
                  </div>
                </figure>
              </div>
            </section>
          </div>

          <Ticker />
        </div>

        {/* ------------------------------------------------------------ */}
        {/* The daily shape                                               */}
        {/* ------------------------------------------------------------ */}
        <section id="day" className="scroll-mt-16 bg-background py-20 sm:py-28">
          <div className="mx-auto w-full max-w-[1240px] px-5 sm:px-8">
            <div className="grid gap-10 lg:grid-cols-[0.72fr_1.28fr] lg:items-end">
              <div>
                <p className="inline-flex items-center gap-2 font-mono text-xs font-medium text-primary">
                  <TimerReset className="size-3.5" aria-hidden /> The daily
                  shape
                </p>
                <h2 className="mt-4 font-display text-4xl font-bold leading-[1.02] tracking-tight text-foreground sm:text-5xl">
                  No blank page.
                  <br />
                  No debate.
                </h2>
                <p className="mt-4 max-w-md text-base leading-7 text-muted-foreground">
                  Every day has the same three passes. You open the dashboard,
                  see the two tracks, and start. Finish both and the day counts;
                  finish one and progress still moves.
                </p>
              </div>

              <div className="overflow-hidden rounded-[28px] border border-border bg-card shadow-[0_30px_70px_-48px_rgba(0,0,0,0.45)]">
                <div className="grid md:grid-cols-3">
                  {passes.map((pass, index) => (
                    <div
                      key={pass.title}
                      className={cn(
                        "flex flex-col p-6 sm:p-7",
                        index > 0 &&
                          "border-t border-border md:border-l md:border-t-0",
                      )}
                    >
                      <div className="flex items-center gap-3">
                        <span
                          className={cn(
                            "flex h-11 min-w-14 items-center justify-center gap-1 rounded-xl px-2.5",
                            pass.marker,
                          )}
                        >
                          <span className="font-mono text-lg font-bold leading-none">
                            {pass.minutes}
                          </span>
                          <span className="font-mono text-[10px] font-medium">
                            {pass.label}
                          </span>
                        </span>
                        <h3 className="font-display text-2xl font-semibold tracking-tight text-foreground">
                          {pass.title}
                        </h3>
                      </div>
                      <p className="mt-4 text-sm leading-6 text-muted-foreground">
                        {pass.copy}
                      </p>
                      <p className="mt-auto pt-6 font-mono text-[11px] text-primary">
                        {pass.kicker}
                      </p>
                    </div>
                  ))}
                </div>
                <div className="flex flex-col gap-2 bg-card px-6 py-4 text-foreground sm:flex-row sm:items-center sm:justify-between">
                  <span className="inline-flex items-center gap-2 text-sm font-medium">
                    <CheckCircle2
                      className="size-4 text-foreground/80"
                      aria-hidden
                    />
                    DSA marked and Core marked
                  </span>
                  <span className="font-mono text-xs font-semibold text-foreground/80">
                    DAY COMPLETE → STREAK +1
                  </span>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* ------------------------------------------------------------ */}
        {/* The route                                                     */}
        {/* ------------------------------------------------------------ */}
        <section
          id="route"
          className="scroll-mt-16 border-y border-border bg-muted py-20 sm:py-28"
        >
          <div className="mx-auto w-full max-w-[1240px] px-5 sm:px-8">
            <div className="grid gap-10 lg:grid-cols-[280px_1fr] lg:gap-16">
              <div className="self-start lg:sticky lg:top-24">
                <p className="font-mono text-xs font-medium text-primary">
                  The route
                </p>
                <h2 className="mt-4 font-display text-4xl font-bold leading-[1.02] tracking-tight text-foreground sm:text-5xl">
                  From first loop to agents in production.
                </h2>
                <p className="mt-4 text-base leading-7 text-muted-foreground">
                  The first 26 weeks adapt your roadmap from January through
                  June. The next 26 extend it through December with advanced
                  engineering, system design, and a complete Agentic AI path.
                </p>
                <div className="mt-6 flex flex-wrap gap-2 font-mono text-[11px]">
                  <span className="rounded-lg border border-border bg-card px-2.5 py-1.5 text-foreground">
                    52 weeks + finale
                  </span>
                  <span className="rounded-lg border border-border bg-card px-2.5 py-1.5 text-foreground">
                    {program ? program.total_days * 2 : "730 / 732"} daily
                    sessions
                  </span>
                </div>
              </div>

              <ol className="border-t border-border">
                {chapters.map((chapter) => (
                  <li
                    key={chapter.title}
                    className={cn(
                      "grid gap-3 border-b border-border py-7 sm:grid-cols-[150px_1fr] sm:gap-8",
                      chapter.highlight &&
                        "-mx-3 my-3 rounded-[24px] border border-border bg-card px-5 py-8 text-foreground sm:-mx-5 sm:grid-cols-[150px_1fr] sm:px-7",
                    )}
                  >
                    <div>
                      <p
                        className={cn(
                          "font-mono text-xs font-semibold",
                          chapter.highlight
                            ? "text-foreground/80"
                            : "text-primary",
                        )}
                      >
                        {chapter.range}
                      </p>
                      <p
                        className={cn(
                          "mt-1 font-mono text-[11px]",
                          chapter.highlight
                            ? "text-muted-foreground"
                            : "text-muted-foreground",
                        )}
                      >
                        {chapter.weeks}
                      </p>
                    </div>
                    <div>
                      <div className="flex flex-wrap items-center gap-2.5">
                        <h3
                          className={cn(
                            "font-display text-2xl font-semibold tracking-tight sm:text-[1.7rem]",
                            chapter.highlight
                              ? "text-foreground"
                              : "text-foreground",
                          )}
                        >
                          {chapter.title}
                        </h3>
                        {chapter.highlight && (
                          <span className="rounded-md bg-primary px-2 py-1 font-mono text-[10px] font-bold text-primary-foreground">
                            14 weeks · new track
                          </span>
                        )}
                      </div>
                      <p
                        className={cn(
                          "mt-2.5 max-w-2xl text-sm leading-6",
                          chapter.highlight
                            ? "text-muted-foreground"
                            : "text-muted-foreground",
                        )}
                      >
                        {chapter.copy}
                      </p>
                      <div className="mt-4 flex flex-wrap gap-1.5">
                        {chapter.tags.map((tag) => (
                          <span
                            key={tag}
                            className={cn(
                              "rounded-md border px-2 py-1 font-mono text-[11px]",
                              chapter.highlight
                                ? "border-border bg-muted/70 text-muted-foreground"
                                : "border-border bg-card text-foreground",
                            )}
                          >
                            {tag}
                          </span>
                        ))}
                      </div>
                    </div>
                  </li>
                ))}
              </ol>
            </div>
          </div>
        </section>

        {/* ------------------------------------------------------------ */}
        {/* Toolkit                                                       */}
        {/* ------------------------------------------------------------ */}
        <section id="toolkit" className="scroll-mt-16 py-20 sm:py-28">
          <div className="mx-auto w-full max-w-[1240px] px-5 sm:px-8">
            <div className="max-w-2xl">
              <p className="inline-flex items-center gap-2 font-mono text-xs font-medium text-primary">
                <Clock3 className="size-3.5" aria-hidden /> Beyond the checklist
              </p>
              <h2 className="mt-4 font-display text-4xl font-bold leading-[1.02] tracking-tight text-foreground sm:text-5xl">
                Built for the days you don&apos;t feel like it.
              </h2>
              <p className="mt-4 text-base leading-7 text-muted-foreground">
                A whiteboard for thinking, a streak that only counts real days,
                and one reminder at 8:30 PM IST. Nothing else asking for your
                attention.
              </p>
            </div>

            <div className="mt-10 grid overflow-hidden rounded-[28px] border border-border bg-card shadow-[0_30px_70px_-50px_rgba(0,0,0,0.4)] lg:grid-cols-3">
              {toolkit.map((item, index) => (
                <article
                  key={item.title}
                  className={cn(
                    "flex flex-col p-6 sm:p-7",
                    index > 0 &&
                      "border-t border-border lg:border-l lg:border-t-0",
                  )}
                >
                  {item.visual}
                  <h3 className="mt-6 flex items-center gap-2 font-display text-2xl font-semibold tracking-tight text-foreground">
                    <item.icon className="size-4 text-primary" aria-hidden />
                    {item.title}
                  </h3>
                  <p className="mt-2.5 text-sm leading-6 text-muted-foreground">
                    {item.copy}
                  </p>
                  <p className="mt-5 font-mono text-[11px] text-primary">
                    {item.note}
                  </p>
                </article>
              ))}
            </div>
          </div>
        </section>

        {/* ------------------------------------------------------------ */}
        {/* Final CTA                                                     */}
        {/* ------------------------------------------------------------ */}
        <div className="landing-surface text-foreground">
          <div className="mx-auto w-full max-w-[1240px] px-5 py-20 sm:px-8 sm:py-24">
            <div className="grid gap-10 lg:grid-cols-[1.1fr_0.9fr] lg:items-end">
              <div>
                <p className="font-mono text-xs font-medium text-muted-foreground">
                  {program?.phase === "ACTIVE"
                    ? `Day ${program.day_number} of ${program.total_days} · ${todayLabel ?? "Today"}`
                    : program?.phase === "AFTER_END"
                      ? `${program.total_days} days complete`
                      : program?.phase === "BEFORE_START" && todayLabel
                        ? `${todayLabel} · The year starts in ${program.days_until_start} ${program.days_until_start === 1 ? "day" : "days"}`
                        : (todayLabel ?? "A fresh plan, every year")}
                </p>
                <h2 className="mt-4 font-display text-5xl font-bold leading-[0.94] tracking-[-0.04em] text-foreground sm:text-7xl">
                  {closingTitle}
                </h2>
                <p className="mt-5 max-w-xl text-base leading-7 text-muted-foreground sm:text-lg sm:leading-8">
                  {program?.phase === "AFTER_END"
                    ? "Review your completed sessions, revisit your whiteboards, and see how far you came."
                    : program?.phase === "BEFORE_START"
                      ? "Explore the plan and get ready for your first two sessions. Five minutes at a time is how a year gets built."
                      : "Open CS Grind, see today's two sessions, and keep showing up. Five minutes at a time is how a year gets built."}
                </p>
                <div className="mt-8 flex flex-wrap items-center gap-3">
                  <Link
                    href={primaryHref}
                    className="inline-flex h-12 items-center gap-2 rounded-xl bg-primary px-6 text-base font-semibold text-primary-foreground transition hover:-translate-y-0.5 hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    {primaryLabel} <ArrowRight className="size-4" aria-hidden />
                  </Link>
                  {!user && (
                    <Link
                      href="/register"
                      className="inline-flex h-12 items-center rounded-xl border border-border bg-muted/60 px-6 text-base font-medium text-foreground transition hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                    >
                      Create your account
                    </Link>
                  )}
                </div>
              </div>

              <figure className="rounded-[24px] border border-border bg-card/95 p-6 backdrop-blur-sm">
                <div className="flex items-center gap-2.5">
                  <span className="flex size-8 items-center justify-center rounded-lg bg-mauve text-ink">
                    <QuoteIcon className="size-3.5" aria-hidden />
                  </span>
                  <figcaption className="font-mono text-[11px] text-muted-foreground">
                    {todayLabel ? `Today · ${todayLabel}` : "Today in IST"}
                  </figcaption>
                </div>
                <blockquote className="mt-4 font-display text-2xl leading-snug tracking-tight text-foreground">
                  “
                  {quote?.text ??
                    "Keep showing up. The reps will speak for themselves."}
                  ”
                </blockquote>
                {quote?.author && (
                  <p className="mt-3 font-mono text-[11px] text-muted-foreground">
                    — {quote.author}
                  </p>
                )}
              </figure>
            </div>
          </div>
        </div>
      </main>

      <footer
        className="border-t border-border bg-card"
        aria-label="Site footer"
      >
        <div className="mx-auto w-full max-w-[1240px] px-5 py-8 sm:px-8 sm:py-10">
          <div className="flex flex-col gap-7 md:flex-row md:items-start md:justify-between md:gap-10">
            <div className="max-w-sm space-y-4">
              <Brand />
              <p className="text-sm leading-6 text-muted-foreground">
                Every Day. One Goal. Keep Grinding.
              </p>
            </div>
            <nav
              aria-label="Footer navigation"
              className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm font-medium"
            >
              <a
                href="#route"
                className="inline-flex min-h-11 items-center rounded-sm text-muted-foreground transition-colors hover:text-foreground"
              >
                The roadmap
              </a>
              <a
                href="#toolkit"
                className="inline-flex min-h-11 items-center rounded-sm text-muted-foreground transition-colors hover:text-foreground"
              >
                Toolkit
              </a>
              <Link
                href={user ? "/dashboard" : "/login"}
                className="inline-flex min-h-11 items-center rounded-sm text-primary transition-colors hover:text-foreground"
              >
                {user ? "Open dashboard" : "Sign in"}
              </Link>
            </nav>
          </div>
          <div className="mt-7 flex flex-col gap-3 border-t border-border pt-5 text-xs leading-5 text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
            <p>
              January 1 — December 31 · All dates and reminders use Asia/Kolkata
              (IST).
            </p>
            <a
              href="#top"
              className="inline-flex min-h-11 shrink-0 items-center gap-1.5 self-end rounded-sm font-medium text-foreground hover:text-primary sm:self-auto"
            >
              Back to top{" "}
              <ArrowUpRight className="size-3.5 -rotate-45" aria-hidden />
            </a>
          </div>
        </div>
      </footer>
    </div>
  );
}
