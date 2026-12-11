const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const ts = require('typescript');

const fakeBytes = Buffer.from([0xff, 0xd8, 0xff, 0xe0, 0x01, 0xff, 0xd9]);
const baseEnv = {
  BACKEND_URL: 'https://backend.test',
  TELEGRAM_BOT_TOKEN: 'test-token',
  TELEGRAM_BOT_SECRET: 'test-secret',
  GEMINI_API_KEY: 'test-gemini',
  TELEGRAM_BOT_USERNAME: 'myexpense_bot',
};
const photo = [
  { file_id: 'small', width: 10, height: 10, file_unique_id: 's' },
  { file_id: 'stmt-img', width: 100, height: 100, file_unique_id: 'l' },
];

function createWorkerHarness({ onFetch, envOverrides } = {}) {
  const calls = [];
  const fetch = async (input, options = {}) => {
    const url = String(input);
    const body = options.body ? JSON.parse(options.body) : undefined;
    calls.push({ url, method: options.method || 'GET', body });
    if (onFetch) {
      const custom = await onFetch(url, { ...options, body, calls });
      if (custom) return custom;
    }
    return Response.json({ ok: true, result: { message_id: 400 } });
  };

  const source = fs.readFileSync(require('node:path').join(__dirname, '../src/index.ts'), 'utf8');
  const compiled = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  const sandbox = { exports: {}, fetch, Request, Response, URL, Uint8Array, btoa, console, Promise };
  vm.runInNewContext(compiled, sandbox);

  const env = { ...baseEnv, ...(envOverrides || {}) };
  const dispatch = async (update) =>
    sandbox.exports.default.fetch(
      new Request('https://worker.test', {
        method: 'POST',
        body: JSON.stringify(update),
        headers: { 'Content-Type': 'application/json' },
      }),
      env
    );
  const requestPath = async (path) =>
    sandbox.exports.default.fetch(new Request(`https://worker.test${path}`, { method: 'GET' }), env);

  return { calls, dispatch, requestPath };
}

test('Credit statement screenshot matches credit card and stages update_credit_account confirmation', async () => {
  const mcpCalls = [];
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('/getFile?')) return Response.json({ ok: true, result: { file_path: 'photos/stmt.jpg' } });
      if (url.includes('/file/bot')) return new Response(fakeBytes, { headers: { 'Content-Type': 'image/jpeg' } });
      if (url.includes('generativelanguage.googleapis.com')) {
        return Response.json({
          candidates: [
            {
              content: {
                parts: [
                  {
                    text: JSON.stringify({
                      imageType: 'CREDIT_STATEMENT',
                      amount: 14200,
                      category: 'Other',
                      description: 'UOB TMRW Statement',
                      cardName: 'UOB TMRW',
                      bankName: 'UOB',
                      statementDate: '2026-12-01',
                      statementBalance: 14200,
                      statementMinimumDue: 710,
                      statementDueDate: '2026-12-20',
                      currentBalance: 14200,
                    }),
                  },
                ],
              },
            },
          ],
        });
      }
      if (url.endsWith('/mcp')) {
        const name = body.params?.name;
        const args = body.params?.arguments;
        mcpCalls.push({ name, args });
        if (name === 'list_credit_accounts') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              structuredContent: {
                accounts: [{ id: 'acc-uob', name: 'UOB TMRW', bank: 'UOB', currentBalance: 10000 }],
              },
            },
          });
        }
        if (name === 'stage_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: { structuredContent: { id: 'stmt-act-1', status: 'PENDING' } },
          });
        }
        if (name === 'execute_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: { structuredContent: { actionId: 'stmt-act-1', status: 'CONFIRMED', previewText: 'อัพเดทยอดบัตร UOB TMRW' } },
          });
        }
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 100,
    message: {
      message_id: 101,
      chat: { id: 777, type: 'private' },
      from: { id: 10, first_name: 'Alice' },
      date: 1,
      photo,
    },
  });

  const stageCall = mcpCalls.find((c) => c.name === 'stage_pending_action');
  assert.ok(stageCall, 'should stage update_credit_account');
  assert.equal(stageCall.args.toolName, 'update_credit_account');
  assert.equal(stageCall.args.payload.accountId, 'acc-uob');
  assert.equal(stageCall.args.payload.statementBalance, 14200);
  assert.equal(stageCall.args.payload.statementMinimumDue, 710);

  const sent = harness.calls.find((c) => c.url.endsWith('/sendMessage') && c.body.reply_markup?.inline_keyboard);
  assert.ok(sent, 'should send confirmation button');
  assert.ok(sent.body.reply_markup.inline_keyboard.flat().some((b) => b.callback_data === 'act:ok:stmt-act-1'));

  await harness.dispatch({
    update_id: 101,
    callback_query: {
      id: 'cb-stmt',
      from: { id: 10, first_name: 'Alice' },
      data: 'act:ok:stmt-act-1',
      message: { message_id: 400, chat: { id: 777, type: 'private' }, date: 1 },
    },
  });
  assert.ok(mcpCalls.some((c) => c.name === 'execute_pending_action' && c.args.actionId === 'stmt-act-1'));
});

