import type { Metadata } from "next";
import { TodoView } from "@/components/todo/todo-view";

export const metadata: Metadata = { title: "To-Do" };

export default function TodoPage() {
  return <TodoView />;
}
