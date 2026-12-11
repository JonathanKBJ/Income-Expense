export interface Env {
  BACKEND_URL: string;
  TELEGRAM_BOT_TOKEN: string;
  TELEGRAM_BOT_SECRET: string;
  GEMINI_API_KEY: string;
  GEMINI_MODEL?: string; // Optional comma-separated Gemini model override (e.g. "gemini-3.5-flash-lite,gemini-3.8-flash")
  DEEPSEEK_API_KEY?: string;
  LLM_PROVIDER?: string; // "gemini" | "deepseek" | "auto"
  TELEGRAM_BOT_USERNAME?: string;
}

interface TelegramUser {
  id: number;
  first_name: string;
  username?: string;
  is_bot?: boolean;
}

interface TelegramChat {
  id: number;
  type: string;
  title?: string;
}

interface TelegramPhotoSize {
  file_id: string;
  file_unique_id: string;
  width: number;
  height: number;
  file_size?: number;
}

interface TelegramVoice {
  file_id: string;
  duration?: number;
  mime_type?: string;
  file_size?: number;
}

interface TelegramAudio {
  file_id: string;
  duration?: number;
  mime_type?: string;
  file_size?: number;
}

interface TelegramMessage {
  message_id: number;
  from?: TelegramUser;
  chat: TelegramChat;
  date: number;
  text?: string;
  caption?: string;
  photo?: TelegramPhotoSize[];
  voice?: TelegramVoice;
  audio?: TelegramAudio;
  reply_to_message?: TelegramMessage;
}

interface TelegramCallbackQuery {
  id: string;
  from: TelegramUser;
  message?: TelegramMessage;
  data?: string;
}

interface TelegramUpdate {
  update_id: number;
  message?: TelegramMessage;
  callback_query?: TelegramCallbackQuery;
}

interface TelegramInlineKeyboardButton {
  text: string;
  callback_data?: string;
  url?: string;
}

interface TelegramSendMessageOptions {
  parse_mode?: "Markdown" | "HTML";
  reply_parameters?: { message_id: number };
  reply_markup?: {
    inline_keyboard?: TelegramInlineKeyboardButton[][];
    keyboard?: Array<Array<{ text: string; web_app?: { url: string } }>>;
    resize_keyboard?: boolean;
    is_persistent?: boolean;
  };
}

interface TelegramApiResponse<T = unknown> {
  ok: boolean;
  result?: T;
  description?: string;
  error_code?: number;
}

interface TelegramFileResult {
  file_id: string;
  file_path: string;
}

interface TelegramMessageResult {
  message_id: number;
}

interface VerifyLinkApiResponse {
  username?: string;
  groupName?: string;
  error?: string;
}

interface PendingBill {
  id: string;
  type: string;
  category: string;
  description: string;
  amount: number;
  date: string;
  status: string;
  username?: string;
}

interface PendingBillsApiResponse {
  pendingBills?: PendingBill[];
  error?: string;
}

interface TransactionApiResponse {
  id?: string;
  description?: string;
  amount: number;
  paidAmount?: number;
  error?: string;
}

interface ParsedSlipInfo {
  imageType?: "TRANSFER_SLIP" | "CREDIT_STATEMENT";
  amount: number;
  category: string;
  description: string;
  recipientName?: string;
  recipientBank?: string;
  memo?: string;
  date?: string;
  refNo?: string;
  cardName?: string;
  bankName?: string;
  statementDate?: string;
  statementBalance?: number;
  statementMinimumDue?: number;
  statementDueDate?: string;
  currentBalance?: number;
}

interface SlipMatchCandidate {
  transactionId: string;
  description: string;
  category: string;
  amount: number;
  remainingAmount: number;
  score: number;
  confidence: string;
  amountDiff: number;
  reasons?: string[];
}

interface SlipMatchComboCandidate {
  transactionIds: string[];
  descriptions: string[];
  combinedAmount: number;
  amountDiff: number;
  score: number;
  reason: string;
}

interface MatchSlipResponse {
  isDuplicateSlip?: boolean;
  duplicateTransactionId?: string;
  candidates: SlipMatchCandidate[];
  multiBillCandidates?: SlipMatchComboCandidate[];
}

interface GeminiFunctionCall {
  name: string;
  args?: Record<string, unknown>;
}

interface GeminiPart {
  text?: string;
  thought?: boolean;
  thoughtSignature?: string;
  functionCall?: GeminiFunctionCall;
  functionResponse?: { name: string; response: Record<string, unknown> };
}

interface GeminiApiResponse {
  candidates?: Array<{
    content?: {
      role?: string;
      parts?: GeminiPart[];
    };
  }>;
  error?: {
    message?: string;
  };
}

const DEFAULT_GEMINI_MODELS = [
  "gemini-3.5-flash-lite",
  "gemini-flash-lite-latest",
  "gemini-3.8-flash",
  "gemini-flash-latest",
];

function getGeminiModels(customModels?: string): string[] {
  const custom = (customModels || "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
  if (custom.length === 0) return DEFAULT_GEMINI_MODELS;
  const merged: string[] = [];
  for (const m of [...custom, ...DEFAULT_GEMINI_MODELS]) {
    if (!merged.includes(m)) merged.push(m);
  }
  return merged;
}

function extractGeminiText(parts?: GeminiPart[]): string {
  if (!Array.isArray(parts)) return "";
  return parts
    .filter((p) => !p.thought && typeof p.text === "string")
    .map((p) => p.text || "")
    .join("")
    .trim();
}

function translateErrorToThai(raw?: string): string {
  const msg = (raw || "").trim();
  if (!msg) return "เกิดข้อผิดพลาดที่ไม่ทราบสาเหตุ กรุณาลองใหม่อีกครั้ง";

  let itemPrefix = "";
  let inner = msg;
  const wrappedMatch = msg.match(/^(?:failed to (?:update|delete)|validation failed for)\s+"([^"]+)":\s*(.+)$/i);
  if (wrappedMatch) {
    itemPrefix = `รายการ "${wrappedMatch[1]}": `;
    inner = wrappedMatch[2].trim();
  }
  const lower = inner.toLowerCase();

  if (lower.includes("receipt image is required")) {
    return (
      `${itemPrefix}ยังไม่มีรูปสลิปแนบ จึงไม่สามารถตั้งสถานะเป็น "จ่ายแล้ว (PAID)" ได้\n` +
      `💡 ส่งรูปสลิปเข้ามาในแชทเพื่อตัดบิล หรือสั่งให้ AI พรีวิวเพื่อกดยืนยันจ่ายแบบไม่แนบสลิปได้ครับ`
    );
  }
  if (/[\u0E00-\u0E7F]/.test(inner)) {
    return msg;
  }
  if (lower.includes("telegram account not linked") || lower.includes("not linked") || lower.includes("use /link")) {
    return "บัญชีหรือแชทนี้ยังไม่ได้ผูกกับกลุ่ม กรุณาสร้างรหัสจากหน้าเว็บ (เมนู Group) แล้วส่ง /link TG-XXXXXX";
  }
  if (lower.includes("pending action has expired") || lower.includes("action expired")) {
    return "คำสั่งรอยืนยันนี้หมดอายุแล้ว กรุณาสั่งให้บอททำรายการใหม่อีกครั้งครับ";
  }
  if (lower.includes("pending action not found")) {
    return "ไม่พบคำสั่งรอยืนยันนี้ในกลุ่มที่ใช้งานอยู่ หรือคำสั่งถูกลบไปแล้ว";
  }
  if (lower.includes("action already") && (lower.includes("confirmed") || lower.includes("processed") || lower.includes("cancelled"))) {
    if (lower.includes("cancelled")) {
      return "คำสั่งนี้ถูกยกเลิกไปแล้วครับ";
    }
    return "คำสั่งนี้ถูกยืนยันหรือดำเนินการไปแล้ว ไม่สามารถทำซ้ำได้ครับ";
  }
  if (lower.includes("only the requester or group owner")) {
    return "เฉพาะผู้ที่สั่งคำสั่งนี้หรือเจ้าของกลุ่ม (OWNER) เท่านั้นที่สามารถยืนยันหรือยกเลิกได้";
  }
  if (lower.includes("forbidden") || lower.includes("insufficient permissions") || lower.includes("role ")) {
    if (lower.includes("write scope")) {
      return "Token นี้มีสิทธิ์อ่านอย่างเดียว (read-only) ไม่สามารถแก้ไขข้อมูลได้";
    }
    if (lower.includes("owner")) {
      return "สิทธิ์ไม่เพียงพอ ต้องเป็นเจ้าของกลุ่ม (OWNER) จึงจะทำรายการนี้ได้";
    }
    if (lower.includes("editor")) {
      return "สิทธิ์ไม่เพียงพอ (ระดับ VIEWER ไม่สามารถแก้ไขข้อมูลได้ ต้องเป็น EDITOR ขึ้นไป)";
    }
    return "ไม่มีสิทธิ์ดำเนินการคำสั่งนี้ในกลุ่มปัจจุบัน";
  }
  if (lower.includes("transaction id") && lower.includes("not found")) {
    return "ไม่พบรหัสรายการที่ระบุในกลุ่มนี้ กรุณาตรวจสอบรายการอีกครั้ง";
  }
  if (lower.includes("transaction not found")) {
    return `${itemPrefix}ไม่พบรายการนี้ในระบบ (อาจถูกลบไปแล้ว)`;
  }
  if (lower.includes("only expense bills can be paid")) {
    return "สามารถตัดจ่ายบิลได้เฉพาะรายการประเภท 'รายจ่าย (EXPENSE)' เท่านั้น";
  }
  if (lower.includes("cannot update status or paidamount on an income")) {
    return `${itemPrefix}ไม่สามารถเปลี่ยนสถานะจ่ายแล้วหรือยอดชำระกับรายการ 'รายรับ (INCOME)' ได้`;
  }
  if (lower.includes("amount must be greater than 0")) {
    return `${itemPrefix}จำนวนเงินต้องมากกว่า 0 บาท`;
  }
  if (lower.includes("paidamount must be >= 0")) {
    return `${itemPrefix}ยอดที่ชำระต้องไม่ติดลบ`;
  }
  if (lower.includes("when status is 'paid', paidamount must be greater than 0")) {
    return `${itemPrefix}เมื่อตั้งสถานะเป็นจ่ายแล้ว ยอดที่ชำระต้องมากกว่า 0 บาท`;
  }
  if (lower.includes("date must be in yyyy-mm-dd")) {
    return `${itemPrefix}รูปแบบวันที่ไม่ถูกต้อง ต้องเป็น YYYY-MM-DD (เช่น 2026-05-15)`;
  }
  if (lower.includes("billingcycle must be in yyyy-mm")) {
    return `${itemPrefix}รูปแบบรอบบิลไม่ถูกต้อง ต้องเป็น YYYY-MM (เช่น 2026-05)`;
  }
  if (lower.includes("status must be 'pending' or 'paid'")) {
    return `${itemPrefix}สถานะต้องเป็น PENDING (รอจ่าย) หรือ PAID (จ่ายแล้ว) เท่านั้น`;
  }
  if (lower.includes("month must be between 1 and 12")) {
    return "เดือนต้องอยู่ระหว่าง 1 ถึง 12";
  }
  if (lower.includes("year must be between")) {
    return "ปี ค.ศ. ไม่ถูกต้อง";
  }
  if (lower.includes("duplicate update for transaction")) {
    return "พบคำสั่งแก้ไขซ้ำซ้อนในรายการเดียวกัน กรุณาระบุแต่ละรายการเพียงครั้งเดียว";
  }
  if (lower.includes("each update item must specify")) {
    return "กรุณาระบุชื่อรายการหรือรหัสรายการที่ต้องการแก้ไข";
  }
  if (lower.includes("updates must not be empty")) {
    return "ยังไม่มีรายการที่ระบุให้แก้ไขหรือลบ";
  }
  if (lower.includes("cannot switch groups inside a group-bound chat")) {
    return "ไม่สามารถสลับกลุ่มในแชทกลุ่มได้ กรุณาทักแชทส่วนตัวกับบอทเพื่อสลับกลุ่มครับ";
  }
  if (lower.includes("matching group not found")) {
    return "ไม่พบกลุ่มที่ระบุในบัญชีของคุณ";
  }
  if (lower.includes("is no longer available to new users") || (lower.includes("models/") && lower.includes("not found"))) {
    return "โมเดล AI ที่เรียกใช้งานถูกปิดให้บริการหรือชื่อโมเดลไม่ถูกต้อง กรุณาอัปเดตการตั้งค่าโมเดล";
  }
  if (lower.includes("quota exceeded") || lower.includes("resource_exhausted") || lower.includes("429") || lower.includes("rate limit")) {
    return "โควต้าการใช้งาน AI เต็มชั่วคราว (Rate Limit) กรุณารอสักครู่แล้วลองใหม่อีกครั้ง";
  }
  if (lower.includes("overloaded") || lower.includes("503") || lower.includes("service unavailable")) {
    return "เซิร์ฟเวอร์ AI หรือระบบหลังบ้านกำลังทำงานหนัก กรุณาลองใหม่อีกครั้งในอีกสักครู่";
  }
  if (lower.includes("timeout") || lower.includes("timed out") || lower.includes("network") || lower.includes("fetch failed")) {
    return "การเชื่อมต่อเซิร์ฟเวอร์ใช้เวลานานเกินไปหรือขาดการเชื่อมต่อ กรุณาลองใหม่อีกครั้ง";
  }
  if (lower.includes("mcp http 401") || lower.includes("unauthorized") || lower.includes("invalid bot secret")) {
    return "การยืนยันตัวตนกับเซิร์ฟเวอร์ไม่ผ่าน กรุณาตรวจสอบ TELEGRAM_BOT_SECRET";
  }
  if (lower.includes("failed to load") || lower.includes("failed to fetch") || lower.includes("failed to update") || lower.includes("failed to delete")) {
    return `${itemPrefix}เกิดข้อผิดพลาดระหว่างอัปเดตข้อมูลในฐานข้อมูล กรุณาลองใหม่อีกครั้ง`;
  }

  return `${itemPrefix}ไม่สามารถดำเนินการได้ (${inner})`;
}

