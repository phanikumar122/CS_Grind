// Custom Cloudflare Worker entrypoint wrapping the OpenNext Next.js handler
// so Cron Triggers can wake the InstaBox backend before the 20:30 IST reminder job.

// @ts-expect-error .open-next/worker.js is generated during `opennextjs-cloudflare build`.
import openNextHandler from "./.open-next/worker.js";

interface WorkerEnv {
  API_INTERNAL_URL?: string;
}

interface ExecutionContextLike {
  waitUntil(promise: Promise<unknown>): void;
}

interface ScheduledControllerLike {
  cron: string;
}

interface OpenNextWorkerHandler {
  fetch(
    request: Request,
    env: WorkerEnv,
    ctx: ExecutionContextLike,
  ): Promise<Response>;
}

const handler = openNextHandler as OpenNextWorkerHandler;

async function wakeBackend(
  apiInternalUrl: string | undefined,
  cron: string,
): Promise<void> {
  const base = apiInternalUrl?.trim().replace(/\/+$/, "") ?? "";
  if (!base || base.includes("<machine-id>")) {
    console.warn("wakeBackend skipped: API_INTERNAL_URL is not configured", {
      cron,
    });
    return;
  }

  let target: URL;
  try {
    target = new URL(`${base}/readyz`);
  } catch {
    console.warn("wakeBackend skipped: invalid API_INTERNAL_URL", { cron });
    return;
  }
  if (target.protocol !== "https:" && target.protocol !== "http:") {
    console.warn("wakeBackend skipped: unsupported URL protocol", { cron });
    return;
  }

  try {
    const res = await fetch(target.toString(), {
      method: "GET",
      headers: {
        Accept: "application/json",
        "User-Agent": "cs-grind-year-wake-cron/1.0",
      },
      cache: "no-store",
      signal: AbortSignal.timeout(25_000),
    });
    console.log("wakeBackend completed", {
      cron,
      status: res.status,
      ok: res.ok,
    });
  } catch (err) {
    console.error("wakeBackend failed", {
      cron,
      error: err instanceof Error ? err.message : "unknown error",
    });
  }
}

const worker = {
  fetch(request: Request, env: WorkerEnv, ctx: ExecutionContextLike) {
    return handler.fetch(request, env, ctx);
  },

  scheduled(
    controller: ScheduledControllerLike,
    env: WorkerEnv,
    ctx: ExecutionContextLike,
  ) {
    ctx.waitUntil(wakeBackend(env.API_INTERNAL_URL, controller.cron));
  },
};

export default worker;
