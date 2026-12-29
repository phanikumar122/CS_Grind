import type { Metadata } from "next";
import { LandingPage } from "@/components/landing/landing-page";

export const metadata: Metadata = {
  title: "CS Grind Year — DSA, Software Engineering & Agentic AI, planned to the day.",
  description:
    "A year-round preparation platform for DSA, software engineering, and Agentic AI: daily tracks, streaks, an Excalidraw whiteboard, and 8:30 PM IST reminders.",
};

export default function Home() {
  return <LandingPage />;
}