interface DeepSeekToolCall {
  id: string;
  type: "function";
  function: {
    name: string;
    arguments: string;
  };
}

interface DeepSeekResponse {
  choices?: Array<{
    message?: {
      role: string;
      content?: string | null;
      tool_calls?: DeepSeekToolCall[];
    };
  }>;
  error?: {
    message?: string;
  };
}

interface ChatMemoryTurn {
  role: "user" | "assistant";
  text: string;
  timestamp: string;
}

interface AgentToolSpec {
  name: string;
  description: string;
  parameters: Record<string, unknown>;
}

const CATEGORIES = [
  "Food & Dining",
  "Transportation",
  "Utilities",
  "Shopping",
  "Housing",
  "Healthcare",
  "Entertainment",
  "Other",
];

const TIER2_CONFIRM_TOOLS = new Set([
  "clone_month_transactions",
  "batch_update_transactions",
  "delete_transactions",
  "apply_sync_credit_dues",
]);

const TIER2_STAGE_DIRECT_TOOLS = new Set([
  "update_credit_account",
  "reconcile_credit_account",
  "delete_credit_account",
  "manage_credit_installment",
  "delete_credit_transaction",
  "delete_loan",
  "delete_loan_entry",
  "update_group_settings",
]);

const AGENT_TOOLS: AgentToolSpec[] = [
  {
    name: "list_transactions",
    description: "List transactions and monthly totals for a month and year.",
    parameters: {
      type: "object",
      properties: {
        month: { type: "integer", description: "Month 1-12" },
        year: { type: "integer", description: "Year e.g. 2026" },
        type: { type: "string", description: "Optional INCOME or EXPENSE" },
        status: { type: "string", description: "Optional PENDING or PAID" },
      },
    },
  },
  {
    name: "search_transactions",
    description: "Search transactions by keyword, category, type, status, or amount range.",
    parameters: {
      type: "object",
      properties: {
        query: { type: "string", description: "Search keyword" },
        month: { type: "integer" },
        year: { type: "integer" },
        type: { type: "string" },
        status: { type: "string" },
        category: { type: "string" },
        limit: { type: "integer" },
      },
    },
  },
  {
    name: "get_wallet_summary",
    description: "Get per-member wallet summary (income, paid, pending, net) for a month/year.",
    parameters: {
      type: "object",
      properties: {
        month: { type: "integer" },
        year: { type: "integer" },
      },
    },
  },
  {
    name: "get_annual_summary",
    description: "Get annual income, expense, net balance, and category totals for a year.",
    parameters: {
      type: "object",
      properties: {
        year: { type: "integer" },
      },
    },
  },
  {
    name: "create_transaction",
    description: "Create a single INCOME or EXPENSE transaction.",
    parameters: {
      type: "object",
      properties: {
        type: { type: "string", description: "INCOME or EXPENSE" },
        category: { type: "string" },
        description: { type: "string" },
        amount: { type: "number" },
        date: { type: "string", description: "YYYY-MM-DD" },
        status: { type: "string", description: "PENDING or PAID" },
      },
      required: ["type", "category", "description", "amount"],
    },
  },
  {
    name: "update_transaction",
    description: "Update a single transaction by transactionId (amount, description, category, date, status, paidAmount).",
    parameters: {
      type: "object",
      properties: {
        transactionId: { type: "string" },
        amount: { type: "number" },
        description: { type: "string" },
        category: { type: "string" },
        date: { type: "string" },
        status: { type: "string", description: "PENDING or PAID" },
        paidAmount: { type: "number" },
      },
      required: ["transactionId"],
    },
  },
  {
    name: "batch_update_transactions",
    description: "Update or delete multiple transactions in a billing month by transactionId or matchDescription.",
    parameters: {
      type: "object",
      properties: {
        month: { type: "integer" },
        year: { type: "integer" },
        dryRun: { type: "boolean" },
        updates: {
          type: "array",
          items: {
            type: "object",
            properties: {
              transactionId: { type: "string" },
              matchDescription: { type: "string" },
              amount: { type: "number" },
              description: { type: "string" },
              category: { type: "string" },
              date: { type: "string" },
              status: { type: "string", description: "PENDING or PAID" },
              paidAmount: { type: "number" },
              delete: { type: "boolean" },
            },
          },
        },
      },
      required: ["month", "year", "updates"],
    },
  },
  {
    name: "clone_month_transactions",
    description: "Clone transactions from sourceMonth/sourceYear to targetMonth/targetYear. Supports autoSyncCreditDues and skipDuplicates.",
    parameters: {
      type: "object",
      properties: {
        sourceMonth: { type: "integer" },
        sourceYear: { type: "integer" },
        targetMonth: { type: "integer" },
        targetYear: { type: "integer" },
        skipDuplicates: { type: "boolean" },
        autoSyncCreditDues: { type: "boolean" },
        dryRun: { type: "boolean" },
      },
      required: ["sourceMonth", "sourceYear", "targetMonth", "targetYear"],
    },
  },
  {
    name: "delete_transactions",
    description: "Delete one or more transactions by transactionIds.",
    parameters: {
      type: "object",
      properties: {
        transactionIds: { type: "array", items: { type: "string" } },
        dryRun: { type: "boolean" },
      },
      required: ["transactionIds"],
    },
  },
  {
    name: "preview_sync_credit_dues",
    description: "Preview differences between dashboard bills and credit card / loan dues.",
    parameters: {
      type: "object",
      properties: {
        month: { type: "integer" },
        year: { type: "integer" },
      },
    },
  },
  {
    name: "apply_sync_credit_dues",
    description: "Apply credit card and loan dues onto dashboard transactions.",
    parameters: {
      type: "object",
      properties: {
        updates: {
          type: "array",
          items: {
            type: "object",
            properties: {
              transactionId: { type: "string" },
              amount: { type: "number" },
              creditAccountId: { type: "string" },
              loanId: { type: "string" },
            },
            required: ["transactionId", "amount"],
          },
        },
      },
      required: ["updates"],
    },
  },
  {
    name: "manage_payee_aliases",
    description: "List, upsert, or delete learned slip payee aliases.",
    parameters: {
      type: "object",
      properties: {
        action: { type: "string", description: "list, upsert, or delete" },
        id: { type: "string" },
        rawPayee: { type: "string" },
        bankName: { type: "string" },
        targetDescription: { type: "string" },
        targetCategory: { type: "string" },
      },
      required: ["action"],
    },
  },
  {
    name: "list_categories",
    description: "List available INCOME and EXPENSE categories.",
    parameters: {
      type: "object",
      properties: {
        type: { type: "string" },
      },
    },
  },
  {
    name: "list_my_groups",
    description: "List groups the user belongs to and show active group.",
    parameters: { type: "object", properties: {} },
  },
  {
    name: "switch_active_group",
    description: "Switch the active group for this private chat by groupId or groupName.",
    parameters: {
      type: "object",
      properties: {
        groupId: { type: "string" },
        groupName: { type: "string" },
      },
    },
  },
  {
    name: "get_usage_stats",
    description: "Check free-tier usage quotas.",
    parameters: { type: "object", properties: {} },
  },
  {
    name: "list_credit_accounts",
    description: "List all credit cards, cash cards, and personal loans with balances, utilization, and due amounts.",
    parameters: { type: "object", properties: {} },
  },
  {
    name: "get_credit_account_detail",
    description: "Get full detail of a credit card/account by accountId or fuzzy accountName.",
    parameters: {
      type: "object",
      properties: {
        accountId: { type: "string" },
        accountName: { type: "string" },
      },
    },
  },
  {
    name: "update_credit_account",
    description: "Update credit card balance, settings, or official statement snapshot (all 4 statement fields required together).",
    parameters: {
      type: "object",
      properties: {
        accountId: { type: "string" },
        currentBalance: { type: "number" },
        statementDate: { type: "string" },
        statementBalance: { type: "number" },
        statementMinimumDue: { type: "number" },
        statementDueDate: { type: "string" },
        clearStatement: { type: "boolean" },
        notes: { type: "string" },
      },
      required: ["accountId"],
    },
  },
  {
    name: "reconcile_credit_account",
    description: "Reconcile split balances (principal, interest, fee) of a credit account.",
    parameters: {
      type: "object",
      properties: {
        accountId: { type: "string" },
        asOfDate: { type: "string" },
        principalBalance: { type: "number" },
        interestBalance: { type: "number" },
        feeBalance: { type: "number" },
        note: { type: "string" },
      },
      required: ["accountId", "asOfDate", "principalBalance", "interestBalance", "feeBalance"],
    },
  },
  {
    name: "add_credit_transaction",
    description: "Record a CHARGE or PAYMENT on a credit account.",
    parameters: {
      type: "object",
      properties: {
        accountId: { type: "string" },
        type: { type: "string", description: "CHARGE or PAYMENT" },
        amount: { type: "number" },
        date: { type: "string" },
        description: { type: "string" },
      },
      required: ["accountId", "type", "amount"],
    },
  },
  {
    name: "manage_credit_installment",
    description: "Add, update, settle_early, or delete a credit account installment plan.",
    parameters: {
      type: "object",
      properties: {
        action: { type: "string", description: "add, update, settle_early, or delete" },
        accountId: { type: "string" },
        installmentId: { type: "string" },
        itemName: { type: "string" },
        totalAmount: { type: "number" },
        monthlyAmount: { type: "number" },
        totalTerms: { type: "integer" },
        settlementDate: { type: "string" },
        note: { type: "string" },
      },
      required: ["action", "accountId"],
    },
  },
  {
    name: "list_loans",
    description: "List all BORROW and LEND loans with outstanding balances.",
    parameters: { type: "object", properties: {} },
  },
  {
    name: "get_loan_detail",
    description: "Get full detail of a loan by loanId or fuzzy loanName.",
    parameters: {
      type: "object",
      properties: {
        loanId: { type: "string" },
        loanName: { type: "string" },
      },
    },
  },
  {
    name: "create_loan",
    description: "Create a BORROW or LEND loan.",
    parameters: {
      type: "object",
      properties: {
        type: { type: "string", description: "BORROW or LEND" },
        name: { type: "string" },
        counterparty: { type: "string" },
        principal: { type: "number" },
        installmentAmount: { type: "number" },
        paymentDay: { type: "integer" },
        startDate: { type: "string" },
      },
      required: ["type", "name", "counterparty", "principal"],
    },
  },
  {
    name: "add_loan_entry",
    description: "Record a loan entry (WITHDRAWAL, DEPOSIT, or INSTALLMENT).",
    parameters: {
      type: "object",
      properties: {
        loanId: { type: "string" },
        entryType: { type: "string", description: "WITHDRAWAL, DEPOSIT, or INSTALLMENT" },
        amount: { type: "number" },
        date: { type: "string" },
        description: { type: "string" },
      },
      required: ["loanId", "entryType", "amount"],
    },
  },
  {
    name: "manage_categories",
    description: "Create, rename, or delete a group category.",
    parameters: {
      type: "object",
      properties: {
        action: { type: "string", description: "create, rename, or delete" },
        categoryId: { type: "string" },
        name: { type: "string" },
        type: { type: "string" },
      },
      required: ["action"],
    },
  },
  {
    name: "get_group_info",
    description: "Get active group info, members, and sharing settings.",
    parameters: { type: "object", properties: {} },
  },
  {
    name: "update_group_settings",
    description: "Update group sharing settings or billing cycleCutoffDay (OWNER only).",
    parameters: {
      type: "object",
      properties: {
        shareCredit: { type: "boolean" },
        shareLoans: { type: "boolean" },
        shareAnnual: { type: "boolean" },
        cycleCutoffDay: { type: "integer" },
      },
    },
  },
  {
    name: "get_upcoming_dues_digest",
    description: "Get upcoming credit card and loan dues within N days plus high utilization alerts and spending pace.",
    parameters: {
      type: "object",
      properties: {
        daysAhead: { type: "integer" },
      },
    },
  },
];

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);

    if (url.pathname === "/cron/post-installments") {
      const result = await runPostInstallmentsCron(env);
      return new Response(JSON.stringify(result, null, 2), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }

    if (url.pathname === "/cron/daily-digest") {
      const result = await runDailyDigestCron(env);
      return new Response(JSON.stringify(result, null, 2), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }

    if (request.method === "GET") {
      return new Response("Telegram Bot Worker is healthy! 🚀", { status: 200 });
    }

    if (request.method !== "POST") {
      return new Response("Method not allowed", { status: 405 });
    }

    try {
      const update = (await request.json()) as TelegramUpdate;

      if (update.message) {
        await handleMessage(update.message, env);
      } else if (update.callback_query) {
        await handleCallbackQuery(update.callback_query, env);
      }

      return new Response("OK", { status: 200 });
    } catch (err: unknown) {
      console.error("Worker error:", err);
      return new Response("OK", { status: 200 });
    }
  },

  async scheduled(event: ScheduledEvent, env: Env, ctx: ExecutionContext): Promise<void> {
    ctx.waitUntil(Promise.allSettled([runPostInstallmentsCron(env), runDailyDigestCron(env)]));
  },
};