test('DM voice note transcribes audio via Gemini and runs MCP conversational agent', async () => {
  let geminiCalls = 0;
  const mcpCalls = [];
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('/getFile?')) return Response.json({ ok: true, result: { file_path: 'voice/msg.oga' } });
      if (url.includes('/file/bot')) return new Response(fakeBytes, { headers: { 'Content-Type': 'audio/ogg' } });
      if (url.includes('/api/telegram/chat-memory')) {
        return Response.json({ activeGroupName: 'Personal', memory: { messages: [] } });
      }
      if (url.includes('generativelanguage.googleapis.com')) {
        geminiCalls++;
        if (geminiCalls === 1) {
          return Response.json({
            candidates: [{ content: { parts: [{ text: 'เช็คยอดบัตรเครดิตที่ใกล้ครบกำหนดหน่อย' }] } }],
          });
        }
        if (geminiCalls === 2) {
          return Response.json({
            candidates: [
              {
                content: {
                  role: 'model',
                  parts: [{ functionCall: { name: 'get_upcoming_dues_digest', args: { daysAhead: 3 } } }],
                },
              },
            ],
          });
        }
        return Response.json({
          candidates: [
            {
              content: {
                role: 'model',
                parts: [{ text: 'มีบัตร UOB TMRW ครบกำหนดใน 2 วัน ยอด ฿710 ครับ' }],
              },
            },
          ],
        });
      }
      if (url.endsWith('/mcp')) {
        mcpCalls.push(body.params?.name);
        return Response.json({
          jsonrpc: '2.0',
          id: 1,
          result: { structuredContent: { upcomingCreditDues: [{ name: 'UOB TMRW', amount: 710, daysUntil: 2 }] } },
        });
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 200,
    message: {
      message_id: 201,
      chat: { id: 888, type: 'private' },
      from: { id: 10, first_name: 'Alice' },
      date: 1,
      voice: { file_id: 'voice-1', duration: 3, mime_type: 'audio/ogg' },
    },
  });

  assert.ok(mcpCalls.includes('get_upcoming_dues_digest'), 'voice transcript should invoke MCP digest tool');
  const replyMsgs = harness.calls.filter((c) => c.url.endsWith('/sendMessage')).map((c) => c.body.text);
  assert.ok(replyMsgs.some((t) => t.includes('ได้ยินว่า')));
  assert.ok(replyMsgs.some((t) => t.includes('UOB TMRW')));
});

test('/cron/daily-digest endpoint forwards to backend daily digest cron', async () => {
  const harness = createWorkerHarness({
    onFetch: (url) => {
      if (url.endsWith('/api/telegram/cron/daily-digest')) {
        return Response.json({ groupsChecked: 1, alertsSent: 1 });
      }
      return null;
    },
  });

  const res = await harness.requestPath('/cron/daily-digest');
  assert.equal(res.status, 200);
  const data = await res.json();
  assert.equal(data.alertsSent, 1);
  assert.ok(harness.calls.some((c) => c.url.endsWith('/api/telegram/cron/daily-digest')));
});

