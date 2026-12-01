import { afterEach, describe, expect, it, vi } from "vitest";

import { listConflicts } from "./syncApi";

describe("sync API", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("reports the HTTP status when the server returns invalid JSON", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("service unavailable", { status: 503 })));

    await expect(listConflicts("http://localhost:8080")).rejects.toThrow(
      "Sync API returned an invalid JSON response (HTTP 503)",
    );
  });

  it("preserves error messages from API envelopes", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(
      JSON.stringify({ success: false, error: { message: "Session expired" } }),
      { status: 401 },
    )));

    await expect(listConflicts("http://localhost:8080")).rejects.toThrow("Session expired");
  });
});
