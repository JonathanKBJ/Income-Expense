import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { message } from "antd";
import { useLanguage } from "../contexts/LanguageContext";
import { TX_CACHE_PREFIX } from "../api/client";
import type {
  CompactTransaction,
  CreateTransactionRequest,
  MomChangeMap,
  Transaction,
  TransactionSummary,
  UpdateTransactionRequest,
} from "../types/transaction";
import * as api from "../api/transactions";

const MAX_CACHE_ENTRIES = 6;

interface CachedTransactionsPayload {
  transactions: Transaction[];
  summary: TransactionSummary;
  prevMonthTransactions: CompactTransaction[];
  cachedAt: number;
}

function buildCacheKey(month: number, year: number, groupId?: string | null): string | null {
  try {
    const rawUser = localStorage.getItem("auth_user");
    if (!rawUser) return null;
    const parsed = JSON.parse(rawUser) as { id?: string };
    if (!parsed?.id) return null;
    const resolvedGroup = groupId || localStorage.getItem("active_group_id") || "default";
    return `${TX_CACHE_PREFIX}${parsed.id}:${resolvedGroup}:${year}-${month}`;
  } catch {
    return null;
  }
}

function stripReceipts(txs: Transaction[]): Transaction[] {
  return txs.map((tx) => ({ ...tx, receiptImage: undefined }));
}

function readCache(key: string | null): CachedTransactionsPayload | null {
  if (!key) return null;
  try {
    const raw = localStorage.getItem(key);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as CachedTransactionsPayload;
    if (!Array.isArray(parsed?.transactions) || !parsed?.summary) return null;
    return {
      transactions: parsed.transactions,
      summary: parsed.summary,
      prevMonthTransactions: Array.isArray(parsed.prevMonthTransactions)
        ? parsed.prevMonthTransactions
        : [],
      cachedAt: typeof parsed.cachedAt === "number" ? parsed.cachedAt : 0,
    };
  } catch {
    return null;
  }
}

function writeCache(
  key: string | null,
  transactions: Transaction[],
  summary: TransactionSummary,
  prevMonthTransactions: CompactTransaction[]
): void {
  if (!key) return;
  try {
    const payload: CachedTransactionsPayload = {
      transactions: stripReceipts(transactions),
      summary,
      prevMonthTransactions,
      cachedAt: Date.now(),
    };
    localStorage.setItem(key, JSON.stringify(payload));

    const entries: Array<{ key: string; cachedAt: number }> = [];
    for (const k of Object.keys(localStorage)) {
      if (!k.startsWith(TX_CACHE_PREFIX)) continue;
      let ts = 0;
      try {
        const parsed = JSON.parse(localStorage.getItem(k) || "{}") as { cachedAt?: number };
        ts = typeof parsed.cachedAt === "number" ? parsed.cachedAt : 0;
      } catch {
        ts = 0;
      }
      entries.push({ key: k, cachedAt: ts });
    }
    if (entries.length > MAX_CACHE_ENTRIES) {
      entries.sort((a, b) => a.cachedAt - b.cachedAt);
      const excess = entries.length - MAX_CACHE_ENTRIES;
      for (let i = 0; i < excess; i++) {
        localStorage.removeItem(entries[i].key);
      }
    }
  } catch {
    // Ignore quota or storage errors; live data remains in memory.
  }
}

/**
 * Compute the previous month/year given a current month and year.
 */
function getPreviousMonth(month: number, year: number): { month: number; year: number } {
  if (month === 1) return { month: 12, year: year - 1 };
  return { month: month - 1, year };
}

/**
 * Build a composite key for matching transactions across months.
 * Matches by userId (wallet owner) + category + description + type.
 * This mirrors the clone/copy logic which preserves these fields.
 */
function makeMomKey(tx: CompactTransaction): string {
  const uid = tx.userId ?? "__nobody__";
  return `${uid}|${tx.type}|${tx.category}|${(tx.description || "").trim().toLowerCase()}`;
}

/**
 * Compute month-over-month change data by matching current transactions
 * against previous month transactions using the composite key.
 */
function computeMomChanges(
  currentTxs: Transaction[],
  prevTxs: CompactTransaction[]
): MomChangeMap {
  const map: MomChangeMap = {};

  // Build lookup from previous month
  const prevLookup: Record<string, CompactTransaction> = {};
  for (const pt of prevTxs) {
    const key = makeMomKey(pt);
    if (!prevLookup[key]) {
      prevLookup[key] = pt;
    }
  }

  for (const ct of currentTxs) {
    const key = makeMomKey(ct);
    const prev = prevLookup[key];
    if (prev) {
      const pct = prev.amount > 0
        ? Math.round(((ct.amount - prev.amount) / prev.amount) * 1000) / 10
        : ct.amount > 0 ? 100 : 0;
      map[ct.id] = {
        previousAmount: prev.amount,
        currentAmount: ct.amount,
        percentChange: pct,
        isNew: false,
        isUnchanged: ct.amount === prev.amount,
        prevTxId: prev.id,
      };
    }
  }

  return map;
}