test('Slip confirmation falls back on Markdown parse error and preserves telegramChatId, slipRefNo, and actslip receipt', async () => {
  const mcpCalls = [];
  let rejectMarkdownOnce = true;
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('/getFile?')) return Response.json({ ok: true, result: { file_path: 'photos/combo.jpg' } });
      if (url.includes('/file/bot')) return new Response(fakeBytes, { headers: { 'Content-Type': 'image/jpeg' } });
      if (url.includes('generativelanguage.googleapis.com')) {
        return Response.json({
          candidates: [
            {
              content: {
                parts: [
                  {
                    text: JSON.stringify({
                      amount: 1000,
                      category: 'Utilities',
                      description: 'Shop_With_Underscore',
                      recipientName: 'Vendor_Name_Special',
                      refNo: 'REF-NEW-777',
                    }),
                  },
                ],
              },
            },
          ],
        });
      }
      if (url.endsWith('/sendMessage') && body.parse_mode === 'Markdown' && body.reply_markup?.inline_keyboard && rejectMarkdownOnce) {
        rejectMarkdownOnce = false;
        return Response.json({ ok: false, error_code: 400, description: "Bad Request: can't parse entities" });
      }
      if (url.endsWith('/mcp')) {
        const name = body.params?.name;
        const args = body.params?.arguments;
        mcpCalls.push({ name, args });
        if (name === 'match_slip_candidates') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              structuredContent: {
                isDuplicateSlip: false,
                candidates: [],
                multiBillCandidates: [
                  {
                    transactionIds: ['tx-w', 'tx-i'],
                    descriptions: ['Water', 'Internet'],
                    combinedAmount: 1000,
                    amountDiff: 0,
                    score: 85,
                    reason: 'ยอดรวม 2 บิล 1000',
                  },
                ],
              },
            },
          });
        }
        if (name === 'stage_pending_action') {
          return Response.json({ jsonrpc: '2.0', id: 1, result: { structuredContent: { id: 'combo-1' } } });
        }
        if (name === 'execute_pending_action') {
          return Response.json({ jsonrpc: '2.0', id: 1, result: { structuredContent: { previewText: 'Paid 2 bills' } } });
        }
      }
      if (url.endsWith('/api/telegram/transactions') || url.endsWith('/api/telegram/pay-bill')) {
        return Response.json({ id: 'saved-1', amount: 1000, paidAmount: 1000 });
      }
      return null;
    },
  });

  const original = {
    message_id: 301,
    chat: { id: -555, type: 'group' },
    from: { id: 22, first_name: 'Bob' },
    date: 1,
    photo,
  };
  await harness.dispatch({ update_id: 300, message: original });

  // Markdown fallback sent the inline keyboard without parse_mode on retry
  const fallbackSend = harness.calls.find(
    (c) => c.url.endsWith('/sendMessage') && !c.body.parse_mode && c.body.reply_markup?.inline_keyboard
  );
  assert.ok(fallbackSend, 'should retry sendMessage without parse_mode when Markdown fails');
  const buttons = fallbackSend.body.reply_markup.inline_keyboard.flat();
  assert.ok(buttons.some((b) => b.callback_data === 'actslip:ok:combo-1'));

  // Clicking combo button passes receiptImage to execute_pending_action
  await harness.dispatch({
    update_id: 301,
    callback_query: {
      id: 'cb-combo',
      from: original.from,
      data: 'actslip:ok:combo-1',
      message: { message_id: 400, chat: original.chat, date: 1, text: fallbackSend.body.text, reply_to_message: original },
    },
  });
  const execCombo = mcpCalls.find((c) => c.name === 'execute_pending_action');
  assert.ok(execCombo);
  assert.equal(execCombo.args.actionId, 'combo-1');
  assert.ok(execCombo.args.receiptImage.startsWith('data:image/jpeg;base64,'));

  // Clicking new: passes slipRefNo, and pay: passes telegramChatId
  await harness.dispatch({
    update_id: 302,
    callback_query: {
      id: 'cb-new',
      from: original.from,
      data: 'new:1000:2',
      message: { message_id: 400, chat: original.chat, date: 1, text: fallbackSend.body.text, reply_to_message: original },
    },
  });
  const newTxCall = harness.calls.find((c) => c.url.endsWith('/api/telegram/transactions'));
  assert.equal(newTxCall.body.slipRefNo, 'REF-NEW-777');

  await harness.dispatch({
    update_id: 303,
    callback_query: {
      id: 'cb-pay',
      from: original.from,
      data: 'pay:tx-w',
      message: { message_id: 400, chat: original.chat, date: 1, text: fallbackSend.body.text, reply_to_message: original },
    },
  });
  const payCall = harness.calls.find((c) => c.url.endsWith('/api/telegram/pay-bill'));
  assert.equal(payCall.body.telegramChatId, '-555');
});

