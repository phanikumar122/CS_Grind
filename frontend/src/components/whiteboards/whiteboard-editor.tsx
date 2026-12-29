"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import dynamic from "next/dynamic";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import {
  AlertCircle,
  ArrowLeft,
  Check,
  Circle,
  CloudUpload,
  Loader2,
  RefreshCw,
  Save,
  Trash2,
} from "lucide-react";
import { toast } from "sonner";
import type { CanvasScene } from "@/components/whiteboards/excalidraw-canvas";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiFetch } from "@/lib/api";
import type {
  StoredScene,
  SubjectOption,
  Whiteboard,
  WhiteboardOptions,
} from "@/lib/types";

if (typeof window !== "undefined") {
  (
    window as Window & { EXCALIDRAW_ASSET_PATH?: string }
  ).EXCALIDRAW_ASSET_PATH = "/excalidraw-assets/";
}

const ExcalidrawCanvas = dynamic(
  () => import("@/components/whiteboards/excalidraw-canvas"),
  {
    ssr: false,
    loading: () => (
      <div className="flex h-full w-full flex-col items-center justify-center gap-3 bg-background text-sm text-muted-foreground">
        <Loader2 className="size-5 animate-spin" aria-hidden />
        Loading the whiteboard editor…
      </div>
    ),
  },
);

const APP_STATE_KEYS = [
  "viewBackgroundColor",
  "gridSize",
  "gridStep",
  "gridModeEnabled",
] as const;

const selectClass =
  "h-9 max-w-[11.5rem] rounded-lg border border-input bg-background px-2.5 text-xs text-foreground outline-none transition focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/40 disabled:opacity-50";

type SaveState = "saved" | "dirty" | "saving" | "error";

interface MetaState {
  title: string;
  subjectId: string;
  topicId: string;
  subtopicId: string;
}

function normalizeScene(scene: StoredScene | null | undefined): StoredScene {
  const appState: Record<string, unknown> = {};
  const sourceAppState = scene?.appState ?? {};
  for (const key of APP_STATE_KEYS) {
    if (key in sourceAppState) appState[key] = sourceAppState[key];
  }
  return {
    type: "excalidraw",
    version: 2,
    elements: Array.isArray(scene?.elements) ? scene.elements : [],
    appState,
    files:
      scene?.files &&
      typeof scene.files === "object" &&
      !Array.isArray(scene.files)
        ? scene.files
        : {},
  };
}

function sortedObject(
  source: Record<string, unknown>,
): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const key of Object.keys(source).sort()) out[key] = source[key];
  return out;
}

// Fingerprint matches the server's canonical field order closely enough to
// avoid false dirty states from object key order.
function sceneFingerprint(scene: StoredScene): string {
  const normalized = normalizeScene(scene);
  return JSON.stringify({
    type: "excalidraw",
    version: 2,
    elements: normalized.elements,
    appState: sortedObject(normalized.appState ?? {}),
    files: sortedObject(normalized.files ?? {}),
  });
}

function sceneFromCanvas(change: CanvasScene): StoredScene {
  const appState: Record<string, unknown> = {};
  const source = change.appState as unknown as Record<string, unknown>;
  for (const key of APP_STATE_KEYS) {
    if (key in source) appState[key] = source[key];
  }
  return {
    type: "excalidraw",
    version: 2,
    elements: change.elements.map((element) => element as unknown),
    appState,
    files: change.files as unknown as Record<string, unknown>,
  };
}