/**
 * Compute summary from a transactions array (mirrors backend aggregation logic).
 */
function computeSummary(transactions: Transaction[]): TransactionSummary {
  const summary: TransactionSummary = { totalIncome: 0, totalPaid: 0, totalPending: 0 };
  for (const t of transactions) {
    if (t.type === "INCOME") {
      summary.totalIncome += t.amount;
    } else {
      if (t.status === "PAID") {
        summary.totalPaid += t.paidAmount ?? 0;
      } else if (t.status === "PENDING") {
        summary.totalPending += t.amount;
      }
    }
  }
  return summary;
}

interface UseTransactionsReturn {
  transactions: Transaction[];
  summary: TransactionSummary;
  loading: boolean;
  isRefreshingFromCache: boolean;
  error: string | null;
  month: number;
  year: number;
  setMonth: (m: number) => void;
  setYear: (y: number) => void;
  refresh: () => Promise<void>;
  create: (req: CreateTransactionRequest) => Promise<void>;
  createBatch: (reqs: CreateTransactionRequest[]) => Promise<void>;
  update: (id: string, req: UpdateTransactionRequest) => Promise<void>;
  remove: (id: string) => Promise<void>;
  removeBatch: (ids: string[]) => Promise<void>;
  momChanges: MomChangeMap;
}

const defaultSummary: TransactionSummary = {
  totalIncome: 0,
  totalPaid: 0,
  totalPending: 0,
};

/**
 * Custom hook that manages transaction state, month/year navigation,
 * and all CRUD operations. Acts as the central state manager for the app.
 *
 * Performance optimizations:
 * - Stale-while-revalidate cache in localStorage (receiptImage stripped, max 6 entries)
 *   renders last-known totals instantly while refreshing live data in the background.
 * - Previous month uses a lightweight "compact" endpoint (no receipt images, no JOINs).
 * - Create/Update/Delete use optimistic UI updates — local state is updated immediately
 *   after the API call succeeds, avoiding a full re-fetch. Falls back to full refresh on error.
 */
