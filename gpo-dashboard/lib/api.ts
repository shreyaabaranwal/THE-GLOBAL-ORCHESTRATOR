const API_URL = process.env.NEXT_PUBLIC_API_URL;

// Skips ngrok's browser interstitial warning page, which otherwise
// returns HTML instead of JSON on the free tier.
const NGROK_HEADERS = { "ngrok-skip-browser-warning": "true" };

export interface SystemStatus {
  argo: { app: string; syncStatus: string; health: string; revision: string };
  canary: { service: string; phase: string; weight: number; maxWeight: number };
  policies: { name: string; action: string; ready: boolean }[];
}

export interface DeployRequest {
  service: string;
  region: string;
  version: string;
  replicas: number;
}

export const isLiveMode = Boolean(API_URL);

export async function fetchStatus(): Promise<SystemStatus | null> {
  if (!API_URL) return null;
  try {
    const res = await fetch(`${API_URL}/status`, {
      cache: "no-store",
      headers: NGROK_HEADERS,
    });
    if (!res.ok) throw new Error("bad response");
    return res.json();
  } catch {
    return null;
  }
}

export async function triggerDeploy(
  req: DeployRequest
): Promise<{ status: string; service?: string; error?: string }> {
  if (!API_URL) {
    return { status: "failed", error: "NEXT_PUBLIC_API_URL not configured" };
  }
  try {
    const res = await fetch(`${API_URL}/deploy`, {
      method: "POST",
      headers: { "Content-Type": "application/json", ...NGROK_HEADERS },
      body: JSON.stringify(req),
    });
    return await res.json();
  } catch (err) {
    return { status: "failed", error: String(err) };
  }
}
