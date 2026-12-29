import type { Metadata } from "next";
import { WhiteboardsView } from "@/components/whiteboards/whiteboards-view";

export const metadata: Metadata = {
  title: "Whiteboards",
};

export default function WhiteboardsPage() {
  return <WhiteboardsView />;
}
