import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, apiFetch, validationFields } from "./api";

describe("apiFetch", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("rejects an HTML success response before it can crash a view", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response("<html>Unavailable</html>")),
    );
    await expect(apiFetch("/api/test")).rejects.toMatchObject({
      code: "INVALID_RESPONSE",
    });
  });

  it("allows an empty 204 response", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response(null, { status: 204 })),
    );
    await expect(apiFetch("/api/test")).resolves.toBeUndefined();
  });

  it("returns JSON and keeps server validation errors", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(Response.json({ enabled: false }))
      .mockResolvedValueOnce(
        Response.json(
          {
            error: {
              code: "VALIDATION_ERROR",
              message: "Invalid email",
              details: { fields: { email: "Enter a valid email" } },
            },
          },
          { status: 422 },
        ),
      );
    vi.stubGlobal("fetch", fetchMock);
    await expect(apiFetch("/api/test")).resolves.toEqual({ enabled: false });
    await expect(apiFetch("/api/test")).rejects.toMatchObject({
      status: 422,
      details: { fields: { email: "Enter a valid email" } },
    });
  });
});

describe("validationFields", () => {
  it("extracts string field errors from an ApiError", () => {
    const error = new ApiError(
      422,
      "VALIDATION_ERROR",
      "Please correct the highlighted fields.",
      {
        fields: {
          email: "enter a valid email address",
          password: "password must be at least 12 characters",
          count: 3,
        },
      },
    );
    expect(validationFields(error)).toEqual({
      email: "enter a valid email address",
      password: "password must be at least 12 characters",
    });
  });

  it("returns an empty object for other errors or missing details", () => {
    expect(validationFields(new Error("boom"))).toEqual({});
    expect(validationFields(new ApiError(401, "UNAUTHORIZED", "no"))).toEqual(
      {},
    );
    expect(
      validationFields(
        new ApiError(422, "VALIDATION_ERROR", "bad", { fields: "nope" }),
      ),
    ).toEqual({});
    expect(validationFields(null)).toEqual({});
  });

  it("keeps the status, code, details, and request id on ApiError", () => {
    const error = new ApiError(
      409,
      "WHITEBOARD_VERSION_CONFLICT",
      "changed",
      { current_version: 3 },
      "req-1",
    );
    expect(error.status).toBe(409);
    expect(error.code).toBe("WHITEBOARD_VERSION_CONFLICT");
    expect(error.details?.current_version).toBe(3);
    expect(error.requestId).toBe("req-1");
    expect(error.message).toBe("changed");
  });
});
