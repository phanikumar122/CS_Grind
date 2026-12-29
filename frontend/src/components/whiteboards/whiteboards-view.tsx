"use client";

import { useCallback, useEffect, useMemo, useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  AlertCircle,
  Loader2,
  PenLine,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  X,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch, validationFields } from "@/lib/api";
import { formatTimestamp } from "@/lib/format";
import type { SubjectOption, WhiteboardOptions, WhiteboardSummary } from "@/lib/types";
import { cn } from "@/lib/utils";

const selectClass =
  "h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground shadow-xs outline-none transition focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/40 disabled:cursor-not-allowed disabled:opacity-50";

function associationLine(board: WhiteboardSummary): string {
  const parts = [board.subject_name, board.topic_title, board.subtopic_title].filter(Boolean);
  return parts.length > 0 ? parts.join(" / ") : "Unfiled board";
}

function DoodleStrip() {
  return (
    <div className="relative h-24 overflow-hidden rounded-t-2xl border-b border-border bg-muted/40">
      <div className="dotted-surface absolute inset-0 opacity-60" aria-hidden />
      <svg
        viewBox="0 0 320 96"
        className="absolute inset-0 h-full w-full"
        preserveAspectRatio="xMidYMid slice"
        aria-hidden
      >
        <rect x="24" y="28" width="58" height="36" rx="8" className="fill-card stroke-primary/40" strokeWidth="1.5" />
        <rect x="122" y="16" width="64" height="34" rx="8" className="fill-card stroke-border" strokeWidth="1.5" />
        <rect x="216" y="40" width="72" height="34" rx="8" className="fill-card stroke-primary/25" strokeWidth="1.5" />
        <path d="M82 46 C98 46, 106 36, 122 33" fill="none" className="stroke-muted-foreground/40" strokeWidth="1.5" strokeDasharray="4 4" />
        <path d="M186 34 C200 34, 204 52, 216 55" fill="none" className="stroke-muted-foreground/40" strokeWidth="1.5" strokeDasharray="4 4" />
        <path d="M112 70 C138 82, 170 60, 184 76" fill="none" className="stroke-primary/40" strokeWidth="1.5" />
      </svg>
      <span className="absolute right-4 top-4 flex size-8 items-center justify-center rounded-lg border border-border bg-card/90 text-foreground shadow-sm">
        <PenLine className="size-4" aria-hidden />
      </span>
    </div>
  );
}

