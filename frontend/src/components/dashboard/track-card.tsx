"use client";

import {
  Check,
  CheckCircle2,
  Circle,
  Clock3,
  Code2,
  Cpu,
  Loader2,
  Target,
  Undo2,
  type LucideIcon,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { ResourceLinks } from "@/components/resources/resource-links";
import { Button } from "@/components/ui/button";
import { difficultyLabel, formatTimestamp, trackLabel } from "@/lib/format";
import type { Phase, TrackCode, TrackDay } from "@/lib/types";
import { cn } from "@/lib/utils";

interface Theme {
  icon: LucideIcon;
  iconClass: string;
  softClass: string;
  textClass: string;
  completeButton: string;
  badgeClass: string;
}

const themes: Record<TrackCode, Theme> = {
  DSA: {
    icon: Code2,
    iconClass: "bg-primary text-primary-foreground",
    softClass: "bg-gradient-to-b from-muted/70 to-transparent",
    textClass: "text-muted-foreground",
    completeButton:
      "border-border bg-background text-foreground hover:bg-secondary",
    badgeClass: "border-border bg-background text-muted-foreground",
  },
  CORE_CS: {
    icon: Cpu,
    iconClass: "bg-mauve text-ink",
    softClass: "bg-gradient-to-b from-muted/70 to-transparent",
    textClass: "text-muted-foreground",
    completeButton:
      "border-border bg-background text-foreground hover:bg-secondary",
    badgeClass: "border-border bg-background text-muted-foreground",
  },
};

export function TrackCard({
  trackDay,
  completed,
  completedAt,
  canComplete,
  phase,
  pending,
  onToggle,
}: {
  trackDay: TrackDay;
  completed: boolean;
  completedAt: string | null;
  canComplete: boolean;
  phase: Phase;
  pending: boolean;
  onToggle: () => void;
}) {
  const theme = themes[trackDay.track];
  const Icon = theme.icon;
  const label = trackLabel(trackDay.track);
  const schedule = trackDay.schedule;
  const busyOther = pending;

  return (
    <article
      className={cn(
        "relative overflow-hidden rounded-2xl border bg-card p-5 shadow-sm transition-colors sm:p-6",
        completed ? "border-primary/40" : "border-border",
      )}
      aria-labelledby={`track-${trackDay.track}-title`}
    >
      <div
        className={cn(
          "pointer-events-none absolute inset-x-0 top-0 h-24",
          theme.softClass,
        )}
        aria-hidden
      />
      <div className="relative">
        <div className="flex items-start justify-between gap-4">
          <div className="flex items-center gap-3">
            <span
              className={cn(
                "flex size-11 items-center justify-center rounded-2xl shadow-sm",
                theme.iconClass,
              )}
            >
              <Icon className="size-5" aria-hidden />
            </span>
            <div>
              <p
                className={cn(
                  "font-mono text-[11px] font-semibold",
                  theme.textClass,
                )}
              >
                {schedule
                  ? trackDay.track === "DSA"
                    ? schedule.subject.name
                    : `${label} / ${schedule.subject.name}`
                  : label}
              </p>
              <h2
                id={`track-${trackDay.track}-title`}
                className="mt-1 font-display text-xl font-semibold leading-[1.15] tracking-tight text-foreground sm:text-2xl"
              >
                {schedule ? schedule.subtopic.title : `Today's ${label} grind`}
              </h2>
            </div>
          </div>
          {completed && (
            <span className="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-primary/30 bg-primary/10 px-2.5 py-1 text-xs font-semibold text-primary">
              <CheckCircle2 className="size-3.5" aria-hidden /> Done
            </span>
          )}
        </div>

        {schedule ? (
          <div className="mt-5">
            <p className="font-mono text-[11px] font-medium text-muted-foreground">
              Unit: {schedule.topic.title}
            </p>

            <div className="mt-3 flex flex-wrap items-center gap-2">
              <Badge
                variant="outline"
                className={cn(
                  "rounded-full px-2.5 py-0.5 text-xs font-medium",
                  theme.badgeClass,
                )}
              >
                {difficultyLabel(schedule.difficulty)}
              </Badge>
              {schedule.estimated_minutes !== null && (
                <Badge
                  variant="outline"
                  className="rounded-full border-border bg-card px-2.5 py-0.5 text-xs font-medium text-muted-foreground"
                >
                  <Clock3 className="size-3" aria-hidden />{" "}
                  {schedule.estimated_minutes} min
                </Badge>
              )}
            </div>

            {schedule.subtopic.description && (
              <p className="mt-4 text-sm leading-6 text-muted-foreground">
                {schedule.subtopic.description}
              </p>
            )}

            {schedule.learning_objectives.length > 0 && (
              <div className="mt-5 rounded-xl border border-border/80 bg-background/60 p-4">
                <p className="flex items-center gap-2 text-xs font-semibold tracking-[0.12em] text-muted-foreground uppercase">
                  <Target className="size-3.5" aria-hidden /> By the end of this
                  session
                </p>
                <ul className="mt-3 space-y-2">
                  {schedule.learning_objectives.map((objective) => (
                    <li
                      key={objective}
                      className="flex gap-2.5 text-sm leading-6 text-foreground/90"
                    >
                      <Check
                        className={cn(
                          "mt-1 size-3.5 shrink-0",
                          theme.textClass,
                        )}
                        aria-hidden
                      />
                      <span>{objective}</span>
                    </li>
                  ))}
                </ul>
              </div>
            )}

            <ResourceLinks
              resources={trackDay.resources}
              focusIDs={trackDay.focus_resource_ids ?? []}
              label={`${label}: ${schedule.subtopic.title}`}
            />
          </div>
        ) : (
          <div className="mt-5 rounded-2xl border border-dashed border-border bg-background/60 p-4">
            <p className="text-sm leading-6 text-muted-foreground">
              Curriculum topics are not loaded yet.{" "}
              {phase === "ACTIVE"
                ? "Put in the work, log the session below, and today still counts toward your streak."
                : "Once the day is active, you can log the session below and it will count toward your streak."}{" "}
              Topics, objectives, and resources will appear here automatically
              once the curriculum is added.
            </p>
          </div>
        )}

        <div className="mt-6 flex flex-col gap-2 border-t border-border/80 pt-5 sm:flex-row sm:items-center sm:justify-between">
          <div>
            {completed && completedAt ? (
              <p className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                <CheckCircle2 className="size-3.5 text-primary" aria-hidden />
                Completed {formatTimestamp(completedAt)}
              </p>
            ) : phase === "BEFORE_START" ? (
              <p className="text-xs text-muted-foreground">
                Preview only — logging opens on January 1.
              </p>
            ) : phase === "AFTER_END" ? (
              <p className="text-xs text-muted-foreground">
                The program has ended. This day is review only.
              </p>
            ) : (
              <p className="text-xs text-muted-foreground">
                {completed
                  ? "Task complete."
                  : `Mark this when your ${label} session is done.`}
              </p>
            )}
          </div>

          {canComplete && (
            <Button
              type="button"
              onClick={onToggle}
              disabled={busyOther}
              aria-pressed={completed}
              variant={completed ? "outline" : "default"}
              className={cn(
                "h-11 rounded-full px-5 text-sm font-semibold sm:min-w-[11.5rem]",
                completed
                  ? theme.completeButton
                  : "bg-primary text-primary-foreground hover:bg-primary/90",
              )}
            >
              {busyOther ? (
                <>
                  <Loader2 className="size-4 animate-spin" aria-hidden />{" "}
                  Saving…
                </>
              ) : completed ? (
                <>
                  <Undo2 className="size-4" aria-hidden /> Undo {label}{" "}
                  completion
                </>
              ) : (
                <>
                  <Circle className="size-4" aria-hidden /> Mark {label}{" "}
                  complete
                </>
              )}
            </Button>
          )}
        </div>
      </div>
    </article>
  );
}