/**
 * Cron job: Proactive daily dues, utilization alert, and Sunday weekly digest
 */
async function runDailyDigestCron(env: Env): Promise<unknown> {
  console.log("Running scheduled daily-digest cron job at:", new Date().toISOString());
  try {
    const res = await fetch(`${env.BACKEND_URL}/api/telegram/cron/daily-digest`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
      },
      body: JSON.stringify({}),
    });
    if (!res.ok) {
      const errText = await res.text();
      console.error("Backend daily-digest cron failed with status", res.status, errText);
      return { error: `status ${res.status}: ${errText}` };
    }
    return await res.json();
  } catch (err: unknown) {
    console.error("Error executing daily-digest cron:", err);
    return { error: String(err) };
  }
}

/**
 * Cron job: Post due installments on statement day and broadcast Telegram alert
 */
async function runPostInstallmentsCron(env: Env): Promise<unknown> {
  console.log("Running scheduled post-installments cron job at:", new Date().toISOString());
  try {
    const res = await fetch(`${env.BACKEND_URL}/api/telegram/cron/post-installments`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
      },
      body: JSON.stringify({}),
    });
    if (!res.ok) {
      const errText = await res.text();
      console.error("Backend post-installments cron failed with status", res.status, errText);
      return { error: `status ${res.status}: ${errText}` };
    }
    const data = await res.json();
    console.log("Post-installments cron succeeded:", JSON.stringify(data));
    return data;
  } catch (err: unknown) {
    console.error("Error executing post-installments cron:", err);
    return { error: String(err) };
  }
}

/**
 * Handle incoming Telegram messages (text, commands, photo slips, AI chat).
 */
async function handleMessage(msg: TelegramMessage, env: Env): Promise<void> {
  const text = (msg.text || msg.caption || "").trim();
  const chatId = msg.chat.id;
  const user = msg.from;

  if (!user) return;

  // 1. Command: /start or /help or Quick Menu
  if (text === "/start" || text === "/help" || text.includes("วิธีใช้งาน")) {
    const helpText =
      `🤖 *ยินดีต้อนรับสู่ Expense Tracker AI Bot*\n\n` +
      `📌 *คำสั่งและปุ่มลัดที่ใช้งานได้:*\n` +
      `• \`/bills\` หรือ *[ 📋 บิลรอจ่าย ]* — ดูบิลค้างชำระในกลุ่ม\n` +
      `• \`/summary\` หรือ *[ 📊 สรุปเดือนนี้ ]* — ให้ AI สรุปรายรับ-รายจ่ายเดือนนี้\n` +
      `• \`/ai <คำสั่ง>\` — สั่งงานด้วยภาษาธรรมชาติในกลุ่ม (แชทส่วนตัวพิมพ์คุยได้เลย!)\n` +
      `• \`/usage\` หรือ *[ 📈 เช็คโควต้า ]* — ตรวจสอบโควต้าบริการฟรี\n` +
      `• \`/link <รหัส>\` — เชื่อมต่อบัญชีผู้ใช้และกลุ่ม\n` +
      `• ส่งรูป *สลิปโอนเงิน* — AI จับคู่บิลให้อัตโนมัติ (แม้ชื่อผู้รับหรือยอดต่างจากเดิม)\n` +
      `• ส่งรูป *หน้าสรุปยอดบัตรเครดิต* — AI อ่านยอดสรุป/ขั้นต่ำ/วันครบกำหนด เพื่ออัพเดทบัตรทันที\n` +
      `• ส่ง *ข้อความเสียง (Voice)* — พูดสั่งบันทึก/แก้ไข/ถามยอดได้ทันที\n\n` +
      `💬 *ตัวอย่างสั่งงานผ่านแชท:*\n` +
      `• _"โคลนรายการเดือนที่แล้วมาเดือนนี้ แล้วซิงค์ยอดบัตรเครดิตให้ด้วย"_\n` +
      `• _"แก้เดือนนี้: เงินเดือน 48500 ค่าไฟ 1820 ค่าเน็ต 640"_\n` +
      `• _"บัตรเครดิตใบไหนใกล้ครบกำหนด วงเงินคงเหลือเท่าไหร่"_`;

    const quickKeyboard = {
      keyboard: [
        [
          { text: "📋 บิลรอจ่าย" },
          { text: "📊 สรุปเดือนนี้" },
        ],
        [
          { text: "📈 เช็คโควต้า" },
          { text: "❓ วิธีใช้งาน" },
        ],
        [
          { text: "🌐 เปิดหน้าเว็บแอป", web_app: { url: "https://expensetracker-ashen-nu.vercel.app" } },
        ],
      ],
      resize_keyboard: true,
      is_persistent: true,
    };

    await sendTelegramMessage(env, chatId, helpText, {
      parse_mode: "Markdown",
      reply_markup: quickKeyboard,
    });
    return;
  }

  // 2. Command: /bills or /pending or Quick Menu
  if (text === "/bills" || text === "/pending" || text.includes("บิลรอจ่าย") || text.includes("บิลที่รอจ่าย")) {
    await handlePendingBillsCommand(chatId, user, env);
    return;
  }

  // 3. Command: /usage or /quota or Quick Menu
  if (text === "/usage" || text === "/quota" || text.includes("เช็คโควต้า")) {
    await handleUsageCommand(chatId, env);
    return;
  }

  // 4. Command: /link <CODE> or direct TG-XXXXXX code
  const linkMatch = text.match(/(?:\/link\s+)?(TG-\d{6})/i);
  if (linkMatch) {
    const code = linkMatch[1].toUpperCase();
    await handleLinkCommand(chatId, user, code, env);
    return;
  }

  // 5. Photo slip / credit statement detection
  if (msg.photo && msg.photo.length > 0) {
    await handlePhotoSlip(msg, env);
    return;
  }

  // 6. Voice note / audio message
  if (msg.voice || msg.audio) {
    const canProcessAudio =
      msg.chat.type === "private" ||
      Boolean(msg.reply_to_message?.from?.is_bot) ||
      text.toLowerCase().startsWith("/ai");
    if (canProcessAudio) {
      await handleVoiceMessage(msg, env);
      return;
    }
  }

  // 7. Natural-language AI Agent (DM always, Group when addressed)
  const promptText = extractAgentPrompt(msg, text, env);
  if (promptText) {
    await handleNaturalLanguageMessage(msg, promptText, env);
  }
}

function extractAgentPrompt(msg: TelegramMessage, text: string, env: Env): string | null {
  if (!text) return null;

  if (text.includes("สรุปเดือนนี้") || text === "/summary") {
    return "สรุปรายรับ รายจ่าย บิลรอจ่าย และยอดคงเหลือแยกตามสมาชิกของเดือนนี้ให้หน่อย";
  }

  const lower = text.toLowerCase();
  if (lower.startsWith("/ai ")) {
    return text.slice(4).trim();
  }
  if (lower.startsWith("/chat ")) {
    return text.slice(6).trim();
  }
  if (lower === "/newmonth" || lower === "/clone") {
    return "ช่วยโคลนรายการจากเดือนที่แล้วมาเดือนนี้แบบพรีวิว พร้อมซิงค์ยอดบัตรเครดิต/สินเชื่อล่าสุดให้หน่อย";
  }
  if (lower === "/sync") {
    return "ช่วยตรวจสอบยอดบัตรเครดิตและสินเชื่อที่ต้องซิงค์ในเดือนนี้ให้หน่อย";
  }
  if (lower === "/groups") {
    return "แสดงรายชื่อกลุ่มทั้งหมดของฉันและบอกว่าตอนนี้ใช้งานกลุ่มไหนอยู่";
  }
  if (lower === "/aliases") {
    return "แสดงรายการจำชื่อผู้รับบนสลิป (Payee Aliases) ทั้งหมดของกลุ่มนี้";
  }

  if (msg.chat.type === "private") {
    if (text.startsWith("/")) return null;
    return text;
  }

  // In group/supergroup chats, only respond when explicitly addressed or replying to bot
  if (msg.reply_to_message?.from?.is_bot) {
    return text;
  }
  if (env.TELEGRAM_BOT_USERNAME) {
    const mention = `@${env.TELEGRAM_BOT_USERNAME.replace(/^@/, "").toLowerCase()}`;
    if (lower.includes(mention)) {
      return text.replace(new RegExp(mention, "ig"), "").trim();
    }
  }
  return null;
}

/**
 * Call embedded Go MCP Server (/mcp) via JSON-RPC 2.0.
 */
async function callMcpTool<T = Record<string, unknown>>(
  env: Env,
  telegramUserId: string | number,
  telegramChatId: string | number,
  toolName: string,
  args: Record<string, unknown> = {}
): Promise<{ ok: boolean; data?: T; error?: string }> {
  const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");
  const res = await fetch(`${backendUrl}/mcp`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
      "X-Telegram-User-Id": String(telegramUserId),
      "X-Telegram-Chat-Id": String(telegramChatId),
    },
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: 1,
      method: "tools/call",
      params: { name: toolName, arguments: args },
    }),
  });

  let payload: {
    error?: { message?: string };
    result?: {
      isError?: boolean;
      structuredContent?: T;
      content?: Array<{ type: string; text: string }>;
    };
  };
  try {
    payload = (await res.json()) as typeof payload;
  } catch {
    return { ok: false, error: `Invalid MCP response (${res.status})` };
  }

  if (!res.ok || payload.error) {
    return { ok: false, error: payload.error?.message || `MCP HTTP ${res.status}` };
  }

  if (!payload.result || (!payload.result.structuredContent && !payload.result.content)) {
    return { ok: false, error: "Not an MCP response" };
  }

  if (payload.result.isError) {
    const msg = payload.result.content?.[0]?.text || "Tool execution failed";
    return { ok: false, error: msg };
  }

  if (payload.result.structuredContent !== undefined) {
    return { ok: true, data: payload.result.structuredContent };
  }

  const text = payload.result.content?.[0]?.text || "{}";
  try {
    return { ok: true, data: JSON.parse(text) as T };
  } catch {
    return { ok: true, data: { text } as unknown as T };
  }
}

/**
 * Handle account & group linking via code.
 */
