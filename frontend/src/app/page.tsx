import type { Metadata } from "next";
import { LandingPage } from "@/components/landing/landing-page";

export const metadata: Metadata = {
  title: "CS Grind Year — Your daily coding plan",
  description:
    "Build a consistent coding habit with a daily plan for DSA, software engineering, and Agentic AI. Practice, track your progress, and pick up where you left off.",
};

export default function Home() {
  return <LandingPage />;
}
