export type Language = "en" | "th";

export interface TranslationKeys {
  common: {
    appName: string;
    dashboard: string;
    annual: string;
    categories: string;
    admin: string;
    performance: string;
    finance: string;
    settings: string;
    system: string;
    logout: string;
    login: string;
    register: string;
    myGroup: string;
    loans: string;
    creditCards: string;
    copyright: string;
    save: string;
    cancel: string;
    delete: string;
    edit: string;
    close: string;
    back: string;
    loading: string;
    refresh: string;
    retry: string;
    serverWaking: string;
    syncingCachedData: string;
    serverUnreachable: string;
    select: string;
    all: string;
    actions: string;
    status: string;
    date: string;
    type: string;
    amount: string;
    description: string;
    income: string;
    expense: string;
    pending: string;
    paid: string;
    active: string;
    closed: string;
    currentGroup: string;
    momChange: string;
  };
  dashboard: {
    title: string;
    addTransaction: string;
    transactionList: string;
    totalIncome: string;
    totalPaid: string;
    totalPending: string;
    netBalance: string;
    incomeByCategory: string;
    expensesByCategory: string;
    recentGroupActivity: string;
  };
  transactions: {
    copyFromMonth: string;
    collapseForm: string;
    expandForm: string;
    category: string;
    selectCategory: string;
    optionalDescription: string;
    paidAmount: string;
    receiptAttachment: string;
    uploadReceipt: string;
    receiptRequired: string;
    addIncome: string;
    addExpense: string;
    successAdded: string;
    noTransactions: string;
    addFirstTransaction: string;
    loadingTransactions: string;
    allStatus: string;
    cancelSelect: string;
    deleteSelected: string;
    deleteTransactionConfirm: string;
    deleteSelectedConfirm: (count: number) => string;
    deletedSuccessfully: string;
    failedDeleteItems: string;
    receiptRequiredPaid: string;
    viewReceipt: string;
    removeReceipt: string;
    attachReceipt: string;
    createdBy: string;
    owner: string;
    momNew: string;
    momUnchanged: string;
    momTooltip: string;
    filterByMember: string;
    billingCycle: string;
    billingCycleCol: string;
    dueDate: string;
    billingCycleHint: string;
    cycleBadge: (cycle: string) => string;
  };
  copy: {
    title: string;
    compareTitle: string;
    compareDescription: string;
    targetGroup: string;
    members: string;
    sourceMonth: string;
    destinationMonth: string;
    refreshList: string;
    availableTransactions: string;
    duplicateTooltip: string;
    duplicate: string;
    newItem: string;
    filterAll: string;
    filterNew: string;
    filterDuplicate: string;
    selectAll: string;
    selectedCount: (selected: number, total: number) => string;
    excludeDuplicates: string;
    emptyMonth: string;
    emptyFilter: string;
    dateColumn: string;
    copyItems: (count: number) => string;
  };
  categoriesPage: {
    manage: string;
    loading: string;
    newCategory: (type: string) => string;
    empty: (type: string) => string;
    deleteConfirm: (name: string) => string;
    confirmDelete: string;
  };
  group: {
    groupNameUpdated: string;
    renameFailed: string;
    inviteFailed: string;
    inviteCopied: string;
    joined: string;
    joinFailed: string;
    left: string;
    leaveFailed: string;
    user: string;
    role: string;
    members: string;
    memberCount: (count: number) => string;
    rename: string;
    inviteMembers: string;
    copyCode: string;
    expires: string;
    generateInvite: string;
    joinGroup: string;
    pasteInviteCode: string;
    join: string;
    leaveGroup: string;
    leaveConfirm: string;
    onlyOwnerWarning: string;
    reloginNote: string;
    recentActivity: string;
    switchedTo: (name: string) => string;
    switchFailed: string;
    walletName: string;
    walletCreated: string;
    walletCreateFailed: string;
    createWallet: string;
    menuSharingTitle: string;
    menuSharingSubtitle: string;
    shareCreditTitle: string;
    shareCreditDesc: string;
    shareLoansTitle: string;
    shareLoansDesc: string;
    shareAnnualTitle: string;
    shareAnnualDesc: string;
    ownerOnlyNote: string;
    menuDisabledForMembers: string;
    menuSharingUpdated: string;
    sharedWithGroup: string;
    personalOnly: string;
    sharedModeBadge: string;
    personalModeBadge: string;
    ownerOnlyAccess: string;
    telegramTitle: string;
    telegramSubtitle: string;
    telegramGenerateKey: string;
    telegramKeyGenerated: string;
    telegramKeyInstruction: string;
    telegramKeyExpires: string;
    telegramLinked: string;
    telegramNotLinked: string;
    telegramGroupStatus: string;
    telegramUserStatus: string;
    telegramCopyKey: string;
    telegramCopied: string;
    telegramUsageTitle: string;
    telegramUsageBtn: string;
    cycleCutoffDayTitle: string;
    cycleCutoffDayDesc: string;
    cycleCutoffDaySuffix: string;
    cycleCutoffUpdated: string;
    mcpTitle: string;
    mcpSubtitle: string;
    mcpEndpointLabel: string;
    mcpEndpointCopied: string;
    mcpTokenNamePlaceholder: string;
    mcpCreateTokenBtn: string;
    mcpTokenCreatedTitle: string;
    mcpTokenCreatedWarning: string;
    mcpTokenCopied: string;
    mcpCopyToken: string;
    mcpActiveTag: string;
    mcpRevokedTag: string;
    mcpRevokeBtn: string;
    mcpRevokeConfirm: string;
    mcpRevokedSuccess: string;
    mcpNoTokens: string;
    mcpLastUsed: string;
    mcpNeverUsed: string;
    mcpGuideTitle: string;
    mcpGuideText: string;
    mcpTokenNameCol: string;
  };
  loansPage: {
    title: string;
    newLoan: string;
    loanDetails: string;
    name: string;
    borrow: string;
    lend: string;
    withdrawal: string;
    deposit: string;
    installment: string;
    counterparty: string;
    principal: string;
    owed: string;
    pool: string;
    progress: string;
    paid: string;
    withdrawn: string;
    start: string;
    months: string;
    dueDay: string;
    entry: string;
    noEntries: string;
    noLoans: string;
    create: string;
    editEntry: string;
    addEntry: string;
    receipt: string;
    notes: string;
    payDay: string;
    closeLoanTitle: string;
    closeLoanDescription: string;
    deleteConfirm: string;
    fillRequired: string;
    loadFailed: string;
    created: string;
    createFailed: string;
    entryAdded: string;
    entryAddFailed: string;
    loanClosed: string;
    closeFailed: string;
    loanDeleted: string;
    deleteFailed: string;
    entryDeleted: string;
    entryDeleteFailed: string;
    entryUpdated: string;
    entryUpdateFailed: string;
    dashboard: string;
    allTypes: string;
    totalPrincipal: string;
    totalPaid: string;
    totalRemaining: string;
  };
  creditPage: {
    title: string;
    subtitle: string;
    newAccount: string;
    accountDetails: string;
    accountName: string;
    accountType: string;
    creditCard: string;
    cashCard: string;
    personalLoan: string;
    bank: string;
    creditLimit: string;
    currentBalance: string;
    availableCredit: string;
    creditUtilization: string;
    statementDay: string;
    dueDay: string;
    interestRate: string;
    minPaymentRate: string;
    minPaymentFloor: string;
    estimatedMinPayment: string;
    monthlyInstallmentDue: string;
    totalDueThisMonth: string;
    officialStatement: string;
    statementSnapshotHelp: string;
    statementDate: string;
    statementBalance: string;
    statementMinimumDue: string;
    statementDueDate: string;
    statementFieldsRequired: string;
    clearStatement: string;
    remainingStatementDue: string;
    estimatedMinimum: string;
    nextCycleEstimatedMinimum: string;
    savedStatement: string;
    statementMinimumHelp: string;
    activeInstallmentCount: string;
    installments: string;
    newInstallment: string;
    itemName: string;
    totalAmount: string;
    monthlyAmount: string;
    totalTerms: string;
    paidTerms: string;
    termsProgress: string;
    advanceTerm: string;
    settleEarly: string;
    earlySettled: string;
    settlementDate: string;
    settlementNote: string;
    settlementWarning: string;
    settlementBillsNotice: string;
    settlementIrreversible: string;
    settlementInvalidDate: string;
    settlementSuccess: string;
    settlementFailed: string;
    billInstallment: string;
    billedThisCycle: string;
    transactions: string;
    newTransaction: string;
    charge: string;
    payment: string;
    paymentType: string;
    payFull: string;
    payMinimum: string;
    payInstallment: string;
    payCustom: string;
    receipt: string;
    noAccounts: string;
    noInstallments: string;
    noTransactions: string;
    deleteAccountConfirm: string;
    deleteInstallmentConfirm: string;
    deleteTransactionConfirm: string;
    created: string;
    createFailed: string;
    updated: string;
    updateFailed: string;
    deleted: string;
    deleteFailed: string;
    loadFailed: string;
    totalCreditLimit: string;
    calcModeLabel: string;
    calcModeBalancePercent: string;
    calcModePrincipalPlusInterest: string;
    calcModeInterestOnly: string;
    totalOutstanding: string;
    totalAvailable: string;
    totalDueEstimated: string;
    totalNextCycleOutstanding: string;
    totalNextCycleEstimatedDue: string;
    splitMode: string;
    legacyMode: string;
    reconcile: string;
    reconcileHelp: string;
    reconcileConfirm: string;
    reconcileSuccess: string;
    reconcileFailed: string;
    baselineDate: string;
    baselineNote: string;
    baselineHelp: string;
    principalBalance: string;
    interestBalance: string;
    feeBalance: string;
    totalPostedDebt: string;
    limitBasis: string;
    principalBasis: string;
    totalBasis: string;
    allocationOrder: string;
    feesFirst: string;
    interestFirst: string;
    historicalAllocations: string;
    historicalHelp: string;
    historicalSelect: string;
    allocation: string;
    principalAmount: string;
    interestAmount: string;
    feeAmount: string;
    actualAllocation: string;
    ruleAllocation: string;
    ruleHelp: string;
    allocationMismatch: string;
    allocationRequired: string;
    allocationExceedsBalance: string;
    frozenHistory: string;
    frozenEntry: string;
    newEntryDate: string;
    splitBalanceEdit: string;
    legacyOptInHelp: string;
    splitCashNotice: string;
    splitInstallmentNotice: string;
    forecastHelp: string;
    forecastInterest: string;
    forecastStatement: string;
    dashboardManualNotice: string;
    postedDebtHelp: string;
    editTransaction: string;
    installmentLink: string;
    chargeInterest: string;
    chargePrincipal: string;
    installmentDescription: string;
  };
  auth: {
    welcomeBack: string;
    loginSubtitle: string;
    username: string;
    password: string;
    confirmPassword: string;
    signIn: string;
    noAccount: string;
    registerNow: string;
    createAccount: string;
    registerSubtitle: string;
    usernameRequired: string;
    passwordRequired: string;
    confirmRequired: string;
    passwordMin: string;
    passwordMismatch: string;
    loggedIn: string;
    loginFailed: string;
    registrationFailed: string;
    accountCreated: string;
  };
  annual: {
    loading: string;
    summaryFor: (year: number) => string;
    totalExpense: string;
    monthlyOverview: string;
    topExpenses: string;
    noExpenses: string;
  };
  wallet: {
    title: string;
    income: string;
    expense: string;
    pending: string;
    netBalance: string;
    perPerson: string;
    groupTotal: string;
    allMembers: string;
    paid: string;
    allMembersFilter: string;
  };
  theme: {
    light: string;
    dark: string;
  };
  months: string[];
}