async function handleLinkCommand(chatId: number, user: TelegramUser, code: string, env: Env): Promise<void> {
  const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");

  try {
    const res = await fetch(`${backendUrl}/api/telegram/verify-link`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
      },
      body: JSON.stringify({
        code,
        telegramUserId: String(user.id),
        telegramUsername: user.username || user.first_name,
        telegramChatId: String(chatId),
      }),
    });

    const data = (await res.json()) as VerifyLinkApiResponse;
    if (!res.ok) {
      const errMsg = translateErrorToThai(data.error || "รหัสไม่ถูกต้องหรือหมดอายุแล้ว");
      await sendTelegramMessage(env, chatId, `❌ ผูกบัญชีไม่สำเร็จ: ${errMsg}`);
      return;
    }

    const successMsg =
      `🎉 *ผูกบัญชีสำเร็จเรียบร้อย!*\n\n` +
      `👤 ผู้ใช้: *${data.username}* (@${user.username || user.first_name})\n` +
      `👥 กลุ่ม: *${data.groupName}*\n\n` +
      `ตอนนี้คุณสามารถส่งรูปภาพสลิปเพื่อตัดบิล หรือพิมพ์สั่งงาน AI ในแชทนี้ได้ทันทีครับ ✨`;
    await sendTelegramSmart(env, chatId, successMsg, { parse_mode: "Markdown" });
  } catch (err: unknown) {
    const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
    await sendTelegramMessage(env, chatId, `❌ เกิดข้อผิดพลาดในการเชื่อมต่อเซิร์ฟเวอร์: ${errMsg}`);
  }
}

async function downloadTelegramFileById(fileId: string, env: Env): Promise<string> {
  const fileRes = await fetch(
    `https://api.telegram.org/bot${env.TELEGRAM_BOT_TOKEN}/getFile?file_id=${encodeURIComponent(fileId)}`
  );
  if (!fileRes.ok) throw new Error("Telegram file lookup failed");
  const fileData = (await fileRes.json()) as TelegramApiResponse<TelegramFileResult>;
  if (!fileData.ok || !fileData.result?.file_path) {
    throw new Error("Telegram file unavailable");
  }

  const fileDownloadRes = await fetch(
    `https://api.telegram.org/file/bot${env.TELEGRAM_BOT_TOKEN}/${fileData.result.file_path}`
  );
  if (!fileDownloadRes.ok) throw new Error("Telegram file download failed");
  const bytes = new Uint8Array(await fileDownloadRes.arrayBuffer());
  if (!bytes.byteLength) throw new Error("Telegram file is empty");
  let binary = "";
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return btoa(binary);
}

async function downloadSlipPhoto(
  photos: TelegramPhotoSize[] | undefined,
  env: Env
): Promise<string> {
  const photo = photos?.[photos.length - 1];
  if (!photo) {
    throw new Error("ไม่พบรูปสลิปต้นฉบับ กรุณาส่งรูปสลิปอีกครั้งแล้วกดยืนยันจากข้อความใหม่");
  }

  try {
    return await downloadTelegramFileById(photo.file_id, env);
  } catch {
    throw new Error("ดาวน์โหลดรูปสลิปไม่ได้ กรุณาส่งรูปสลิปอีกครั้งแล้วกดยืนยันจากข้อความใหม่");
  }
}

/**
 * Handle bank slip or credit statement screenshot parsing using Gemini Vision + MCP.
 */
async function handlePhotoSlip(msg: TelegramMessage, env: Env): Promise<void> {
  const chatId = msg.chat.id;
  const user = msg.from;
  if (!user || !msg.photo) return;

  const progressMsg = await sendTelegramMessage(env, chatId, "🔍 ตรวจพบรูปภาพ กำลังวิเคราะห์ข้อมูล... ⏳");
  const progressMsgId = progressMsg.result?.message_id;

  try {
    const base64Data = await downloadSlipPhoto(msg.photo, env);
    const parsedSlip = await parseSlipWithGemini(base64Data, env.GEMINI_API_KEY, env.GEMINI_MODEL);
    recordUsage(env, 1, 1, 0);

    if (parsedSlip.imageType === "CREDIT_STATEMENT") {
      await handleCreditStatementPhoto(msg, parsedSlip, progressMsgId, env);
      return;
    }

    const catIdx = Math.max(0, CATEGORIES.indexOf(parsedSlip.category));
    const inlineKeyboard: TelegramInlineKeyboardButton[][] = [];

    let responseText =
      `📄 *รายละเอียดสลิปที่ตรวจพบ:*\n` +
      `• 💰 ยอดเงิน: *฿${parsedSlip.amount.toLocaleString()}*\n` +
      `• 🏷️ หมวดหมู่: *${parsedSlip.category}*\n` +
      `• 📝 รายละเอียด: ${parsedSlip.description || "โอนเงิน"}`;
    if (parsedSlip.recipientName) {
      responseText += `\n• 🏦 ผู้รับ: ${parsedSlip.recipientName}`;
    }
    if (parsedSlip.recipientBank) {
      responseText += `\n• 🏛️ ธนาคาร: ${parsedSlip.recipientBank}`;
    }
    if (parsedSlip.refNo) {
      responseText += `\n• 🔖 Ref: ${parsedSlip.refNo}`;
    }
    responseText += `\n• 👤 โดย: @${user.username || user.first_name}`;

    // Try Smart Slip Matching via embedded MCP server first
    let usedSmartMatch = false;
    try {
      const mcpMatch = await callMcpTool<MatchSlipResponse>(env, user.id, chatId, "match_slip_candidates", {
        amount: parsedSlip.amount,
        recipientName: parsedSlip.recipientName || parsedSlip.description || "",
        recipientBank: parsedSlip.recipientBank || "",
        memo: parsedSlip.memo || "",
        date: parsedSlip.date || "",
        refNo: parsedSlip.refNo || "",
        caption: msg.caption || "",
      });

      if (mcpMatch.ok && mcpMatch.data && Array.isArray(mcpMatch.data.candidates)) {
        usedSmartMatch = true;
        const matchData = mcpMatch.data;

        if (matchData.isDuplicateSlip) {
          responseText += `\n\n⚠️ *คำเตือน: สลิปนี้ (Ref: ${parsedSlip.refNo}) เคยถูกบันทึกไปแล้ว*`;
        }

        const topCandidates = matchData.candidates.slice(0, 3);
        if (topCandidates.length > 0) {
          responseText += `\n\n🎯 *รายการบิลค้างชำระที่น่าจะตรงกัน:*`;
          topCandidates.forEach((c, idx) => {
            const diffTxt = Math.abs(c.amountDiff) < 0.01
              ? "ยอดตรงเป๊ะ"
              : c.amountDiff > 0
                ? `+฿${c.amountDiff.toLocaleString()}`
                : `-฿${Math.abs(c.amountDiff).toLocaleString()}`;
            const reasonTxt = c.reasons && c.reasons.length > 0 ? ` — ${c.reasons.slice(0, 2).join(", ")}` : "";
            responseText += `\n${idx + 1}. *${c.description}* (฿${c.remainingAmount.toLocaleString()} | ${c.score}% ${diffTxt})${reasonTxt}`;

            if (Math.abs(c.amountDiff) < 0.01) {
              inlineKeyboard.push([
                {
                  text: `✅ ตัดจ่าย: ${c.description} (฿${c.remainingAmount.toLocaleString()}) ⭐${c.score}%`,
                  callback_data: `pay:${c.transactionId}`,
                },
              ]);
            } else {
              inlineKeyboard.push([
                {
                  text: `✅ ตัดจ่าย+แก้ยอด: ${c.description} (฿${c.remainingAmount.toLocaleString()}→฿${parsedSlip.amount.toLocaleString()}) ⭐${c.score}%`,
                  callback_data: `payadj:${c.transactionId}:${parsedSlip.amount}`,
                },
              ]);
            }
          });
        }

        // Optional multi-bill subset-sum combo button
        const combos = matchData.multiBillCandidates || [];
        if (combos.length > 0) {
          const combo = combos[0];
          const staged = await callMcpTool<{ id: string }>(env, user.id, chatId, "stage_pending_action", {
            toolName: "pay_multi_bills",
            payload: {
              transactionIds: combo.transactionIds,
              slipRefNo: parsedSlip.refNo || "",
            },
            previewText: combo.reason,
          });
          if (staged.ok && staged.data?.id) {
            responseText += `\n\n🧩 *${combo.reason}*`;
            inlineKeyboard.push([
              {
                text: `✅ ตัดจ่ายรวม ${combo.descriptions.length} บิล (฿${combo.combinedAmount.toLocaleString()})`,
                callback_data: `actslip:ok:${staged.data.id}`,
              },
            ]);
          }
        }
      }
    } catch (err: unknown) {
      console.warn("Smart MCP slip match unavailable, falling back:", err);
    }

    // Legacy fallback if MCP server unavailable (preserves full compatibility with existing tests/backends)
    if (!usedSmartMatch) {
      let pendingBills: PendingBill[] = [];
      try {
        const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");
        const billsRes = await fetch(
          `${backendUrl}/api/telegram/pending-bills?telegram_user_id=${user.id}&telegram_chat_id=${chatId}`,
          {
            headers: { "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET },
          }
        );
        if (billsRes.ok) {
          const billsData = (await billsRes.json()) as PendingBillsApiResponse;
          pendingBills = billsData.pendingBills || [];
        }
      } catch (err: unknown) {
        console.warn("Could not fetch pending bills from backend (skipping match):", err);
      }

      const match = pendingBills.find((b) => Math.abs(b.amount - parsedSlip.amount) < 0.01);
      if (match) {
        inlineKeyboard.push([
          {
            text: `✅ ตัดจ่ายบิล: ${match.description} (฿${match.amount.toLocaleString()})`,
            callback_data: `pay:${match.id}`,
          },
        ]);
        responseText += `\n\n🎯 *พบรายการค้างชำระที่ตรงกับยอดนี้!*\n• ${match.description} (฿${match.amount.toLocaleString()})\nคุณต้องการนำสลิปนี้ไปตัดจ่ายบิลนี้เลยหรือไม่?`;
      }
    }

    inlineKeyboard.push([
      {
        text: `➕ บันทึกเป็นรายการใหม่ (฿${parsedSlip.amount.toLocaleString()})`,
        callback_data: `new:${parsedSlip.amount}:${catIdx}`,
      },
    ]);
    inlineKeyboard.push([
      {
        text: `❌ ยกเลิก`,
        callback_data: `cancel`,
      },
    ]);

    if (progressMsgId) {
      await deleteTelegramMessage(env, chatId, progressMsgId);
    }

    await sendTelegramSmart(env, chatId, responseText, {
      parse_mode: "Markdown",
      reply_parameters: { message_id: msg.message_id },
      reply_markup: { inline_keyboard: inlineKeyboard },
    });
  } catch (err: unknown) {
    console.error("Error processing slip:", err);
    const errMsg = translateErrorToThai(err instanceof Error ? err.message : "รูปภาพไม่ชัดเจน");
    if (progressMsgId) {
      await editTelegramMessage(env, chatId, progressMsgId, `⚠️ ไม่สามารถอ่านสลิปได้: ${errMsg}`);
    } else {
      await sendTelegramMessage(env, chatId, `⚠️ ไม่สามารถอ่านสลิปได้: ${errMsg}`);
    }
  }
}

function extractSlipMetadataFromMessage(msgText?: string): { payeeName: string; bankName: string; slipRefNo: string } {
  if (!msgText) return { payeeName: "", bankName: "", slipRefNo: "" };
  const payeeMatch = msgText.match(/ผู้รับ:\s*([^\n]+)/);
  const bankMatch = msgText.match(/ธนาคาร:\s*([^\n]+)/);
  const refMatch = msgText.match(/Ref:\s*([^\n]+)/);
  return {
    payeeName: payeeMatch ? payeeMatch[1].trim() : "",
    bankName: bankMatch ? bankMatch[1].trim() : "",
    slipRefNo: refMatch ? refMatch[1].trim() : "",
  };
}

/**
 * Handle inline button click events (Callback Queries).
 */
async function handleCallbackQuery(cb: TelegramCallbackQuery, env: Env): Promise<void> {
  const data = cb.data || "";
  const chatId = cb.message?.chat.id;
  const messageId = cb.message?.message_id;
  const user = cb.from;

  if (!chatId || !messageId) return;

  const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");

  // 1. Cancel
  if (data === "cancel") {
    await answerCallbackQuery(env, cb.id, "ยกเลิกแล้ว");
    await editTelegramMessage(env, chatId, messageId, "❌ ยกเลิกการทำรายการเรียบร้อยแล้ว");
    return;
  }

  // 2. Staged Tier-2 Pending Action Confirm / Cancel (including voluntary no-receipt act:ok:nr:)
  if (data.startsWith("act:ok:")) {
    const allowWithoutReceipt = data.startsWith("act:ok:nr:");
    const actionId = allowWithoutReceipt ? data.slice("act:ok:nr:".length) : data.slice("act:ok:".length);
    await answerCallbackQuery(env, cb.id, "กำลังดำเนินการ...");
    const execArgs: Record<string, unknown> = { actionId };
    if (allowWithoutReceipt) {
      execArgs.allowWithoutReceipt = true;
    }
    const res = await callMcpTool<{ previewText?: string; toolName?: string; result?: Record<string, unknown> }>(
      env,
      user.id,
      chatId,
      "execute_pending_action",
      execArgs
    );
    if (!res.ok) {
      await editTelegramMessage(env, chatId, messageId, `❌ ดำเนินการไม่สำเร็จ: ${translateErrorToThai(res.error)}`);
      return;
    }
    const preview = res.data?.previewText || "ดำเนินการตามแผนเรียบร้อยแล้ว";
    const noReceiptNote = allowWithoutReceipt ? "\n📝 บันทึกจ่ายแล้วแบบไม่แนบสลิปตามการยืนยันของผู้ใช้" : "";
    await editTelegramMessage(
      env,
      chatId,
      messageId,
      `✅ *ดำเนินการสำเร็จ!*\n\n${preview}${noReceiptNote}\n\n👤 ยืนยันโดย: @${user.username || user.first_name}`,
      { parse_mode: "Markdown" }
    );
    return;
  }

  if (data.startsWith("actslip:ok:")) {
    const actionId = data.slice("actslip:ok:".length);
    await answerCallbackQuery(env, cb.id, "กำลังตัดจ่ายรวมหลายบิล...");
    try {
      const receiptImage = `data:image/jpeg;base64,${await downloadSlipPhoto(cb.message?.reply_to_message?.photo, env)}`;
      const res = await callMcpTool<{ previewText?: string }>(
        env,
        user.id,
        chatId,
        "execute_pending_action",
        { actionId, receiptImage }
      );
      if (!res.ok) {
        await editTelegramMessage(env, chatId, messageId, `❌ ตัดจ่ายรวมไม่สำเร็จ: ${translateErrorToThai(res.error)}`);
        return;
      }
      const preview = res.data?.previewText || "ตัดจ่ายรวมหลายบิลเรียบร้อยแล้ว";
      await editTelegramMessage(
        env,
        chatId,
        messageId,
        `✅ *ตัดจ่ายรวมสำเร็จ!*\n\n${preview}\n\n👤 ยืนยันโดย: @${user.username || user.first_name}`,
        { parse_mode: "Markdown" }
      );
    } catch (err: unknown) {
      const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
      await editTelegramMessage(env, chatId, messageId, `❌ ตัดจ่ายรวมไม่สำเร็จ: ${errMsg}`);
    }
    return;
  }

  if (data.startsWith("act:no:")) {
    const actionId = data.slice("act:no:".length);
    await answerCallbackQuery(env, cb.id, "ยกเลิกแล้ว");
    await callMcpTool(env, user.id, chatId, "cancel_pending_action", { actionId });
    await editTelegramMessage(env, chatId, messageId, "❌ ยกเลิกคำสั่งเรียบร้อยแล้ว");
    return;
  }

  // 3. Pay matching bill (exact or adjusted amount): pay:<txId> or payadj:<txId>:<amount>
  if (data.startsWith("pay:") || data.startsWith("payadj:")) {
    let txId = "";
    let paidAmount = 0;
    let adjustAmountToPaid = false;

    if (data.startsWith("payadj:")) {
      const parts = data.split(":");
      txId = parts[1] || "";
      paidAmount = parseFloat(parts[2] || "0") || 0;
      adjustAmountToPaid = true;
    } else {
      txId = data.replace("pay:", "");
    }

    await answerCallbackQuery(env, cb.id, "กำลังตัดจ่ายบิล...");

    try {
      const receiptImage = `data:image/jpeg;base64,${await downloadSlipPhoto(cb.message?.reply_to_message?.photo, env)}`;
      const meta = extractSlipMetadataFromMessage(cb.message?.text || cb.message?.caption);

      const bodyPayload: Record<string, unknown> = {
        transactionId: txId,
        telegramUserId: String(user.id),
        telegramChatId: String(chatId),
        receiptImage,
      };
      if (paidAmount > 0) bodyPayload.paidAmount = paidAmount;
      if (adjustAmountToPaid) bodyPayload.adjustAmountToPaid = true;
      if (meta.payeeName) bodyPayload.payeeName = meta.payeeName;
      if (meta.bankName) bodyPayload.bankName = meta.bankName;
      if (meta.slipRefNo) bodyPayload.slipRefNo = meta.slipRefNo;

      const res = await fetch(`${backendUrl}/api/telegram/pay-bill`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
        },
        body: JSON.stringify(bodyPayload),
      });

      const tx = (await res.json()) as TransactionApiResponse;
      if (!res.ok) {
        throw new Error(tx.error || "Failed to pay bill");
      }

      const aliasNote = meta.payeeName ? `\n🧠 จำผู้รับ "${meta.payeeName}" ไว้ใช้รอบหน้าแล้ว` : "";
      const successText =
        `✅ *ตัดจ่ายบิลเรียบร้อยแล้ว!*\n` +
        `📝 รายการ: *${tx.description || "บิลค้างชำระ"}*\n` +
        `💰 ยอดที่ชำระ: ฿${(tx.paidAmount || tx.amount).toLocaleString()}\n` +
        `👤 ดำเนินการโดย: @${user.username || user.first_name}${aliasNote}`;
      await editTelegramMessage(env, chatId, messageId, successText, { parse_mode: "Markdown" });
    } catch (err: unknown) {
      const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
      await editTelegramMessage(env, chatId, messageId, `❌ ตัดจ่ายบิลไม่สำเร็จ: ${errMsg}`);
    }
    return;
  }

  // 4. Create new transaction: new:<amount>:<catIdx>
  if (data.startsWith("new:")) {
    const parts = data.split(":");
    const amount = parseFloat(parts[1]);
    const catIdx = parseInt(parts[2], 10) || 0;
    const category = CATEGORIES[catIdx] || "Other";

    await answerCallbackQuery(env, cb.id, "กำลังบันทึกรายการ...");

    try {
      const receiptImage = `data:image/jpeg;base64,${await downloadSlipPhoto(cb.message?.reply_to_message?.photo, env)}`;
      const meta = extractSlipMetadataFromMessage(cb.message?.text || cb.message?.caption);
      const desc = meta.payeeName ? `สลิปโอนเงิน: ${meta.payeeName}` : "สลิปโอนเงิน (Telegram)";

      const res = await fetch(`${backendUrl}/api/telegram/transactions`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
        },
        body: JSON.stringify({
          telegramUserId: String(user.id),
          telegramChatId: String(chatId),
          type: "EXPENSE",
          category,
          description: desc,
          amount,
          status: "PAID",
          receiptImage,
          ...(meta.slipRefNo ? { slipRefNo: meta.slipRefNo } : {}),
        }),
      });

      const tx = (await res.json()) as TransactionApiResponse;
      if (!res.ok) {
        throw new Error(tx.error || "Failed to create transaction");
      }
      recordUsage(env, 0, 1, 1);

      const successText =
        `✅ *บันทึกรายจ่ายใหม่สำเร็จ!*\n` +
        `💰 ยอดเงิน: ฿${amount.toLocaleString()}\n` +
        `🏷️ หมวดหมู่: *${category}*\n` +
        `👤 บันทึกโดย: @${user.username || user.first_name}`;
      await editTelegramMessage(env, chatId, messageId, successText, { parse_mode: "Markdown" });
    } catch (err: unknown) {
      const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
      await editTelegramMessage(env, chatId, messageId, `❌ บันทึกรายการไม่สำเร็จ: ${errMsg}`);
    }
    return;
  }
}

