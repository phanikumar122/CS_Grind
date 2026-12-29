import type { Metadata } from "next";
import { ReviewView } from "@/components/review/review-view";
export const metadata: Metadata = { title: "Weekly review & backlog" };
export default function Page() {
  return <ReviewView />;
}
