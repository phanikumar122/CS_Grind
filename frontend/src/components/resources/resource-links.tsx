"use client";

import { useId, useMemo, useState } from "react";
import { BookOpen, ChevronDown, ExternalLink, Play } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { Resource } from "@/lib/types";

const kinds: Record<string, string> = {
  official: "Official docs",
  article: "Article",
  tutorial: "Tutorial",
  reference: "Reference",
  practice: "Practice",
  video: "YouTube",
};

function checkedLabel(checked: string | null | undefined) {
  if (!checked) return null;
  const value = new Date(checked);
  if (Number.isNaN(value.getTime())) return null;
  return new Intl.DateTimeFormat("en-IN", {
    timeZone: "Asia/Kolkata",
    day: "numeric",
    month: "short",
    year: "numeric",
  }).format(value);
}

export function ResourceLinks({
  resources,
  focusIDs = [],
  label,
  empty = false,
}: {
  resources: Resource[];
  focusIDs?: string[];
  label: string;
  empty?: boolean;
}) {
  const id = useId();
  const [kind, setKind] = useState("all");
  const [provider, setProvider] = useState("all");
  const focus = useMemo(() => new Set(focusIDs), [focusIDs]);
  const providers = useMemo(
    () =>
      [
        ...new Set(resources.map((r) => r.provider || new URL(r.url).hostname)),
      ].sort(),
    [resources],
  );
  const visible = useMemo(
    () =>
      resources
        .filter(
          (r) =>
            (kind === "all" ||
              (kind === "video"
                ? r.kind === "video"
                : kind === "official"
                  ? r.kind === "official"
                  : kind === "practice"
                    ? r.kind === "practice"
                    : !["video", "official", "practice"].includes(
                        r.kind ?? "",
                      ))) &&
            (provider === "all" ||
              (r.provider || new URL(r.url).hostname) === provider),
        )
        .sort((a, b) => Number(focus.has(b.id)) - Number(focus.has(a.id))),
    [resources, kind, provider, focus],
  );

  if (!resources.length)
    return empty ? (
      <p className="mt-3 text-xs leading-5 text-muted-foreground">
        No reviewed resources have been added for this topic yet.
      </p>
    ) : null;
  const videos = resources.filter((r) => r.kind === "video").length;
  return (
    <details className="group/resources mt-3 rounded-lg border border-border bg-card">
      <summary
        className="flex min-h-11 cursor-pointer list-none items-center gap-2 rounded-lg px-3 py-2 text-xs font-medium text-foreground transition hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden"
        aria-label={`Resources for ${label}: ${resources.length} links`}
      >
        <BookOpen className="size-3.5 shrink-0 text-primary" aria-hidden />
        <span>
          Resources{" "}
          <span className="ml-1 text-muted-foreground">{resources.length}</span>
        </span>
        {videos > 0 && (
          <span className="ml-auto inline-flex items-center gap-1 font-normal text-muted-foreground">
            <Play className="size-3" aria-hidden />
            {videos} {videos === 1 ? "video" : "videos"}
          </span>
        )}
        <ChevronDown
          className="ml-auto size-3.5 shrink-0 text-muted-foreground transition-transform group-open/resources:rotate-180 motion-reduce:transition-none"
          aria-hidden
        />
      </summary>
      <div className="space-y-3 border-t border-border p-3">
        <div className="grid gap-2 xl:grid-cols-2">
          <div>
            <label
              htmlFor={`${id}-kind`}
              className="mb-1 block text-[11px] text-muted-foreground"
            >
              Resource type
            </label>
            <select
              id={`${id}-kind`}
              value={kind}
              onChange={(e) => setKind(e.target.value)}
              className="h-10 w-full min-w-0 rounded-md border border-input bg-background px-2 text-xs text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <option value="all">All types</option>
              <option value="official">Official docs</option>
              <option value="article">Articles &amp; tutorials</option>
              <option value="video">YouTube videos</option>
              <option value="practice">Practice &amp; visualizations</option>
            </select>
          </div>
          <div>
            <label
              htmlFor={`${id}-source`}
              className="mb-1 block text-[11px] text-muted-foreground"
            >
              Source
            </label>
            <select
              id={`${id}-source`}
              value={provider}
              onChange={(e) => setProvider(e.target.value)}
              className="h-10 w-full min-w-0 rounded-md border border-input bg-background px-2 text-xs text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <option value="all">All sources</option>
              {providers.map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
          </div>
        </div>
        <p aria-live="polite" className="text-[11px] text-muted-foreground">
          {visible.length} of {resources.length} links · opens in a new tab
        </p>
        {visible.length ? (
          <ul className="space-y-2">
            {visible.map((resource) => {
              const checked = checkedLabel(resource.checked_at);
              return (
                <li
                  key={resource.id}
                  className="rounded-lg border border-border bg-background p-3"
                >
                  <p className="mb-1.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-[10px] font-medium text-muted-foreground">
                    <span>
                      {kinds[resource.kind ?? ""] ??
                        resource.category ??
                        "Resource"}
                    </span>
                    <span aria-hidden>·</span>
                    <span>
                      {resource.provider || new URL(resource.url).hostname}
                    </span>
                    <span className="rounded bg-muted px-1.5 py-0.5">
                      {focus.has(resource.id)
                        ? "Daily reference"
                        : "Topic guide"}
                    </span>
                  </p>
                  <a
                    href={resource.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex max-w-full items-start gap-2 rounded text-xs font-medium leading-5 text-foreground underline decoration-primary/40 underline-offset-4 hover:decoration-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    <span className="min-w-0 break-words">
                      {resource.title}
                    </span>
                    <ExternalLink
                      className="mt-1 size-3 shrink-0 text-muted-foreground"
                      aria-hidden
                    />
                    <span className="sr-only"> (opens in a new tab)</span>
                  </a>
                  {resource.author && (
                    <p className="mt-1 text-[11px] leading-5 text-muted-foreground">
                      {resource.author}
                    </p>
                  )}
                  {resource.note && (
                    <p className="mt-2 border-l-2 border-primary/30 pl-2 text-[11px] leading-5 text-muted-foreground">
                      {resource.note}
                    </p>
                  )}
                  <p className="mt-2 text-[10px] leading-4 text-muted-foreground">
                    {checked
                      ? `${resource.kind === "video" ? "Video metadata" : "Link"} checked ${checked}`
                      : "Check date not recorded"}
                  </p>
                </li>
              );
            })}
          </ul>
        ) : (
          <div className="rounded-lg border border-dashed border-border p-3">
            <p className="text-xs leading-5 text-muted-foreground">
              No links match these filters.
            </p>
            <Button
              type="button"
              variant="link"
              className="mt-1 h-9 px-0 text-xs"
              onClick={() => {
                setKind("all");
                setProvider("all");
              }}
            >
              Show all resources
            </Button>
          </div>
        )}
      </div>
    </details>
  );
}