/**
 * Conversational AI Agent: uses Gemini Function Calling (or DeepSeek API) + embedded MCP Tools.
 */
async function handleNaturalLanguageMessage(msg: TelegramMessage, promptText: string, env: Env): Promise<void> {
  const chatId = msg.chat.id;
  const user = msg.from;
  if (!user) return;

  const progressMsg = await sendTelegramMessage(env, chatId, "🤖 กำลังตรวจสอบข้อมูล... ⏳", {
    reply_parameters: { message_id: msg.message_id },
  });
  const progressMsgId = progressMsg.result?.message_id;

  try {
    // Load conversation memory & active group info (best-effort)
    let memoryTurns: ChatMemoryTurn[] = [];
    let activeGroupName = "";
    const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");
    try {
      const memRes = await fetch(
        `${backendUrl}/api/telegram/chat-memory?telegram_user_id=${user.id}&telegram_chat_id=${chatId}`,
        { headers: { "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET } }
      );
      if (memRes.ok) {
        const memData = (await memRes.json()) as {
          activeGroupName?: string;
          memory?: { messages?: ChatMemoryTurn[] };
        };
        activeGroupName = memData.activeGroupName || "";
        memoryTurns = memData.memory?.messages || [];
      }
    } catch {
      // Ignore memory load errors
    }

    const nowBkk = new Date(Date.now() + 7 * 60 * 60 * 1000).toISOString().slice(0, 10);
    const systemPrompt =
      `คุณคือผู้ช่วยการเงินของแอป Income-Expense ใน Telegram\n` +
      `วันที่ปัจจุบัน (เวลาไทย UTC+7): ${nowBkk}\n` +
      (activeGroupName ? `กลุ่มที่ใช้งานอยู่: ${activeGroupName}\n` : "") +
      `กติกาสำคัญ:\n` +
      `1. ตอบเป็นภาษาไทยที่กระชับ อ่านง่าย ใส่ ฿ นำหน้ายอดเงิน\n` +
      `2. ห้ามเดาข้อมูลหรือ transactionId เอง ให้เรียก list_transactions / search_transactions ก่อนเสมอเมื่อผู้ใช้พูดถึงรายการหรือต้องการแก้ไข\n` +
      `3. สำหรับการโคลนเดือน, แก้ไข/ลบหลายรายการ, หรือซิงค์ยอดบัตร: ระบบจะบังคับโหมด dryRun=true เพื่อแสดงพรีวิวและปุ่มให้ผู้ใช้กดยืนยัน ห้ามบอกว่าทำเสร็จแล้วก่อนผู้ใช้กดยืนยัน\n` +
      `4. เมื่อแก้ไขหลายรายการใน batch_update_transactions ให้ระบุ matchDescription หรือ transactionId ที่ได้จาก list_transactions ให้ชัดเจน\n` +
      `5. หากผลพรีวิวระบุว่าขาดรูปสลิป (missingReceiptCount > 0 หรือ missingReceipt: true) ห้ามบอกว่าทำเสร็จแล้ว ให้แจ้งผู้ใช้เป็นภาษาไทยอย่างชัดเจนว่ารายการใดบ้างยังไม่มีสลิปแนบ และแนะนำว่าสามารถส่งรูปสลิปเข้ามาเพื่อตัดบิล หรือกดปุ่มยืนยันด้านล่างเพื่อบันทึกจ่ายแล้วแบบไม่แนบสลิปโดยสมัครใจได้`;

    const stagedActions: Array<{
      id: string;
      previewText: string;
      requiresNoReceiptConfirm?: boolean;
      missingReceiptItems?: string[];
    }> = [];

    const executeToolForAgent = async (toolName: string, rawArgs: Record<string, unknown>): Promise<Record<string, unknown>> => {
      const args = { ...rawArgs };
      const wantsPaidWithoutReceipt =
        (toolName === "update_transaction" && String(args.status || "").toUpperCase() === "PAID") ||
        (toolName === "pay_pending_bill" && !args.receiptImage);
      if (wantsPaidWithoutReceipt) {
        const safeArgs: Record<string, unknown> = { ...rawArgs };
        delete safeArgs.allowWithoutReceipt;
        const previewText = formatTier2Preview(toolName, safeArgs);
        const staged = await callMcpTool<{ id: string }>(env, user.id, chatId, "stage_pending_action", {
          toolName,
          payload: safeArgs,
          previewText,
        });
        if (staged.ok && staged.data?.id) {
          stagedActions.push({
            id: staged.data.id,
            previewText,
            requiresNoReceiptConfirm: true,
          });
          return {
            staged: true,
            stagedActionId: staged.data.id,
            confirmationRequired: true,
            missingReceipt: true,
            previewText,
            message:
              "รายการนี้ยังไม่มีรูปสลิปแนบ แจ้งผู้ใช้ว่าสามารถส่งรูปสลิปเข้ามาเพื่อตัดบิล หรือกดปุ่มด้านล่างเพื่อยืนยันบันทึกเป็นจ่ายแล้วแบบไม่แนบสลิปโดยสมัครใจ",
          };
        }
        return {
          error: staged.error || "Failed to stage action",
          thaiMessage: translateErrorToThai(staged.error),
        };
      }

      if (TIER2_STAGE_DIRECT_TOOLS.has(toolName)) {
        const previewText = formatTier2Preview(toolName, args);
        const staged = await callMcpTool<{ id: string }>(env, user.id, chatId, "stage_pending_action", {
          toolName,
          payload: args,
          previewText,
        });
        if (staged.ok && staged.data?.id) {
          stagedActions.push({ id: staged.data.id, previewText });
          return { staged: true, stagedActionId: staged.data.id, previewText, confirmationRequired: true };
        }
        return { error: staged.error || "Failed to stage action", thaiMessage: translateErrorToThai(staged.error) };
      }

      if (TIER2_CONFIRM_TOOLS.has(toolName)) {
        // Force dry-run inside LLM loop; stage real execution for confirmation button
        if (toolName === "apply_sync_credit_dues") {
          const updates = Array.isArray(args.updates) ? args.updates : [];
          if (updates.length > 0) {
            const previewText = `ซิงค์ยอดบัตรเครดิต/สินเชื่อ ${updates.length} รายการ`;
            const staged = await callMcpTool<{ id: string }>(env, user.id, chatId, "stage_pending_action", {
              toolName,
              payload: args,
              previewText,
            });
            if (staged.ok && staged.data?.id) {
              stagedActions.push({ id: staged.data.id, previewText });
              return { staged: true, actionId: staged.data.id, previewText, count: updates.length };
            }
          }
          return { staged: false, message: "No updates to sync" };
        }

        args.dryRun = true;
        delete args.allowWithoutReceipt;
        const previewRes = await callMcpTool<Record<string, unknown>>(env, user.id, chatId, toolName, args);
        if (!previewRes.ok) {
          return { error: previewRes.error || "Tool failed", thaiMessage: translateErrorToThai(previewRes.error) };
        }
        const previewData = previewRes.data || {};
        const hasPlannedWork =
          Number(previewData.clonedCount || 0) > 0 ||
          Number(previewData.updatedCount || 0) > 0 ||
          Number(previewData.deletedCount || 0) > 0;

        if (hasPlannedWork) {
          const missingCount = Number(previewData.missingReceiptCount || 0);
          const missingItems = Array.isArray(previewData.missingReceiptItems)
            ? (previewData.missingReceiptItems as string[])
            : [];
          const cleanRawArgs: Record<string, unknown> = { ...rawArgs, dryRun: false };
          delete cleanRawArgs.allowWithoutReceipt;

          const previewText = formatTier2Preview(toolName, previewData);
          const staged = await callMcpTool<{ id: string }>(env, user.id, chatId, "stage_pending_action", {
            toolName,
            payload: cleanRawArgs,
            previewText,
          });
          if (staged.ok && staged.data?.id) {
            stagedActions.push({
              id: staged.data.id,
              previewText,
              requiresNoReceiptConfirm: missingCount > 0,
              missingReceiptItems: missingItems,
            });
            return {
              ...previewData,
              stagedActionId: staged.data.id,
              confirmationRequired: true,
              ...(missingCount > 0
                ? {
                    missingReceiptWarning:
                      `รายการต่อไปนี้ยังไม่มีรูปสลิปแนบ: ${missingItems.join(", ")} — ` +
                      `แจ้งผู้ใช้ว่าสามารถส่งรูปสลิปเข้ามา หรือกดปุ่มยืนยันบันทึกแบบไม่แนบสลิปด้านล่างได้`,
                  }
                : {}),
            };
          }
        }
        return previewData;
      }

      const res = await callMcpTool<Record<string, unknown>>(env, user.id, chatId, toolName, args);
      if (!res.ok) {
        return { error: res.error || "Tool failed", thaiMessage: translateErrorToThai(res.error) };
      }
      return res.data || {};
    };

    const replyText = await runAgentWithConfiguredProvider(
      env,
      systemPrompt,
      memoryTurns,
      promptText,
      executeToolForAgent
    );
    recordUsage(env, 1, 1, 0);

    // Save updated memory (best-effort)
    try {
      const updatedTurns: ChatMemoryTurn[] = [
        ...memoryTurns.slice(-6),
        { role: "user", text: promptText, timestamp: new Date().toISOString() },
        { role: "assistant", text: replyText, timestamp: new Date().toISOString() },
      ];
      await fetch(`${backendUrl}/api/telegram/chat-memory`, {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
          "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
        },
        body: JSON.stringify({
          telegramUserId: String(user.id),
          telegramChatId: String(chatId),
          messages: updatedTurns,
        }),
      });
    } catch {
      // Ignore memory save failures
    }

    if (progressMsgId) {
      await deleteTelegramMessage(env, chatId, progressMsgId);
    }

    const sendOpts: TelegramSendMessageOptions = {
      parse_mode: "Markdown",
      reply_parameters: { message_id: msg.message_id },
    };

    if (stagedActions.length > 0) {
      const latest = stagedActions[stagedActions.length - 1];
      if (latest.requiresNoReceiptConfirm) {
        sendOpts.reply_markup = {
          inline_keyboard: [
            [{ text: "✅ ยืนยันจ่ายแล้ว (ไม่แนบสลิป)", callback_data: `act:ok:nr:${latest.id}` }],
            [{ text: "❌ ยกเลิก (จะส่งสลิปแทน)", callback_data: `act:no:${latest.id}` }],
          ],
        };
      } else {
        sendOpts.reply_markup = {
          inline_keyboard: [
            [
              { text: "✅ ยืนยันดำเนินการ", callback_data: `act:ok:${latest.id}` },
              { text: "❌ ยกเลิก", callback_data: `act:no:${latest.id}` },
            ],
          ],
        };
      }
    }

    await sendTelegramSmart(env, chatId, replyText, sendOpts);
  } catch (err: unknown) {
    const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
    if (progressMsgId) {
      await editTelegramMessage(env, chatId, progressMsgId, `⚠️ เกิดข้อผิดพลาด: ${errMsg}`);
    } else {
      await sendTelegramMessage(env, chatId, `⚠️ เกิดข้อผิดพลาด: ${errMsg}`);
    }
  }
}

function formatTier2Preview(toolName: string, data: Record<string, unknown>): string {
  if (toolName === "clone_month_transactions") {
    return (
      `โคลนรายการจาก ${data.sourceCycle} → ${data.targetCycle}: ` +
      `${data.clonedCount} รายการ (ข้ามซ้ำ ${data.skippedDuplicates || 0}, ซิงค์บัตร ${data.syncedCreditCount || 0})`
    );
  }
  if (toolName === "batch_update_transactions") {
    const changes = Array.isArray(data.changes) ? (data.changes as Array<Record<string, unknown>>) : [];
    const lines = changes.slice(0, 8).map((c) => {
      if (c.action === "DELETE") {
        return `• ลบ ${c.description} (฿${Number(c.oldAmount || 0).toLocaleString()})`;
      }
      const statusPart = c.newStatus
        ? ` [สถานะ: ${c.newStatus === "PAID" ? "จ่ายแล้ว" : String(c.newStatus)}]`
        : "";
      const rcptWarn = c.missingReceipt ? " ⚠️ ไม่มีสลิป" : "";
      return `• ${c.description}: ฿${Number(c.oldAmount || 0).toLocaleString()} → ฿${Number(c.newAmount || 0).toLocaleString()}${statusPart}${rcptWarn}`;
    });
    const missingCount = Number(data.missingReceiptCount || 0);
    const missingItems = Array.isArray(data.missingReceiptItems) ? (data.missingReceiptItems as string[]) : [];
    const missingFooter =
      missingCount > 0
        ? `\n⚠️ ยังไม่มีรูปสลิปแนบ ${missingCount} รายการ (${missingItems.join(", ")})`
        : "";
    return `แก้ไข/ลบ ${changes.length} รายการ (รอบ ${data.year}-${String(data.month).padStart(2, "0")}):\n${lines.join("\n")}${missingFooter}`;
  }
  if (toolName === "update_transaction") {
    const amtTxt = data.amount !== undefined ? ` ยอด ฿${Number(data.amount).toLocaleString()}` : "";
    const statusTxt = data.status ? ` สถานะ: ${String(data.status).toUpperCase() === "PAID" ? "จ่ายแล้ว (ไม่แนบสลิป)" : String(data.status)}` : "";
    return `อัพเดทรายการ (${data.transactionId})${amtTxt}${statusTxt}`;
  }
  if (toolName === "pay_pending_bill") {
    return `ตัดจ่ายบิล (${data.transactionId}) แบบไม่แนบสลิป`;
  }
  if (toolName === "delete_transactions") {
    return `ลบรายการจำนวน ${data.deletedCount || 0} รายการ`;
  }
  if (toolName === "update_credit_account") {
    return `อัพเดทข้อมูลบัตรเครดิต (ID: ${data.accountId})`;
  }
  if (toolName === "reconcile_credit_account") {
    return `กระทบยอดบัตรเครดิต ณ วันที่ ${data.asOfDate} (เงินต้น ฿${Number(data.principalBalance || 0).toLocaleString()})`;
  }
  if (toolName === "manage_credit_installment") {
    return `จัดการรายการผ่อนชำระ (${data.action}) ของบัตร ${data.accountId}`;
  }
  if (toolName === "update_group_settings") {
    return `เปลี่ยนแปลงการตั้งค่าการแชร์/วันตัดรอบของกลุ่ม`;
  }
  return `ยืนยันคำสั่ง ${toolName}`;
}

async function handleCreditStatementPhoto(
  msg: TelegramMessage,
  parsed: ParsedSlipInfo,
  progressMsgId: number | undefined,
  env: Env
): Promise<void> {
  const chatId = msg.chat.id;
  const user = msg.from;
  if (!user) return;

  const listRes = await callMcpTool<{
    accounts?: Array<{ id: string; name: string; bank: string; currentBalance: number }>;
  }>(env, user.id, chatId, "list_credit_accounts", {});

  const accounts = listRes.ok && Array.isArray(listRes.data?.accounts) ? listRes.data.accounts : [];
  const hint = `${parsed.cardName || ""} ${parsed.bankName || ""} ${parsed.description || ""} ${msg.caption || ""}`
    .toLowerCase()
    .replace(/[\s\-_.]/g, "");

  let matched = accounts.find((acc) => {
    const n = `${acc.name || ""}`.toLowerCase().replace(/[\s\-_.]/g, "");
    const b = `${acc.bank || ""}`.toLowerCase().replace(/[\s\-_.]/g, "");
    return (n && hint.includes(n)) || (b && hint.includes(b)) || (n && n.includes(hint) && hint.length >= 3);
  });

  if (!matched && accounts.length === 1) {
    matched = accounts[0];
  }

  let summaryText =
    `💳 *ตรวจพบหน้าสรุปยอดบัตรเครดิต/สินเชื่อ:*\n` +
    (parsed.cardName || parsed.bankName ? `• 🏦 บัตร/ธนาคาร: *${parsed.cardName || parsed.bankName}*\n` : "") +
    (parsed.statementBalance !== undefined ? `• 🧾 ยอดสรุปในใบแจ้งหนี้: *฿${parsed.statementBalance.toLocaleString()}*\n` : "") +
    (parsed.statementMinimumDue !== undefined ? `• 💸 ยอดขั้นต่ำ: *฿${parsed.statementMinimumDue.toLocaleString()}*\n` : "") +
    (parsed.currentBalance !== undefined ? `• 💰 ยอดคงค้างปัจจุบัน: *฿${parsed.currentBalance.toLocaleString()}*\n` : "") +
    (parsed.statementDate ? `• 📆 วันสรุปยอด: ${parsed.statementDate}\n` : "") +
    (parsed.statementDueDate ? `• ⏰ วันครบกำหนดชำระ: *${parsed.statementDueDate}*\n` : "");

  const inlineKeyboard: TelegramInlineKeyboardButton[][] = [];

  if (matched) {
    const payload: Record<string, unknown> = { accountId: matched.id };
    const hasAllStmt =
      parsed.statementDate &&
      parsed.statementDueDate &&
      parsed.statementBalance !== undefined &&
      parsed.statementMinimumDue !== undefined;

    if (hasAllStmt) {
      payload.statementDate = parsed.statementDate;
      payload.statementBalance = parsed.statementBalance;
      payload.statementMinimumDue = parsed.statementMinimumDue;
      payload.statementDueDate = parsed.statementDueDate;
    }
    if (parsed.currentBalance !== undefined && parsed.currentBalance >= 0) {
      payload.currentBalance = parsed.currentBalance;
    } else if (parsed.statementBalance !== undefined && parsed.statementBalance >= 0 && !hasAllStmt) {
      payload.currentBalance = parsed.statementBalance;
    }

    if (Object.keys(payload).length > 1) {
      const previewText =
        `อัพเดทยอดบัตร *${matched.name}*` +
        (hasAllStmt
          ? `: ยอดสรุป ฿${Number(parsed.statementBalance).toLocaleString()}, ขั้นต่ำ ฿${Number(parsed.statementMinimumDue).toLocaleString()}, ครบกำหนด ${parsed.statementDueDate}`
          : `: ยอดคงค้าง ฿${Number(payload.currentBalance).toLocaleString()}`);

      const staged = await callMcpTool<{ id: string }>(env, user.id, chatId, "stage_pending_action", {
        toolName: "update_credit_account",
        payload,
        previewText,
      });

      if (staged.ok && staged.data?.id) {
        summaryText += `\n🎯 *จับคู่กับบัญชี:* *${matched.name}*\nกดยืนยันด้านล่างเพื่ออัพเดทข้อมูลบัตรทันที`;
        inlineKeyboard.push([
          { text: `✅ อัพเดทยอดบัตร: ${matched.name}`, callback_data: `act:ok:${staged.data.id}` },
        ]);
        inlineKeyboard.push([{ text: "❌ ยกเลิก", callback_data: `act:no:${staged.data.id}` }]);
      }
    }
  } else if (accounts.length > 0) {
    summaryText += `\n⚠️ *ยังไม่แน่ใจว่าเป็นบัตรใบไหน* (บัตรที่มี: ${accounts.map((a) => a.name).join(", ")})\nสามารถพิมพ์บอกบอทได้เลย เช่น _"อัพเดทยอดบัตร ${accounts[0].name} เป็น ..." _`;
  }

  if (progressMsgId) {
    await deleteTelegramMessage(env, chatId, progressMsgId);
  }
  await sendTelegramSmart(env, chatId, summaryText, {
    parse_mode: "Markdown",
    reply_parameters: { message_id: msg.message_id },
    ...(inlineKeyboard.length > 0 ? { reply_markup: { inline_keyboard: inlineKeyboard } } : {}),
  });
}

async function handleVoiceMessage(msg: TelegramMessage, env: Env): Promise<void> {
  const chatId = msg.chat.id;
  const user = msg.from;
  const audio = msg.voice || msg.audio;
  if (!user || !audio) return;

  const progressMsg = await sendTelegramMessage(env, chatId, "🎙️ กำลังฟังและถอดความข้อความเสียง... ⏳", {
    reply_parameters: { message_id: msg.message_id },
  });
  const progressMsgId = progressMsg.result?.message_id;

  try {
    const base64Audio = await downloadTelegramFileById(audio.file_id, env);
    const mimeType = audio.mime_type || "audio/ogg";
    const transcript = await transcribeVoiceWithGemini(base64Audio, mimeType, env.GEMINI_API_KEY, env.GEMINI_MODEL);
    recordUsage(env, 1, 1, 0);

    if (progressMsgId) {
      await deleteTelegramMessage(env, chatId, progressMsgId);
    }
    if (!transcript) {
      await sendTelegramMessage(env, chatId, "⚠️ ไม่ได้ยินคำสั่งในคลิปเสียง กรุณาลองพูดใหม่อีกครั้งครับ", {
        reply_parameters: { message_id: msg.message_id },
      });
      return;
    }

    await sendTelegramSmart(env, chatId, `🎙️ *ได้ยินว่า:* "${transcript}"`, {
      parse_mode: "Markdown",
      reply_parameters: { message_id: msg.message_id },
    });
    await handleNaturalLanguageMessage(msg, transcript, env);
  } catch (err: unknown) {
    const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
    if (progressMsgId) {
      await editTelegramMessage(env, chatId, progressMsgId, `⚠️ ไม่สามารถถอดเสียงได้: ${errMsg}`);
    } else {
      await sendTelegramMessage(env, chatId, `⚠️ ไม่สามารถถอดเสียงได้: ${errMsg}`);
    }
  }
}

async function transcribeVoiceWithGemini(
  base64Audio: string,
  mimeType: string,
  apiKey: string,
  customModels?: string
): Promise<string> {
  const modelsToTry = getGeminiModels(customModels);
  const body = {
    contents: [
      {
        parts: [
          {
            text: "Transcribe this voice message accurately in Thai/English as plain text only. Do not add commentary or formatting.",
          },
          {
            inline_data: {
              mime_type: mimeType,
              data: base64Audio,
            },
          },
        ],
      },
    ],
  };

  let lastErr = "";
  for (const model of modelsToTry) {
    const url = `https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent?key=${apiKey}`;
    try {
      const res = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });
      const data = (await res.json()) as GeminiApiResponse;
      if (res.ok) {
        const txt = extractGeminiText(data.candidates?.[0]?.content?.parts);
        if (txt) return txt;
        lastErr = `Model ${model} returned empty transcript`;
      } else {
        lastErr = data.error?.message || `Gemini audio HTTP ${res.status}`;
      }
      console.warn(`Voice transcription failed for ${model}: ${lastErr}`);
    } catch (err: unknown) {
      lastErr = err instanceof Error ? err.message : String(err);
      console.warn(`Voice transcription request error for ${model}: ${lastErr}`);
    }
  }
  throw new Error(lastErr || "Voice transcription failed");
}

