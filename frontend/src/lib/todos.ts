export interface Todo {
  id: string;
  title: string;
  completed: boolean;
}

export const TODO_TITLE_LIMIT = 300;

export function todoStorageKey(userId: string): string {
  return `cs-grind:todos:v1:${userId}`;
}

export function parseTodos(raw: string | null): Todo[] {
  if (raw === null) return [];
  const value: unknown = JSON.parse(raw);
  if (!Array.isArray(value)) throw new Error("Invalid task list");
  const ids = new Set<string>();
  return value.map((item: unknown) => {
    if (
      typeof item !== "object" ||
      item === null ||
      !("id" in item) ||
      typeof item.id !== "string" ||
      !item.id ||
      ids.has(item.id) ||
      !("title" in item) ||
      typeof item.title !== "string" ||
      !item.title.trim() ||
      item.title.length > TODO_TITLE_LIMIT ||
      !("completed" in item) ||
      typeof item.completed !== "boolean"
    )
      throw new Error("Invalid task");
    ids.add(item.id);
    return { id: item.id, title: item.title, completed: item.completed };
  });
}
