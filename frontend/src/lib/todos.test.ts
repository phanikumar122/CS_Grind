import { describe, expect, it } from "vitest";
import { parseTodos, todoStorageKey, TODO_TITLE_LIMIT } from "./todos";

describe("personal to-do storage", () => {
  it("starts empty without creating study or example tasks", () => {
    expect(parseTodos(null)).toEqual([]);
    expect(parseTodos("[]")).toEqual([]);
  });

  it("keeps each account's tasks separate", () => {
    expect(todoStorageKey("first-user")).not.toBe(
      todoStorageKey("second-user"),
    );
  });

  it("round-trips only the user's task data", () => {
    const tasks = [{ id: "task-1", title: "My own task", completed: false }];
    expect(parseTodos(JSON.stringify(tasks))).toEqual(tasks);
  });

  it("rejects corrupt data instead of silently replacing saved tasks", () => {
    for (const value of [
      "broken",
      "null",
      "{}",
      '[{"id":"1"}]',
      JSON.stringify([{ id: "1", title: " ", completed: false }]),
      JSON.stringify([
        { id: "1", title: "x".repeat(TODO_TITLE_LIMIT + 1), completed: false },
      ]),
      JSON.stringify([{ id: "1", title: "Task", completed: "false" }]),
      JSON.stringify(
        Array(2).fill({ id: "duplicate", title: "Task", completed: false }),
      ),
    ])
      expect(() => parseTodos(value)).toThrow();
  });
});