async function runAgentWithConfiguredProvider(
  env: Env,
  systemPrompt: string,
  history: ChatMemoryTurn[],
  userText: string,
  execTool: (name: string, args: Record<string, unknown>) => Promise<Record<string, unknown>>
): Promise<string> {
  const provider = (env.LLM_PROVIDER || "auto").toLowerCase();

  if (provider === "deepseek" && env.DEEPSEEK_API_KEY) {
    return callDeepSeekAgent(systemPrompt, history, userText, env.DEEPSEEK_API_KEY, execTool);
  }

  try {
    return await callGeminiAgent(systemPrompt, history, userText, env.GEMINI_API_KEY, execTool, env.GEMINI_MODEL);
  } catch (geminiErr: unknown) {
    if (env.DEEPSEEK_API_KEY && provider !== "gemini") {
      console.warn("Gemini agent failed, falling back to DeepSeek API:", geminiErr);
      return callDeepSeekAgent(systemPrompt, history, userText, env.DEEPSEEK_API_KEY, execTool);
    }
    throw geminiErr;
  }
}

async function callGeminiAgent(
  systemPrompt: string,
  history: ChatMemoryTurn[],
  userText: string,
  apiKey: string,
  execTool: (name: string, args: Record<string, unknown>) => Promise<Record<string, unknown>>,
  customModels?: string
): Promise<string> {
  const contents: Array<{ role: string; parts: GeminiPart[] }> = [];
  for (const h of history) {
    contents.push({
      role: h.role === "assistant" ? "model" : "user",
      parts: [{ text: h.text }],
    });
  }
  contents.push({ role: "user", parts: [{ text: userText }] });

  const modelsToTry = getGeminiModels(customModels);
  let activeModel = modelsToTry[0];

  for (let step = 0; step < 5; step++) {
    const body = {
      systemInstruction: { parts: [{ text: systemPrompt }] },
      contents,
      tools: [
        {
          functionDeclarations: AGENT_TOOLS.map((t) => ({
            name: t.name,
            description: t.description,
            parameters: t.parameters,
          })),
        },
      ],
    };

    let data: GeminiApiResponse | null = null;
    let lastErr = "";
    for (const model of step === 0 ? modelsToTry : [activeModel]) {
      const url = `https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent?key=${apiKey}`;
      try {
        const res = await fetch(url, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        });
        const json = (await res.json()) as GeminiApiResponse;
        if (res.ok && json.candidates?.[0]?.content?.parts) {
          activeModel = model;
          data = json;
          break;
        }
        lastErr = json.error?.message || `Gemini HTTP ${res.status}`;
        console.warn(`Gemini agent failed for ${model}: ${lastErr}`);
      } catch (err: unknown) {
        lastErr = err instanceof Error ? err.message : String(err);
        console.warn(`Gemini agent request error for ${model}: ${lastErr}`);
      }
    }

    if (!data) {
      throw new Error(lastErr || "Gemini request failed");
    }

    const parts = data.candidates?.[0]?.content?.parts || [];
    contents.push({ role: "model", parts });

    const fnCalls = parts.filter((p) => p.functionCall).map((p) => p.functionCall!);
    if (fnCalls.length === 0) {
      const reply = extractGeminiText(parts);
      return reply || "ดำเนินการเรียบร้อยครับ";
    }

    const responseParts: GeminiPart[] = [];
    for (const fc of fnCalls) {
      const result = await execTool(fc.name, fc.args || {});
      responseParts.push({
        functionResponse: {
          name: fc.name,
          response: result,
        },
      });
    }
    contents.push({ role: "user", parts: responseParts });
  }

  return "ขออภัย คำสั่งซับซ้อนเกินไป กรุณาแบ่งเป็นคำสั่งสั้นๆ อีกครั้งครับ";
}