test('Gemini 3.x slip parsing uses 3.x model chain, omits temperature, falls back on 503, and ignores thought parts', async () => {
  const geminiRequests = [];
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('/getFile?')) return Response.json({ ok: true, result: { file_path: 'photos/slip3.jpg' } });
      if (url.includes('/file/bot')) return new Response(fakeBytes, { headers: { 'Content-Type': 'image/jpeg' } });
      if (url.includes('generativelanguage.googleapis.com')) {
        geminiRequests.push({ url, body });
        if (geminiRequests.length === 1) {
          return Response.json({ error: { message: 'Model overloaded' } }, { status: 503 });
        }
        return Response.json({
          candidates: [
            {
              content: {
                parts: [
                  { thought: true, text: 'Analyzing Thai slip...' },
                  {
                    text: JSON.stringify({
                      imageType: 'TRANSFER_SLIP',
                      amount: 320,
                      description: 'KBank Coffee',
                      category: 'Food & Dining',
                    }),
                  },
                ],
              },
            },
          ],
        });
      }
      if (url.endsWith('/mcp') && body.params?.name === 'match_slip_candidates') {
        return Response.json({
          jsonrpc: '2.0',
          id: 1,
          result: { structuredContent: { isDuplicateSlip: false, candidates: [], multiBillCandidates: [] } },
        });
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 400,
    message: {
      message_id: 401,
      chat: { id: -777, type: 'group' },
      from: { id: 33, first_name: 'Mint' },
      date: 1,
      photo,
    },
  });

  assert.equal(geminiRequests.length, 2, 'should fall back from 503 to next Gemini 3.x model');
  assert.ok(geminiRequests[0].url.includes('/models/gemini-3.5-flash-lite:generateContent'));
  assert.ok(!/gemini-2\.[05]/.test(geminiRequests[0].url), 'must not call deprecated gemini-2.x models');
  assert.ok(geminiRequests[1].url.includes('/models/gemini-flash-lite-latest:generateContent'));
  assert.equal(geminiRequests[0].body.generationConfig?.temperature, undefined);
  assert.equal(geminiRequests[0].body.generationConfig?.responseMimeType, 'application/json');

  const confirmation = harness.calls.find(
    (c) => c.url.endsWith('/sendMessage') && c.body.reply_markup?.inline_keyboard
  );
  assert.ok(confirmation, 'slip confirmation message should be sent');
  assert.ok(confirmation.body.text.includes('320'), 'parsed amount should appear in confirmation');
  assert.ok(!confirmation.body.text.includes('Analyzing Thai slip'), 'thought part must not leak');
});

