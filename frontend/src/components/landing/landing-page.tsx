"use client";

import Link from "next/link";
import {
  ArrowRight,
  BellRing,
  Check,
  ChevronDown,
  Code2,
  ListRestart,
  PenLine,
  Route,
  TrendingUp,
} from "lucide-react";
import { useAuth } from "@/components/auth/auth-provider";
import { Brand } from "@/components/brand";
import { ThemeToggle } from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";

const features = [
  {
    icon: PenLine,
    title: "A whiteboard for your ideas",
    description:
      "Draw a linked list, trace an algorithm, or sketch a system. Save your boards and return to your thinking later.",
  },
  {
    icon: TrendingUp,
    title: "Progress you can look back on",
    description:
      "See completed days on your activity calendar and follow your streak. A day counts when both learning tracks are done.",
  },
  {
    icon: ListRestart,
    title: "Space to review and catch up",
    description:
      "Look back at your week, revisit missed sessions, and write a reflection on what clicked and what needs more practice.",
  },
  {
    icon: BellRing,
    title: "An optional evening nudge",
    description:
      "Enable email reminders for 8:30 PM IST when your day is unfinished. Turn them on or off in your settings.",
  },
];

const steps = [
  {
    title: "Open your daily plan",
    description:
      "Your dashboard brings together a DSA task and a Core CS topic, with learning objectives and resources to get started.",
  },
  {
    title: "Work through the ideas",
    description:
      "Read, write code, and try the exercises. Use a whiteboard when drawing your approach makes it easier to understand.",
  },
  {
    title: "Mark your work and reflect",
    description:
      "Complete both tracks to finish the day. Come back for your next session, and use the weekly review to see what needs another look.",
  },
];

const questions = [
  {
    question: "How does the yearly plan work?",
    answer:
      "The roadmap follows the calendar year, from January 1 to December 31. Your dashboard shows the current day's work, and the roadmap lets you browse the full schedule. Before the year begins, you can preview the first day.",
  },
  {
    question: "How much time should I set aside?",
    answer:
      "Each day's tasks include estimated study times where available. Check both tracks before you start and make room for reading, coding, and reviewing. Some topics will need more practice than others.",
  },
  {
    question: "What happens if I miss a day?",
    answer:
      "Use the weekly review to find missed sessions, revisit their resources, and record catch-up work. Daily completion and streaks follow the current day in Indian Standard Time (IST); catching up does not backdate a streak.",
  },
];

