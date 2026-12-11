const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const ts = require('typescript');

const image = Buffer.from([0xff, 0xd8, 0xff, 0xe0, 0x01, 0xff, 0xd9]);
const baseEnv = {
  BACKEND_URL: 'https://backend.test',
  TELEGRAM_BOT_TOKEN: 'test-token',
  TELEGRAM_BOT_SECRET: 'test-secret',
  GEMINI_API_KEY: 'test-gemini',
  TELEGRAM_BOT_USERNAME: 'myexpense_bot',
};
const photo = [
  { file_id: 'small', width: 10, height: 10, file_unique_id: 's' },
  { file_id: 'original-slip', width: 100, height: 100, file_unique_id: 'l' },
];

function createWorkerHarness({ envOverrides = {}, onFetch } = {}) {
  const calls = [];
  const fetch = async (input, options = {}) => {
    const url = String(input);
    const body = options.body ? JSON.parse(options.body) : undefined;
    calls.push({ url, method: options.method || 'GET', headers: options.headers || {}, body });
    if (onFetch) {
      const custom = await onFetch(url, { ...options, body, calls });
      if (custom) return custom;
    }
    return Response.json({ ok: true, result: { message_id: 300 } });
  };

  const source = fs.readFileSync(require('node:path').join(__dirname, '../src/index.ts'), 'utf8');
  const compiled = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  const sandbox = { exports: {}, fetch, Request, Response, URL, Uint8Array, btoa, console };
  vm.runInNewContext(compiled, sandbox);

  const env = { ...baseEnv, ...envOverrides };
  const dispatch = async (update) =>
    sandbox.exports.default.fetch(
      new Request('https://worker.test', {
        method: 'POST',
        body: JSON.stringify(update),
        headers: { 'Content-Type': 'application/json' },
      }),
      env
    );

  return { calls, dispatch };
}

