import type { Metadata } from "next";
import { AccountActionForm } from "@/components/auth/account-action-form";
export const metadata: Metadata = {
  title: "Verify email",
  robots: { index: false, follow: false },
  referrer: "no-referrer",
};
export default function Page() {
  return <AccountActionForm mode="verify" />;
}
