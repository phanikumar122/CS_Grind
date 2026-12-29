import Link from "next/link";
import { ArrowLeft, CalendarCheck2, Flame, PenLine } from "lucide-react";
import { Brand } from "@/components/brand";
import { ThemeToggle } from "@/components/theme-toggle";

const points = [
  { icon: CalendarCheck2, text: "One DSA and one Core CS task every day" },
  { icon: Flame, text: "Streaks and a full-year activity calendar" },
  { icon: PenLine, text: "Private Excalidraw boards tied to your topics" },
];

export function AuthShell({
  title,
  subtitle,
  children,
  footer,
}: {
  title: string;
  subtitle: string;
  children: React.ReactNode;
  footer: React.ReactNode;
}) {
  return (
    <div className="grid min-h-dvh bg-background lg:grid-cols-[1.05fr_1fr]">
      <aside className="blueprint-grid relative hidden flex-col justify-between overflow-hidden bg-ink p-10 text-white lg:flex xl:p-14">
        <div className="flex items-center justify-between">
          <Brand inverted />
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 rounded-full border border-white/10 px-3.5 py-1.5 text-xs text-white/70 transition hover:bg-white/10 hover:text-white"
          >
            <ArrowLeft className="size-3.5" aria-hidden /> Back to home
          </Link>
        </div>

        <div className="max-w-lg py-10">
          <p className="font-mono text-[11px] font-medium tracking-[0.24em] text-white/50 uppercase">
            January 1 — December 31 · Every year
          </p>
          <p className="mt-6 font-display text-5xl leading-[1.03] tracking-tight text-white xl:text-6xl">
            Never waste time deciding what to study.
          </p>
          <p className="mt-5 text-lg leading-8 text-white/70">
            Open CS Grind and start grinding. One page tells you what to do
            today, tracks whether you finished it, and keeps the streak honest.
          </p>
          <ul className="mt-10 space-y-4">
            {points.map((point) => (
              <li
                key={point.text}
                className="flex items-center gap-3 text-sm text-white/70"
              >
                <span className="flex size-8 items-center justify-center rounded-lg border border-white/10 bg-white/[0.04] text-white/80">
                  <point.icon className="size-4" aria-hidden />
                </span>
                {point.text}
              </li>
            ))}
          </ul>
        </div>

        <p className="font-mono text-xs tracking-[0.18em] text-white/50 uppercase">
          Every Day. One Goal. Keep Grinding.
        </p>
      </aside>

      <main className="flex flex-col px-5 py-6 sm:px-10">
        <div className="flex items-center justify-between gap-3">
          <div className="lg:hidden">
            <Brand />
          </div>
          <div className="ml-auto flex items-center gap-3">
            <ThemeToggle />
            <Link
              href="/"
              className="text-sm font-medium text-muted-foreground hover:text-foreground"
            >
              Home
            </Link>
          </div>
        </div>

        <div className="flex flex-1 items-center justify-center py-10">
          <div className="w-full max-w-md">
            <p className="font-mono text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">
              CS Grind Year
            </p>
            <h1 className="mt-3 font-display text-4xl leading-tight tracking-tight text-foreground sm:text-5xl">
              {title}
            </h1>
            <p className="mt-3 text-sm leading-6 text-muted-foreground">
              {subtitle}
            </p>
            <div className="mt-8">{children}</div>
            <div className="mt-7 text-sm text-muted-foreground">{footer}</div>
          </div>
        </div>

        <p className="text-center text-xs text-muted-foreground lg:text-left">
          Dates, streaks, and reminders are computed in Asia/Kolkata (IST).
        </p>
      </main>
    </div>
  );
}

export function AuthFormSkeleton() {
  return (
    <div
      className="min-h-dvh bg-background"
      aria-busy="true"
      aria-label="Loading sign-in form"
    >
      <div className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-4 px-6">
        <div className="h-4 w-28 animate-pulse rounded bg-muted" />
        <div className="h-10 w-2/3 animate-pulse rounded-lg bg-muted" />
        <div className="h-11 w-full animate-pulse rounded-lg bg-muted" />
        <div className="h-11 w-full animate-pulse rounded-lg bg-muted" />
        <div className="h-11 w-full animate-pulse rounded-full bg-muted" />
      </div>
    </div>
  );
}
