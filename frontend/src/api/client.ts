export const API_BASE = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080";

// Custom event dispatched when the server returns 401 (token expired/invalid).
// App.tsx listens for this to trigger logout without a hard reload.
export const AUTH_EXPIRED_EVENT = "auth:expired";

// Custom event dispatched when backend requests are slow or retrying (e.g. Render cold start).
export const BACKEND_WAKING_EVENT = "backend:waking";

// Key prefix for stale-while-revalidate transaction caches stored in localStorage.
export const TX_CACHE_PREFIX = "tx_cache_v1:";

const SLOW_REQUEST_MS = 3000;
const RETRY_DELAYS_MS = [2000, 4000, 6000];
const RETRYABLE_STATUSES = new Set([502, 503, 504]);

let slowRequestCount = 0;
let warmUpStarted = false;

function dispatchWaking(waking: boolean) {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new CustomEvent(BACKEND_WAKING_EVENT, { detail: { waking } }));
}

function trackSlowRequest() {
  let markedSlow = false;
  let finished = false;

  const markSlowNow = () => {
    if (finished || markedSlow) return;
    markedSlow = true;
    slowRequestCount += 1;
    if (slowRequestCount === 1) {
      dispatchWaking(true);
    }
  };

  const timer =
    typeof window !== "undefined" ? window.setTimeout(markSlowNow, SLOW_REQUEST_MS) : undefined;

  const done = () => {
    if (finished) return;
    finished = true;
    if (timer !== undefined && typeof window !== "undefined") {
      window.clearTimeout(timer);
    }
    if (markedSlow) {
      slowRequestCount = Math.max(0, slowRequestCount - 1);
      if (slowRequestCount === 0) {
        dispatchWaking(false);
      }
    }
  };

  return { markSlowNow, done };
}

function sleep(ms: number) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export function clearTransactionCache(): void {
  try {
    const keys = Object.keys(localStorage);
    for (const key of keys) {
      if (key.startsWith(TX_CACHE_PREFIX)) {
        localStorage.removeItem(key);
      }
    }
  } catch {
    // Ignore storage errors (e.g. private browsing restrictions)
  }
}

export function warmUpBackend(): void {
  if (warmUpStarted || typeof window === "undefined") return;
  warmUpStarted = true;

  const tracker = trackSlowRequest();
  void fetch(`${API_BASE}/health`, { method: "GET", cache: "no-store" })
    .catch(() => {
      // Best-effort wake-up ping; subsequent apiFetch calls handle retries/errors.
    })
    .finally(() => {
      tracker.done();
    });
}

export async function apiFetch(endpoint: string, options: RequestInit = {}) {
  const token = localStorage.getItem("auth_token");
  const method = (options.method || "GET").toUpperCase();
  const canRetry = method === "GET" || method === "HEAD";

  const headers = {
    "Content-Type": "application/json",
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...options.headers,
  };

  const tracker = trackSlowRequest();
  try {
    let response: Response | undefined;
    const maxAttempts = canRetry ? RETRY_DELAYS_MS.length + 1 : 1;

    for (let attempt = 0; attempt < maxAttempts; attempt++) {
      try {
        response = await fetch(`${API_BASE}${endpoint}`, {
          ...options,
          headers,
        });
      } catch (err) {
        const isAbort = err instanceof Error && err.name === "AbortError";
        if (!canRetry || isAbort || attempt >= RETRY_DELAYS_MS.length) {
          throw err;
        }
        tracker.markSlowNow();
        await sleep(RETRY_DELAYS_MS[attempt]);
        continue;
      }

      if (canRetry && RETRYABLE_STATUSES.has(response.status) && attempt < RETRY_DELAYS_MS.length) {
        tracker.markSlowNow();
        await sleep(RETRY_DELAYS_MS[attempt]);
        continue;
      }

      break;
    }

    if (!response) {
      throw new Error("Network error");
    }

    if (response.status === 401) {
      // Token expired or invalid — clear storage and notify the app via event.
      // Using a custom event avoids a hard reload loop when the hook fires before
      // the auth state has been checked (e.g. useTransactions mounting on the
      // login page before isAuthenticated is confirmed).
      localStorage.removeItem("auth_token");
      localStorage.removeItem("auth_user");
      localStorage.removeItem("active_group");
      localStorage.removeItem("active_group_id");
      clearTransactionCache();
      window.dispatchEvent(new Event(AUTH_EXPIRED_EVENT));
      throw new Error("Session expired. Please log in again.");
    }

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({ error: "Network error" }));
      throw new Error(errorData.error || `HTTP ${response.status}`);
    }

    // Handle empty responses (like 204 No Content)
    if (response.status === 204) {
      return null;
    }

    return response.json();
  } finally {
    tracker.done();
  }
}
