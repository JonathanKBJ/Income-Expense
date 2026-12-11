import { apiFetch } from "./client";

export interface TelegramStatus {
  isUserLinked: boolean;
  telegramUsername?: string;
  isGroupLinked: boolean;
  telegramChatId?: string;
}

export interface GenerateLinkCodeResponse {
  code: string;
  expiresAt: string;
  expiresIn: number;
}

export async function getTelegramStatus(): Promise<TelegramStatus> {
  return apiFetch("/api/me/telegram/status");
}

export async function generateTelegramLinkCode(): Promise<GenerateLinkCodeResponse> {
  return apiFetch("/api/me/telegram/link-code", {
    method: "POST",
  });
}

export interface ServiceQuotaItem {
  name: string;
  usedToday: number;
  dailyLimit: number;
  remainingToday: number;
  unit: string;
  percentUsed: number;
  note: string;
}

export interface TelegramUsageStats {
  date: string;
  gemini: ServiceQuotaItem;
  cloudflare: ServiceQuotaItem;
  render: ServiceQuotaItem;
  database: ServiceQuotaItem;
  totalTransactions: number;
}

export async function getTelegramUsageStats(): Promise<TelegramUsageStats> {
  return apiFetch("/api/me/telegram/usage");
}

export interface MCPToken {
  id: string;
  userId: string;
  groupId: string;
  name: string;
  scopes: string;
  lastUsedAt?: string;
  revokedAt?: string;
  createdAt: string;
}

export interface CreateMCPTokenResponse {
  token: string;
  tokenInfo: MCPToken;
}

export async function listMCPTokens(): Promise<{ tokens: MCPToken[] }> {
  return apiFetch("/api/me/mcp-tokens");
}

export async function createMCPToken(name: string, scopes = "read,write"): Promise<CreateMCPTokenResponse> {
  return apiFetch("/api/me/mcp-tokens", {
    method: "POST",
    body: JSON.stringify({ name, scopes }),
  });
}

export async function revokeMCPToken(id: string): Promise<{ message: string }> {
  return apiFetch(`/api/me/mcp-tokens/${id}`, {
    method: "DELETE",
  });
}