test('Smart slip match via /mcp renders payadj button for close amount and sends adjustAmountToPaid on click', async () => {
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('/getFile?')) return Response.json({ ok: true, result: { file_path: 'photos/slip.jpg' } });
      if (url.includes('/file/bot')) return new Response(image, { headers: { 'Content-Type': 'image/jpeg' } });
      if (url.includes('generativelanguage.googleapis.com')) {
        return Response.json({
          candidates: [
            {
              content: {
                parts: [
                  {
                    text: JSON.stringify({
                      amount: 1542,
                      category: 'Utilities',
                      description: 'การไฟฟ้านครหลวง',
                      recipientName: 'การไฟฟ้านครหลวง',
                      recipientBank: 'MEA',
                      refNo: 'REF-888',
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
          result: {
            isError: false,
            structuredContent: {
              isDuplicateSlip: false,
              candidates: [
                {
                  transactionId: 'tx-elec',
                  description: 'ค่าไฟ',
                  category: 'Utilities',
                  amount: 1500,
                  remainingAmount: 1500,
                  score: 82,
                  confidence: 'HIGH',
                  amountDiff: 42,
                  reasons: ['ยอดใกล้เคียงมาก (ต่าง ฿42.00)'],
                },
              ],
            },
          },
        });
      }
      if (url.endsWith('/api/telegram/pay-bill')) {
        return Response.json({ id: 'tx-elec', description: 'ค่าไฟ', amount: 1542, paidAmount: 1542 });
      }
      return null;
    },
  });

  const original = {
    message_id: 55,
    chat: { id: -999, type: 'group' },
    from: { id: 101, first_name: 'Alice' },
    date: 1,
    photo,
  };
  await harness.dispatch({ update_id: 1, message: original });

  const sent = harness.calls.find((c) => c.url.endsWith('/sendMessage') && c.body.reply_markup?.inline_keyboard);
  assert.ok(sent, 'should send inline keyboard');
  const buttons = sent.body.reply_markup.inline_keyboard.flat();
  const adjBtn = buttons.find((b) => b.callback_data === 'payadj:tx-elec:1542');
  assert.ok(adjBtn, 'should include payadj button for non-exact match');

  await harness.dispatch({
    update_id: 2,
    callback_query: {
      id: 'cb-1',
      from: original.from,
      data: 'payadj:tx-elec:1542',
      message: {
        message_id: 300,
        chat: original.chat,
        date: 1,
        text: sent.body.text,
        reply_to_message: original,
      },
    },
  });

  const payCall = harness.calls.find((c) => c.url.endsWith('/api/telegram/pay-bill'));
  assert.ok(payCall, 'should invoke /api/telegram/pay-bill');
  assert.equal(payCall.body.adjustAmountToPaid, true);
  assert.equal(payCall.body.paidAmount, 1542);
  assert.equal(payCall.body.payeeName, 'การไฟฟ้านครหลวง');
  assert.equal(payCall.body.slipRefNo, 'REF-888');
  assert.ok(payCall.body.receiptImage.startsWith('data:image/jpeg;base64,'));
});

test('DM conversational agent enforces dryRun=true, stages Tier-2 action, and executes on confirmation', async () => {
  let geminiTurn = 0;
  const mcpToolCalls = [];
  const harness = createWorkerHarness({
    onFetch: (url, { body }) => {
      if (url.includes('/api/telegram/chat-memory')) {
        return Response.json({ activeGroupName: 'Family', memory: { messages: [] } });
      }
      if (url.includes('generativelanguage.googleapis.com')) {
        geminiTurn++;
        if (geminiTurn === 1) {
          return Response.json({
            candidates: [
              {
                content: {
                  role: 'model',
                  parts: [
                    {
                      functionCall: {
                        name: 'batch_update_transactions',
                        args: {
                          month: 12,
                          year: 2026,
                          dryRun: false, // LLM tries to skip dryRun; Worker MUST override!
                          updates: [{ matchDescription: 'ค่าไฟ', amount: 1820 }],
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
                role: 'model',
                parts: [{ text: 'เตรียมแก้ค่าไฟเป็น ฿1,820 แล้ว กดยืนยันด้านล่างได้เลยครับ' }],
              },
            },
          ],
        });
      }
      if (url.endsWith('/mcp')) {
        const name = body.params?.name;
        const args = body.params?.arguments;
        mcpToolCalls.push({ name, args });
        if (name === 'batch_update_transactions') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              structuredContent: {
                dryRun: true,
                month: 12,
                year: 2026,
                updatedCount: 1,
                deletedCount: 0,
                changes: [{ description: 'ค่าไฟ', action: 'UPDATE', oldAmount: 1500, newAmount: 1820 }],
              },
            },
          });
        }
        if (name === 'stage_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: { structuredContent: { id: 'act-1234', status: 'PENDING' } },
          });
        }
        if (name === 'execute_pending_action') {
          return Response.json({
            jsonrpc: '2.0',
            id: 1,
            result: {
              structuredContent: {
                actionId: 'act-1234',
                status: 'CONFIRMED',
                previewText: 'แก้ไขค่าไฟเป็น ฿1,820',
              },
            },
          });
        }
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 10,
    message: {
      message_id: 77,
      chat: { id: 555, type: 'private' },
      from: { id: 101, first_name: 'Alice' },
      date: 1,
      text: 'แก้ค่าไฟเดือนนี้เป็น 1820',
    },
  });

  const batchCall = mcpToolCalls.find((c) => c.name === 'batch_update_transactions');
  assert.ok(batchCall, 'should call batch_update_transactions');
  assert.equal(batchCall.args.dryRun, true, 'Worker MUST force dryRun=true in LLM loop');

  const stageCall = mcpToolCalls.find((c) => c.name === 'stage_pending_action');
  assert.ok(stageCall, 'should stage pending action');
  assert.equal(stageCall.args.payload.dryRun, false);

  const replyMsg = harness.calls.find(
    (c) => c.url.endsWith('/sendMessage') && c.body.reply_markup?.inline_keyboard
  );
  assert.ok(replyMsg, 'should attach confirm/cancel buttons');
  const confirmBtn = replyMsg.body.reply_markup.inline_keyboard.flat().find((b) => b.callback_data === 'act:ok:act-1234');
  assert.ok(confirmBtn);

  await harness.dispatch({
    update_id: 11,
    callback_query: {
      id: 'cb-confirm',
      from: { id: 101, first_name: 'Alice' },
      data: 'act:ok:act-1234',
      message: { message_id: 300, chat: { id: 555, type: 'private' }, date: 1 },
    },
  });

  const execCall = mcpToolCalls.find((c) => c.name === 'execute_pending_action');
  assert.ok(execCall, 'clicking confirm should call execute_pending_action');
  assert.equal(execCall.args.actionId, 'act-1234');
});

test('Group chat ignores casual chatter but responds to /ai command', async () => {
  let llmCalls = 0;
  const harness = createWorkerHarness({
    onFetch: (url) => {
      if (url.includes('generativelanguage.googleapis.com')) {
        llmCalls++;
        return Response.json({
          candidates: [{ content: { role: 'model', parts: [{ text: 'สรุปเดือนนี้เรียบร้อยครับ' }] } }],
        });
      }
      return null;
    },
  });

  await harness.dispatch({
    update_id: 20,
    message: {
      message_id: 80,
      chat: { id: -999, type: 'group' },
      from: { id: 101, first_name: 'Alice' },
      date: 1,
      text: 'เย็นนี้กินอะไรกันดี',
    },
  });
  assert.equal(llmCalls, 0, 'casual group chatter must not trigger AI');

  await harness.dispatch({
    update_id: 21,
    message: {
      message_id: 81,
      chat: { id: -999, type: 'group' },
      from: { id: 101, first_name: 'Alice' },
      date: 1,
      text: '/ai เดือนนี้ใช้ไปเท่าไหร่แล้ว',
    },
  });
  assert.equal(llmCalls, 1, '/ai in group should trigger AI');
});

test('DeepSeek API fallback works when Gemini fails and DEEPSEEK_API_KEY is set', async () => {
  let deepseekTurn = 0;
  const harness = createWorkerHarness({
    envOverrides: { DEEPSEEK_API_KEY: 'sk-deepseek-test', LLM_PROVIDER: 'auto' },
    onFetch: (url, { body }) => {
      if (url.includes('generativelanguage.googleapis.com')) {
        return Response.json({ error: { message: 'Quota exceeded' } }, { status: 429 });
      }
      if (url.includes('api.deepseek.com/chat/completions')) {
        deepseekTurn++;
        if (deepseekTurn === 1) {
          return Response.json({
            choices: [
              {
                message: {
                  role: 'assistant',
                  tool_calls: [
                    {
                      id: 'call_1',
                      type: 'function',
                      function: { name: 'list_my_groups', arguments: '{}' },
                    },
                  ],
                },
              },
            ],
          });
        }
        return Response.json({
          choices: [{ message: { role: 'assistant', content: 'ตอนนี้คุณอยู่ในกลุ่ม Family Group ครับ' } }],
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
    update_id: 30,
    message: {
      message_id: 90,
      chat: { id: 555, type: 'private' },
      from: { id: 101, first_name: 'Alice' },
      date: 1,
      text: 'ตอนนี้ใช้กลุ่มไหนอยู่',
    },
  });

  const finalMsg = harness.calls.filter((c) => c.url.endsWith('/sendMessage')).pop();
  assert.ok(finalMsg.body.text.includes('Family Group'));
});