async function callDeepSeekAgent(
  systemPrompt: string,
  history: ChatMemoryTurn[],
  userText: string,
  apiKey: string,
  execTool: (name: string, args: Record<string, unknown>) => Promise<Record<string, unknown>>
): Promise<string> {
  const messages: Array<Record<string, unknown>> = [{ role: "system", content: systemPrompt }];
  for (const h of history) {
    messages.push({ role: h.role, content: h.text });
  }
  messages.push({ role: "user", content: userText });

  const openAITools = AGENT_TOOLS.map((t) => ({
    type: "function",
    function: {
      name: t.name,
      description: t.description,
      parameters: t.parameters,
    },
  }));

  for (let step = 0; step < 5; step++) {
    const res = await fetch("https://api.deepseek.com/chat/completions", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${apiKey}`,
      },
      body: JSON.stringify({
        model: "deepseek-chat",
        messages,
        tools: openAITools,
        temperature: 0.2,
      }),
    });

    const data = (await res.json()) as DeepSeekResponse;
    if (!res.ok || !data.choices?.[0]?.message) {
      throw new Error(data.error?.message || `DeepSeek HTTP ${res.status}`);
    }

    const assistantMsg = data.choices[0].message;
    messages.push(assistantMsg);

    const toolCalls = assistantMsg.tool_calls || [];
    if (toolCalls.length === 0) {
      return (assistantMsg.content || "").trim() || "ดำเนินการเรียบร้อยครับ";
    }

    for (const tc of toolCalls) {
      let parsedArgs: Record<string, unknown> = {};
      try {
        parsedArgs = JSON.parse(tc.function.arguments || "{}") as Record<string, unknown>;
      } catch {
        parsedArgs = {};
      }
      const result = await execTool(tc.function.name, parsedArgs);
      messages.push({
        role: "tool",
        tool_call_id: tc.id,
        content: JSON.stringify(result),
      });
    }
  }

  return "ขออภัย คำสั่งซับซ้อนเกินไป กรุณาแบ่งเป็นคำสั่งสั้นๆ อีกครั้งครับ";
}

/**
 * Call Gemini Vision to extract detailed financial fields from a Thai slip image.
 */
async function parseSlipWithGemini(
  base64Image: string,
  apiKey: string,
  customModels?: string
): Promise<ParsedSlipInfo> {
  const modelsToTry = getGeminiModels(customModels);
  const prompt = `Analyze this Thai financial image: it can be EITHER a bank transfer/payment slip ("TRANSFER_SLIP") OR a credit card / loan app statement summary screenshot ("CREDIT_STATEMENT").
Extract the details as pure JSON without markdown backticks.
Schema:
{
  "imageType": "TRANSFER_SLIP" or "CREDIT_STATEMENT",
  "amount": number (for TRANSFER_SLIP: exact transfer amount; for CREDIT_STATEMENT: statementBalance or currentBalance),
  "description": string (short summary of recipient/merchant or card name),
  "recipientName": string (TRANSFER_SLIP payee full name if visible),
  "recipientBank": string (TRANSFER_SLIP recipient bank if visible),
  "memo": string (TRANSFER_SLIP memo if visible),
  "date": string (YYYY-MM-DD in Gregorian year if visible, else empty),
  "refNo": string (TRANSFER_SLIP reference ID if visible, else empty),
  "category": string (one of: "Food & Dining", "Transportation", "Utilities", "Shopping", "Housing", "Healthcare", "Entertainment", "Other"),
  "cardName": string (CREDIT_STATEMENT card/account name e.g. "UOB TMRW", "SCB Up2Me", "KTC"),
  "bankName": string (CREDIT_STATEMENT bank name e.g. "UOB", "SCB", "KTC", "KBANK"),
  "statementDate": string (CREDIT_STATEMENT YYYY-MM-DD if visible),
  "statementBalance": number (CREDIT_STATEMENT billed/statement balance if visible),
  "statementMinimumDue": number (CREDIT_STATEMENT minimum payment due if visible),
  "statementDueDate": string (CREDIT_STATEMENT payment due date YYYY-MM-DD if visible),
  "currentBalance": number (CREDIT_STATEMENT total current/used balance if visible)
}
Rules:
- Convert Thai Buddhist year (e.g. 2569) to Gregorian year (2026).
- Return ONLY valid raw JSON.`;

  const body = {
    contents: [
      {
        parts: [
          { text: prompt },
          {
            inline_data: {
              mime_type: "image/jpeg",
              data: base64Image,
            },
          },
        ],
      },
    ],
    generationConfig: {
      responseMimeType: "application/json",
    },
  };

  let lastError = "";

  for (const model of modelsToTry) {
    const url = `https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent?key=${apiKey}`;
    try {
      const res = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });

      const data = (await res.json()) as GeminiApiResponse;
      if (!res.ok) {
        lastError = data.error?.message || `Model ${model} returned error`;
        console.warn(`Slip parse failed for ${model}: ${lastError}`);
        continue;
      }

      const rawJson = extractGeminiText(data.candidates?.[0]?.content?.parts);
      if (!rawJson) {
        lastError = `Model ${model} returned empty response`;
        console.warn(`Slip parse empty for ${model}`);
        continue;
      }

      const cleanJson = rawJson.replace(/^```json\s*/i, "").replace(/```\s*$/, "").trim();
      const parsed = JSON.parse(cleanJson) as Record<string, unknown>;

      const amountVal = parsed.amount;
      const amount = typeof amountVal === "number" ? amountVal : parseFloat(String(amountVal)) || 0;
      const category = typeof parsed.category === "string" ? parsed.category : "Other";
      const description = typeof parsed.description === "string" ? parsed.description : "สลิปโอนเงิน";

      return {
        imageType: parsed.imageType === "CREDIT_STATEMENT" ? "CREDIT_STATEMENT" : "TRANSFER_SLIP",
        amount,
        category,
        description,
        recipientName: typeof parsed.recipientName === "string" ? parsed.recipientName : "",
        recipientBank: typeof parsed.recipientBank === "string" ? parsed.recipientBank : "",
        memo: typeof parsed.memo === "string" ? parsed.memo : "",
        date: typeof parsed.date === "string" ? parsed.date : "",
        refNo: typeof parsed.refNo === "string" ? parsed.refNo : "",
        cardName: typeof parsed.cardName === "string" ? parsed.cardName : "",
        bankName: typeof parsed.bankName === "string" ? parsed.bankName : "",
        statementDate: typeof parsed.statementDate === "string" ? parsed.statementDate : "",
        statementBalance: typeof parsed.statementBalance === "number" ? parsed.statementBalance : undefined,
        statementMinimumDue: typeof parsed.statementMinimumDue === "number" ? parsed.statementMinimumDue : undefined,
        statementDueDate: typeof parsed.statementDueDate === "string" ? parsed.statementDueDate : "",
        currentBalance: typeof parsed.currentBalance === "number" ? parsed.currentBalance : undefined,
      };
    } catch (err: unknown) {
      lastError = err instanceof Error ? err.message : String(err);
      console.warn(`Slip parse request error for ${model}: ${lastError}`);
    }
  }

  throw new Error(lastError || "Failed to parse slip with all available models");
}

/**
 * Handle /usage command to display free-tier quotas and remaining limits.
 */
async function handleUsageCommand(chatId: number, env: Env): Promise<void> {
  const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");

  try {
    const res = await fetch(`${backendUrl}/api/telegram/usage`, {
      headers: { "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET },
    });

    if (!res.ok) {
      throw new Error(`Server returned ${res.status}`);
    }

    const data = (await res.json()) as {
      date: string;
      gemini: { usedToday: number; dailyLimit: number; remainingToday: number; percentUsed: number };
      cloudflare: { usedToday: number; dailyLimit: number; remainingToday: number; percentUsed: number };
      render: { note: string };
      database: { totalTransactions: number; note: string };
      totalTransactions: number;
    };

    const geminiRemainPct = Math.max(0, 100 - data.gemini.percentUsed).toFixed(1);
    const cfRemainPct = Math.max(0, 100 - data.cloudflare.percentUsed).toFixed(1);

    const usageText =
      `📊 *สรุปโควต้าการใช้งานฟรีคงเหลือ (Usage Remaining)*\n` +
      `📅 วันที่: ${data.date}\n\n` +
      `🤖 *Google Gemini AI (สแกนสลิป & แชท):*\n` +
      `• ใช้ไปวันนี้: ${data.gemini.usedToday.toLocaleString()} ครั้ง\n` +
      `• คงเหลือวันนี้: *${data.gemini.remainingToday.toLocaleString()}* / ${data.gemini.dailyLimit.toLocaleString()} ครั้ง (${geminiRemainPct}%)\n` +
      `• ขีดจำกัดความเร็ว: 15 ครั้ง/นาที\n\n` +
      `⚡ *Cloudflare Worker (Bot Gateway):*\n` +
      `• ใช้ไปวันนี้: ${data.cloudflare.usedToday.toLocaleString()} requests\n` +
      `• คงเหลือวันนี้: *${data.cloudflare.remainingToday.toLocaleString()}* / 100,000 requests (${cfRemainPct}%)\n\n` +
      `🖥️ *Render Backend (Go API + MCP Server):*\n` +
      `• โควต้า: 750 ชม./เดือน (รัน 24/7 ได้ทั้งเดือนหากมี 1 service)\n\n` +
      `🗄️ *Turso Database (LibSQL):*\n` +
      `• รายการในระบบ: ${data.totalTransactions.toLocaleString()} รายการ\n` +
      `• ขีดจำกัด: 25,000,000 Writes / 1,000,000,000 Reads ต่อเดือน`;

    await sendTelegramSmart(env, chatId, usageText, { parse_mode: "Markdown" });
  } catch (err: unknown) {
    const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
    await sendTelegramMessage(env, chatId, `⚠️ ไม่สามารถดึงข้อมูลโควต้าได้: ${errMsg}`);
  }
}

/**
 * Handle /bills or /pending command to display pending bills waiting for payment.
 */
async function handlePendingBillsCommand(chatId: number, user: TelegramUser, env: Env): Promise<void> {
  const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");

  try {
    const res = await fetch(
      `${backendUrl}/api/telegram/pending-bills?telegram_user_id=${user.id}&telegram_chat_id=${chatId}`,
      {
        headers: { "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET },
      }
    );

    if (!res.ok) {
      const data = (await res.json()) as { error?: string };
      throw new Error(data.error || `Server returned ${res.status}`);
    }

    const data = (await res.json()) as {
      groupId: string;
      groupName: string;
      userId: string;
      pendingBills: PendingBill[];
    };

    const bills = data.pendingBills || [];

    if (bills.length === 0) {
      const emptyText =
        `🎉 *ไม่มีบิลที่รอจ่ายในกลุ่มนี้*\n\n` +
        `ทุกรายการในกลุ่ม "${data.groupName || "ปัจจุบัน"}" ชำระครบถ้วนเรียบร้อยแล้วครับ ✨\n\n` +
        `💡 _สามารถส่งรูปภาพสลิปเข้ามาเพื่อบันทึกรายการใหม่ได้ตลอดเวลาครับ_`;
      await sendTelegramSmart(env, chatId, emptyText, { parse_mode: "Markdown" });
      return;
    }

    const totalAmount = bills.reduce((sum, b) => sum + (b.amount || 0), 0);

    let text =
      `📋 *รายการบิลที่รอจ่าย (Pending Bills)*\n` +
      `👥 กลุ่ม: *${data.groupName || "ปัจจุบัน"}*\n` +
      `💰 ยอดรวมที่รอจ่าย: *฿${totalAmount.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}* (${bills.length} รายการ)\n` +
      `───────────────────\n`;

    bills.slice(0, 10).forEach((b, idx) => {
      const desc = b.description || "ไม่ระบุรายละเอียด";
      const cat = b.category || "General";
      const who = b.username ? ` (โดย @${b.username})` : "";
      text += `*${idx + 1}. ${desc}*\n`;
      text += `   • 💰 ยอด: ฿${b.amount.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}\n`;
      text += `   • 🏷️ หมวดหมู่: ${cat} | 📅 ${b.date}${who}\n\n`;
    });

    if (bills.length > 10) {
      text += `_...และอีก ${bills.length - 10} รายการ (ดูทั้งหมดได้ที่หน้าเว็บแอป)_\n\n`;
    }

    text += `💡 *วิธีตัดจ่าย:* ส่งรูปสลิปเข้ามาในแชท บอทจะประเมินและแนะนำรายการที่ตรงกันให้ทันที!`;

    await sendTelegramSmart(env, chatId, text, { parse_mode: "Markdown" });
  } catch (err: unknown) {
    const errMsg = translateErrorToThai(err instanceof Error ? err.message : String(err));
    await sendTelegramMessage(env, chatId, `⚠️ ไม่สามารถดึงรายการบิลรอจ่ายได้: ${errMsg}`);
  }
}

/**
 * Increment usage statistics asynchronously in Go backend.
 */
async function recordUsage(env: Env, geminiCalls = 0, workerRequests = 0, botTransactions = 0): Promise<void> {
  try {
    const backendUrl = env.BACKEND_URL.replace(/\/+$/, "");
    await fetch(`${backendUrl}/api/telegram/usage/increment`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Telegram-Bot-Secret": env.TELEGRAM_BOT_SECRET,
      },
      body: JSON.stringify({
        geminiCalls,
        workerRequests,
        botTransactions,
      }),
    });
  } catch (err: unknown) {
    console.warn("Failed to record usage increment:", err);
  }
}

/**
 * Telegram Bot API Helpers
 */
async function sendTelegramSmart(
  env: Env,
  chatId: number,
  text: string,
  options: TelegramSendMessageOptions = {}
): Promise<TelegramApiResponse<TelegramMessageResult>> {
  const res = await sendTelegramMessage(env, chatId, text, options);
  if (!res.ok && options.parse_mode) {
    const fallbackOpts = { ...options };
    delete fallbackOpts.parse_mode;
    return sendTelegramMessage(env, chatId, text, fallbackOpts);
  }
  return res;
}

async function sendTelegramMessage(
  env: Env,
  chatId: number,
  text: string,
  options: TelegramSendMessageOptions = {}
): Promise<TelegramApiResponse<TelegramMessageResult>> {
  const res = await fetch(`https://api.telegram.org/bot${env.TELEGRAM_BOT_TOKEN}/sendMessage`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      chat_id: chatId,
      text,
      ...options,
    }),
  });
  return res.json() as Promise<TelegramApiResponse<TelegramMessageResult>>;
}

