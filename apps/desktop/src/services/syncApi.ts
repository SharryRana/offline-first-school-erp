import type { SyncConflict, SyncPullResult, SyncPushRequest, SyncPushResult } from "../domain/offline";

interface Envelope<T> {
  success: boolean;
  data: T;
  error?: { code?: string; message?: string };
}

async function request<T>(baseUrl: string, path: string, init: RequestInit, accessToken?: string): Promise<T> {
  const headers = new Headers(init.headers ?? {});
  headers.set("Content-Type", "application/json");
  if (accessToken) {
    headers.set("Authorization", `Bearer ${accessToken}`);
  }

  const res = await fetch(`${baseUrl}${path}`, { ...init, headers });
  let payload: Envelope<T>;
  try {
    payload = (await res.json()) as Envelope<T>;
  } catch {
    throw new Error(`Sync API returned an invalid JSON response (HTTP ${res.status})`);
  }

  if (!res.ok || !payload.success) {
    throw new Error(payload.error?.message ?? "Sync API request failed");
  }

  return payload.data;
}

export function pushOutboxEvents(baseUrl: string, body: SyncPushRequest, accessToken?: string): Promise<SyncPushResult> {
  return request<SyncPushResult>(
    baseUrl,
    "/api/v1/sync/outbox/push",
    {
      method: "POST",
      body: JSON.stringify(body),
    },
    accessToken,
  );
}

export function pullChanges(baseUrl: string, stream: string, cursor: string, limit: number, accessToken?: string): Promise<SyncPullResult> {
  const params = new URLSearchParams({ stream, cursor, limit: String(limit) });
  return request<SyncPullResult>(baseUrl, `/api/v1/sync/changes/pull?${params.toString()}`, { method: "GET" }, accessToken);
}

export function listConflicts(baseUrl: string, accessToken?: string): Promise<SyncConflict[]> {
  return request<SyncConflict[]>(baseUrl, "/api/v1/sync/conflicts", { method: "GET" }, accessToken);
}

export function resolveConflict(baseUrl: string, conflictID: string, resolution: string, accessToken?: string): Promise<{ status: string }> {
  return request<{ status: string }>(
    baseUrl,
    `/api/v1/sync/conflicts/${conflictID}/resolve`,
    {
      method: "POST",
      body: JSON.stringify({ resolution }),
    },
    accessToken,
  );
}