export function WhiteboardsView() {
  const router = useRouter();
  const [boards, setBoards] = useState<WhiteboardSummary[] | null>(null);
  const [subjects, setSubjects] = useState<SubjectOption[]>([]);
  const [optionsLoaded, setOptionsLoaded] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [subjectFilter, setSubjectFilter] = useState("");

  const [createOpen, setCreateOpen] = useState(false);
  const [title, setTitle] = useState("");
  const [subjectId, setSubjectId] = useState("");
  const [topicId, setTopicId] = useState("");
  const [subtopicId, setSubtopicId] = useState("");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);

  const [deleteTarget, setDeleteTarget] = useState<WhiteboardSummary | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async () => {
    setError(null);
    try {
      const list = await apiFetch<{ items: WhiteboardSummary[] }>("/api/v1/whiteboards");
      setBoards(list.items);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Your whiteboards could not be loaded.");
    } finally {
      setLoading(false);
    }

    try {
      const opts = await apiFetch<WhiteboardOptions>("/api/v1/whiteboards/options");
      setSubjects(opts.subjects);
    } catch {
      setSubjects([]);
    } finally {
      setOptionsLoaded(true);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const selectedSubject = useMemo(
    () => subjects.find((subject) => subject.id === subjectId) ?? null,
    [subjects, subjectId],
  );
  const selectedTopic = useMemo(
    () => selectedSubject?.topics.find((topic) => topic.id === topicId) ?? null,
    [selectedSubject, topicId],
  );

  const filtered = useMemo(() => {
    if (!boards) return [];
    const needle = query.trim().toLowerCase();
    return boards.filter((board) => {
      if (subjectFilter && board.subject_id !== subjectFilter) return false;
      if (!needle) return true;
      return (
        board.title.toLowerCase().includes(needle) ||
        associationLine(board).toLowerCase().includes(needle)
      );
    });
  }, [boards, query, subjectFilter]);

  function resetCreateForm() {
    setTitle("");
    setSubjectId("");
    setTopicId("");
    setSubtopicId("");
    setFieldErrors({});
    setFormError(null);
  }

  function handleCreateOpenChange(open: boolean) {
    setCreateOpen(open);
    if (!open) resetCreateForm();
  }

  async function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFormError(null);
    setFieldErrors({});
    if (!title.trim()) {
      setFieldErrors({ title: "Give the whiteboard a title." });
      return;
    }
    setCreating(true);
    try {
      const created = await apiFetch<WhiteboardSummary>("/api/v1/whiteboards", {
        method: "POST",
        body: {
          title: title.trim(),
          subject_id: subjectId || null,
          topic_id: topicId || null,
          subtopic_id: subtopicId || null,
        },
      });
      toast.success("Whiteboard created.");
      setCreateOpen(false);
      router.push(`/whiteboards/${created.id}`);
    } catch (err) {
      if (err instanceof ApiError) {
        const fields = validationFields(err);
        if (Object.keys(fields).length > 0) setFieldErrors(fields);
        else setFormError(err.message);
      } else {
        setFormError("The whiteboard could not be created. Please try again.");
      }
    } finally {
      setCreating(false);
    }
  }

  async function handleDelete() {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<void>(`/api/v1/whiteboards/${deleteTarget.id}`, { method: "DELETE" });
      setBoards((current) => (current ? current.filter((b) => b.id !== deleteTarget.id) : current));
      toast.success("Whiteboard deleted.");
      setDeleteTarget(null);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "The whiteboard could not be deleted.");
    } finally {
      setDeleting(false);
    }
  }

  return (
    <div className="space-y-6">
      <header className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="font-mono text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">Whiteboards</p>
          <h1 className="mt-2 font-display text-4xl leading-[1.05] tracking-tight sm:text-5xl">
            Think on paper.
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">
            Sketch data structures, trace pointers, and map processes in the open-source Excalidraw
            editor. Every board is private to you and saved in your own database.
          </p>
        </div>
        <Button
          type="button"
          onClick={() => setCreateOpen(true)}
          className="h-11 shrink-0 rounded-full px-5 text-sm font-semibold"
        >
          <Plus className="size-4" aria-hidden /> New whiteboard
        </Button>
      </header>

      {boards && boards.length > 0 && (
        <div className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-3 shadow-sm sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
            <Input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search whiteboards…"
              aria-label="Search whiteboards"
              className="h-10 border-transparent bg-background pl-9 shadow-none focus-visible:border-input"
            />
          </div>
          <select
            value={subjectFilter}
            onChange={(event) => setSubjectFilter(event.target.value)}
            aria-label="Filter by subject"
            className={cn(selectClass, "sm:w-56")}
            disabled={subjects.length === 0}
          >
            <option value="">All subjects</option>
            {subjects.map((subject) => (
              <option key={subject.id} value={subject.id}>
                {subject.name}
              </option>
            ))}
          </select>
        </div>
      )}

      {loading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" aria-busy="true" aria-label="Loading whiteboards">
          {Array.from({ length: 3 }).map((_, index) => (
            <Skeleton key={index} className="h-64 rounded-2xl" />
          ))}
        </div>
      ) : error ? (
        <div className="mx-auto max-w-lg rounded-2xl border border-border bg-card p-8 text-center shadow-sm">
          <span className="mx-auto flex size-12 items-center justify-center rounded-xl bg-muted text-foreground">
            <AlertCircle className="size-5" aria-hidden />
          </span>
          <h2 className="mt-4 text-lg font-semibold">Couldn&apos;t load your whiteboards</h2>
          <p className="mt-2 text-sm text-muted-foreground">{error}</p>
          <Button
            type="button"
            onClick={() => {
              setLoading(true);
              void load();
            }}
            className="mt-5 h-10 rounded-full px-5"
          >
            <RefreshCw className="size-4" aria-hidden /> Try again
          </Button>
        </div>
      ) : boards && boards.length === 0 ? (
        <div className="relative overflow-hidden rounded-2xl border border-dashed border-border bg-card px-6 py-16 text-center shadow-sm">
          <div className="dotted-surface pointer-events-none absolute inset-0 opacity-50" aria-hidden />
          <div className="relative mx-auto max-w-md">
            <span className="mx-auto flex size-14 items-center justify-center rounded-xl bg-muted text-foreground">
              <PenLine className="size-6" aria-hidden />
            </span>
            <h2 className="mt-5 text-xl font-semibold tracking-tight">No whiteboards yet.</h2>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">
              Start a blank canvas for a tricky topic. You can attach it to a subject, topic, or
              subtopic now, or leave it unfiled and sort it out later.
            </p>
            <Button
              type="button"
              onClick={() => setCreateOpen(true)}
              className="mt-6 h-11 rounded-full px-5 font-semibold"
            >
              <Plus className="size-4" aria-hidden /> Create your first whiteboard
            </Button>
          </div>
        </div>
      ) : filtered.length === 0 ? (
        <div className="rounded-3xl border border-dashed border-border bg-card px-6 py-12 text-center">
          <p className="text-sm font-medium">No whiteboards match those filters.</p>
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setQuery("");
              setSubjectFilter("");
            }}
            className="mt-4 h-9 rounded-full px-4"
          >
            <X className="size-3.5" aria-hidden /> Clear filters
          </Button>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {filtered.map((board) => (
            <article
              key={board.id}
              className="group relative overflow-hidden rounded-2xl border border-border bg-card shadow-sm transition hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-md"
            >
              <Link href={`/whiteboards/${board.id}`} className="block outline-none focus-visible:ring-2 focus-visible:ring-ring">
                <DoodleStrip />
                <div className="p-5 pr-14">
                  <h2 className="line-clamp-2 text-lg font-semibold leading-snug tracking-tight text-foreground group-hover:underline">
                    {board.title}
                  </h2>
                  <p className="mt-2 line-clamp-1 text-xs font-medium text-muted-foreground">
                    {associationLine(board)}
                  </p>
                  <p className="mt-4 text-xs text-muted-foreground">
                    Updated {formatTimestamp(board.updated_at)}
                  </p>
                </div>
              </Link>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={`Delete ${board.title}`}
                onClick={() => setDeleteTarget(board)}
                className="absolute right-3 top-3 rounded-full bg-card/90 text-muted-foreground shadow-sm backdrop-blur hover:bg-destructive/10 hover:text-destructive"
              >
                <Trash2 className="size-3.5" aria-hidden />
              </Button>
            </article>
          ))}
        </div>
      )}

      <Dialog open={createOpen} onOpenChange={handleCreateOpenChange}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>New whiteboard</DialogTitle>
            <DialogDescription>
              Name the board, then optionally tie it to a topic so it is easy to find later.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreate} className="space-y-4" noValidate>
            {formError && (
              <div role="alert" className="rounded-xl border border-destructive/30 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive">
                {formError}
              </div>
            )}
            <div className="space-y-2">
              <Label htmlFor="whiteboard-title">Title</Label>
              <Input
                id="whiteboard-title"
                value={title}
                onChange={(event) => setTitle(event.target.value)}
                placeholder="e.g. Heap operations, step by step"
                maxLength={160}
                aria-invalid={Boolean(fieldErrors.title)}
                disabled={creating}
                autoFocus
                className="h-11 bg-card text-base"
              />
              {fieldErrors.title && <p className="text-xs text-destructive">{fieldErrors.title}</p>}
            </div>

            {optionsLoaded && subjects.length === 0 ? (
              <p className="rounded-xl border border-dashed border-border bg-background/60 px-3.5 py-3 text-xs leading-5 text-muted-foreground">
                Curriculum topics aren&apos;t loaded yet, so this board will start unfiled. You can
                attach it to a subject or topic from the editor once the curriculum is available.
              </p>
            ) : (
              <div className="grid gap-3">
                <div className="space-y-2">
                  <Label htmlFor="wb-subject">Subject (optional)</Label>
                  <select
                    id="wb-subject"
                    value={subjectId}
                    onChange={(event) => {
                      setSubjectId(event.target.value);
                      setTopicId("");
                      setSubtopicId("");
                    }}
                    className={selectClass}
                    disabled={creating || !optionsLoaded}
                  >
                    <option value="">No subject</option>
                    {subjects.map((subject) => (
                      <option key={subject.id} value={subject.id}>
                        {subject.name}
                      </option>
                    ))}
                  </select>
                  {fieldErrors.subject_id && <p className="text-xs text-destructive">{fieldErrors.subject_id}</p>}
                </div>
                {selectedSubject && (
                  <div className="space-y-2">
                    <Label htmlFor="wb-topic">Topic (optional)</Label>
                    <select
                      id="wb-topic"
                      value={topicId}
                      onChange={(event) => {
                        setTopicId(event.target.value);
                        setSubtopicId("");
                      }}
                      className={selectClass}
                      disabled={creating}
                    >
                      <option value="">No topic</option>
                      {selectedSubject.topics.map((topic) => (
                        <option key={topic.id} value={topic.id}>
                          {topic.title}
                        </option>
                      ))}
                    </select>
                    {fieldErrors.topic_id && <p className="text-xs text-destructive">{fieldErrors.topic_id}</p>}
                  </div>
                )}
                {selectedTopic && selectedTopic.subtopics.length > 0 && (
                  <div className="space-y-2">
                    <Label htmlFor="wb-subtopic">Subtopic (optional)</Label>
                    <select
                      id="wb-subtopic"
                      value={subtopicId}
                      onChange={(event) => setSubtopicId(event.target.value)}
                      className={selectClass}
                      disabled={creating}
                    >
                      <option value="">Whole topic</option>
                      {selectedTopic.subtopics.map((subtopic) => (
                        <option key={subtopic.id} value={subtopic.id}>
                          {subtopic.title}
                        </option>
                      ))}
                    </select>
                    {fieldErrors.subtopic_id && <p className="text-xs text-destructive">{fieldErrors.subtopic_id}</p>}
                  </div>
                )}
              </div>
            )}

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => handleCreateOpenChange(false)} disabled={creating} className="rounded-full">
                Cancel
              </Button>
              <Button type="submit" disabled={creating} className="rounded-full px-5 font-semibold">
                {creating ? (
                  <>
                    <Loader2 className="size-4 animate-spin" aria-hidden /> Creating…
                  </>
                ) : (
                  <>
                    <Plus className="size-4" aria-hidden /> Create & open
                  </>
                )}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <Dialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open && !deleting) setDeleteTarget(null);
        }}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Delete this whiteboard?</DialogTitle>
            <DialogDescription>
              “{deleteTarget?.title}” and its drawing will be permanently removed. This can&apos;t be undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setDeleteTarget(null)} disabled={deleting} className="rounded-full">
              Keep it
            </Button>
            <Button type="button" variant="destructive" onClick={() => void handleDelete()} disabled={deleting} className="rounded-full">
              {deleting ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <Trash2 className="size-4" aria-hidden />}
              Delete whiteboard
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