test('Gemini 3.x multi-turn agent respects GEMINI_MODEL override, preserves thoughtSignature, and strips thought text', async () => {
  const geminiRequests = [];
  const harness = createWorkerHarness({
    envOverrides: { GEMINI_MODEL: 'gemini-custom-test' },
    onFetch: (url, { body }) => {
      if (url.includes('generativelanguage.googleapis.com')) {
        geminiRequests.push({ url, body });
        if (geminiRequests.length === 1) {
          return Response.json({
            candidates: [
              {
                content: {
                  parts: [
                    { thought: true, text: 'Internal reasoning' },
                    {
                      functionCall: { name: 'list_my_groups', args: {} },
                      thoughtSignature: 'sig-xyz-123',
                    },
                  ],
                },
              },
            ],
          });
        }
        return Response.json({
          candidates: [
            {
              content: {
                parts: [
                  { thought: true, text: 'Drafting reply...' },
                  { text: 'ตอนนี้ใช้กลุ่ม Family Group ครับ' },
                ],
              },
            },
          ],
        });
      }
      if (url.endsWith('/mcp') && body.params?.name === 'list_my_groups') {
        return Response.json({
          jsonrpc: '2.0',
          id: 1,
          result: { structuredContent: { activeGroupName: 'Family Group', groups: [] } },
        });
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 410,
    message: {
      message_id: 411,
      chat: { id: 888, type: 'private' },
      from: { id: 101, first_name: 'Alice' },
      date: 1,
      text: 'ตอนนี้ใช้กลุ่มไหนอยู่',
    },
  });

  assert.equal(geminiRequests.length, 2, 'should complete 2 Gemini turns around function call');
  assert.ok(geminiRequests[0].url.includes('/models/gemini-custom-test:generateContent'));
  assert.equal(geminiRequests[0].body.generationConfig?.temperature, undefined);

  const turn2Contents = geminiRequests[1].body.contents;
  const modelTurn = turn2Contents.find((c) => c.role === 'model');
  assert.ok(modelTurn, 'turn 2 must include replayed model turn');
  const fcPart = modelTurn.parts.find((p) => p.functionCall);
  assert.ok(fcPart, 'replayed model turn must include functionCall part');
  assert.equal(fcPart.thoughtSignature, 'sig-xyz-123', 'must preserve thoughtSignature verbatim');

  const finalSend = harness.calls.find(
    (c) => c.url.endsWith('/sendMessage') && c.body.text?.includes('Family Group')
  );
  assert.ok(finalSend, 'should send final Thai reply');
  assert.equal(finalSend.body.text, 'ตอนนี้ใช้กลุ่ม Family Group ครับ');
  assert.ok(!finalSend.body.text.includes('Drafting reply'));
  assert.ok(!finalSend.body.text.includes('Internal reasoning'));
});

test('Hybrid missing-receipt batch update prompts voluntary act:ok:nr button and sends allowWithoutReceipt on click', async () => {
  const mcpCalls = [];
  let geminiTurn = 0;
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('generativelanguage.googleapis.com')) {
        geminiTurn++;
        if (geminiTurn === 1) {
          return Response.json({
            candidates: [
              {
                content: {
                  parts: [
                    {
                      functionCall: {
                        name: 'batch_update_transactions',
                        args: {
                          month: 5,
                          year: 2026,
                          allowWithoutReceipt: true,
                          updates: [{ matchDescription: 'MSX', status: 'PAID' }],
                        },
                      },
                    },
                  ],
                },
              },
            ],
          });
        }
        return Response.json({
          candidates: [
            {
              content: {
                parts: [
                  {
                    text: 'รายการ "MSX" ยังไม่มีรูปสลิปแนบครับ สามารถส่งรูปสลิปเข้ามา หรือกดปุ่มด้านล่างเพื่อยืนยันจ่ายแล้วแบบไม่แนบสลิปได้ครับ',
                  },
                ],
              },
            },
          ],
        });
      }
      if (url.endsWith('/mcp')) {
        const name = body.params?.name;
        const args = body.params?.arguments || {};
        mcpCalls.push({ name, args });
        if (name === 'batch_update_transactions') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              structuredContent: {
                dryRun: true,
                month: 5,
                year: 2026,
                updatedCount: 1,
                missingReceiptCount: 1,
                missingReceiptItems: ['MSX'],
                changes: [
                  {
                    transactionId: 'tx-msx',
                    description: 'MSX',
                    oldAmount: 5000,
                    newAmount: 5000,
                    newStatus: 'PAID',
                    missingReceipt: true,
                  },
                ],
              },
            },
          });
        }
        if (name === 'stage_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: { structuredContent: { id: 'act-nr-1', status: 'PENDING' } },
          });
        }
        if (name === 'execute_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              structuredContent: {
                actionId: 'act-nr-1',
                status: 'CONFIRMED',
                previewText: 'แก้ไข/ลบ 1 รายการ (รอบ 2026-05)',
              },
            },
          });
        }
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 500,
    message: {
      message_id: 501,
      chat: { id: 999, type: 'private' },
      from: { id: 101, first_name: 'Alice' },
      date: 1,
      text: 'อัพเดทรายการเดือน5ที่รอจ่ายเป็นจ่ายแล้ว',
    },
  });

  const batchPreviewCall = mcpCalls.find((c) => c.name === 'batch_update_transactions');
  assert.ok(batchPreviewCall, 'should call batch_update_transactions preview');
  assert.equal(batchPreviewCall.args.dryRun, true);
  assert.equal(batchPreviewCall.args.allowWithoutReceipt, undefined, 'must strip allowWithoutReceipt from LLM args');

  const stageCall = mcpCalls.find((c) => c.name === 'stage_pending_action');
  assert.ok(stageCall, 'should stage pending action');
  assert.equal(stageCall.args.payload.allowWithoutReceipt, undefined, 'staged payload must never auto-enable allowWithoutReceipt');

  const promptMsg = harness.calls.find(
    (c) => c.url.endsWith('/sendMessage') && c.body.reply_markup?.inline_keyboard
  );
  assert.ok(promptMsg, 'should send inline keyboard');
  const buttons = promptMsg.body.reply_markup.inline_keyboard.flat();
  const nrBtn = buttons.find((b) => b.callback_data === 'act:ok:nr:act-nr-1');
  assert.ok(nrBtn, 'should render act:ok:nr button for missing receipt action');
  assert.ok(nrBtn.text.includes('ไม่แนบสลิป'));
  assert.ok(buttons.some((b) => b.callback_data === 'act:no:act-nr-1'));

  await harness.dispatch({
    update_id: 501,
    callback_query: {
      id: 'cb-nr',
      from: { id: 101, first_name: 'Alice' },
      data: 'act:ok:nr:act-nr-1',
      message: { message_id: 400, chat: { id: 999, type: 'private' }, date: 1 },
    },
  });

  const execCall = mcpCalls.find((c) => c.name === 'execute_pending_action');
  assert.ok(execCall, 'should call execute_pending_action on act:ok:nr click');
  assert.equal(execCall.args.actionId, 'act-nr-1');
  assert.equal(execCall.args.allowWithoutReceipt, true);

  const editedSuccess = harness.calls.find(
    (c) => c.url.endsWith('/editMessageText') && c.body.text?.includes('บันทึกจ่ายแล้วแบบไม่แนบสลิป')
  );
  assert.ok(editedSuccess, 'should confirm voluntary no-receipt execution in Thai');
});

