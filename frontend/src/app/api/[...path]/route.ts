import { NextRequest } from "next/server";
import { isLaunchLocked, LAUNCH_AT } from "@/lib/launch";

export const dynamic = "force-dynamic";

const FORWARD_HEADERS = [
  "accept",
  "content-type",
  "cookie",
  "origin",
  "referer",
  "user-agent",
  "x-csrf-token",
  "x-request-id",
];

const NULL_BODY_STATUSES = new Set([101, 204, 205, 304]);

async function proxy(
  req: NextRequest,
  context: { params: Promise<{ path: string[] }> },
) {
  const base = (process.env.API_INTERNAL_URL ?? "http://localhost:8080").replace(
    /\/+$/,
    "",
  );
  const { path } = await context.params;
  // Keep sign-in, account recovery, and the public landing page available.
  // Feature data and mutations remain locked even when requested directly.
  if (
    isLaunchLocked(Date.now()) &&
    !(path[0] === "v1" && ["auth", "public"].includes(path[1]))
  ) {
    return Response.json(
      {
        error: {
          code: "LAUNCH_LOCKED",
          message: "All pages unlock January 1, 2027 at 12:00 AM IST.",
        },
      },
      {
        status: 423,
        headers: {
          "Cache-Control": "no-store",
          "Retry-After": new Date(LAUNCH_AT).toUTCString(),
        },
      },
    );
  }
  const target = `${base}/api/${path.join("/")}${req.nextUrl.search}`;

  const headers = new Headers();
  for (const name of FORWARD_HEADERS) {
    const value = req.headers.get(name);
    if (value) headers.set(name, value);
  }

  const hasBody = !["GET", "HEAD"].includes(req.method);
  const upstream = await fetch(target, {
    method: req.method,
    headers,
    body: hasBody ? await req.arrayBuffer() : undefined,
    redirect: "manual",
    cache: "no-store",
  });

  const out = new Headers();
  for (const name of [
    "content-type",
    "location",
    "cache-control",
    "referrer-policy",
    "x-request-id",
  ]) {
    const value = upstream.headers.get(name);
    if (value) out.set(name, value);
  }
  for (const cookie of upstream.headers.getSetCookie()) {
    out.append("set-cookie", cookie);
  }

  const body =
    req.method === "HEAD" || NULL_BODY_STATUSES.has(upstream.status)
      ? null
      : upstream.body;

  return new Response(body, {
    status: upstream.status,
    headers: out,
  });
}

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
export const OPTIONS = proxy;