export function LandingPage() {
  const { user } = useAuth();
  const primaryHref = user ? "/dashboard" : "/register";
  const primaryLabel = user ? "Open your dashboard" : "Start learning";

  return (
    <div className="flex min-h-dvh flex-col bg-background text-foreground">
      <a
        href="#main-content"
        className="sr-only fixed top-3 left-3 z-50 rounded-lg bg-card px-4 py-3 focus:not-sr-only"
      >
        Skip to content
      </a>

      <header className="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-5 py-6 sm:px-8">
        <Brand />
        <nav
          aria-label="Main navigation"
          className="flex items-center gap-2 sm:gap-5"
        >
          <a
            href="#learning-tracks"
            className="hidden min-h-11 items-center rounded-lg px-2 text-sm text-muted-foreground hover:text-foreground md:inline-flex"
          >
            What you’ll learn
          </a>
          <a
            href="#how-it-works"
            className="hidden min-h-11 items-center rounded-lg px-2 text-sm text-muted-foreground hover:text-foreground md:inline-flex"
          >
            How it works
          </a>
          <a
            href="#questions"
            className="hidden min-h-11 items-center rounded-lg px-2 text-sm text-muted-foreground hover:text-foreground md:inline-flex"
          >
            Questions
          </a>
          <ThemeToggle />
          <Link
            href={user ? "/dashboard" : "/login"}
            className="inline-flex min-h-11 items-center rounded-lg px-3 text-sm font-medium text-foreground transition-colors hover:bg-secondary"
          >
            {user ? "Dashboard" : "Log in"}
          </Link>
        </nav>
      </header>

      <main
        id="main-content"
        className="mx-auto w-full max-w-6xl flex-1 px-5 sm:px-8"
      >
        <section
          aria-labelledby="hero-heading"
          className="grid items-center gap-12 pt-12 pb-16 sm:pt-20 sm:pb-20 lg:grid-cols-[1.15fr_1fr] lg:gap-16 lg:pt-24 lg:pb-24"
        >
          <div>
            <p className="mb-5 inline-flex items-center gap-2 text-sm font-medium text-primary">
              <Code2 className="size-4" aria-hidden />A little progress, every
              day
            </p>
            <h1
              id="hero-heading"
              className="max-w-xl font-display text-5xl leading-[1.06] font-semibold tracking-[-0.045em] sm:text-6xl lg:text-[4.5rem]"
            >
              Your next step in code. Planned.
            </h1>
            <p className="mt-6 max-w-md text-base leading-7 text-muted-foreground sm:text-lg sm:leading-8">
              Spend less time deciding what to study. Follow a daily plan,
              practice your skills, and build a coding habit that lasts.
            </p>
            <div className="mt-8 flex flex-wrap items-center gap-x-5 gap-y-3">
              <Button asChild className="h-12 rounded-xl px-6 text-base">
                <Link href={primaryHref}>
                  {primaryLabel}
                  <ArrowRight className="size-4" aria-hidden />
                </Link>
              </Button>
              <a
                href="#daily-plan"
                className="inline-flex min-h-11 items-center rounded-lg text-sm font-medium text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"
              >
                See a sample day
              </a>
            </div>
            <p className="mt-4 text-sm text-muted-foreground">
              Two learning tracks. One clear plan.
            </p>
          </div>

          <section
            id="daily-plan"
            aria-labelledby="sample-heading"
            className="scroll-mt-8 rounded-3xl border border-border bg-card p-5 shadow-[0_16px_48px_-24px_rgba(114,9,183,0.22)] sm:p-7"
          >
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-5">
              <h2
                id="sample-heading"
                className="font-display text-2xl font-semibold tracking-tight"
              >
                A day on CS Grind
              </h2>
              <span className="rounded-full bg-secondary px-3 py-1 text-xs font-medium text-muted-foreground">
                Sample plan
              </span>
            </div>
            <ol className="divide-y divide-border">
              <li className="flex items-start gap-4 py-6">
                <span className="mt-1 flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground">
                  <Check className="size-4" aria-hidden />
                  <span className="sr-only">Example completed task:</span>
                </span>
                <div>
                  <p className="text-xs font-medium text-primary">
                    DSA practice
                  </p>
                  <h3 className="mt-1.5 text-lg font-semibold tracking-tight">
                    Get comfortable with arrays
                  </h3>
                  <p className="mt-1.5 text-sm leading-6 text-muted-foreground">
                    Learn the pattern. Solve a problem. Explain your approach.
                  </p>
                </div>
              </li>
              <li className="flex items-start gap-4 py-6">
                <span className="mt-1 flex size-7 shrink-0 items-center justify-center rounded-full border border-border bg-background">
                  <span
                    className="size-2 rounded-full bg-muted-foreground"
                    aria-hidden
                  />
                  <span className="sr-only">Example upcoming task:</span>
                </span>
                <div>
                  <p className="text-xs font-medium text-muted-foreground">
                    Core CS
                  </p>
                  <h3 className="mt-1.5 text-lg font-semibold tracking-tight">
                    Understand how Java works
                  </h3>
                  <p className="mt-1.5 text-sm leading-6 text-muted-foreground">
                    Explore a concept, try it out, and capture what you learned.
                  </p>
                </div>
              </li>
            </ol>
            <div className="flex items-center gap-3 rounded-xl bg-accent px-4 py-3.5 text-sm text-accent-foreground">
              <Code2 className="size-5 shrink-0 text-primary" aria-hidden />
              <p>Learn it. Practice it. Pick up here tomorrow.</p>
            </div>
          </section>
        </section>

        <section
          id="learning-tracks"
          aria-labelledby="tracks-heading"
          className="scroll-mt-8 border-t border-border py-16 sm:py-24"
        >
          <div className="max-w-2xl">
            <h2
              id="tracks-heading"
              className="font-display text-3xl font-semibold tracking-tight sm:text-4xl"
            >
              Practice solving problems. Learn to build things.
            </h2>
            <p className="mt-5 max-w-xl text-base leading-7 text-muted-foreground">
              Two tracks run alongside each other, so you develop your
              problem-solving skills and your understanding of real software
              together.
            </p>
          </div>
          <div className="mt-10 grid gap-6 lg:mt-12 lg:grid-cols-2 lg:gap-8">
            <article className="flex flex-col rounded-3xl border border-border bg-card p-6 sm:p-9">
              <Code2 className="size-6 text-primary" aria-hidden />
              <h3 className="mt-6 font-display text-2xl font-semibold tracking-tight">
                Data structures & algorithms
              </h3>
              <p className="mt-4 text-base leading-7 text-muted-foreground">
                Understand why a solution works, choose the right data
                structure, and get comfortable explaining the tradeoffs.
              </p>
              <ul className="mt-8 space-y-4 text-sm leading-6">
                {[
                  "Start with arrays, strings, and the basics of complexity.",
                  "Work through trees, graphs, and common problem patterns.",
                  "Build toward dynamic programming and interview practice.",
                ].map((item) => (
                  <li key={item} className="flex items-start gap-3">
                    <Check
                      className="mt-1 size-4 shrink-0 text-primary"
                      aria-hidden
                    />
                    <span>{item}</span>
                  </li>
                ))}
              </ul>
              <p className="mt-8 border-t border-border pt-5 text-sm text-muted-foreground">
                Your daily practice in thinking through a problem.
              </p>
            </article>
            <article className="flex flex-col rounded-3xl border border-border bg-accent/30 p-6 sm:p-9">
              <Route className="size-6 text-primary" aria-hidden />
              <h3 className="mt-6 font-display text-2xl font-semibold tracking-tight">
                Software engineering & AI
              </h3>
              <p className="mt-4 text-base leading-7 text-muted-foreground">
                Follow a path from programming foundations to building
                applications, designing systems, and working with AI agents.
              </p>
              <ul className="mt-8 space-y-4 text-sm leading-6">
                {[
                  "Learn Java, databases, networking, and backend development.",
                  "Explore frontend development, deployment, and system design.",
                  "Build with language models, AI agents, and hands-on projects.",
                ].map((item) => (
                  <li key={item} className="flex items-start gap-3">
                    <Check
                      className="mt-1 size-4 shrink-0 text-primary"
                      aria-hidden
                    />
                    <span>{item}</span>
                  </li>
                ))}
              </ul>
              <p className="mt-8 border-t border-border pt-5 text-sm text-muted-foreground">
                Your daily step toward understanding the whole application.
              </p>
            </article>
          </div>
        </section>

        <section
          id="how-it-works"
          aria-labelledby="routine-heading"
          className="scroll-mt-8 border-t border-border py-16 sm:py-24"
        >
          <div className="max-w-xl">
            <h2
              id="routine-heading"
              className="font-display text-3xl font-semibold tracking-tight sm:text-4xl"
            >
              A routine you can come back to.
            </h2>
            <p className="mt-5 text-base leading-7 text-muted-foreground">
              You bring the focus. Your plan gives you a place to start and a
              way to keep track of the work.
            </p>
          </div>
          <ol className="mt-10 grid gap-10 sm:mt-12 md:grid-cols-3 md:gap-10">
            {steps.map((step, index) => (
              <li key={step.title}>
                <span
                  className="flex size-10 items-center justify-center rounded-full border border-border bg-card text-sm font-semibold text-primary"
                  aria-hidden
                >
                  {index + 1}
                </span>
                <h3 className="mt-5 text-lg font-semibold tracking-tight">
                  {step.title}
                </h3>
                <p className="mt-3 max-w-sm text-sm leading-7 text-muted-foreground">
                  {step.description}
                </p>
              </li>
            ))}
          </ol>
        </section>

        <section
          aria-labelledby="tools-heading"
          className="grid gap-10 border-t border-border py-16 sm:py-24 lg:grid-cols-[0.8fr_1.2fr] lg:gap-20"
        >
          <div className="max-w-md">
            <h2
              id="tools-heading"
              className="font-display text-3xl font-semibold tracking-tight sm:text-4xl"
            >
              More than a list of topics.
            </h2>
            <p className="mt-5 text-base leading-7 text-muted-foreground">
              Keep your practice, sketches, and reflections in one place. These
              tools support the work you do each day.
            </p>
          </div>
          <div className="grid gap-x-10 gap-y-10 sm:grid-cols-2 sm:gap-y-12">
            {features.map(({ icon: Icon, title, description }) => (
              <div key={title}>
                <Icon className="mb-5 size-5 text-primary" aria-hidden />
                <h3 className="text-base font-semibold tracking-tight">
                  {title}
                </h3>
                <p className="mt-3 max-w-sm text-sm leading-7 text-muted-foreground">
                  {description}
                </p>
              </div>
            ))}
          </div>
        </section>

        <section
          id="questions"
          aria-labelledby="questions-heading"
          className="grid scroll-mt-8 gap-8 border-t border-border py-16 sm:py-24 lg:grid-cols-[0.8fr_1.2fr] lg:gap-20"
        >
          <div>
            <h2
              id="questions-heading"
              className="font-display text-3xl font-semibold tracking-tight sm:text-4xl"
            >
              Before you get started.
            </h2>
            <p className="mt-5 max-w-sm text-base leading-7 text-muted-foreground">
              A few useful things to know about studying with CS Grind.
            </p>
          </div>
          <div className="divide-y divide-border border-y border-border">
            {questions.map(({ question, answer }) => (
              <details key={question} className="group py-1">
                <summary className="flex min-h-16 cursor-pointer list-none items-center justify-between gap-6 rounded-md py-5 text-base font-medium focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring [&::-webkit-details-marker]:hidden">
                  {question}
                  <ChevronDown
                    className="size-4 shrink-0 text-muted-foreground transition-transform group-open:rotate-180"
                    aria-hidden
                  />
                </summary>
                <p className="max-w-xl pb-6 pr-6 text-sm leading-7 text-muted-foreground">
                  {answer}
                </p>
              </details>
            ))}
          </div>
        </section>

        <section
          aria-labelledby="start-heading"
          className="mb-12 flex flex-col items-start justify-between gap-8 rounded-3xl bg-accent px-6 py-10 sm:mb-16 sm:p-12 md:flex-row md:items-center"
        >
          <div className="max-w-lg">
            <h2
              id="start-heading"
              className="font-display text-3xl font-semibold tracking-tight sm:text-4xl"
            >
              Give your next study session a plan.
            </h2>
            <p className="mt-4 text-base leading-7 text-muted-foreground">
              {user
                ? "Open your dashboard to continue your practice, or explore what is coming up on your roadmap."
                : "Create your account and take a look at the roadmap. Your next step starts there."}
            </p>
          </div>
          <Button asChild className="h-12 rounded-xl px-6 text-base">
            <Link href={primaryHref}>
              {primaryLabel}
              <ArrowRight className="size-4" aria-hidden />
            </Link>
          </Button>
        </section>
      </main>

      <footer className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-3 border-t border-border px-5 py-6 text-xs text-muted-foreground sm:px-8">
        <p>CS Grind Year</p>
        <p>Your space to learn, practice, and keep going.</p>
      </footer>
    </div>
  );
}
