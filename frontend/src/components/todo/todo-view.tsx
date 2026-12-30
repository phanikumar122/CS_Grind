"use client";

import {
  useCallback,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
  type FormEvent,
} from "react";
import { Check, ClipboardList, Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { useAuth } from "@/components/auth/auth-provider";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  parseTodos,
  TODO_TITLE_LIMIT,
  todoStorageKey,
  type Todo,
} from "@/lib/todos";
import { cn } from "@/lib/utils";

const CHANGE_EVENT = "cs-grind:todos-changed";
const UNAVAILABLE = "storage-unavailable";
const filters = ["All", "Active", "Completed"] as const;
type Filter = (typeof filters)[number];

function subscribe(callback: () => void) {
  window.addEventListener("storage", callback);
  window.addEventListener(CHANGE_EVENT, callback);
  return () => {
    window.removeEventListener("storage", callback);
    window.removeEventListener(CHANGE_EVENT, callback);
  };
}

function serverSnapshot() {
  return undefined;
}

export function TodoView() {
  const { user } = useAuth();
  return user ? <PersonalTodos key={user.id} userId={user.id} /> : null;
}

function PersonalTodos({ userId }: { userId: string }) {
  const storageKey = todoStorageKey(userId);
  const getSnapshot = useCallback(() => {
    try {
      return localStorage.getItem(storageKey);
    } catch {
      return UNAVAILABLE;
    }
  }, [storageKey]);
  const raw = useSyncExternalStore(subscribe, getSnapshot, serverSnapshot);
  const { todos, loadError } = useMemo(() => {
    try {
      if (raw === UNAVAILABLE) throw new Error("Storage unavailable");
      return { todos: parseTodos(raw ?? null), loadError: false };
    } catch {
      return { todos: [] as Todo[], loadError: true };
    }
  }, [raw]);
  const [title, setTitle] = useState("");
  const [titleError, setTitleError] = useState("");
  const [saveError, setSaveError] = useState("");
  const [filter, setFilter] = useState<Filter>("All");
  const [editing, setEditing] = useState<Todo | null>(null);
  const [editTitle, setEditTitle] = useState("");
  const [editError, setEditError] = useState("");
  const [deleting, setDeleting] = useState<Todo | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const ready = raw !== undefined && !loadError;
  const completed = todos.filter((todo) => todo.completed).length;
  const visible = todos.filter(
    (todo) =>
      filter === "All" ||
      (filter === "Completed" ? todo.completed : !todo.completed),
  );

  function updateTodos(transform: (current: Todo[]) => Todo[]): boolean {
    setSaveError("");
    try {
      // Read at the time of the action so another tab's changes are retained.
      const current = parseTodos(localStorage.getItem(storageKey));
      localStorage.setItem(storageKey, JSON.stringify(transform(current)));
      window.dispatchEvent(new Event(CHANGE_EVENT));
      return true;
    } catch {
      setSaveError(
        "Your changes could not be saved. Check that browser storage is available, then try again. Your input has been kept.",
      );
      return false;
    }
  }

  function addTodo(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!title.trim()) {
      setTitleError("Enter a task to add to your list.");
      inputRef.current?.focus();
      return;
    }
    if (!ready) return;
    const todo: Todo = {
      id: crypto.randomUUID(),
      title: title.trim(),
      completed: false,
    };
    if (updateTodos((current) => [todo, ...current])) {
      setTitle("");
      setTitleError("");
      setFilter("All");
      inputRef.current?.focus();
      toast.success("Task added.");
    }
  }

  function saveEdit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!editTitle.trim()) {
      setEditError("Enter a task title.");
      return;
    }
    if (!editing) return;
    if (
      updateTodos((current) =>
        current.map((todo) =>
          todo.id === editing.id ? { ...todo, title: editTitle.trim() } : todo,
        ),
      )
    ) {
      setEditing(null);
      toast.success("Task updated.");
    }
  }

  return (
    <div className="space-y-6">
      <header>
        <p className="font-mono text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">
          To-Do
        </p>
        <h1 className="mt-2 font-display text-4xl leading-[1.05] tracking-tight sm:text-5xl">
          Your list. Your pace.
        </h1>
        <p className="mt-3 max-w-2xl text-sm leading-6 text-muted-foreground">
          A little space for the things you want to get done. Add your own
          tasks, one at a time.
        </p>
      </header>

      <section
        aria-label="Personal to-do list"
        className="overflow-hidden rounded-2xl border border-border bg-card shadow-sm"
      >
        <form
          onSubmit={addTodo}
          className="space-y-3 border-b border-border p-4 sm:p-6"
        >
          <Label htmlFor="todo-title">Add a task</Label>
          <div className="flex flex-col gap-3 sm:flex-row">
            <Input
              ref={inputRef}
              id="todo-title"
              name="task"
              value={title}
              onChange={(event) => {
                setTitle(event.target.value);
                setTitleError("");
              }}
              maxLength={TODO_TITLE_LIMIT}
              placeholder="What would you like to get done?"
              autoComplete="off"
              aria-invalid={Boolean(titleError)}
              aria-describedby={titleError ? "todo-title-error" : undefined}
              className="h-11 flex-1 bg-background"
            />
            <Button
              type="submit"
              disabled={!ready}
              className="h-11 rounded-full px-5"
            >
              <Plus className="size-4" aria-hidden /> Add task
            </Button>
          </div>
          {titleError && (
            <p
              id="todo-title-error"
              role="alert"
              className="text-sm text-destructive"
            >
              {titleError}
            </p>
          )}
        </form>

        {loadError && (
          <div role="alert" className="space-y-3 p-6">
            <p className="font-medium">Your tasks could not be loaded.</p>
            <p className="text-sm text-muted-foreground">
              Check that browser storage is available. Your saved list has been
              kept as it is.
            </p>
            <Button
              variant="outline"
              className="h-11"
              onClick={() => window.dispatchEvent(new Event(CHANGE_EVENT))}
            >
              Try again
            </Button>
          </div>
        )}
        {saveError && (
          <p
            role="alert"
            className="mx-4 mt-4 rounded-lg border border-destructive/30 p-3 text-sm text-destructive sm:mx-6"
          >
            {saveError}
          </p>
        )}

        {raw === undefined ? (
          <div
            aria-label="Loading tasks"
            aria-busy="true"
            className="space-y-3 p-6"
          >
            <Skeleton className="h-12 w-full rounded-lg" />
            <Skeleton className="h-12 w-full rounded-lg" />
          </div>
        ) : (
          !loadError && (
            <>
              {todos.length > 0 && (
                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-6">
                  <div
                    role="group"
                    aria-label="Filter tasks"
                    className="flex gap-1"
                  >
                    {filters.map((item) => (
                      <Button
                        key={item}
                        variant={filter === item ? "secondary" : "ghost"}
                        aria-pressed={filter === item}
                        onClick={() => setFilter(item)}
                        className="h-11 rounded-full px-3 text-xs sm:text-sm"
                      >
                        {item}
                      </Button>
                    ))}
                  </div>
                  <p
                    role="status"
                    className="text-xs tabular-nums text-muted-foreground"
                  >
                    {completed} of {todos.length} completed
                  </p>
                </div>
              )}

              {visible.length > 0 ? (
                <ul className="divide-y divide-border">
                  {visible.map((todo) => (
                    <li
                      key={todo.id}
                      className="flex items-start gap-1 px-3 py-3 sm:gap-2 sm:px-5"
                    >
                      <label className="flex min-h-11 min-w-0 flex-1 cursor-pointer items-start gap-3 rounded-lg px-1 py-2.5 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-ring">
                        <input
                          type="checkbox"
                          checked={todo.completed}
                          onChange={() =>
                            updateTodos((current) =>
                              current.map((item) =>
                                item.id === todo.id
                                  ? { ...item, completed: !item.completed }
                                  : item,
                              ),
                            )
                          }
                          className="mt-0.5 size-5 shrink-0 accent-primary"
                        />
                        <span
                          className={cn(
                            "min-w-0 text-sm leading-6 wrap-anywhere",
                            todo.completed &&
                              "text-muted-foreground line-through",
                          )}
                        >
                          {todo.title}
                        </span>
                      </label>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-11 text-muted-foreground"
                        aria-label={`Edit task: ${todo.title}`}
                        onClick={() => {
                          setEditing(todo);
                          setEditTitle(todo.title);
                          setEditError("");
                          setSaveError("");
                        }}
                      >
                        <Pencil className="size-4" aria-hidden />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-11 text-muted-foreground hover:text-destructive"
                        aria-label={`Delete task: ${todo.title}`}
                        onClick={() => {
                          setDeleting(todo);
                          setSaveError("");
                        }}
                      >
                        <Trash2 className="size-4" aria-hidden />
                      </Button>
                    </li>
                  ))}
                </ul>
              ) : (
                <div className="flex min-h-72 flex-col items-center justify-center px-6 py-12 text-center">
                  <span className="mb-4 flex size-12 items-center justify-center rounded-2xl bg-muted text-muted-foreground">
                    {filter === "Active" && todos.length > 0 ? (
                      <Check className="size-6" aria-hidden />
                    ) : (
                      <ClipboardList className="size-6" aria-hidden />
                    )}
                  </span>
                  <h2 className="text-lg font-semibold">
                    {todos.length === 0
                      ? "A fresh start."
                      : filter === "Active"
                        ? "All caught up."
                        : "No completed tasks yet."}
                  </h2>
                  <p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">
                    {todos.length === 0
                      ? "Your list is empty. Add your first task above whenever you’re ready."
                      : filter === "Active"
                        ? "Every task on your list is complete."
                        : "Tasks you check off will appear here."}
                  </p>
                </div>
              )}
            </>
          )
        )}
      </section>
      <p className="text-xs leading-5 text-muted-foreground">
        Saved for your account in this browser. Tasks stay separate from your
        study schedule and streaks.
      </p>

      <Dialog
        open={Boolean(editing)}
        onOpenChange={(open) => {
          if (!open) {
            setEditing(null);
            setSaveError("");
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit task</DialogTitle>
            <DialogDescription>Make this task work for you.</DialogDescription>
          </DialogHeader>
          <form onSubmit={saveEdit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="edit-todo-title">Task</Label>
              <Input
                id="edit-todo-title"
                value={editTitle}
                onChange={(event) => {
                  setEditTitle(event.target.value);
                  setEditError("");
                }}
                maxLength={TODO_TITLE_LIMIT}
                aria-invalid={Boolean(editError)}
                aria-describedby={editError ? "edit-todo-error" : undefined}
                className="h-11"
              />
              {editError && (
                <p
                  id="edit-todo-error"
                  role="alert"
                  className="text-sm text-destructive"
                >
                  {editError}
                </p>
              )}
            </div>
            {saveError && (
              <p role="alert" className="text-sm text-destructive">
                {saveError}
              </p>
            )}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                className="h-11"
                onClick={() => {
                  setEditing(null);
                  setSaveError("");
                }}
              >
                Cancel
              </Button>
              <Button type="submit" className="h-11">
                Save changes
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <Dialog
        open={Boolean(deleting)}
        onOpenChange={(open) => {
          if (!open) {
            setDeleting(null);
            setSaveError("");
          }
        }}
      >
        <DialogContent
          onOpenAutoFocus={(event) => {
            event.preventDefault();
            document.getElementById("cancel-delete-todo")?.focus();
          }}
        >
          <DialogHeader>
            <DialogTitle>Delete this task?</DialogTitle>
            <DialogDescription className="wrap-anywhere">
              “{deleting?.title}” will be removed from your list. This cannot be
              undone.
            </DialogDescription>
          </DialogHeader>
          {saveError && (
            <p role="alert" className="text-sm text-destructive">
              {saveError}
            </p>
          )}
          <DialogFooter>
            <Button
              id="cancel-delete-todo"
              variant="outline"
              className="h-11"
              onClick={() => {
                setDeleting(null);
                setSaveError("");
              }}
            >
              Cancel
            </Button>
            <Button
              variant="destructive"
              className="h-11"
              onClick={() => {
                if (
                  deleting &&
                  updateTodos((current) =>
                    current.filter((todo) => todo.id !== deleting.id),
                  )
                ) {
                  setDeleting(null);
                  inputRef.current?.focus();
                  toast.success("Task deleted.");
                }
              }}
            >
              Delete task
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