export const translations: Record<Language, TranslationKeys> = {
  en: {
    common: {
      appName: "Expense Tracker",
      dashboard: "Dashboard",
      annual: "Annual Dashboard",
      categories: "Categories",
      admin: "Admin Panel",
      performance: "Performance",
      finance: "Finance",
      settings: "Settings",
      system: "System",
      logout: "Logout",
      login: "Login",
      register: "Register",
      myGroup: "My Group",
      loans: "Loans & Debts",
      creditCards: "Credit & Loans",
      copyright: "Monthly Expense Tracker",
      save: "Save",
      cancel: "Cancel",
      delete: "Delete",
      edit: "Edit",
      close: "Close",
      back: "Back",
      loading: "Loading",
      refresh: "Refresh",
      retry: "Retry",
      serverWaking: "Waking up the server (Render Free). This may take 15–30 seconds...",
      syncingCachedData: "Showing cached data while syncing latest updates...",
      serverUnreachable: "Could not reach the server (it may still be waking up). Please try again.",
      select: "Select",
      all: "All",
      actions: "Actions",
      status: "Status",
      date: "Date",
      type: "Type",
      amount: "Amount",
      description: "Description",
      income: "Income",
      expense: "Expense",
      pending: "Pending",
      paid: "Paid",
      active: "Active",
      closed: "Closed",
      currentGroup: "Current group",
      momChange: "∆ MoM",
    },
    dashboard: {
      title: "Financial Overview",
      addTransaction: "Add Transaction",
      transactionList: "Transactions",
      totalIncome: "Total Income",
      totalPaid: "Total Paid",
      totalPending: "Total Pending",
      netBalance: "Net Balance",
      incomeByCategory: "Income by Category",
      expensesByCategory: "Expenses by Category",
      recentGroupActivity: "Recent Group Activity",
    },
    transactions: {
      copyFromMonth: "Copy from Month",
      collapseForm: "Collapse form",
      expandForm: "Expand form",
      category: "Category",
      selectCategory: "Select category...",
      optionalDescription: "Optional description...",
      paidAmount: "Paid Amount",
      receiptAttachment: "Receipt Attachment",
      uploadReceipt: "Upload Receipt",
      receiptRequired: "* Receipt is required to mark as PAID",
      addIncome: "Add Income",
      addExpense: "Add Expense",
      successAdded: "Transaction added successfully!",
      noTransactions: "No transactions for this month",
      addFirstTransaction: "Add your first transaction above",
      loadingTransactions: "Loading transactions...",
      allStatus: "All Status",
      cancelSelect: "Cancel Select",
      deleteSelected: "Delete",
      deleteTransactionConfirm: "Delete this transaction?",
      deleteSelectedConfirm: (count) => `Delete ${count} selected transactions?`,
      deletedSuccessfully: "Deleted successfully",
      failedDeleteItems: "Failed to delete items",
      receiptRequiredPaid: "Receipt image is required to mark as PAID",
      viewReceipt: "View Receipt",
      removeReceipt: "Remove Receipt",
      attachReceipt: "Attach Receipt",
      createdBy: "Owner",
      owner: "Owner",
      momNew: "NEW",
      momUnchanged: "—",
      momTooltip: "Prev: {prev} → Now: {curr} ({pct})",
      filterByMember: "Filter by Member",
      billingCycle: "Billing Cycle",
      billingCycleCol: "Billing Cycle",
      dueDate: "Due Date",
      billingCycleHint: "Accounting budget month for this transaction",
      cycleBadge: (cycle) => `Cycle: ${cycle}`,
    },
    copy: {
      title: "Copy Transactions from Other Month",
      compareTitle: "Compare and Clone",
      compareDescription: "Select a source month to pull transactions from. We'll automatically identify matches in the destination month to help you avoid duplicates.",
      targetGroup: "Target Wallet/Group",
      members: "members",
      sourceMonth: "Source Month",
      destinationMonth: "Destination Month",
      refreshList: "Refresh List",
      availableTransactions: "Available Transactions",
      duplicateTooltip: "Match found in destination month",
      duplicate: "Duplicate",
      newItem: "New",
      filterAll: "All",
      filterNew: "New",
      filterDuplicate: "Duplicate",
      selectAll: "Select all",
      selectedCount: (selected, total) => `${selected}/${total} selected`,
      excludeDuplicates: "Exclude duplicates",
      emptyMonth: "No transactions found in the selected source month.",
      emptyFilter: "No transactions match this filter.",
      dateColumn: "Target Date",
      copyItems: (count) => `Copy ${count} Item(s)`,
    },
    categoriesPage: {
      manage: "Manage Categories",
      loading: "Loading categories...",
      newCategory: (type) => `New ${type.toLowerCase()} category...`,
      empty: (type) => `No ${type.toLowerCase()} categories yet`,
      deleteConfirm: (name) => `Delete "${name}"?`,
      confirmDelete: "Confirm delete",
    },
    group: {
      groupNameUpdated: "Group name updated",
      renameFailed: "Failed to rename group",
      inviteFailed: "Failed to create invite",
      inviteCopied: "Invite code copied!",
      joined: "Joined group! Please re-login.",
      joinFailed: "Failed to join group",
      left: "Left group! Re-logging in...",
      leaveFailed: "Failed to leave group",
      user: "User",
      role: "Role",
      members: "Members",
      memberCount: (count) => `${count} members`,
      rename: "Rename",
      inviteMembers: "Invite Members",
      copyCode: "Copy code",
      expires: "Expires",
      generateInvite: "Generate Invite Link",
      joinGroup: "Join a Group",
      pasteInviteCode: "Paste invite code",
      join: "Join",
      leaveGroup: "Leave Group",
      leaveConfirm: "Are you sure you want to leave this group?",
      onlyOwnerWarning: "If you are the only owner, you must promote another member first.",
      reloginNote: "You will need to re-login after leaving.",
      recentActivity: "Recent Activity",
      switchedTo: (name) => `Switched to ${name}`,
      switchFailed: "Failed to switch group",
      walletName: "Wallet name",
      walletCreated: "Wallet created",
      walletCreateFailed: "Failed to create wallet",
      createWallet: "Create New Wallet",
      menuSharingTitle: "Menu Sharing Permissions",
      menuSharingSubtitle: "Configure which menus and data are shared with group members",
      shareCreditTitle: "Credit Cards & Loans",
      shareCreditDesc: "When enabled, members share credit cards and loans. When disabled, each member only sees their own cards.",
      shareLoansTitle: "Loans & Debts",
      shareLoansDesc: "When enabled, members share loan records. When disabled, each member only sees their own loans.",
      shareAnnualTitle: "Annual Dashboard",
      shareAnnualDesc: "When enabled, annual overview aggregates all group transactions. When disabled, members see only their own annual stats.",
      ownerOnlyNote: "Only group owner can modify menu sharing permissions",
      menuDisabledForMembers: "This feature is restricted by the group owner",
      menuSharingUpdated: "Sharing permissions updated successfully",
      sharedWithGroup: "Shared with Group",
      personalOnly: "Personal Only",
      sharedModeBadge: "Group Shared",
      personalModeBadge: "Personal",
      ownerOnlyAccess: "Owner Only",
      telegramTitle: "Telegram Bot Integration",
      telegramSubtitle: "Link with Telegram Bot to submit slips and receive notifications in group chat",
      telegramGenerateKey: "Generate Link Key",
      telegramKeyGenerated: "Link key generated successfully",
      telegramKeyInstruction: "Send this command into your Telegram group chat containing the bot:",
      telegramKeyExpires: "Expires in 15 minutes",
      telegramLinked: "Connected",
      telegramNotLinked: "Not connected",
      telegramGroupStatus: "Group Chat:",
      telegramUserStatus: "Your Account:",
      telegramCopyKey: "Copy Link Command",
      telegramCopied: "Command copied to clipboard",
      telegramUsageTitle: "Free Tier Quotas & Usage Remaining",
      telegramUsageBtn: "Check Quotas",
      cycleCutoffDayTitle: "Billing Cycle Cutoff Day",
      cycleCutoffDayDesc: "Transactions dated on or after this day default to the next month's billing cycle (e.g. salary day on 25th).",
      cycleCutoffDaySuffix: "th of month",
      cycleCutoffUpdated: "Billing cutoff day updated",
      mcpTitle: "MCP Server Access (ChatGPT / Claude / Antigravity)",
      mcpSubtitle: "Connect external AI assistants directly to your group's financial tools via Streamable HTTP MCP.",
      mcpEndpointLabel: "MCP Endpoint URL",
      mcpEndpointCopied: "MCP Endpoint URL copied",
      mcpTokenNamePlaceholder: "Token label (e.g. ChatGPT Business)",
      mcpCreateTokenBtn: "Create Token",
      mcpTokenCreatedTitle: "New MCP Personal Access Token",
      mcpTokenCreatedWarning: "Copy this token now — for security, it will not be shown again.",
      mcpTokenCopied: "MCP token copied",
      mcpCopyToken: "Copy Token",
      mcpActiveTag: "Active",
      mcpRevokedTag: "Revoked",
      mcpRevokeBtn: "Revoke",
      mcpRevokeConfirm: "Revoke this token? Any client using it will lose access immediately.",
      mcpRevokedSuccess: "MCP token revoked",
      mcpNoTokens: "No MCP tokens yet.",
      mcpLastUsed: "Last used",
      mcpNeverUsed: "Never used",
      mcpGuideTitle: "Quick Setup",
      mcpGuideText: "Paste the MCP Endpoint URL and pass Authorization: Bearer <token> in your Custom MCP Connector (ChatGPT Business, Claude, Antigravity, or Cursor).",
      mcpTokenNameCol: "Name",
    },
    loansPage: {
      title: "Loans & Debts",
      newLoan: "New Loan",
      loanDetails: "Loan details",
      name: "Name",
      borrow: "Borrow",
      lend: "Lend",
      withdrawal: "Withdrawal",
      deposit: "Deposit",
      installment: "Installment",
      counterparty: "Counterparty",
      principal: "Principal",
      owed: "Owed",
      pool: "Pool",
      progress: "Progress",
      paid: "Paid",
      withdrawn: "Withdrawn",
      start: "Start",
      months: "months",
      dueDay: "due day",
      entry: "Entry",
      noEntries: "No entries",
      noLoans: "No loans",
      create: "Create",
      editEntry: "Edit Entry",
      addEntry: "Add Entry",
      receipt: "Receipt",
      notes: "Notes",
      payDay: "Pay day",
      closeLoanTitle: "Close this loan?",
      closeLoanDescription: "This will mark the loan as closed.",
      deleteConfirm: "Delete?",
      fillRequired: "Please fill in name, counterparty, and principal",
      loadFailed: "Failed to load loans",
      created: "Loan created",
      createFailed: "Failed to create loan",
      entryAdded: "Entry added",
      entryAddFailed: "Failed to add entry",
      loanClosed: "Loan closed",
      closeFailed: "Failed to close loan",
      loanDeleted: "Loan deleted",
      deleteFailed: "Failed to delete loan",
      entryDeleted: "Entry deleted",
      entryDeleteFailed: "Failed to delete entry",
      entryUpdated: "Entry updated",
      entryUpdateFailed: "Failed to update entry",
      dashboard: "Dashboard",
      allTypes: "All Types",
      totalPrincipal: "Total Principal",
      totalPaid: "Total Paid",
      totalRemaining: "Remaining",
    },
    creditPage: {
      title: "Credit Cards & Loans",
      subtitle: "Track credit cards, cash lines, and personal loans with installment or revolving payments",
      newAccount: "Add Account",
      accountDetails: "Account Details",
      accountName: "Account / Card Name",
      accountType: "Account Type",
      creditCard: "Credit Card",
      cashCard: "Cash Card",
      personalLoan: "Personal Loan",
      bank: "Bank / Issuer",
      creditLimit: "Credit Limit",
      currentBalance: "Outstanding Balance",
      availableCredit: "Available Credit",
      creditUtilization: "Utilization",
      statementDay: "Statement Day",
      dueDay: "Due Day",
      interestRate: "Interest Rate (% APR)",
      minPaymentRate: "Min Payment (% Rate)",
      minPaymentFloor: "Min Payment Floor (฿)",
      estimatedMinPayment: "Est. Min Payment",
      monthlyInstallmentDue: "Installments Due",
      totalDueThisMonth: "Est. Due This Month",
      officialStatement: "Official bank statement",
      statementSnapshotHelp: "Optional: enter all four values from one statement. This minimum applies only to its current billing cycle; later cycles remain estimates.",
      statementDate: "Statement date",
      statementBalance: "Statement closing balance",
      statementMinimumDue: "Actual statement minimum",
      statementDueDate: "Payment due date",
      statementFieldsRequired: "Enter all four statement fields, or clear all four to remove the statement.",
      clearStatement: "Remove statement",
      remainingStatementDue: "Remaining statement minimum",
      estimatedMinimum: "Estimated minimum",
      nextCycleEstimatedMinimum: "Next cycle estimated minimum",
      savedStatement: "Saved statement (not active this cycle)",
      statementMinimumHelp: "The bank's original minimum is fixed. Remaining due subtracts payments recorded through today; changing the payment date does not prorate it.",
      activeInstallmentCount: "Active Installments",
      installments: "Installment Plans",
      newInstallment: "Add Installment",
      itemName: "Item / Service",
      totalAmount: "Total Amount",
      monthlyAmount: "Monthly Amount",
      totalTerms: "Total Terms",
      paidTerms: "Paid Terms",
      termsProgress: "Terms Progress",
      advanceTerm: "Pay 1 Term",
      settleEarly: "Settle early",
      earlySettled: "Settled early",
      settlementDate: "Settlement date",
      settlementNote: "Settlement note (optional)",
      settlementWarning: "PAYMENT ALREADY RECORDED: Record the actual payment separately before continuing. This action does not create a payment or reduce the account balance. It only stops future installments and releases this plan's reserved credit.",
      settlementBillsNotice: "Review existing pending Dashboard bills separately. They are account-level bills and will not be automatically deleted or adjusted.",
      settlementIrreversible: "This closes the plan permanently. The original terms, amounts and payment history are retained; the plan cannot be edited or reopened.",
      settlementInvalidDate: "Choose a valid date no later than today (Bangkok).",
      settlementSuccess: "Installment plan settled early",
      settlementFailed: "Unable to settle this plan. Review the details and try again.",
      billInstallment: "Post to Statement",
      billedThisCycle: "Billed This Cycle",
      transactions: "Transactions & Payments",
      newTransaction: "Record Usage / Payment",
      charge: "Charge / Withdrawal",
      payment: "Payment / Settlement",
      paymentType: "Payment Option",
      payFull: "Pay Full Balance",
      payMinimum: "Pay Minimum",
      payInstallment: "Pay Installment",
      payCustom: "Custom Amount",
      receipt: "Slip / Receipt",
      noAccounts: "No credit cards or personal loans yet",
      noInstallments: "No installment plans for this account",
      noTransactions: "No transactions recorded yet",
      deleteAccountConfirm: "Are you sure you want to delete this credit account?",
      deleteInstallmentConfirm: "Are you sure you want to delete this installment plan?",
      deleteTransactionConfirm: "Are you sure you want to delete this transaction?",
      created: "Account created successfully",
      createFailed: "Failed to create account",
      updated: "Updated successfully",
      updateFailed: "Failed to update",
      deleted: "Deleted successfully",
      deleteFailed: "Failed to delete",
      loadFailed: "Failed to load credit accounts",
      totalCreditLimit: "Total Credit Limit",
      totalOutstanding: "Total Outstanding",
      totalAvailable: "Total Available",
      totalDueEstimated: "Est. Due This Month",
      totalNextCycleOutstanding: "Est. Next Month Debt",
      totalNextCycleEstimatedDue: "Est. Next Month Due",
      calcModeLabel: "Minimum Calculation Rule",
      calcModeBalancePercent: "% of Total Debt (Standard Cards, UOB Cash Plus, First Choice)",
      calcModePrincipalPlusInterest: "% of Principal + 100% Interest (Money Thunder)",
      calcModeInterestOnly: "100% Interest Only (Finnix)",
      splitMode: "Principal / interest / fees",
      legacyMode: "Legacy accounting",
      reconcile: "Reconcile balances",
      reconcileHelp: "Opt in for this account only using confirmed balances from a bank statement or receipt. No other account changes. Reconciliation replaces this account's posted balances; it does not record a cash payment or replay history.",
      reconcileConfirm: "Confirm reconciliation",
      reconcileSuccess: "Balances reconciled",
      reconcileFailed: "Unable to reconcile balances. Review the details and try again.",
      baselineDate: "Balances as of",
      baselineNote: "Statement / receipt reference and explanation",
      baselineHelp: "Choose a date on or after all recorded transactions and the last baseline, no later than today (Bangkok). The snapshot is retained permanently.",
      principalBalance: "Outstanding principal",
      interestBalance: "Posted interest",
      feeBalance: "Posted fees",
      totalPostedDebt: "Total posted debt",
      limitBasis: "Available credit basis",
      principalBasis: "Principal only",
      totalBasis: "Total posted debt",
      allocationOrder: "Rule payment order",
      feesFirst: "Fees → interest → principal",
      interestFirst: "Interest → fees → principal",
      historicalAllocations: "Annotate historical transactions (optional)",
      historicalHelp: "Select existing entries and enter the exact breakdown from their receipts. Components must equal each entry's amount. This adds ACTUAL allocation metadata only; no payment is duplicated and balances are not replayed.",
      historicalSelect: "Select a historical transaction",
      allocation: "Allocation / source",
      principalAmount: "Principal",
      interestAmount: "Interest",
      feeAmount: "Fees",
      actualAllocation: "ACTUAL — exact receipt amounts",
      ruleAllocation: "RULE — recorded-balance waterfall",
      ruleHelp: "RULE uses only already posted liabilities in the configured order. It is not bank-confirmed and does not post estimated interest. Preview may change if another entry is saved first.",
      allocationMismatch: "Principal + interest + fees must equal the amount, to the cent.",
      allocationRequired: "Enter all three nonnegative amounts with no more than two decimal places.",
      allocationExceedsBalance: "Payment exceeds the recorded balance in one or more components.",
      frozenHistory: "History on or before the baseline date is frozen. Use a new reconciliation to correct historical allocation metadata; it does not replay balances.",
      frozenEntry: "Frozen by baseline — cannot edit or delete",
      newEntryDate: "New and edited entries must be dated after the baseline date.",
      splitBalanceEdit: "Use Reconcile balances to change posted balances. Ordinary settings cannot change these totals.",
      legacyOptInHelp: "New accounts start with legacy accounting. After saving, use Reconcile balances to opt this account into separate principal, interest and fee tracking.",
      splitCashNotice: "Dashboard cash expenses do not automatically reduce this account's credit balance. Record the allocated credit payment separately here.",
      splitInstallmentNotice: "Automatic installment posting is skipped for this account. Post each installment manually here with its actual principal, interest and fee breakdown.",
      forecastHelp: "Forecasts are estimates only, not posted liabilities or bank-confirmed amounts. Posted interest and fees are included once in total debt.",
      forecastInterest: "Additional estimated next-cycle interest",
      forecastStatement: "Estimated next-cycle total debt",
      dashboardManualNotice: "Cash payment saved. This account does not update credit automatically; record the allocated credit payment separately in Credit.",
      postedDebtHelp: "Total posted debt = principal + posted interest + posted fees. Available credit uses the selected basis and any unbilled installment reservation.",
      editTransaction: "Edit credit transaction",
      installmentLink: "Linked installment (optional)",
      chargeInterest: "Post statement interest",
      chargePrincipal: "Borrowing / purchase",
      installmentDescription: "Installment",
    },
    auth: {
      welcomeBack: "Welcome Back",
      loginSubtitle: "Manage your expenses with ease",
      username: "Username",
      password: "Password",
      confirmPassword: "Confirm Password",
      signIn: "Sign In",
      noAccount: "Don't have an account?",
      registerNow: "Register now",
      createAccount: "Create Account",
      registerSubtitle: "Start tracking your finances today",
      usernameRequired: "Please input your username!",
      passwordRequired: "Please input your password!",
      confirmRequired: "Please confirm your password!",
      passwordMin: "Password must be at least 6 characters!",
      passwordMismatch: "The two passwords do not match!",
      loggedIn: "Logged in successfully!",
      loginFailed: "Login failed",
      registrationFailed: "Registration failed",
      accountCreated: "Account created successfully! Please sign in.",
    },
    annual: {
      loading: "Loading annual data...",
      summaryFor: (year) => `Summary for ${year}`,
      totalExpense: "Total Expense",
      monthlyOverview: "Monthly Overview",
      topExpenses: "Top 5 Highest Expenses",
      noExpenses: "No expenses recorded.",
    },
    wallet: {
      title: "Wallet",
      income: "Income",
      expense: "Expense",
      pending: "Pending",
      netBalance: "Balance",
      perPerson: "Per Person",
      groupTotal: "Group Total",
      allMembers: "All Members",
      paid: "Paid",
      allMembersFilter: "All Members",
    },
    theme: {
      light: "Switch to Light Mode",
      dark: "Switch to Dark Mode",
    },
    months: [
      "January", "February", "March", "April", "May", "June",
      "July", "August", "September", "October", "November", "December",
    ],
  },
  th: {
    common: {
      appName: "ระบบบันทึกรายรับ-รายจ่าย",
      dashboard: "แดชบอร์ด",
      annual: "สรุปรายปี",
      categories: "หมวดหมู่",
      admin: "ผู้ดูแลระบบ",
      performance: "ภาพรวม",
      finance: "การเงิน",
      settings: "ตั้งค่า",
      system: "ระบบ",
      logout: "ออกจากระบบ",
      login: "เข้าสู่ระบบ",
      register: "สมัครสมาชิก",
      myGroup: "กลุ่มของฉัน",
      loans: "เงินกู้และหนี้สิน",
      creditCards: "บัตรเครดิต & สินเชื่อ",
      copyright: "ระบบบันทึกรายรับ-รายจ่ายรายเดือน",
      save: "บันทึก",
      cancel: "ยกเลิก",
      delete: "ลบ",
      edit: "แก้ไข",
      close: "ปิด",
      back: "กลับ",
      loading: "กำลังโหลด",
      refresh: "รีเฟรช",
      retry: "ลองใหม่",
      serverWaking: "กำลังปลุกเซิร์ฟเวอร์ (Render Free) อาจใช้เวลาประมาณ 15–30 วินาที กรุณารอสักครู่...",
      syncingCachedData: "แสดงข้อมูลล่าสุดที่บันทึกไว้ กำลังอัปเดตข้อมูลใหม่...",
      serverUnreachable: "ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้ (เซิร์ฟเวอร์อาจกำลังเริ่มทำงาน) กรุณาลองใหม่อีกครั้ง",
      select: "เลือก",
      all: "ทั้งหมด",
      actions: "จัดการ",
      status: "สถานะ",
      date: "วันที่",
      type: "ประเภท",
      amount: "จำนวนเงิน",
      description: "รายละเอียด",
      income: "รายรับ",
      expense: "รายจ่าย",
      pending: "รอดำเนินการ",
      paid: "จ่ายแล้ว",
      active: "ใช้งานอยู่",
      closed: "ปิดแล้ว",
      currentGroup: "กลุ่มปัจจุบัน",
      momChange: "∆ MoM",
    },
    dashboard: {
      title: "ภาพรวมการเงิน",
      addTransaction: "เพิ่มรายการ",
      transactionList: "รายการธุรกรรม",
      totalIncome: "รายรับรวม",
      totalPaid: "จ่ายแล้วรวม",
      totalPending: "ค้างจ่ายรวม",
      netBalance: "คงเหลือสุทธิ",
      incomeByCategory: "รายรับตามหมวดหมู่",
      expensesByCategory: "รายจ่ายตามหมวดหมู่",
      recentGroupActivity: "กิจกรรมล่าสุดของกลุ่ม",
    },
    transactions: {
      copyFromMonth: "คัดลอกจากเดือนอื่น",
      collapseForm: "ย่อฟอร์ม",
      expandForm: "ขยายฟอร์ม",
      category: "หมวดหมู่",
      selectCategory: "เลือกหมวดหมู่...",
      optionalDescription: "รายละเอียดเพิ่มเติม...",
      paidAmount: "ยอดที่จ่ายแล้ว",
      receiptAttachment: "แนบใบเสร็จ",
      uploadReceipt: "อัปโหลดใบเสร็จ",
      receiptRequired: "* ต้องแนบใบเสร็จเพื่อทำเครื่องหมายว่าจ่ายแล้ว",
      addIncome: "เพิ่มรายรับ",
      addExpense: "เพิ่มรายจ่าย",
      successAdded: "เพิ่มรายการสำเร็จ",
      noTransactions: "ไม่มีรายการในเดือนนี้",
      addFirstTransaction: "เพิ่มรายการแรกจากฟอร์มด้านบน",
      loadingTransactions: "กำลังโหลดรายการ...",
      allStatus: "ทุกสถานะ",
      cancelSelect: "ยกเลิกการเลือก",
      deleteSelected: "ลบ",
      deleteTransactionConfirm: "ต้องการลบรายการนี้หรือไม่?",
      deleteSelectedConfirm: (count) => `ต้องการลบ ${count} รายการที่เลือกหรือไม่?`,
      deletedSuccessfully: "ลบสำเร็จ",
      failedDeleteItems: "ลบรายการไม่สำเร็จ",
      receiptRequiredPaid: "ต้องแนบรูปใบเสร็จเพื่อทำเครื่องหมายว่าจ่ายแล้ว",
      viewReceipt: "ดูใบเสร็จ",
      removeReceipt: "ลบใบเสร็จ",
      attachReceipt: "แนบใบเสร็จ",
      createdBy: "เจ้าของ",
      owner: "เจ้าของ",
      momNew: "ใหม่",
      momUnchanged: "—",
      momTooltip: "เดือนก่อน: {prev} → ปัจจุบัน: {curr} ({pct})",
      filterByMember: "กรองตามสมาชิก",
      billingCycle: "รอบเดือนงบประมาณ",
      billingCycleCol: "รอบบัญชี",
      dueDate: "กำหนดการจ่าย",
      billingCycleHint: "ระบุว่าเป็นบิลของรอบเดือนไหน (เช่น 2026-11 แม้วันที่ตามบิลจะเป็น 31 ต.ค.)",
      cycleBadge: (cycle) => `รอบ ${cycle}`,
    },
    copy: {
      title: "คัดลอกรายการจากเดือนอื่น",
      compareTitle: "เปรียบเทียบและคัดลอก",
      compareDescription: "เลือกเดือนต้นทางเพื่อดึงรายการ ระบบจะช่วยตรวจหารายการที่ตรงกันในเดือนปลายทางเพื่อลดการคัดลอกซ้ำ",
      targetGroup: "กระเป๋า/กลุ่มปลายทาง",
      members: "สมาชิก",
      sourceMonth: "เดือนต้นทาง",
      destinationMonth: "เดือนปลายทาง",
      refreshList: "รีเฟรชรายการ",
      availableTransactions: "รายการที่คัดลอกได้",
      duplicateTooltip: "พบรายการที่ตรงกันในเดือนปลายทาง",
      duplicate: "ซ้ำ",
      newItem: "ใหม่",
      filterAll: "ทั้งหมด",
      filterNew: "ใหม่",
      filterDuplicate: "ซ้ำ",
      selectAll: "เลือกทั้งหมด",
      selectedCount: (selected, total) => `เลือก ${selected}/${total}`,
      excludeDuplicates: "ไม่เลือกรายการซ้ำ",
      emptyMonth: "ไม่พบรายการในเดือนต้นทางที่เลือก",
      emptyFilter: "ไม่มีรายการที่ตรงกับตัวกรองนี้",
      dateColumn: "วันที่ปลายทาง",
      copyItems: (count) => `คัดลอก ${count} รายการ`,
    },
    categoriesPage: {
      manage: "จัดการหมวดหมู่",
      loading: "กำลังโหลดหมวดหมู่...",
      newCategory: (type) => `เพิ่มหมวดหมู่${type.toLowerCase()}ใหม่...`,
      empty: (type) => `ยังไม่มีหมวดหมู่${type.toLowerCase()}`,
      deleteConfirm: (name) => `ลบ "${name}" หรือไม่?`,
      confirmDelete: "ยืนยันการลบ",
    },
    group: {
      groupNameUpdated: "อัปเดตชื่อกลุ่มแล้ว",
      renameFailed: "เปลี่ยนชื่อกลุ่มไม่สำเร็จ",
      inviteFailed: "สร้างคำเชิญไม่สำเร็จ",
      inviteCopied: "คัดลอกรหัสเชิญแล้ว",
      joined: "เข้าร่วมกลุ่มแล้ว กรุณาเข้าสู่ระบบใหม่",
      joinFailed: "เข้าร่วมกลุ่มไม่สำเร็จ",
      left: "ออกจากกลุ่มแล้ว กำลังเข้าสู่ระบบใหม่...",
      leaveFailed: "ออกจากกลุ่มไม่สำเร็จ",
      user: "ผู้ใช้",
      role: "บทบาท",
      members: "สมาชิก",
      memberCount: (count) => `${count} สมาชิก`,
      rename: "เปลี่ยนชื่อ",
      inviteMembers: "เชิญสมาชิก",
      copyCode: "คัดลอกรหัส",
      expires: "หมดอายุ",
      generateInvite: "สร้างลิงก์เชิญ",
      joinGroup: "เข้าร่วมกลุ่ม",
      pasteInviteCode: "วางรหัสเชิญ",
      join: "เข้าร่วม",
      leaveGroup: "ออกจากกลุ่ม",
      leaveConfirm: "คุณต้องการออกจากกลุ่มนี้หรือไม่?",
      onlyOwnerWarning: "หากคุณเป็นเจ้าของเพียงคนเดียว ต้องเลื่อนสมาชิกคนอื่นเป็นเจ้าของก่อน",
      reloginNote: "คุณจะต้องเข้าสู่ระบบใหม่หลังออกจากกลุ่ม",
      recentActivity: "กิจกรรมล่าสุด",
      switchedTo: (name) => `สลับไปที่ ${name}`,
      switchFailed: "สลับกลุ่มไม่สำเร็จ",
      walletName: "ชื่อกระเป๋า",
      walletCreated: "สร้างกระเป๋าแล้ว",
      walletCreateFailed: "สร้างกระเป๋าไม่สำเร็จ",
      createWallet: "สร้างกระเป๋าใหม่",
      menuSharingTitle: "สิทธิ์การแชร์เมนูในกลุ่ม",
      menuSharingSubtitle: "เลือกเปิด/ปิดเมนูที่ต้องการแชร์ให้สมาชิกในกลุ่มเข้าถึงและใช้งานร่วมกัน",
      shareCreditTitle: "บัตรเครดิต & สินเชื่อส่วนบุคคล",
      shareCreditDesc: "เมื่อเปิดแชร์ สมาชิกทุกคนจะเห็นบัตรเครดิตร่วมกัน หากปิด สมาชิกแต่ละคนจะเห็นเฉพาะบัตรส่วนตัวของตนเอง",
      shareLoansTitle: "เงินกู้ & หนี้สิน",
      shareLoansDesc: "เมื่อเปิดแชร์ สมาชิกทุกคนจะเห็นรายการเงินกู้ร่วมกัน หากปิด สมาชิกแต่ละคนจะเห็นเฉพาะรายการของตนเอง",
      shareAnnualTitle: "แดชบอร์ดสรุปรายปี",
      shareAnnualDesc: "เมื่อเปิดแชร์ จะสรุปภาพรวมรายปีทั้งกลุ่ม หากปิด สมาชิกแต่ละคนจะเห็นเฉพาะสถิติส่วนบุคคลของตนเอง",
      ownerOnlyNote: "เฉพาะเจ้าของกลุ่ม (Owner) เท่านั้นที่สามารถเปลี่ยนการตั้งค่าการแชร์เมนูได้",
      menuDisabledForMembers: "เมนูนี้ถูกจำกัดการเข้าถึงโดยเจ้าของกลุ่ม",
      menuSharingUpdated: "อัปเดตสิทธิ์การแชร์เมนูเรียบร้อยแล้ว",
      sharedWithGroup: "แชร์ให้สมาชิกในกลุ่ม",
      personalOnly: "ส่วนตัว (เห็นเฉพาะของตนเอง)",
      sharedModeBadge: "แชร์ในกลุ่ม",
      personalModeBadge: "ส่วนตัว",
      ownerOnlyAccess: "เฉพาะเจ้าของกลุ่ม",
      telegramTitle: "เชื่อมต่อ Telegram Bot",
      telegramSubtitle: "ผูกกลุ่มและบัญชีของคุณกับ Telegram Bot เพื่อส่งสลิปตัดบิลและรับการแจ้งเตือนในแชทกลุ่ม",
      telegramGenerateKey: "สร้างรหัสเชื่อมต่อ Telegram",
      telegramKeyGenerated: "สร้างรหัสเชื่อมต่อสำเร็จ",
      telegramKeyInstruction: "คัดลอกคำสั่งนี้ไปส่งในแชทกลุ่ม Telegram ที่มีบอทอยู่:",
      telegramKeyExpires: "รหัสมีอายุ 15 นาที",
      telegramLinked: "เชื่อมต่อแล้ว",
      telegramNotLinked: "ยังไม่เชื่อมต่อ",
      telegramGroupStatus: "แชทกลุ่ม:",
      telegramUserStatus: "บัญชีของคุณ:",
      telegramCopyKey: "คัดลอกคำสั่งเชื่อมต่อ",
      telegramCopied: "คัดลอกคำสั่งเรียบร้อยแล้ว",
      telegramUsageTitle: "โควต้าบริการฟรีคงเหลือ",
      telegramUsageBtn: "เช็คโควต้าคงเหลือ",
      cycleCutoffDayTitle: "วันตัดรอบบัญชีของกลุ่ม",
      cycleCutoffDayDesc: "รายการที่ลงวันที่ตั้งแต่วันนี้เป็นต้นไป ระบบจะแนะนำรอบเดือนเป็นเดือนถัดไปให้อัตโนมัติ (เช่น วันเงินเดือนออก วันที่ 25)",
      cycleCutoffDaySuffix: "ของเดือน",
      cycleCutoffUpdated: "อัปเดตวันตัดรอบบัญชีแล้ว",
      mcpTitle: "เชื่อมต่อ MCP Server (ChatGPT / Claude / Antigravity)",
      mcpSubtitle: "สร้าง Personal Access Token เพื่อเชื่อมต่อ AI ภายนอกเข้ากับข้อมูลการเงินของกลุ่มผ่าน Streamable HTTP MCP",
      mcpEndpointLabel: "ลิงก์ MCP Endpoint",
      mcpEndpointCopied: "คัดลอกลิงก์ MCP Endpoint แล้ว",
      mcpTokenNamePlaceholder: "ตั้งชื่อ Token (เช่น ChatGPT Business)",
      mcpCreateTokenBtn: "สร้าง Token",
      mcpTokenCreatedTitle: "สร้าง MCP Token สำเร็จ",
      mcpTokenCreatedWarning: "กรุณาคัดลอก Token นี้เก็บไว้ทันที ระบบจะไม่แสดงรหัสเต็มซ้ำอีก",
      mcpTokenCopied: "คัดลอก MCP Token แล้ว",
      mcpCopyToken: "คัดลอก Token",
      mcpActiveTag: "ใช้งานอยู่",
      mcpRevokedTag: "ยกเลิกแล้ว",
      mcpRevokeBtn: "เพิกถอน",
      mcpRevokeConfirm: "ต้องการเพิกถอน Token นี้หรือไม่? Client ที่ใช้งานอยู่จะเชื่อมต่อไม่ได้ทันที",
      mcpRevokedSuccess: "เพิกถอน MCP Token เรียบร้อยแล้ว",
      mcpNoTokens: "ยังไม่มี MCP Token ในกลุ่มนี้",
      mcpLastUsed: "ใช้งานล่าสุด",
      mcpNeverUsed: "ยังไม่เคยใช้งาน",
      mcpGuideTitle: "วิธีเชื่อมต่อ",
      mcpGuideText: "นำ MCP Endpoint URL ด้านบนไปใส่ใน Custom MCP Connector (ChatGPT Business, Claude, Antigravity หรือ Cursor) พร้อม Header: Authorization: Bearer <token>",
      mcpTokenNameCol: "ชื่อ Token",
    },
    loansPage: {
      title: "เงินกู้และหนี้สิน",
      newLoan: "เพิ่มเงินกู้",
      loanDetails: "รายละเอียดเงินกู้",
      name: "ชื่อ",
      borrow: "ยืม",
      lend: "ให้ยืม",
      withdrawal: "ถอน",
      deposit: "ฝาก",
      installment: "ผ่อนชำระ",
      counterparty: "คู่สัญญา",
      principal: "เงินต้น",
      owed: "คงค้าง",
      pool: "กองกลาง",
      progress: "ความคืบหน้า",
      paid: "จ่ายแล้ว",
      withdrawn: "ถอนแล้ว",
      start: "เริ่ม",
      months: "เดือน",
      dueDay: "วันครบกำหนด",
      entry: "รายการ",
      noEntries: "ยังไม่มีรายการ",
      noLoans: "ยังไม่มีเงินกู้",
      create: "สร้าง",
      editEntry: "แก้ไขรายการ",
      addEntry: "เพิ่มรายการ",
      receipt: "ใบเสร็จ",
      notes: "หมายเหตุ",
      payDay: "วันที่ชำระ",
      closeLoanTitle: "ปิดเงินกู้นี้หรือไม่?",
      closeLoanDescription: "ระบบจะเปลี่ยนสถานะเงินกู้เป็นปิดแล้ว",
      deleteConfirm: "ลบหรือไม่?",
      fillRequired: "กรุณากรอกชื่อ คู่สัญญา และเงินต้น",
      loadFailed: "โหลดรายการเงินกู้ไม่สำเร็จ",
      created: "สร้างเงินกู้แล้ว",
      createFailed: "สร้างเงินกู้ไม่สำเร็จ",
      entryAdded: "เพิ่มรายการแล้ว",
      entryAddFailed: "เพิ่มรายการไม่สำเร็จ",
      loanClosed: "ปิดเงินกู้แล้ว",
      closeFailed: "ปิดเงินกู้ไม่สำเร็จ",
      loanDeleted: "ลบเงินกู้แล้ว",
      deleteFailed: "ลบเงินกู้ไม่สำเร็จ",
      entryDeleted: "ลบรายการแล้ว",
      entryDeleteFailed: "ลบรายการไม่สำเร็จ",
      entryUpdated: "อัปเดตรายการแล้ว",
      entryUpdateFailed: "อัปเดตรายการไม่สำเร็จ",
      dashboard: "แดชบอร์ด",
      allTypes: "ทั้งหมด",
      totalPrincipal: "เงินต้นทั้งหมด",
      totalPaid: "จ่ายแล้วทั้งหมด",
      totalRemaining: "คงเหลือทั้งหมด",
    },
    creditPage: {
      title: "บัตรเครดิต & สินเชื่อส่วนบุคคล",
      subtitle: "บันทึกและติดตามบัตรเครดิต บัตรกดเงินสด และสินเชื่อ ทั้งแบบผ่อนงวดคงที่และชำระขั้นต่ำ",
      newAccount: "เพิ่มบัญชีบัตร/สินเชื่อ",
      accountDetails: "รายละเอียดบัญชี",
      accountName: "ชื่อบัตร / บัญชีสินเชื่อ",
      accountType: "ประเภทสินเชื่อ/บัตร",
      creditCard: "บัตรเครดิต",
      cashCard: "บัตรกดเงินสด",
      personalLoan: "สินเชื่อส่วนบุคคล",
      bank: "ธนาคาร / สถาบันการเงิน",
      creditLimit: "วงเงินอนุมัติ",
      currentBalance: "ยอดหนี้คงค้าง",
      availableCredit: "วงเงินคงเหลือ",
      creditUtilization: "สัดส่วนการใช้วงเงิน",
      statementDay: "วันสรุปยอดรอบบิล",
      dueDay: "วันครบกำหนดชำระ",
      interestRate: "ดอกเบี้ย (% ต่อปี)",
      minPaymentRate: "อัตราจ่ายขั้นต่ำ (% Rate)",
      minPaymentFloor: "ยอดขั้นต่ำพื้นฐาน (บาท)",
      estimatedMinPayment: "ประมาณการจ่ายขั้นต่ำ",
      monthlyInstallmentDue: "ค่างวดผ่อนประจำเดือน",
      totalDueThisMonth: "ยอดที่ต้องจ่ายเดือนนี้",
      officialStatement: "ใบแจ้งยอดจริงจากธนาคาร",
      statementSnapshotHelp: "ไม่บังคับ: กรอกข้อมูลทั้ง 4 ช่องจากใบแจ้งยอดเดียวกัน ยอดขั้นต่ำนี้ใช้เฉพาะรอบบิลปัจจุบัน ส่วนรอบถัดไปยังเป็นประมาณการ",
      statementDate: "วันที่ออกใบแจ้งยอด",
      statementBalance: "ยอดปิดรอบตามใบแจ้งยอด",
      statementMinimumDue: "ขั้นต่ำจริงตามใบแจ้งยอด",
      statementDueDate: "วันที่ครบกำหนดชำระ",
      statementFieldsRequired: "กรอกข้อมูลใบแจ้งยอดให้ครบทั้ง 4 ช่อง หรือล้างทั้ง 4 ช่องเพื่อลบใบแจ้งยอด",
      clearStatement: "ลบข้อมูลใบแจ้งยอด",
      remainingStatementDue: "ขั้นต่ำตามใบแจ้งยอดที่ยังต้องชำระ",
      estimatedMinimum: "ยอดขั้นต่ำประมาณการ",
      nextCycleEstimatedMinimum: "ประมาณการขั้นต่ำรอบถัดไป",
      savedStatement: "ใบแจ้งยอดที่บันทึกไว้ (ไม่ใช่รอบปัจจุบัน)",
      statementMinimumHelp: "ยอดขั้นต่ำเดิมของธนาคารไม่เปลี่ยน ยอดที่ยังต้องชำระหักการจ่ายที่บันทึกถึงวันนี้แล้ว การเปลี่ยนวันจ่ายจะไม่ปรับลดหรือเพิ่มขั้นต่ำจริง",
      activeInstallmentCount: "รายการผ่อนที่ยังดำเนินอยู่",
      installments: "รายการผ่อนชำระ (Installments)",
      newInstallment: "เพิ่มรายการผ่อน",
      itemName: "สินค้า / รายการที่ผ่อน",
      totalAmount: "ยอดรวมทั้งสิ้น",
      monthlyAmount: "ค่างวดต่องวด",
      totalTerms: "จำนวนงวดทั้งหมด",
      paidTerms: "งวดที่จ่ายแล้ว",
      termsProgress: "ความคืบหน้างวด",
      advanceTerm: "บันทึกจ่าย 1 งวด",
      settleEarly: "ปิดแผนก่อนกำหนด",
      earlySettled: "ปิดแผนก่อนกำหนดแล้ว",
      settlementDate: "วันที่ปิดแผน",
      settlementNote: "หมายเหตุการปิดแผน (ไม่บังคับ)",
      settlementWarning: "ต้องบันทึกการชำระเงินจริงแล้ว: กรุณาบันทึกการชำระเงินแยกต่างหากก่อนดำเนินการ การปิดแผนนี้ไม่สร้างรายการชำระเงินและไม่ลดยอดหนี้ปัจจุบันของบัญชี แต่จะหยุดงวดในอนาคตและคืนวงเงินที่แผนนี้กันไว้เท่านั้น",
      settlementBillsNotice: "กรุณาตรวจสอบบิลค้างชำระที่สร้างไว้ใน Dashboard แยกต่างหาก บิลเหล่านี้เป็นยอดรวมระดับบัญชีและจะไม่ถูกลบหรือปรับยอดอัตโนมัติ",
      settlementIrreversible: "การปิดแผนมีผลถาวร ไม่สามารถแก้ไขหรือเปิดแผนใหม่ได้ จำนวนงวด ยอดเงิน และประวัติการชำระเดิมจะยังคงอยู่",
      settlementInvalidDate: "เลือกวันที่ที่ถูกต้องและไม่เกินวันนี้ (เวลาประเทศไทย)",
      settlementSuccess: "ปิดแผนก่อนกำหนดเรียบร้อยแล้ว",
      settlementFailed: "ปิดแผนไม่สำเร็จ กรุณาตรวจสอบข้อมูลแล้วลองอีกครั้ง",
      billInstallment: "ลงยอดหนี้งวดนี้",
      billedThisCycle: "ลงยอดหนี้แล้ว",
      transactions: "รายการใช้จ่าย & การชำระเงิน",
      newTransaction: "บันทึกการใช้จ่าย / ชำระเงิน",
      charge: "รูดใช้จ่าย / เบิกถอน",
      payment: "ชำระเงินคืน",
      paymentType: "รูปแบบการชำระ",
      payFull: "จ่ายเต็มจำนวนคงค้าง",
      payMinimum: "จ่ายขั้นต่ำ (ตามเกณฑ์)",
      payInstallment: "จ่ายค่างวดผ่อน",
      payCustom: "ระบุยอดเอง",
      receipt: "สลิป / หลักฐานการโอน",
      noAccounts: "ยังไม่มีรายการบัตรเครดิตหรือสินเชื่อ",
      noInstallments: "ยังไม่มีรายการผ่อนชำระในบัญชีนี้",
      noTransactions: "ยังไม่มีประวัติการใช้จ่ายหรือชำระเงิน",
      deleteAccountConfirm: "ยืนยันการลบบัญชีบัตร/สินเชื่อนี้หรือไม่?",
      deleteInstallmentConfirm: "ยืนยันการลบรายการผ่อนชำระนี้หรือไม่?",
      deleteTransactionConfirm: "ยืนยันการลบรายการนี้หรือไม่?",
      created: "สร้างบัญชีสำเร็จ",
      createFailed: "สร้างบัญชีไม่สำเร็จ",
      updated: "อัปเดตข้อมูลสำเร็จ",
      updateFailed: "อัปเดตไม่สำเร็จ",
      deleted: "ลบสำเร็จ",
      deleteFailed: "ลบไม่สำเร็จ",
      loadFailed: "โหลดข้อมูลบัตรเครดิต/สินเชื่อไม่สำเร็จ",
      totalCreditLimit: "วงเงินรวมทั้งหมด",
      totalOutstanding: "ยอดหนี้คงค้างรวม",
      totalAvailable: "วงเงินคงเหลือรวม",
      totalDueEstimated: "ยอดที่ต้องจ่ายเดือนนี้ (ประมาณการ)",
      totalNextCycleOutstanding: "ยอดหนี้คงค้างรวมเดือนถัดไป (ประมาณการ)",
      totalNextCycleEstimatedDue: "ยอดที่ต้องจ่ายเดือนถัดไป (ประมาณการ)",
      calcModeLabel: "รูปแบบการคำนวณขั้นต่ำ",
      calcModeBalancePercent: "คิด % จากยอดหนี้รวม (บัตรเครดิตทั่วไป, First Choice, UOB Cash Plus)",
      calcModePrincipalPlusInterest: "คิด % เงินต้น + ดอกเบี้ยรอบบิล 100% (เช่น Money Thunder)",
      calcModeInterestOnly: "จ่ายเฉพาะดอกเบี้ย 100% (เช่น Finnix)",
      splitMode: "แยกเงินต้น / ดอกเบี้ย / ค่าธรรมเนียม",
      legacyMode: "การคำนวณแบบเดิม",
      reconcile: "กระทบยอดคงเหลือ",
      reconcileHelp: "เปิดใช้เฉพาะบัญชีนี้ด้วยยอดยืนยันจากใบแจ้งยอดหรือใบเสร็จ ไม่กระทบบัญชีอื่น การกระทบยอดจะแทนที่ยอดหนี้ที่บันทึกของบัญชีนี้ ไม่สร้างรายการเงินสดหรือคำนวณประวัติย้อนหลังใหม่",
      reconcileConfirm: "ยืนยันกระทบยอด",
      reconcileSuccess: "กระทบยอดเรียบร้อยแล้ว",
      reconcileFailed: "กระทบยอดไม่สำเร็จ กรุณาตรวจสอบข้อมูลแล้วลองอีกครั้ง",
      baselineDate: "ยอดคงเหลือ ณ วันที่",
      baselineNote: "เลขอ้างอิงใบแจ้งยอด / ใบเสร็จ และคำอธิบาย",
      baselineHelp: "เลือกวันที่ไม่น้อยกว่ารายการล่าสุดและวันกระทบยอดล่าสุด และไม่เกินวันนี้ (เวลาประเทศไทย) ระบบเก็บภาพยอดนี้อย่างถาวร",
      principalBalance: "เงินต้นคงเหลือ",
      interestBalance: "ดอกเบี้ยที่ลงบัญชีแล้ว",
      feeBalance: "ค่าธรรมเนียมที่ลงบัญชีแล้ว",
      totalPostedDebt: "ยอดหนี้ที่ลงบัญชีรวม",
      limitBasis: "ฐานคำนวณวงเงินคงเหลือ",
      principalBasis: "เงินต้นเท่านั้น",
      totalBasis: "ยอดหนี้ที่ลงบัญชีรวม",
      allocationOrder: "ลำดับตัดชำระตามกฎ",
      feesFirst: "ค่าธรรมเนียม → ดอกเบี้ย → เงินต้น",
      interestFirst: "ดอกเบี้ย → ค่าธรรมเนียม → เงินต้น",
      historicalAllocations: "ระบุส่วนประกอบรายการย้อนหลัง (ไม่บังคับ)",
      historicalHelp: "เลือกรายการเดิมแล้วกรอกยอดแยกจริงจากใบเสร็จ ผลรวมต้องเท่ากับยอดรายการ ระบบเพิ่มเฉพาะข้อมูลการตัดชำระจริง (ACTUAL) ไม่สร้างรายการชำระซ้ำและไม่คำนวณยอดคงเหลือย้อนหลังใหม่",
      historicalSelect: "เลือกรายการย้อนหลัง",
      allocation: "การแบ่งยอด / แหล่งข้อมูล",
      principalAmount: "เงินต้น",
      interestAmount: "ดอกเบี้ย",
      feeAmount: "ค่าธรรมเนียม",
      actualAllocation: "ACTUAL — ยอดจริงตามใบเสร็จ",
      ruleAllocation: "RULE — ตัดตามยอดหนี้ที่บันทึก",
      ruleHelp: "RULE ตัดเฉพาะหนี้ที่ลงบัญชีแล้วตามลำดับที่ตั้งไว้ ไม่ใช่ยอดยืนยันจากธนาคารและไม่ลงดอกเบี้ยประมาณการ ตัวอย่างอาจเปลี่ยนหากมีการบันทึกรายการอื่นก่อน",
      allocationMismatch: "เงินต้น + ดอกเบี้ย + ค่าธรรมเนียม ต้องเท่ากับยอดรายการถึงระดับสตางค์",
      allocationRequired: "กรอกทั้งสามยอดเป็นศูนย์หรือจำนวนบวกที่มีทศนิยมไม่เกินสองตำแหน่ง",
      allocationExceedsBalance: "ยอดชำระเกินยอดหนี้ที่บันทึกไว้ในส่วนประกอบอย่างน้อยหนึ่งส่วน",
      frozenHistory: "ประวัติถึงวันกระทบยอดถูกล็อก ใช้การกระทบยอดใหม่เพื่อแก้ข้อมูลส่วนประกอบย้อนหลัง โดยไม่คำนวณยอดคงเหลือย้อนหลังใหม่",
      frozenEntry: "ล็อกตามวันกระทบยอด — แก้ไขหรือลบไม่ได้",
      newEntryDate: "รายการใหม่และรายการที่แก้ไขต้องลงวันที่หลังวันกระทบยอด",
      splitBalanceEdit: "เปลี่ยนยอดหนี้ที่ลงบัญชีผ่านการกระทบยอดคงเหลือเท่านั้น การตั้งค่าทั่วไปแก้ยอดเหล่านี้ไม่ได้",
      legacyOptInHelp: "บัญชีใหม่เริ่มด้วยการคำนวณแบบเดิม หลังบันทึกแล้ว ให้ใช้กระทบยอดคงเหลือเพื่อเปิดการแยกเงินต้น ดอกเบี้ย และค่าธรรมเนียมเฉพาะบัญชีนี้",
      splitCashNotice: "รายจ่ายเงินสดใน Dashboard ไม่ลดยอดหนี้ของบัญชีนี้อัตโนมัติ กรุณาบันทึกการตัดชำระเครดิตแยกต่างหากที่หน้านี้",
      splitInstallmentNotice: "บัญชีนี้ข้ามการลงยอดงวดอัตโนมัติ กรุณาลงยอดแต่ละงวดด้วยตนเองที่หน้านี้ โดยระบุเงินต้น ดอกเบี้ย และค่าธรรมเนียมจริง",
      forecastHelp: "ประมาณการไม่ใช่หนี้ที่ลงบัญชีหรือยอดยืนยันจากธนาคาร ดอกเบี้ยและค่าธรรมเนียมที่ลงแล้วรวมในยอดหนี้เพียงครั้งเดียว",
      forecastInterest: "ดอกเบี้ยเพิ่มเติมรอบหน้าประมาณการ",
      forecastStatement: "ยอดหนี้รวมรอบหน้าประมาณการ",
      dashboardManualNotice: "บันทึกการชำระเงินสดแล้ว บัญชีนี้ไม่อัปเดตยอดเครดิตอัตโนมัติ กรุณาบันทึกการตัดชำระเครดิตแยกต่างหากที่หน้าเครดิต",
      postedDebtHelp: "ยอดหนี้รวม = เงินต้น + ดอกเบี้ยที่ลงบัญชี + ค่าธรรมเนียมที่ลงบัญชี วงเงินคงเหลือใช้ฐานที่เลือกและหักวงเงินกันไว้สำหรับงวดที่ยังไม่เรียกเก็บ",
      editTransaction: "แก้ไขรายการเครดิต",
      installmentLink: "รายการผ่อนที่เกี่ยวข้อง (ไม่บังคับ)",
      chargeInterest: "ลงดอกเบี้ยตามใบแจ้งยอด",
      chargePrincipal: "เบิกถอน / ซื้อสินค้า",
      installmentDescription: "ค่างวด",
    },
    auth: {
      welcomeBack: "ยินดีต้อนรับกลับ",
      loginSubtitle: "จัดการรายรับรายจ่ายได้ง่ายขึ้น",
      username: "ชื่อผู้ใช้",
      password: "รหัสผ่าน",
      confirmPassword: "ยืนยันรหัสผ่าน",
      signIn: "เข้าสู่ระบบ",
      noAccount: "ยังไม่มีบัญชี?",
      registerNow: "สมัครสมาชิก",
      createAccount: "สร้างบัญชี",
      registerSubtitle: "เริ่มติดตามการเงินของคุณวันนี้",
      usernameRequired: "กรุณากรอกชื่อผู้ใช้",
      passwordRequired: "กรุณากรอกรหัสผ่าน",
      confirmRequired: "กรุณายืนยันรหัสผ่าน",
      passwordMin: "รหัสผ่านต้องมีอย่างน้อย 6 ตัวอักษร",
      passwordMismatch: "รหัสผ่านทั้งสองช่องไม่ตรงกัน",
      loggedIn: "เข้าสู่ระบบสำเร็จ",
      loginFailed: "เข้าสู่ระบบไม่สำเร็จ",
      registrationFailed: "สมัครสมาชิกไม่สำเร็จ",
      accountCreated: "สร้างบัญชีสำเร็จ กรุณาเข้าสู่ระบบ",
    },
    annual: {
      loading: "กำลังโหลดข้อมูลรายปี...",
      summaryFor: (year) => `สรุปปี ${year}`,
      totalExpense: "รายจ่ายรวม",
      monthlyOverview: "ภาพรวมรายเดือน",
      topExpenses: "5 รายจ่ายสูงสุด",
      noExpenses: "ยังไม่มีรายจ่ายที่บันทึกไว้",
    },
    wallet: {
      title: "กระเป๋า",
      income: "รายรับ",
      expense: "รายจ่าย",
      pending: "รอจ่าย",
      netBalance: "คงเหลือ",
      perPerson: "แยกตามบุคคล",
      groupTotal: "รวมทั้งกลุ่ม",
      allMembers: "สมาชิกทั้งหมด",
      paid: "จ่ายแล้ว",
      allMembersFilter: "สมาชิกทั้งหมด",
    },
    theme: {
      light: "เปลี่ยนเป็นโหมดสว่าง",
      dark: "เปลี่ยนเป็นโหมดมืด",
    },
    months: [
      "มกราคม", "กุมภาพันธ์", "มีนาคม", "เมษายน", "พฤษภาคม", "มิถุนายน",
      "กรกฎาคม", "สิงหาคม", "กันยายน", "ตุลาคม", "พฤศจิกายน", "ธันวาคม",
    ],
  },
};