export function useTransactions(groupId?: string | null): UseTransactionsReturn {
  const { t } = useLanguage();
  const [month, setMonth] = useState(() => {
    const saved = localStorage.getItem("filter_month");
    return saved ? parseInt(saved, 10) : new Date().getMonth() + 1;
  });
  const [year, setYear] = useState(() => {
    const saved = localStorage.getItem("filter_year");
    return saved ? parseInt(saved, 10) : new Date().getFullYear();
  });
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [summary, setSummary] = useState<TransactionSummary>(defaultSummary);
  const [loading, setLoading] = useState(true);
  const [isRefreshingFromCache, setIsRefreshingFromCache] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Previous month transactions for MoM comparison (compact format)
  const [prevMonthTransactions, setPrevMonthTransactions] = useState<CompactTransaction[]>([]);
  const prevMonthRef = useRef<CompactTransaction[]>([]);
  const cacheKeyRef = useRef<string | null>(null);
  const requestIdRef = useRef(0);

  const momChanges = useMemo(
    () => computeMomChanges(transactions, prevMonthTransactions),
    [transactions, prevMonthTransactions]
  );

  const fetchForPeriod = useCallback(
    async (
      targetMonth: number,
      targetYear: number,
      targetGroupId: string | null | undefined,
      hasCache: boolean
    ) => {
      const reqId = ++requestIdRef.current;
      const cacheKey = buildCacheKey(targetMonth, targetYear, targetGroupId);
      cacheKeyRef.current = cacheKey;

      if (hasCache) {
        setLoading(false);
        setIsRefreshingFromCache(true);
      } else {
        setLoading(true);
        setIsRefreshingFromCache(false);
      }
      setError(null);

      try {
        const prev = getPreviousMonth(targetMonth, targetYear);
        const [data, prevData] = await Promise.all([
          api.getTransactions(targetMonth, targetYear),
          api.getTransactionsCompact(prev.month, prev.year),
        ]);
        if (reqId !== requestIdRef.current) return;
        setTransactions(data.transactions);
        setSummary(data.summary);
        setPrevMonthTransactions(prevData.transactions);
        prevMonthRef.current = prevData.transactions;
        writeCache(cacheKey, data.transactions, data.summary, prevData.transactions);
      } catch (err) {
        if (reqId !== requestIdRef.current) return;
        setError(err instanceof Error ? err.message : "Failed to fetch");
      } finally {
        if (reqId === requestIdRef.current) {
          setLoading(false);
          setIsRefreshingFromCache(false);
        }
      }
    },
    []
  );

  /**
   * Full refresh — fetches current month (full) + previous month (compact) in parallel.
   * Called on retry, polling, or as fallback after a failed CRUD operation.
   */
  const refresh = useCallback(async () => {
    const cacheKey = buildCacheKey(month, year, groupId);
    await fetchForPeriod(month, year, groupId, Boolean(readCache(cacheKey)));
  }, [fetchForPeriod, month, year, groupId]);

  // Hydrate from cache (if available) and fetch live data when month/year/group changes
  useEffect(() => {
    localStorage.setItem("filter_month", month.toString());
    localStorage.setItem("filter_year", year.toString());

    const cacheKey = buildCacheKey(month, year, groupId);
    cacheKeyRef.current = cacheKey;
    const cached = readCache(cacheKey);
    if (cached) {
      setTransactions(cached.transactions);
      setSummary(cached.summary);
      setPrevMonthTransactions(cached.prevMonthTransactions);
      prevMonthRef.current = cached.prevMonthTransactions;
    } else {
      setTransactions([]);
      setSummary(defaultSummary);
      setPrevMonthTransactions([]);
      prevMonthRef.current = [];
    }

    void fetchForPeriod(month, year, groupId, Boolean(cached));
  }, [fetchForPeriod, month, year, groupId]);

  /**
   * Create a transaction with optimistic UI update.
   * Inserts the returned transaction into local state without a full re-fetch.
   * Falls back to full refresh on error.
   */
  const create = useCallback(
    async (req: CreateTransactionRequest) => {
      try {
        const created = await api.createTransaction(req);
        setTransactions((prev) => {
          // Insert at the front to match server sort order (date DESC, created_at DESC)
          const next = [created, ...prev];
          const nextSummary = computeSummary(next);
          setSummary(nextSummary);
          writeCache(cacheKeyRef.current, next, nextSummary, prevMonthRef.current);
          return next;
        });
        if (created.type === "EXPENSE" && created.status === "PAID" && created.creditPostingStatus === "MANUAL_REQUIRED") {
          message.warning(t.creditPage.dashboardManualNotice, 8);
        }
      } catch (err) {
        // On error, fall back to full refresh to ensure consistency
        await refresh();
        throw err;
      }
    },
    [refresh, t.creditPage.dashboardManualNotice]
  );

  /**
   * Create multiple transactions in batch.
   * Falls back to full refresh since the batch endpoint doesn't return individual transactions.
   */
  const createBatch = useCallback(
    async (reqs: CreateTransactionRequest[]) => {
      await api.createTransactionsBatch(reqs);
      await refresh();
    },
    [refresh]
  );

  /**
   * Update a transaction with optimistic UI update.
   * Replaces the updated transaction in local state without a full re-fetch.
   * Falls back to full refresh on error.
   */
  const update = useCallback(
    async (id: string, req: UpdateTransactionRequest) => {
      try {
        const updated = await api.updateTransaction(id, req);
        setTransactions((prev) => {
          const next = prev.map((t) => (t.id === id ? updated : t));
          const nextSummary = computeSummary(next);
          setSummary(nextSummary);
          writeCache(cacheKeyRef.current, next, nextSummary, prevMonthRef.current);
          return next;
        });
        if (updated.type === "EXPENSE" && updated.status === "PAID" && updated.creditPostingStatus === "MANUAL_REQUIRED") {
          message.warning(t.creditPage.dashboardManualNotice, 8);
        }
      } catch (err) {
        await refresh();
        throw err;
      }
    },
    [refresh, t.creditPage.dashboardManualNotice]
  );

  /**
   * Delete a transaction with optimistic UI update.
   * Removes the transaction from local state without a full re-fetch.
   * Falls back to full refresh on error.
   */
  const remove = useCallback(
    async (id: string) => {
      try {
        await api.deleteTransaction(id);
        setTransactions((prev) => {
          const next = prev.filter((t) => t.id !== id);
          const nextSummary = computeSummary(next);
          setSummary(nextSummary);
          writeCache(cacheKeyRef.current, next, nextSummary, prevMonthRef.current);
          return next;
        });
      } catch (err) {
        await refresh();
        throw err;
      }
    },
    [refresh]
  );

  /**
   * Delete multiple transactions in batch with optimistic UI update.
   * Filters out the deleted IDs from local state; falls back to full refresh on error.
   */
  const removeBatch = useCallback(
    async (ids: string[]) => {
      try {
        await api.deleteTransactionsBatch(ids);
        const idSet = new Set(ids);
        setTransactions((prev) => {
          const next = prev.filter((t) => !idSet.has(t.id));
          const nextSummary = computeSummary(next);
          setSummary(nextSummary);
          writeCache(cacheKeyRef.current, next, nextSummary, prevMonthRef.current);
          return next;
        });
      } catch (err) {
        await refresh();
        throw err;
      }
    },
    [refresh]
  );

  return {
    transactions,
    summary,
    loading,
    isRefreshingFromCache,
    error,
    month,
    year,
    setMonth,
    setYear,
    refresh,
    create,
    createBatch,
    update,
    remove,
    removeBatch,
    momChanges,
  };
}