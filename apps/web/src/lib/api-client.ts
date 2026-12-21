export function createIdempotencyKey(prefix: string): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return `${prefix}_${crypto.randomUUID()}`;
  }
  return `${prefix}_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`;
}

export async function safeParseJson<T = Record<string, unknown>>(
  res: Response
): Promise<{ data: T | null; rawText: string; errorMessage: string | null }> {
  const rawText = await res.text();
  const trimmed = rawText.trim();
  if (!trimmed) {
    return {
      data: null,
      rawText,
      errorMessage: res.ok ? null : `Server returned HTTP ${res.status} with an empty response.`,
    };
  }
  try {
    const parsed = JSON.parse(trimmed) as T & { error?: string };
    const errMsg = !res.ok
      ? parsed?.error || `Request failed (HTTP ${res.status}).`
      : null;
    return { data: parsed, rawText, errorMessage: errMsg };
  } catch {
    const snippet = trimmed.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ").slice(0, 140);
    return {
      data: null,
      rawText,
      errorMessage: `Request failed (HTTP ${res.status}): ${snippet || "Unexpected non-JSON server response."}`,
    };
  }
}
