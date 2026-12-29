import { useState, useEffect, useCallback, useMemo, useRef } from "react";
import { Modal, DatePicker, Table, Button, Alert, Space, Typography, Tag, Tooltip, Select, Checkbox, Skeleton } from "antd";
import { ArrowRightOutlined, ReloadOutlined, WarningOutlined, CopyOutlined } from "@ant-design/icons";
import dayjs from "dayjs";
import type { Transaction, CreateTransactionRequest } from "../types/transaction";
import * as api from "../api/transactions";
import type { GroupSummary } from "../api/group";
import { useLanguage } from "../contexts/LanguageContext";

const { Text } = Typography;

const MOBILE_QUERY = "(max-width: 768px)";

type StatusFilter = "all" | "new" | "duplicate";

interface CopyTransactionsModalProps {
  open: boolean;
  onCancel: () => void;
  onSuccess: (reqs: CreateTransactionRequest[], targetGroupId?: string) => Promise<void>;
  currentMonth: number;
  currentYear: number;
  myGroups: GroupSummary[];
  activeGroupId: string;
}

export default function CopyTransactionsModal({
  open,
  onCancel,
  onSuccess,
  currentMonth,
  currentYear,
  myGroups,
  activeGroupId,
}: CopyTransactionsModalProps) {
  const { t } = useLanguage();
  const [isMobile, setIsMobile] = useState(
    () => typeof window !== "undefined" && window.matchMedia(MOBILE_QUERY).matches
  );

  // Selection State
  const [sourceDate, setSourceDate] = useState(() =>
    dayjs().startOf("month").year(currentYear).month(currentMonth - 1).subtract(1, "month")
  );
  const [destDate, setDestDate] = useState(() =>
    dayjs().startOf("month").year(currentYear).month(currentMonth - 1)
  );
  const [targetGroupId, setTargetGroupId] = useState(activeGroupId);
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("all");

  // Data State
  const [sourceTransactions, setSourceTransactions] = useState<Transaction[]>([]);
  const [destTransactions, setDestTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(false);
  const [selectedRowKeys, setSelectedRowKeys] = useState<React.Key[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const requestIdRef = useRef(0);

  useEffect(() => {
    const mediaQuery = window.matchMedia(MOBILE_QUERY);
    const handleChange = (event: MediaQueryListEvent) => setIsMobile(event.matches);
    mediaQuery.addEventListener("change", handleChange);
    return () => mediaQuery.removeEventListener("change", handleChange);
  }, []);

  useEffect(() => {
    if (!open) return;
    const expectedDest = dayjs().startOf("month").year(currentYear).month(currentMonth - 1);
    const expectedSource = expectedDest.subtract(1, "month");
    setDestDate((prev) => (prev.isSame(expectedDest, "month") ? prev : expectedDest));
    setSourceDate((prev) => (prev.isSame(expectedSource, "month") ? prev : expectedSource));
    setTargetGroupId(activeGroupId);
    setStatusFilter("all");
  }, [open, currentMonth, currentYear, activeGroupId]);

  const fetchTransactions = useCallback(async () => {
    const reqId = ++requestIdRef.current;
    setLoading(true);
    try {
      const [sourceData, destData] = await Promise.all([
        api.getTransactions(sourceDate.month() + 1, sourceDate.year()),
        api.getTransactions(destDate.month() + 1, destDate.year()),
      ]);
      if (reqId !== requestIdRef.current) return;
      setSourceTransactions(sourceData.transactions);
      setDestTransactions(destData.transactions);
      setSelectedRowKeys(sourceData.transactions.map((tx) => tx.id));
    } catch (error) {
      if (reqId !== requestIdRef.current) return;
      console.error("Failed to fetch transactions for copy", error);
    } finally {
      if (reqId === requestIdRef.current) {
        setLoading(false);
      }
    }
  }, [sourceDate, destDate]);

  useEffect(() => {
    if (open) {
      fetchTransactions();
    }
  }, [open, fetchTransactions]);

  const monthDiff =
    (destDate.year() - sourceDate.year()) * 12 +
    (destDate.month() - sourceDate.month());

  const getTargetDate = useCallback(
    (dateStr: string) => {
      const parsed = dayjs(dateStr);
      return parsed.isValid()
        ? parsed.add(monthDiff, "month").format("YYYY-MM-DD")
        : destDate.date(1).format("YYYY-MM-DD");
    },
    [monthDiff, destDate]
  );

  const duplicateIds = useMemo(() => {
    const set = new Set<string>();
    for (const record of sourceTransactions) {
      const isDup = destTransactions.some(
        (d) =>
          d.userId === record.userId &&
          d.category === record.category &&
          d.description === record.description &&
          d.amount === record.amount
      );
      if (isDup) set.add(record.id);
    }
    return set;
  }, [sourceTransactions, destTransactions]);

  const duplicateCount = duplicateIds.size;
  const newCount = sourceTransactions.length - duplicateCount;

  const filteredTransactions = useMemo(() => {
    if (statusFilter === "duplicate") {
      return sourceTransactions.filter((tx) => duplicateIds.has(tx.id));
    }
    if (statusFilter === "new") {
      return sourceTransactions.filter((tx) => !duplicateIds.has(tx.id));
    }
    return sourceTransactions;
  }, [sourceTransactions, duplicateIds, statusFilter]);

  const selectedKeySet = useMemo(
    () => new Set(selectedRowKeys.map(String)),
    [selectedRowKeys]
  );

  const selectedDuplicateCount = useMemo(() => {
    let count = 0;
    for (const id of duplicateIds) {
      if (selectedKeySet.has(id)) count++;
    }
    return count;
  }, [duplicateIds, selectedKeySet]);

  const visibleSelectedCount = useMemo(
    () => filteredTransactions.filter((tx) => selectedKeySet.has(tx.id)).length,
    [filteredTransactions, selectedKeySet]
  );
  const allVisibleSelected =
    filteredTransactions.length > 0 && visibleSelectedCount === filteredTransactions.length;
  const someVisibleSelected =
    visibleSelectedCount > 0 && visibleSelectedCount < filteredTransactions.length;

  const toggleItem = useCallback((id: string) => {
    setSelectedRowKeys((prev) => {
      const exists = prev.some((k) => String(k) === id);
      return exists ? prev.filter((k) => String(k) !== id) : [...prev, id];
    });
  }, []);

  const toggleSelectVisible = useCallback(() => {
    const visibleIds = filteredTransactions.map((tx) => tx.id);
    const visibleIdSet = new Set(visibleIds);
    setSelectedRowKeys((prev) => {
      if (allVisibleSelected) {
        return prev.filter((k) => !visibleIdSet.has(String(k)));
      }
      const next = new Set(prev.map(String));
      for (const id of visibleIds) next.add(id);
      return Array.from(next);
    });
  }, [filteredTransactions, allVisibleSelected]);

  const handleExcludeDuplicates = useCallback(() => {
    setSelectedRowKeys((prev) => prev.filter((k) => !duplicateIds.has(String(k))));
  }, [duplicateIds]);

  const handleCopy = async () => {
    const selectedTransactions = sourceTransactions.filter((tx) =>
      selectedKeySet.has(tx.id)
    );

    if (selectedTransactions.length === 0) return;

    const destCycle = destDate.format("YYYY-MM");
    const requests: CreateTransactionRequest[] = selectedTransactions.map((tx) => {
      const common = {
        type: tx.type,
        category: tx.category,
        description: tx.description,
        amount: tx.amount,
        date: getTargetDate(tx.date),
        billingCycle: destCycle,
        userId: tx.userId,
      };
      if (tx.type === "EXPENSE") {
        return {
          ...common,
          type: "EXPENSE",
          status: "PENDING", // Default to pending when copying
          paidAmount: 0,
        } as CreateTransactionRequest;
      }

      return {
        ...common,
        type: "INCOME",
      } as CreateTransactionRequest;
    });

    setSubmitting(true);
    try {
      await onSuccess(requests, targetGroupId !== activeGroupId ? targetGroupId : undefined);
      onCancel();
    } catch (error) {
      console.error("Copy failed", error);
    } finally {
      setSubmitting(false);
    }
  };

  const columns = [
    {
      title: t.common.type,
      dataIndex: "type",
      key: "type",
      width: 90,
      render: (type: string) => (
        <Tag color={type === "INCOME" ? "green" : "volcano"}>
          {type === "INCOME" ? t.common.income : t.common.expense}
        </Tag>
      ),
    },
    {
      title: t.transactions.category,
      dataIndex: "category",
      key: "category",
    },
    {
      title: t.common.description,
      dataIndex: "description",
      key: "description",
    },
    {
      title: t.copy.dateColumn,
      dataIndex: "date",
      key: "targetDate",
      width: 118,
      render: (date: string) => <span className="copy-date-cell">{getTargetDate(date)}</span>,
    },
    {
      title: t.common.amount,
      dataIndex: "amount",
      key: "amount",
      align: "right" as const,
      render: (val: number, record: Transaction) => (
        <span className={`copy-amount-value ${record.type === "INCOME" ? "is-income" : ""}`}>
          {val.toLocaleString(undefined, { minimumFractionDigits: 2 })}
        </span>
      ),
    },
    {
      title: t.common.status,
      key: "status",
      width: 112,
      render: (_: unknown, record: Transaction) => {
        if (duplicateIds.has(record.id)) {
          return (
            <Tooltip title={t.copy.duplicateTooltip}>
              <Tag icon={<WarningOutlined />} color="warning">
                {t.copy.duplicate}
              </Tag>
            </Tooltip>
          );
        }
        return <Tag color="default">{t.copy.newItem}</Tag>;
      },
    },
  ];

  const rowSelection = {
    selectedRowKeys,
    preserveSelectedRowKeys: true,
    onChange: (keys: React.Key[]) => setSelectedRowKeys(keys),
  };

  const formatAmount = (val: number) =>
    `฿${val.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

  return (
    <Modal
      className="copy-transactions-modal"
      title={
        <Space>
          <CopyOutlined />
          <span>{t.copy.title}</span>
        </Space>
      }
      open={open}
      onCancel={onCancel}
      width={isMobile ? "calc(100vw - 16px)" : 840}
      style={
        isMobile
          ? { top: 8, maxWidth: "100%", paddingBottom: 8 }
          : { maxWidth: "95vw", top: 24 }
      }
      footer={[
        <Button key="cancel" onClick={onCancel} className="copy-footer-btn">
          {t.common.cancel}
        </Button>,
        <Button
          key="submit"
          type="primary"
          onClick={handleCopy}
          loading={submitting}
          disabled={selectedRowKeys.length === 0}
          className="copy-footer-btn"
        >
          {t.copy.copyItems(selectedRowKeys.length)}
        </Button>,
      ]}
    >
      <div className="copy-modal-content">
        {!isMobile && (
          <Alert
            message={t.copy.compareTitle}
            description={t.copy.compareDescription}
            type="info"
            showIcon
            className="copy-desktop-alert"
          />
        )}

        <div className="copy-modal-controls">
          {myGroups.length > 1 && (
            <div className="copy-modal-group-selector">
              <Text type="secondary" className="copy-field-label">
                {t.copy.targetGroup}
              </Text>
              <Select
                value={targetGroupId}
                onChange={setTargetGroupId}
                style={{ width: "100%" }}
                options={myGroups.map((g) => ({
                  value: g.id,
                  label: `${g.name} (${g.memberCount} ${t.copy.members})`,
                }))}
              />
            </div>
          )}

          <div className="copy-modal-picker-row">
            <div className="picker-item">
              <Text type="secondary" className="copy-field-label">
                {t.copy.sourceMonth}
              </Text>
              <DatePicker
                picker="month"
                value={sourceDate}
                onChange={(d) => d && setSourceDate(d.startOf("month"))}
                allowClear={false}
                format="MMM YYYY"
                style={{ width: "100%" }}
                inputReadOnly={isMobile}
              />
            </div>

            <div className="picker-arrow" aria-hidden="true">
              <ArrowRightOutlined />
            </div>

            <div className="picker-item">
              <Text type="secondary" className="copy-field-label">
                {t.copy.destinationMonth}
              </Text>
              <DatePicker
                picker="month"
                value={destDate}
                onChange={(d) => d && setDestDate(d.startOf("month"))}
                allowClear={false}
                format="MMM YYYY"
                style={{ width: "100%" }}
                inputReadOnly={isMobile}
              />
            </div>

            <Tooltip title={t.copy.refreshList}>
              <Button
                icon={<ReloadOutlined />}
                onClick={fetchTransactions}
                loading={loading}
                aria-label={t.copy.refreshList}
                className="copy-refresh-btn"
              />
            </Tooltip>
          </div>
        </div>

        <div className="copy-list-toolbar">
          <div className="copy-list-header">
            <span className="copy-list-title">
              {t.copy.availableTransactions} ({sourceTransactions.length})
            </span>
            <span className="copy-selected-badge">
              {t.copy.selectedCount(selectedRowKeys.length, sourceTransactions.length)}
            </span>
          </div>

          <div className="copy-filter-pills" role="tablist" aria-label={t.common.status}>
            <button
              type="button"
              role="tab"
              aria-selected={statusFilter === "all"}
              className={`copy-filter-pill ${statusFilter === "all" ? "is-active" : ""}`}
              onClick={() => setStatusFilter("all")}
            >
              {t.copy.filterAll} ({sourceTransactions.length})
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={statusFilter === "new"}
              className={`copy-filter-pill ${statusFilter === "new" ? "is-active" : ""}`}
              onClick={() => setStatusFilter("new")}
            >
              {t.copy.filterNew} ({newCount})
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={statusFilter === "duplicate"}
              className={`copy-filter-pill is-duplicate ${statusFilter === "duplicate" ? "is-active" : ""} ${duplicateCount > 0 ? "has-items" : ""}`}
              onClick={() => setStatusFilter("duplicate")}
            >
              {duplicateCount > 0 && <span className="copy-dup-dot" aria-hidden="true" />}
              {t.copy.filterDuplicate} ({duplicateCount})
            </button>
          </div>

          <div className="copy-selection-bar">
            <Checkbox
              checked={allVisibleSelected}
              indeterminate={someVisibleSelected}
              onChange={toggleSelectVisible}
              disabled={filteredTransactions.length === 0 || loading}
            >
              {t.copy.selectAll}
            </Checkbox>

            {selectedDuplicateCount > 0 && (
              <button
                type="button"
                className="copy-exclude-dup-btn"
                onClick={handleExcludeDuplicates}
              >
                {t.copy.excludeDuplicates} ({selectedDuplicateCount})
              </button>
            )}
          </div>
        </div>

        {loading ? (
          <div className="copy-loading-skeleton">
            <Skeleton active paragraph={{ rows: 5 }} />
          </div>
        ) : filteredTransactions.length === 0 ? (
          <div className="copy-empty-state">
            {sourceTransactions.length === 0 ? t.copy.emptyMonth : t.copy.emptyFilter}
          </div>
        ) : isMobile ? (
          <div className="copy-mobile-list" role="group" aria-label={t.copy.availableTransactions}>
            {filteredTransactions.map((record) => {
              const isSelected = selectedKeySet.has(record.id);
              const isDuplicate = duplicateIds.has(record.id);
              const isIncome = record.type === "INCOME";
              const title = record.description || record.category;

              return (
                <div
                  key={record.id}
                  role="checkbox"
                  aria-checked={isSelected}
                  tabIndex={0}
                  className={`copy-mobile-row ${isSelected ? "is-selected" : "is-unselected"}`}
                  onClick={() => toggleItem(record.id)}
                  onKeyDown={(e) => {
                    if (e.key === " " || e.key === "Enter") {
                      e.preventDefault();
                      toggleItem(record.id);
                    }
                  }}
                >
                  <Checkbox
                    checked={isSelected}
                    tabIndex={-1}
                    aria-hidden="true"
                    className="copy-mobile-checkbox"
                  />

                  <div className="copy-mobile-row-main">
                    <div className="copy-mobile-row-title">{title}</div>
                    <div className="copy-mobile-row-meta">
                      {record.description && <span>{record.category}</span>}
                      <Tag
                        color={isIncome ? "green" : "volcano"}
                        className="copy-inline-tag"
                      >
                        {isIncome ? t.common.income : t.common.expense}
                      </Tag>
                      <span className="copy-date-cell">{getTargetDate(record.date)}</span>
                      {myGroups.length > 1 && record.ownerUsername && (
                        <span>@{record.ownerUsername}</span>
                      )}
                    </div>
                  </div>

                  <div className="copy-mobile-row-aside">
                    <span className={`copy-amount-value ${isIncome ? "is-income" : ""}`}>
                      {formatAmount(record.amount)}
                    </span>
                    {isDuplicate ? (
                      <Tag icon={<WarningOutlined />} color="warning" className="copy-inline-tag">
                        {t.copy.duplicate}
                      </Tag>
                    ) : (
                      <Tag color="default" className="copy-inline-tag">
                        {t.copy.newItem}
                      </Tag>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        ) : (
          <Table
            rowSelection={rowSelection}
            columns={columns}
            dataSource={filteredTransactions}
            rowKey="id"
            loading={loading}
            pagination={false}
            size="middle"
            scroll={{ x: "max-content", y: 360 }}
          />
        )}
      </div>
    </Modal>
  );
}
