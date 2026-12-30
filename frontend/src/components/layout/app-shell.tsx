"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  CalendarCheck2,
  Flame,
  LayoutDashboard,
  ListTodo,
  ListRestart,
  LogOut,
  PenLine,
  Route,
  Settings,
  TrendingUp,
} from "lucide-react";
import { Brand } from "@/components/brand";
import { ThemeToggle } from "@/components/theme-toggle";
import { useAuth } from "@/components/auth/auth-provider";
import { Button } from "@/components/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { initials } from "@/lib/format";
import { cn } from "@/lib/utils";
import { ApiError } from "@/lib/api";
import { toast } from "sonner";
import { LaunchCountdown } from "@/components/dashboard/launch-countdown";

const navItems = [
  {
    href: "/dashboard",
    label: "Today",
    mobileLabel: "Today",
    icon: LayoutDashboard,
  },
  { href: "/roadmap", label: "Roadmap", mobileLabel: "Roadmap", icon: Route },
  {
    href: "/progress",
    label: "Progress",
    mobileLabel: "Progress",
    icon: TrendingUp,
  },
  {
    href: "/whiteboards",
    label: "Whiteboard",
    mobileLabel: "Whiteboard",
    icon: PenLine,
  },
  { href: "/todo", label: "To-Do", mobileLabel: "To-Do", icon: ListTodo },
  {
    href: "/review",
    label: "Review",
    mobileLabel: "Review",
    icon: ListRestart,
  },
  {
    href: "/settings",
    label: "Settings",
    mobileLabel: "Settings",
    icon: Settings,
  },
];

function isActive(pathname: string, href: string): boolean {
  if (href === "/whiteboards") {
    return pathname === "/whiteboards" || pathname.startsWith("/whiteboards/");
  }
  return pathname === href || pathname.startsWith(`${href}/`);
}

