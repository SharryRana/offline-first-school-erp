const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? "http://localhost:8080";

export function getToken(): string {
  return localStorage.getItem("admin_token") ?? "";
}

export function setToken(token: string): void {
  localStorage.setItem("admin_token", token);
}

export async function apiRequest(path: string, init?: RequestInit): Promise<any> {
  const headers = new Headers(init?.headers ?? {});
  headers.set("Content-Type", "application/json");

  const token = getToken();
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    headers,
  });

  const data = await res.json();
  if (!res.ok) {
    throw new Error(data?.error?.message ?? "Request failed");
  }

  return data?.data;
}
