import { cookies } from "next/headers";

export const GO_API_BASE_URL = (
  process.env.GO_API_BASE_URL || "http://127.0.0.1:8080"
).replace(/\/+$/, "");

/**
 * Returns true when Next.js SSR should read from the Go backend over HTTP
 * instead of opening a local SQLite file (automatically enabled when deploying
 * `apps/web` separately from `apps/api`, e.g., Vercel -> Render, or via USE_GO_API_SSR=true).
 */
export function shouldUseRemoteGoSSR(): boolean {
  if (process.env.USE_GO_API_SSR === "true") return true;
  if (process.env.USE_GO_API_SSR === "false") return false;
  const base = GO_API_BASE_URL.toLowerCase();
  return !base.includes("127.0.0.1") && !base.includes("localhost");
}

/**
 * Server-side authenticated fetch helper forwarding the user's `animora_session`
 * cookie directly to the Go API control plane.
 */
export async function fetchGoSSR<T>(path: string): Promise<T | null> {
  const cookieStore = await cookies();
  const sessionCookie = cookieStore.get("animora_session")?.value;
  const headers: Record<string, string> = {
    Accept: "application/json",
  };
  if (sessionCookie) {
    headers.Cookie = `animora_session=${sessionCookie}`;
  }

  try {
    const res = await fetch(`${GO_API_BASE_URL}${path}`, {
      method: "GET",
      headers,
      cache: "no-store",
    });
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  }
}
