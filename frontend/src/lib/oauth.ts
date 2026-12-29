export type OAuthProvider = "google" | "github";
export type OAuthProviders = Record<OAuthProvider, boolean>;

const messages: Record<string, string> = {
  expired: "That sign-in request expired. Please try again.",
  cancelled: "Sign-in was cancelled. You can try again or use another method.",
  email_unverified:
    "Verify an email address in your Google or GitHub account, then try again.",
  link_required:
    "Use your existing sign-in method, then connect Google or GitHub in Settings. Your progress will stay with your account.",
  account_in_use:
    "That provider account is already connected to another CS Grind account.",
  session_expired:
    "Your session expired. Sign in again before connecting an account.",
  failed:
    "Sign-in could not be completed. Please try again or use email and password.",
};

export function oauthErrorMessage(code: string | null): string | null {
  if (!code) return null;
  return messages[code] ?? messages.failed;
}
