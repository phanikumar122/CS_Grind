"use client";

import { useId, useMemo, useState } from "react";
import { ArrowUpRight, BookOpen, FileText, Play } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import type { Resource, RoadmapEntry } from "@/lib/types";
import { cn } from "@/lib/utils";

const kindLabels: Record<string, string> = {
  official: "Official docs",
  tutorial: "Tutorial",
  article: "Article",
  reference: "Reference",
  practice: "Practice",
  video: "YouTube",
};
const filters = [
  { value: "all", label: "All" },
  { value: "read", label: "Read" },
  { value: "video", label: "Watch" },
  { value: "practice", label: "Practice" },
] as const;

function checkDate(value?: string | null) {
  if (!value || Number.isNaN(Date.parse(value))) return null;
  return new Intl.DateTimeFormat("en-IN", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "Asia/Kolkata",
  }).format(new Date(value));
}

function source(resource: Resource) {
  if (resource.provider) return resource.provider;
  try {
    return new URL(resource.url).hostname;
  } catch {
    return "Learning resource";
  }
}

export function RoadmapResources({
  entry,
  resources,
  day,
}: {
  entry: RoadmapEntry;
  resources: Resource[];
  day: number;
}) {
  const id = useId();
  const [filter, setFilter] = useState("all");
  const [provider, setProvider] = useState("all");
  const focus = useMemo(
    () => new Set(entry.focus_resource_ids ?? []),
    [entry.focus_resource_ids],
  );
  const providers = useMemo(
    () => [...new Set(resources.map(source))].sort(),
    [resources],
  );
  const visible = useMemo(
    () =>
      resources
        .filter(
          (r) =>
            (provider === "all" || source(r) === provider) &&
            (filter === "all" ||
              (filter === "read"
                ? r.kind !== "video" && r.kind !== "practice"
                : r.kind === filter)),
        )
        .sort(
          (a, b) =>
            Number(focus.has(b.id)) - Number(focus.has(a.id)) ||
            Number(b.kind === "official") - Number(a.kind === "official"),
        ),
    [resources, focus, provider, filter],
  );
  if (!resources.length)
    return (
      <p className="mt-3 text-xs text-muted-foreground">
        Resources coming soon
      </p>
    );

  return (
    <Dialog
      onOpenChange={(open) => {
        if (open) {
          setFilter("all");
          setProvider("all");
        }
      }}
    >
      <DialogTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          className="mt-2 h-10 max-w-full justify-start gap-2 rounded-lg px-0 text-xs font-medium text-primary hover:bg-transparent hover:underline"
          aria-label={`View ${resources.length} resources for day ${day}: ${entry.subtopic_title}`}
        >
          <BookOpen className="size-3.5" aria-hidden />
          Resources
          <span className="rounded-md bg-primary/10 px-1.5 py-0.5 text-[10px] tabular-nums">
            {resources.length}
          </span>
          <ArrowUpRight className="size-3" aria-hidden />
        </Button>
      </DialogTrigger>
      <DialogContent
        className="max-h-[88dvh] overflow-y-auto overscroll-contain rounded-2xl p-5 motion-reduce:animate-none sm:max-w-xl sm:p-7"
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          document.getElementById(`${id}-title`)?.focus();
        }}
      >
        <DialogHeader className="pr-6">
          <p className="text-xs font-medium text-primary">
            Day {day} · {entry.topic_title}
          </p>
          <DialogTitle
            id={`${id}-title`}
            tabIndex={-1}
            className="font-display text-xl font-semibold leading-snug tracking-tight focus:outline-none sm:text-2xl"
          >
            {entry.subtopic_title}
          </DialogTitle>
          <DialogDescription className="text-xs leading-6">
            Choose a guide or video to get started. Links open in a new tab.
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-4">
          <div className="flex gap-1" role="group" aria-label="Resource type">
            {filters.map((item) => (
              <Button
                key={item.value}
                type="button"
                variant={filter === item.value ? "secondary" : "ghost"}
                aria-pressed={filter === item.value}
                onClick={() => setFilter(item.value)}
                className="h-10 rounded-lg px-3 text-xs"
              >
                {item.label}
              </Button>
            ))}
          </div>
          <div className="flex min-w-0 items-center gap-2">
            <label htmlFor={`${id}-source`} className="sr-only">
              Resource source
            </label>
            <select
              id={`${id}-source`}
              value={provider}
              onChange={(e) => setProvider(e.target.value)}
              className="h-10 max-w-full rounded-lg border border-input bg-background px-2 text-xs text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <option value="all">All sources</option>
              {providers.map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
          </div>
        </div>
        <p aria-live="polite" className="text-xs text-muted-foreground">
          {visible.length} {visible.length === 1 ? "resource" : "resources"}
          {focus.size > 0 && " · Daily references first"}
        </p>
        {visible.length ? (
          <ul className="divide-y divide-border">
            {visible.map((resource) => {
              const Icon =
                resource.kind === "video"
                  ? Play
                  : resource.kind === "official"
                    ? BookOpen
                    : FileText;
              const checked = checkDate(resource.checked_at);
              return (
                <li key={resource.id} className="py-4 first:pt-0">
                  <div className="flex gap-3">
                    <span className="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                      <Icon className="size-4" aria-hidden />
                    </span>
                    <div className="min-w-0 flex-1">
                      <p className="mb-1 flex flex-wrap gap-x-2 gap-y-1 text-[11px] text-muted-foreground">
                        <span>
                          {kindLabels[resource.kind ?? ""] ?? "Reference"} ·{" "}
                          {source(resource)}
                        </span>
                        {focus.has(resource.id) && (
                          <span className="font-medium text-primary">
                            Daily reference
                          </span>
                        )}
                      </p>
                      <a
                        href={resource.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="group/link inline-flex max-w-full items-start gap-2 rounded text-sm font-medium leading-6 text-foreground underline decoration-border underline-offset-4 hover:decoration-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      >
                        <span className="min-w-0 break-words">
                          {resource.title}
                        </span>
                        <ArrowUpRight
                          className="mt-1 size-3.5 shrink-0 text-muted-foreground group-hover/link:text-primary"
                          aria-hidden
                        />
                        <span className="sr-only"> (opens in a new tab)</span>
                      </a>
                      {resource.author && (
                        <p className="mt-1 text-xs text-muted-foreground">
                          {resource.author}
                        </p>
                      )}
                      {resource.note && (
                        <p className="mt-2 text-xs leading-5 text-muted-foreground">
                          {resource.note}
                        </p>
                      )}
                      {checked && (
                        <p className="mt-2 text-[10px] text-muted-foreground">
                          {resource.kind === "video"
                            ? "Video metadata"
                            : "Link"}{" "}
                          checked {checked}
                        </p>
                      )}
                    </div>
                  </div>
                </li>
              );
            })}
          </ul>
        ) : (
          <div className="py-8 text-center">
            <p className="text-sm text-muted-foreground">
              No resources match these filters.
            </p>
            <Button
              variant="link"
              type="button"
              onClick={() => {
                setFilter("all");
                setProvider("all");
              }}
              className="mt-2"
            >
              Show all resources
            </Button>
          </div>
        )}
        <details className="rounded-lg bg-muted/60 p-3 text-xs text-muted-foreground">
          <summary
            className={cn(
              "min-h-6 cursor-pointer rounded font-medium leading-6 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
            )}
          >
            About these resources
          </summary>
          <p className="mt-2 leading-6">
            Daily references relate to this day&apos;s focus. Other links cover
            the wider topic. Check dates record link or video metadata
            availability; content and playback can change. Some tutorials use
            older versions, and hosted services may require an account or paid
            usage.
          </p>
        </details>
      </DialogContent>
    </Dialog>
  );
}
