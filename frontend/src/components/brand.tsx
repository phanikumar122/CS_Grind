import Link from "next/link";
import { Flame } from "lucide-react";
import { cn } from "@/lib/utils";

export function Brand({
  href = "/",
  inverted = false,
  className,
}: {
  href?: string;
  inverted?: boolean;
  className?: string;
}) {
  return (
    <Link
      href={href}
      className={cn(
        "group inline-flex items-center gap-2.5 rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-primary/60",
        className,
      )}
    >
      <span className="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground shadow-sm transition-transform group-hover:-rotate-3">
        <Flame className="size-5" strokeWidth={2.3} aria-hidden />
      </span>
      <span className="flex flex-col leading-none">
        <span
          className={cn(
            "font-mono text-[10px] font-semibold tracking-[0.16em]",
            inverted ? "text-white/60" : "text-muted-foreground",
          )}
        >
          CS_GRIND
        </span>
        <span
          className={cn(
            "font-display text-[1.35rem] font-bold leading-none tracking-tight",
            inverted ? "text-white" : "text-foreground",
          )}
        >
          Year
        </span>
      </span>
    </Link>
  );
}
