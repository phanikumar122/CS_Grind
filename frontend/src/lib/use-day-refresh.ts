"use client";

import { useEffect, useState } from "react";
import { istDateKey, millisecondsToISTMidnight } from "@/lib/calendar";

// Refresh date-sensitive views at IST midnight and after returning to an idle tab.
export function useDayRefresh(): number {
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    let currentDay = istDateKey();
    let timer: ReturnType<typeof setTimeout>;
    function checkDay() {
      const nextDay = istDateKey();
      if (nextDay !== currentDay) {
        currentDay = nextDay;
        setRevision((value) => value + 1);
      }
    }
    function schedule() {
      timer = setTimeout(() => {
        checkDay();
        schedule();
      }, millisecondsToISTMidnight() + 100);
    }
    function onResume() {
      if (document.visibilityState !== "visible") return;
      checkDay();
      clearTimeout(timer);
      schedule();
    }
    schedule();
    window.addEventListener("focus", onResume);
    document.addEventListener("visibilitychange", onResume);
    return () => {
      clearTimeout(timer);
      window.removeEventListener("focus", onResume);
      document.removeEventListener("visibilitychange", onResume);
    };
  }, []);

  return revision;
}