async function editTelegramMessage(
  env: Env,
  chatId: number,
  messageId: number,
  text: string,
  options: TelegramSendMessageOptions = {}
): Promise<TelegramApiResponse<TelegramMessageResult>> {
  const res = await fetch(`https://api.telegram.org/bot${env.TELEGRAM_BOT_TOKEN}/editMessageText`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      chat_id: chatId,
      message_id: messageId,
      text,
      ...options,
    }),
  });
  const parsed = (await res.json()) as TelegramApiResponse<TelegramMessageResult>;
  if (!parsed.ok && options.parse_mode) {
    const fallbackOpts = { ...options };
    delete fallbackOpts.parse_mode;
    const retryRes = await fetch(`https://api.telegram.org/bot${env.TELEGRAM_BOT_TOKEN}/editMessageText`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        chat_id: chatId,
        message_id: messageId,
        text,
        ...fallbackOpts,
      }),
    });
    return retryRes.json() as Promise<TelegramApiResponse<TelegramMessageResult>>;
  }
  return parsed;
}

async function deleteTelegramMessage(env: Env, chatId: number, messageId: number): Promise<void> {
  await fetch(`https://api.telegram.org/bot${env.TELEGRAM_BOT_TOKEN}/deleteMessage`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      chat_id: chatId,
      message_id: messageId,
    }),
  });
}

async function answerCallbackQuery(env: Env, callbackQueryId: string, text?: string): Promise<void> {
  await fetch(`https://api.telegram.org/bot${env.TELEGRAM_BOT_TOKEN}/answerCallbackQuery`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      callback_query_id: callbackQueryId,
      text,
    }),
  });
}
