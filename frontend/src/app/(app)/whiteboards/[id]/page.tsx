import type { Metadata } from "next";
import { WhiteboardEditor } from "@/components/whiteboards/whiteboard-editor";

export const metadata: Metadata = {
  title: "Whiteboard",
};

export default function WhiteboardEditorPage() {
  return <WhiteboardEditor />;
}