export function AppShell({
  children,
  launchServerNow,
}: {
  children: React.ReactNode;
  launchServerNow: number | null;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, loading, error, refresh, logout } = useAuth();
  const loggingOutRef = useRef(false);
  const [loggingOut, setLoggingOut] = useState(false);
  const [retryingSession, setRetryingSession] = useState(false);
  const launchLocked = launchServerNow !== null;

  useEffect(() => {
    if (user && launchLocked && pathname !== "/dashboard") {
      router.replace("/dashboard");
    }
  }, [user, launchLocked, pathname, router]);

  useEffect(() => {
    if (!loading && !user && !error && !loggingOutRef.current) {
      const next =
        pathname && pathname !== "/"
          ? `?next=${encodeURIComponent(pathname)}`
          : "";
      router.replace(`/login${next}`);
    }
  }, [loading, user, error, pathname, router]);

  async function handleLogout() {
    if (loggingOutRef.current) return;
    loggingOutRef.current = true;
    setLoggingOut(true);
    try {
      await logout();
      router.replace("/login");
    } catch (error) {
      loggingOutRef.current = false;
      setLoggingOut(false);
      toast.error(
        error instanceof ApiError
          ? error.message
          : "Could not log out. Please try again.",
      );
    }
  }

  if (!loading && !user && error) {
    return (
      <main className="flex min-h-dvh flex-col items-center justify-center gap-4 bg-background px-6 text-center">
        <ThemeToggle />
        <h1 className="text-xl font-semibold">
          Couldn&apos;t load your session
        </h1>
        <p role="alert" className="max-w-md text-sm text-muted-foreground">
          {error}
        </p>
        <Button
          type="button"
          disabled={retryingSession}
          onClick={() => {
            setRetryingSession(true);
            void refresh()
              .catch(() => {})
              .finally(() => setRetryingSession(false));
          }}
        >
          {retryingSession ? "Trying again…" : "Try again"}
        </Button>
      </main>
    );
  }

  if (loading || !user) {
    return (
      <div className="flex min-h-dvh flex-col items-center justify-center bg-background px-6 text-center">
        <span className="flex size-12 items-center justify-center rounded-xl bg-primary text-primary-foreground">
          <Flame className="size-6 animate-pulse" aria-hidden />
        </span>
        <p className="mt-5 text-sm font-medium text-muted-foreground">
          {loading ? "Loading your grind…" : "Taking you to sign in…"}
        </p>
      </div>
    );
  }

  const isEditor =
    pathname.startsWith("/whiteboards/") && pathname !== "/whiteboards";

  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <header className="sticky top-0 z-40 border-b border-border/80 bg-background/85 backdrop-blur-xl">
        <div className="mx-auto flex h-16 w-full max-w-7xl items-center justify-between gap-4 px-4 sm:px-6">
          <div className="flex items-center gap-4">
            <Brand href="/dashboard" />
            {!launchLocked && !isEditor && (
              <nav
                className="hidden items-center gap-1 lg:flex"
                aria-label="Primary"
              >
                {navItems.map((item) => {
                  const active = isActive(pathname, item.href);
                  return (
                    <Link
                      key={item.href}
                      href={item.href}
                      aria-current={active ? "page" : undefined}
                      className={cn(
                        "inline-flex items-center gap-1.5 rounded-full px-2.5 py-2 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
                        active
                          ? "bg-primary text-primary-foreground"
                          : "text-muted-foreground hover:bg-secondary hover:text-foreground",
                      )}
                    >
                      <item.icon className="size-4" aria-hidden />
                      {item.label}
                    </Link>
                  );
                })}
              </nav>
            )}
          </div>

          <div className="flex items-center gap-2.5">
            <ThemeToggle />
            <div className="hidden text-right 2xl:block">
              <p className="max-w-[12rem] truncate text-sm font-medium leading-tight text-foreground">
                {user.display_name}
              </p>
              <p className="text-[11px] leading-tight text-muted-foreground">
                {user.role === "ADMIN"
                  ? "Administrator"
                  : "Grinding since day one"}
              </p>
            </div>
            <span
              className="flex size-9 items-center justify-center rounded-full border border-border bg-muted text-xs font-semibold text-foreground"
              aria-hidden
            >
              {initials(user.display_name)}
            </span>
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="Log out"
                  disabled={loggingOut}
                  onClick={handleLogout}
                  className="rounded-full text-muted-foreground hover:text-foreground"
                >
                  <LogOut className="size-4" aria-hidden />
                </Button>
              </TooltipTrigger>
              <TooltipContent>Log out</TooltipContent>
            </Tooltip>
          </div>
        </div>
      </header>

      <main
        className={cn(
          "flex-1",
          launchLocked
            ? "mx-auto w-full max-w-6xl px-4 sm:px-6"
            : isEditor
              ? ""
              : "mx-auto w-full max-w-6xl px-4 py-6 pb-28 sm:px-6 sm:pt-8 sm:pb-28 lg:pb-12",
        )}
      >
        {!launchLocked && user && !user.email_verified && !isEditor && (
          <p className="mb-5 rounded-xl border border-border bg-muted/40 px-4 py-3 text-sm leading-6">
            Confirm your email address.{" "}
            <Link
              href="/settings"
              className="font-medium text-primary underline underline-offset-4"
            >
              Manage email verification
            </Link>
          </p>
        )}
        {launchServerNow !== null ? (
          <LaunchCountdown key={launchServerNow} serverNow={launchServerNow} />
        ) : (
          children
        )}
      </main>

      {!launchLocked && !isEditor && (
        <nav
          className="fixed inset-x-0 bottom-0 z-40 border-t border-border bg-card/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden"
          aria-label="Mobile navigation"
        >
          <div className="grid grid-cols-7">
            {navItems.map((item) => {
              const active = isActive(pathname, item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "flex min-w-0 flex-col items-center gap-1 px-0.5 py-3 text-[9px] font-medium transition-colors focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring min-[375px]:text-[10px] sm:text-xs",
                    active
                      ? "text-primary"
                      : "text-muted-foreground hover:text-foreground",
                  )}
                >
                  <item.icon className="size-5" aria-hidden />
                  {item.mobileLabel}
                </Link>
              );
            })}
          </div>
        </nav>
      )}

      {!launchLocked && !isEditor && (
        <footer className="hidden border-t border-border/70 py-5 md:block">
          <div className="mx-auto flex w-full max-w-6xl items-center justify-between px-6 text-xs text-muted-foreground">
            <span className="inline-flex items-center gap-1.5">
              <CalendarCheck2 className="size-3.5" aria-hidden /> January 1 →
              December 31 · Asia/Kolkata
            </span>
            <span>Every Day. One Goal. Keep Grinding.</span>
          </div>
        </footer>
      )}
    </div>
  );
}