function EditorError({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  return (
    <div className="flex h-[calc(100dvh-4rem)] items-center justify-center bg-background px-4">
      <div className="w-full max-w-md rounded-3xl border border-border bg-card p-8 text-center shadow-sm">
        <span className="mx-auto flex size-12 items-center justify-center rounded-xl bg-muted text-foreground">
          <AlertCircle className="size-5" aria-hidden />
        </span>
        <h1 className="mt-4 text-xl font-semibold">
          Couldn&apos;t open this whiteboard
        </h1>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          {message}
        </p>
        <div className="mt-5 flex justify-center gap-2">
          <Button asChild variant="outline" className="h-10 rounded-full px-4">
            <Link href="/whiteboards">Back to whiteboards</Link>
          </Button>
          <Button
            type="button"
            onClick={onRetry}
            className="h-10 rounded-full px-4"
          >
            <RefreshCw className="size-4" aria-hidden /> Try again
          </Button>
        </div>
      </div>
    </div>
  );
}

export function WhiteboardEditor() {
  const params = useParams<{ id: string }>();
  const id = params.id;
  const router = useRouter();

  const [board, setBoard] = useState<Whiteboard | null>(null);
  const [options, setOptions] = useState<SubjectOption[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [initialScene, setInitialScene] = useState<StoredScene | null>(null);
  const [editorKey, setEditorKey] = useState(0);

  const [title, setTitle] = useState("");
  const [subjectId, setSubjectId] = useState("");
  const [topicId, setTopicId] = useState("");
  const [subtopicId, setSubtopicId] = useState("");

  const [saveState, setSaveState] = useState<SaveState>("saved");
  const [saveError, setSaveError] = useState<string | null>(null);
  const [conflict, setConflict] = useState<{ version: number | null } | null>(
    null,
  );
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const metaRef = useRef<MetaState>({
    title: "",
    subjectId: "",
    topicId: "",
    subtopicId: "",
  });
  const sceneRef = useRef<StoredScene | null>(null);
  const lastSavedRef = useRef("");
  const versionRef = useRef(1);
  const savingRef = useRef(false);
  const queuedRef = useRef(false);
  const conflictRef = useRef<{ version: number | null } | null>(null);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  useEffect(() => {
    if (saveState !== "dirty" && saveState !== "saving") return;
    const handler = (event: BeforeUnloadEvent) => {
      event.preventDefault();
      event.returnValue = "";
    };
    window.addEventListener("beforeunload", handler);
    return () => window.removeEventListener("beforeunload", handler);
  }, [saveState]);

  const applyBoard = useCallback((loaded: Whiteboard) => {
    const scene = normalizeScene(loaded.scene);
    sceneRef.current = scene;
    lastSavedRef.current = sceneFingerprint(scene);
    versionRef.current = loaded.scene_version;
    conflictRef.current = null;
    setConflict(null);
    setBoard(loaded);
    setTitle(loaded.title);
    setSubjectId(loaded.subject_id ?? "");
    setTopicId(loaded.topic_id ?? "");
    setSubtopicId(loaded.subtopic_id ?? "");
    metaRef.current = {
      title: loaded.title,
      subjectId: loaded.subject_id ?? "",
      topicId: loaded.topic_id ?? "",
      subtopicId: loaded.subtopic_id ?? "",
    };
    setInitialScene(scene);
    setEditorKey((key) => key + 1);
    setSaveState("saved");
    setSaveError(null);
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    setLoadError(null);
    try {
      const [loaded, optionsData] = await Promise.all([
        apiFetch<Whiteboard>(`/api/v1/whiteboards/${id}`),
        apiFetch<WhiteboardOptions>("/api/v1/whiteboards/options").catch(
          () => ({ subjects: [] }) as WhiteboardOptions,
        ),
      ]);
      setOptions(optionsData.subjects);
      applyBoard(loaded);
    } catch (error) {
      setLoadError(
        error instanceof ApiError
          ? error.message
          : "This whiteboard could not be loaded.",
      );
    } finally {
      setLoading(false);
    }
  }, [id, applyBoard]);

  useEffect(() => {
    void load();
  }, [load]);

  async function performSave(forceVersion?: number): Promise<boolean> {
    if (savingRef.current) {
      queuedRef.current = true;
      return false;
    }
    const scene = sceneRef.current;
    const meta = metaRef.current;
    if (!scene) return false;
    const trimmedTitle = meta.title.trim();
    if (!trimmedTitle) {
      setSaveState("dirty");
      setSaveError("Add a title before saving.");
      return false;
    }
    if (conflictRef.current && forceVersion === undefined) {
      return false;
    }

    savingRef.current = true;
    setSaveState("saving");
    setSaveError(null);
    const expectedVersion = forceVersion ?? versionRef.current;
    let saved = false;

    try {
      const updated = await apiFetch<Whiteboard>(`/api/v1/whiteboards/${id}`, {
        method: "PUT",
        body: {
          title: trimmedTitle,
          subject_id: meta.subjectId || null,
          topic_id: meta.topicId || null,
          subtopic_id: meta.subtopicId || null,
          scene,
          expected_version: expectedVersion,
        },
      });
      versionRef.current = updated.scene_version;
      lastSavedRef.current = sceneFingerprint(scene);
      conflictRef.current = null;
      setConflict(null);
      setBoard((previous) =>
        previous ? { ...previous, ...updated } : updated,
      );
      saved = true;
    } catch (error) {
      if (
        error instanceof ApiError &&
        error.code === "WHITEBOARD_VERSION_CONFLICT"
      ) {
        const current =
          typeof error.details?.current_version === "number"
            ? error.details.current_version
            : null;
        conflictRef.current = { version: current };
        setConflict({ version: current });
        setSaveState("error");
        setSaveError("This whiteboard was changed in another tab.");
      } else {
        const message =
          error instanceof ApiError
            ? error.message
            : "Saving failed. Check your connection and try again.";
        setSaveState("error");
        setSaveError(message);
      }
    } finally {
      savingRef.current = false;
    }

    if (saved) {
      const latest = sceneRef.current;
      const latestChanged =
        !latest || sceneFingerprint(latest) !== lastSavedRef.current;
      const currentMeta = metaRef.current;
      const metaChanged =
        currentMeta.title.trim() !== trimmedTitle ||
        currentMeta.subjectId !== meta.subjectId ||
        currentMeta.topicId !== meta.topicId ||
        currentMeta.subtopicId !== meta.subtopicId;
      if (latestChanged || metaChanged) {
        queuedRef.current = false;
        setSaveState("dirty");
        scheduleSave();
      } else if (queuedRef.current) {
        queuedRef.current = false;
        void performSave();
      } else {
        setSaveState("saved");
      }
    } else {
      queuedRef.current = false;
    }
    return saved;
  }

  function scheduleSave() {
    if (timerRef.current) clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => {
      timerRef.current = null;
      if (conflictRef.current) return;
      if (!metaRef.current.title.trim()) {
        setSaveState("dirty");
        return;
      }
      void performSave();
    }, 1500);
  }

  function updateMeta(patch: Partial<MetaState>) {
    const next = { ...metaRef.current, ...patch };
    metaRef.current = next;
    if ("title" in patch) setTitle(patch.title ?? "");
    if ("subjectId" in patch) setSubjectId(patch.subjectId ?? "");
    if ("topicId" in patch) setTopicId(patch.topicId ?? "");
    if ("subtopicId" in patch) setSubtopicId(patch.subtopicId ?? "");
    if (conflictRef.current) {
      setSaveState("error");
      return;
    }
    setSaveState("dirty");
    setSaveError(null);
    scheduleSave();
  }

  function handleCanvasChange(change: CanvasScene) {
    const scene = sceneFromCanvas(change);
    sceneRef.current = scene;
    const fingerprint = sceneFingerprint(scene);
    if (fingerprint === lastSavedRef.current) return;
    if (conflictRef.current) {
      setSaveState("error");
      return;
    }
    setSaveState((previous) => (previous === "saving" ? previous : "dirty"));
    scheduleSave();
  }

  async function handleManualSave() {
    if (timerRef.current) {
      clearTimeout(timerRef.current);
      timerRef.current = null;
    }
    if (!metaRef.current.title.trim()) {
      setSaveError("Add a title before saving.");
      setSaveState("error");
      toast.error("Add a title before saving.");
      return;
    }
    if (conflictRef.current) return;
    const ok = await performSave();
    if (ok) toast.success("Whiteboard saved.");
    else if (!conflictRef.current)
      toast.error("Saving failed. Please try again.");
  }

  async function handleReloadLatest() {
    if (timerRef.current) {
      clearTimeout(timerRef.current);
      timerRef.current = null;
    }
    try {
      const latest = await apiFetch<Whiteboard>(`/api/v1/whiteboards/${id}`);
      applyBoard(latest);
      toast.message("Loaded the latest version from the server.");
    } catch (error) {
      toast.error(
        error instanceof ApiError
          ? error.message
          : "Could not reload the whiteboard.",
      );
    }
  }

  async function handleOverwrite() {
    let targetVersion = conflictRef.current?.version ?? null;
    try {
      if (targetVersion === null) {
        const latest = await apiFetch<Whiteboard>(`/api/v1/whiteboards/${id}`);
        targetVersion = latest.scene_version;
      }
      const ok = await performSave(targetVersion);
      if (ok) toast.success("Your version was saved.");
      else if (conflictRef.current) {
        toast.error(
          "The whiteboard changed again. Reload or overwrite once more.",
        );
      }
    } catch (error) {
      toast.error(
        error instanceof ApiError
          ? error.message
          : "Could not save your version.",
      );
    }
  }

  async function handleDelete() {
    setDeleting(true);
    try {
      if (timerRef.current) clearTimeout(timerRef.current);
      await apiFetch<void>(`/api/v1/whiteboards/${id}`, { method: "DELETE" });
      toast.success("Whiteboard deleted.");
      router.push("/whiteboards");
    } catch (error) {
      toast.error(
        error instanceof ApiError
          ? error.message
          : "Could not delete the whiteboard.",
      );
      setDeleting(false);
    }
  }

  const selectedSubject = useMemo(
    () => options.find((subject) => subject.id === subjectId) ?? null,
    [options, subjectId],
  );
  const selectedTopic = useMemo(
    () => selectedSubject?.topics.find((topic) => topic.id === topicId) ?? null,
    [selectedSubject, topicId],
  );

  if (loading) {
    return (
      <div
        className="flex h-[calc(100dvh-4rem)] flex-col"
        aria-busy="true"
        aria-label="Loading whiteboard"
      >
        <div className="flex items-center gap-3 border-b border-border bg-card px-4 py-3">
          <Skeleton className="size-9 rounded-full" />
          <Skeleton className="h-8 w-56" />
          <div className="ml-auto flex gap-2">
            <Skeleton className="h-9 w-24 rounded-full" />
            <Skeleton className="h-9 w-20 rounded-full" />
          </div>
        </div>
        <Skeleton className="m-3 flex-1 rounded-2xl" />
      </div>
    );
  }

  if (loadError || !board) {
    return (
      <EditorError
        message={loadError ?? "Whiteboard not found."}
        onRetry={() => void load()}
      />
    );
  }

  const statusView =
    saveState === "saving" ? (
      <span className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        <Loader2 className="size-3.5 animate-spin" aria-hidden /> Saving…
      </span>
    ) : saveState === "dirty" ? (
      <span className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        <Circle className="size-2.5 fill-current" aria-hidden /> Unsaved changes
      </span>
    ) : saveState === "error" ? (
      <span className="inline-flex items-center gap-1.5 text-xs font-medium text-destructive">
        <AlertCircle className="size-3.5" aria-hidden /> Not saved
      </span>
    ) : (
      <span className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        <Check className="size-3.5" aria-hidden /> Saved
      </span>
    );

  return (
    <div className="flex h-[calc(100dvh-4rem)] min-h-[30rem] flex-col bg-background">
      <div className="border-b border-border bg-card px-2.5 py-2.5 sm:px-4">
        <div className="flex flex-wrap items-center gap-2">
          <Button
            asChild
            variant="ghost"
            size="icon"
            className="shrink-0 rounded-full text-muted-foreground hover:text-foreground"
          >
            <Link href="/whiteboards" aria-label="Back to whiteboards">
              <ArrowLeft className="size-4" aria-hidden />
            </Link>
          </Button>

          <input
            value={title}
            onChange={(event) => updateMeta({ title: event.target.value })}
            aria-label="Whiteboard title"
            maxLength={160}
            placeholder="Untitled whiteboard"
            className="min-w-0 flex-1 basis-40 rounded-lg border border-transparent bg-transparent px-2 py-1.5 text-sm font-semibold text-foreground outline-none transition placeholder:text-muted-foreground focus:border-input focus:bg-background sm:min-w-[12rem] sm:text-base"
          />

          {options.length > 0 && (
            <div className="flex flex-wrap items-center gap-1.5">
              <select
                value={subjectId}
                onChange={(event) =>
                  updateMeta({
                    subjectId: event.target.value,
                    topicId: "",
                    subtopicId: "",
                  })
                }
                aria-label="Subject"
                className={selectClass}
              >
                <option value="">No subject</option>
                {options.map((subject) => (
                  <option key={subject.id} value={subject.id}>
                    {subject.name}
                  </option>
                ))}
              </select>
              {selectedSubject && (
                <select
                  value={topicId}
                  onChange={(event) =>
                    updateMeta({ topicId: event.target.value, subtopicId: "" })
                  }
                  aria-label="Topic"
                  className={selectClass}
                >
                  <option value="">No topic</option>
                  {selectedSubject.topics.map((topic) => (
                    <option key={topic.id} value={topic.id}>
                      {topic.title}
                    </option>
                  ))}
                </select>
              )}
              {selectedTopic && selectedTopic.subtopics.length > 0 && (
                <select
                  value={subtopicId}
                  onChange={(event) =>
                    updateMeta({ subtopicId: event.target.value })
                  }
                  aria-label="Subtopic"
                  className={selectClass}
                >
                  <option value="">Whole topic</option>
                  {selectedTopic.subtopics.map((subtopic) => (
                    <option key={subtopic.id} value={subtopic.id}>
                      {subtopic.title}
                    </option>
                  ))}
                </select>
              )}
            </div>
          )}

          <div className="ml-auto flex items-center gap-2">
            <span className="hidden sm:inline-flex" aria-live="polite">
              {statusView}
            </span>
            <Button
              type="button"
              onClick={() => void handleManualSave()}
              disabled={saveState === "saving" || Boolean(conflict)}
              className="h-9 rounded-full px-4 text-xs font-semibold"
            >
              {saveState === "saving" ? (
                <Loader2 className="size-3.5 animate-spin" aria-hidden />
              ) : (
                <Save className="size-3.5" aria-hidden />
              )}
              Save
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label="Delete whiteboard"
              onClick={() => setDeleteOpen(true)}
              className="rounded-full text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
            >
              <Trash2 className="size-4" aria-hidden />
            </Button>
          </div>
        </div>
        <div className="mt-2 flex items-center justify-between gap-3 pl-10 sm:hidden">
          <span aria-live="polite">{statusView}</span>
        </div>
      </div>

      {conflict && (
        <div
          role="alert"
          className="flex flex-col gap-3 border-b border-border bg-muted px-4 py-3 text-sm text-foreground sm:flex-row sm:items-center sm:justify-between"
        >
          <div className="flex items-start gap-2.5">
            <AlertCircle
              className="mt-0.5 size-4 shrink-0 text-muted-foreground"
              aria-hidden
            />
            <p className="leading-6">
              This whiteboard was updated in another tab or window. Choose which
              version to keep.
            </p>
          </div>
          <div className="flex shrink-0 flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => void handleReloadLatest()}
              className="h-8 rounded-full bg-card"
            >
              <RefreshCw className="size-3.5" aria-hidden /> Reload latest
            </Button>
            <Button
              type="button"
              size="sm"
              onClick={() => void handleOverwrite()}
              className="h-8 rounded-full"
            >
              <CloudUpload className="size-3.5" aria-hidden /> Overwrite with
              mine
            </Button>
          </div>
        </div>
      )}

      {saveError && !conflict && (
        <div
          role="alert"
          className="flex items-center justify-between gap-3 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-xs text-destructive"
        >
          <span className="inline-flex items-center gap-1.5">
            <AlertCircle className="size-3.5" aria-hidden /> {saveError}
          </span>
          <button
            type="button"
            onClick={() => void handleManualSave()}
            className="font-semibold underline underline-offset-2"
          >
            Retry
          </button>
        </div>
      )}

      <div className="relative min-h-0 flex-1 bg-background">
        {initialScene && (
          <ExcalidrawCanvas
            key={editorKey}
            initialScene={initialScene}
            onChange={handleCanvasChange}
          />
        )}
      </div>

      <Dialog
        open={deleteOpen}
        onOpenChange={(open) => !deleting && setDeleteOpen(open)}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Delete this whiteboard?</DialogTitle>
            <DialogDescription>
              “{title || board.title}” and its drawing will be permanently
              removed. This can&apos;t be undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setDeleteOpen(false)}
              disabled={deleting}
              className="rounded-full"
            >
              Keep it
            </Button>
            <Button
              type="button"
              variant="destructive"
              onClick={() => void handleDelete()}
              disabled={deleting}
              className="rounded-full"
            >
              {deleting ? (
                <Loader2 className="size-4 animate-spin" aria-hidden />
              ) : (
                <Trash2 className="size-4" aria-hidden />
              )}
              Delete whiteboard
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
