import { AppShell } from "@/components/layout/app-shell";
import { connection } from "next/server";
import { isLaunchLocked } from "@/lib/launch";

export default async function AppLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  await connection();
  // This server-only value must be evaluated per request after connection().
  // eslint-disable-next-line react-hooks/purity
  const now = Date.now();
  const locked = isLaunchLocked(now);
  return (
    <AppShell launchServerNow={locked ? now : null}>
      {locked ? null : children}
    </AppShell>
  );
}
