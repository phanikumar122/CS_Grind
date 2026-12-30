"use client";

import { useMemo } from "react";
import type { CalendarDay } from "@/lib/types";
import { cn } from "@/lib/utils";

const CELL_PX = 12;
const GAP_PX = 3;
const COLUMN_PX = CELL_PX + GAP_PX;

const MONTH_LABELS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

type HeatLevel = "empty" | "partial" | "full" | "future" | "none";

interface HeatCell {
  date: string | null;
  day: CalendarDay | null;
}

function toDateString(date: Date): string {
  return date.toISOString().slice(0, 10);
}

function buildWeeks(days: CalendarDay[], year: number): HeatCell[][] {
  const byDate = new Map(days.map((day) => [day.date, day]));
  const first = new Date(Date.UTC(year, 0, 1));
  const last = new Date(Date.UTC(year, 11, 31));

  // Grid starts on the Monday on or before January 1.
  const cursor = new Date(first);
  cursor.setUTCDate(cursor.getUTCDate() - ((first.getUTCDay() + 6) % 7));

  const weeks: HeatCell[][] = [];
  while (cursor <= last) {
    const week: HeatCell[] = [];
    for (let i = 0; i < 7; i++) {
      if (cursor.getUTCFullYear() === year) {
        const date = toDateString(cursor);
        week.push({ date, day: byDate.get(date) ?? null });
      } else {
        week.push({ date: null, day: null });
      }
      cursor.setUTCDate(cursor.getUTCDate() + 1);
    }
    weeks.push(week);
  }
  return weeks;
}

function cellLevel(day: CalendarDay | null): HeatLevel {
  if (!day) return "none";
  if (day.day_completed) return "full";
  if (day.dsa_completed || day.core_completed) return "partial";
  if (day.is_future) return "future";
  return "empty";
}

function cellLabel(day: CalendarDay | null): string {
  if (!day) return "";
  const state = day.day_completed
    ? "Both tasks completed"
    : day.dsa_completed
      ? "DSA completed, Core pending"
      : day.core_completed
        ? "Core CS completed, DSA pending"
        : day.is_future
          ? "Upcoming"
          : "Not completed";
  return `Day ${day.day_number}, ${day.date}: ${state}${day.is_today ? " (today)" : ""}`;
}

const levelClass: Record<HeatLevel, string> = {
  empty: "bg-heat-empty",
  partial: "bg-heat-partial",
  full: "bg-heat-full",
  future: "border border-border/80 bg-transparent",
  none: "bg-transparent",
};

export function StreakHeatmap({
  days,
  year,
  compact = false,
  windowWeeks,
}: {
  days: CalendarDay[];
  year: number;
  compact?: boolean;
  /** When set, only this many weeks ending at today's week are shown. */
  windowWeeks?: number;
}) {
  const allWeeks = useMemo(() => buildWeeks(days, year), [days, year]);

  const weeks = useMemo(() => {
    if (!windowWeeks || windowWeeks >= allWeeks.length) return allWeeks;
    let anchor = allWeeks.findIndex((week) =>
      week.some((cell) => cell.day?.is_today),
    );
    if (anchor === -1) {
      // Before the year starts, anchor at week one; after it ends, at the final week.
      let lastReached = -1;
      allWeeks.forEach((week, index) => {
        if (week.some((cell) => cell.day && !cell.day.is_future))
          lastReached = index;
      });
      anchor = lastReached === -1 ? 0 : lastReached;
    }
    const start = Math.max(0, anchor - windowWeeks + 1);
    return allWeeks.slice(start, anchor + 1);
  }, [allWeeks, windowWeeks]);

  const monthLabels = useMemo(() => {
    if (compact) return [];
    const labels: Array<{ index: number; label: string }> = [];
    let previous = -1;
    weeks.forEach((week, index) => {
      const firstInYear = week.find((cell) => cell.date);
      if (!firstInYear?.date) return;
      const month = Number(firstInYear.date.slice(5, 7)) - 1;
      if (month !== previous) {
        labels.push({ index, label: MONTH_LABELS[month] });
        previous = month;
      }
    });
    return labels;
  }, [weeks, compact]);

  const sizeClass = compact ? "size-2" : "size-3";
  const gapClass = compact ? "gap-[2px]" : "gap-[3px]";

  return (
    <div
      tabIndex={compact ? undefined : 0}
      role={compact ? undefined : "region"}
      aria-label={
        compact
          ? undefined
          : `${year} activity calendar; scroll to view all months`
      }
      className={cn(
        compact ? "overflow-hidden" : "overflow-x-auto pb-1",
        "[scrollbar-width:thin]",
      )}
    >
      <div
        className={cn("inline-flex min-w-max", compact ? "gap-0" : "gap-2.5")}
      >
        {!compact && (
          <div className="mt-5 flex flex-col gap-[3px]" aria-hidden>
            {["Mon", "", "Wed", "", "Fri", "", ""].map((label, index) => (
              <span
                key={index}
                className="flex h-3 items-center text-[10px] leading-none text-muted-foreground"
              >
                {label}
              </span>
            ))}
          </div>
        )}

        <div>
          {!compact && (
            <div
              className="relative mb-1 h-4"
              style={{ width: weeks.length * COLUMN_PX - GAP_PX }}
              aria-hidden
            >
              {monthLabels.map((item) => (
                <span
                  key={`${item.label}-${item.index}`}
                  className="absolute top-0 text-[10px] leading-none text-muted-foreground"
                  style={{ left: item.index * COLUMN_PX }}
                >
                  {item.label}
                </span>
              ))}
            </div>
          )}

          <div
            className={cn("flex", gapClass)}
            role="group"
            aria-label={`${year} activity heatmap`}
          >
            {weeks.map((week, weekIndex) => (
              <div key={weekIndex} className={cn("flex flex-col", gapClass)}>
                {week.map((cell, dayIndex) => {
                  if (!cell.date) {
                    return (
                      <span key={dayIndex} className={sizeClass} aria-hidden />
                    );
                  }
                  const level = cellLevel(cell.day);
                  const label = cellLabel(cell.day);
                  return (
                    <span
                      key={cell.date}
                      role={cell.day ? "img" : undefined}
                      aria-hidden={cell.day ? undefined : true}
                      aria-label={label || undefined}
                      title={label || undefined}
                      className={cn(
                        "rounded-[2px]",
                        compact ? "size-2" : "size-3",
                        levelClass[level],
                        cell.day?.is_today &&
                          "ring-2 ring-ring ring-offset-1 ring-offset-card",
                      )}
                    />
                  );
                })}
              </div>
            ))}
          </div>
        </div>
      </div>

      {!compact && (
        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 text-[11px] text-muted-foreground">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5">
            <span className="inline-flex items-center gap-1.5">
              <span
                className="size-3 rounded-[2px] border border-border/80"
                aria-hidden
              />
              Upcoming
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span
                className="size-3 rounded-[2px] bg-heat-empty"
                aria-hidden
              />
              No tasks
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span
                className="size-3 rounded-[2px] bg-heat-partial"
                aria-hidden
              />
              One task
            </span>
            <span className="inline-flex items-center gap-1.5">
              <span className="size-3 rounded-[2px] bg-heat-full" aria-hidden />
              Both tasks
            </span>
          </div>
          <span className="font-mono text-[10px] tracking-wide text-muted-foreground">
            Mon → Sun · {year}
          </span>
        </div>
      )}
    </div>
  );
}