test('Thai error translator localizes receipt-required, expired action, and permission errors into natural Thai', async () => {
  const cases = [
    {
      raw: 'failed to update "MSX": receipt image is required to set expense status to PAID',
      expectSubstr: 'รายการ "MSX": ยังไม่มีรูปสลิปแนบ',
      forbidSubstr: 'receipt image is required',
    },
    {
      raw: 'pending action has expired; please issue the command again',
      expectSubstr: 'หมดอายุแล้ว',
      forbidSubstr: 'pending action has expired',
    },
    {
      raw: 'forbidden: role OWNER required for delete_credit_account',
      expectSubstr: 'เจ้าของกลุ่ม (OWNER)',
      forbidSubstr: 'forbidden: role OWNER',
    },
  ];

  for (let i = 0; i < cases.length; i++) {
    const tc = cases[i];
    const harness = createWorkerHarness({
      onFetch: (url, { body }) => {
        if (url.endsWith('/mcp') && body.params?.name === 'execute_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              isError: true,
              content: [{ type: 'text', text: tc.raw }],
            },
          });
        }
        return null;
      },
    });

    await harness.dispatch({
      update_id: 600 + i,
      callback_query: {
        id: `cb-err-${i}`,
        from: { id: 101, first_name: 'Alice' },
        data: `act:ok:act-err-${i}`,
        message: { message_id: 400 + i, chat: { id: 999, type: 'private' }, date: 1 },
      },
    });

    const editCall = harness.calls.find((c) => c.url.endsWith('/editMessageText'));
    assert.ok(editCall, `expected editMessageText for case ${i}`);
    assert.ok(editCall.body.text.includes(tc.expectSubstr), `expected Thai error "${tc.expectSubstr}", got: ${editCall.body.text}`);
    assert.ok(!editCall.body.text.includes(tc.forbidSubstr), `raw English leaked: ${editCall.body.text}`);
  }
});
