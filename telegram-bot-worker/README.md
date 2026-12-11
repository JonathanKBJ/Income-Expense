# Telegram Bot & Slip AI Parser (Cloudflare Worker)

Cloudflare Worker สำหรับทำหน้าที่เป็น Gateway เชื่อมระหว่าง **Telegram Group Chat** กับ **Expense Tracker Web Backend** พร้อมระบบ **Gemini 3.5 Flash-Lite Multimodal Vision** สแกนสลิปโอนเงินธนาคารไทยอัตโนมัติ

---

## 🚀 ฟีเจอร์หลัก

1. **เชื่อมต่อบัญชีแบบ One-Time Key (`/link TG-XXXXXX`)**
   - สมาชิกกดรับรหัสเชื่อมต่อจากหน้าเว็บ (เมนู Group)
   - นำรหัสมาส่งในกลุ่ม Telegram บอทจะผูกบัญชีผู้ใช้และกลุ่มพร้อมกันในครั้งเดียว
2. **สแกนสลิปโอนเงินอัจฉริยะ (Smart Slip Matching)**
   - สมาชิกส่งรูปสลิปในกลุ่ม Telegram
   - AI (Gemini 3.5 Flash-Lite พร้อม fallback ตระกูล Gemini 3.x) สกัดยอดเงิน, หมวดหมู่, และรายละเอียด
   - ตรวจสอบกับรายการบิลที่ค้างชำระ (`status = 'PENDING'`) ในกลุ่ม
   - แสดงปุ่ม **Inline Keyboard** ให้กดเลือกระหว่าง:
     - `[ ✅ ตัดจ่ายบิลค้างชำระ ]`
     - `[ ➕ บันทึกเป็นรายจ่ายใหม่ ]`
     - `[ ❌ ยกเลิก ]`
   - ข้อความยืนยันตอบกลับรูปสลิปต้นทาง เมื่อกดยืนยันจะดาวน์โหลดรูปและส่ง `receiptImage` แบบ `data:image/jpeg;base64,...` ให้ Backend บันทึกในรายการ ทั้งการตัดจ่ายบิลเดิมและการสร้างรายจ่ายใหม่ เว็บจึงเปิดดูรูปอ้างอิงได้ผ่านปุ่มดูสลิปเดิม
   - ถ้าไม่พบรูปต้นทางหรือดาวน์โหลดไม่ได้ จะไม่บันทึกการจ่ายและแจ้งให้ส่งสลิปใหม่ ปุ่มยืนยันเก่าที่ไม่ได้อ้างกลับรูปต้องส่งสลิปใหม่เช่นกัน
   - ไม่เก็บ URL ดาวน์โหลดของ Telegram ที่มี bot token และไม่เพิ่ม KV หรือที่เก็บไฟล์ใหม่ รายการเก่าที่ไม่มีรูปจะไม่ถูกเติมย้อนหลังอัตโนมัติ
3. **แจ้งเตือนจากเว็บและแจ้งเตือนครบกำหนดรายวันอัตโนมัติ**
   - เมื่อมีสมาชิกบันทึกรายการผ่านหน้าเว็บ Backend จะยิงแจ้งเตือนเข้าแชทกลุ่ม Telegram ทันที
   - Cron 08:00 น. แจ้งเตือนงวดผ่อนบัตร + บิล/บัตรเครดิต/สินเชื่อที่ครบกำหนดใน 3 วัน, เตือนวงเงินบัตร >= 75%, และสรุปประจำสัปดาห์ทุกวันอาทิตย์
4. **ผู้ช่วย AI เต็มรูปแบบ (MCP + Statement OCR + Voice)**
   - พิมพ์คุยภาษาธรรมชาติ หรือส่ง **Voice Note** เพื่อโคลนเดือน, แก้ยอดหลายรายการ, ดู/อัพเดทบัตรเครดิตและสินเชื่อ
   - ส่งรูป **หน้าสรุปยอดบัตรเครดิต (Statement Screenshot)** เพื่ออัพเดทยอดสรุป/ขั้นต่ำ/วันครบกำหนดของบัตรอัตโนมัติ
   - รองรับการเชื่อมต่อ **ChatGPT Business / Claude / Antigravity** ตรงเข้าที่ `https://<backend-url>/mcp` ด้วย Personal Access Token (สร้างได้จากหน้าเว็บเมนู Group)

---

## 🛠️ ขั้นตอนการติดตั้งและการ Deploy

### 1. สร้าง Telegram Bot ด้วย @BotFather
1. เปิด Telegram แล้วค้นหา **`@BotFather`**
2. พิมพ์คำสั่ง `/newbot` ตั้งชื่อและ Username ให้เรียบร้อย จะได้รับ **`TELEGRAM_BOT_TOKEN`**
3. **ตั้งค่าสิทธิ์ในกลุ่ม (สำคัญมาก):**
   - พิมพ์คำสั่ง `/setprivacy`
   - เลือกบอทที่คุณเพิ่งสร้าง
   - เลือก **`Disable`** *(เพื่อให้บอทอ่านรูปภาพสลิปในกลุ่มได้โดยไม่ต้องแท็กชื่อบอท)*

---

### 2. ติดตั้ง Dependencies และ Deploy Worker
เข้าโฟลเดอร์นี้ผ่าน Terminal:

```bash
cd telegram-bot-worker
npm install
```

#### กำหนดค่า Environment Variables:
รันคำสั่งเพิ่ม Secret ใน Cloudflare Worker:
```bash
npx wrangler secret put TELEGRAM_BOT_TOKEN
# วาง Token จาก BotFather

npx wrangler secret put TELEGRAM_BOT_SECRET
# ตั้งรหัสผ่านสุ่มสำหรับสื่อสารกับ Go Backend (เช่น my-secure-bot-secret-2026)

npx wrangler secret put GEMINI_API_KEY
# วาง Gemini API Key จาก Google AI Studio

# (ไม่บังคับ) หากต้องการกำหนด/ล็อกชื่อโมเดล Gemini เอง สามารถเพิ่มใน wrangler.toml [vars] ได้:
# GEMINI_MODEL = "gemini-3.5-flash-lite,gemini-flash-lite-latest,gemini-3.8-flash"

# (ไม่บังคับ) หากต้องการใช้ DeepSeek API ร่วมด้วยหรือเป็น Fallback:
# npx wrangler secret put DEEPSEEK_API_KEY
# ตั้งค่า LLM_PROVIDER = "auto" | "gemini" | "deepseek" ใน wrangler.toml

npx wrangler deploy
```

*(หมายเหตุ: สามารถแก้ไข `BACKEND_URL` ในไฟล์ `wrangler.toml` ให้ตรงกับ URL Backend บน Render ของคุณ เช่น `https://your-app.onrender.com`)*

---

### 3. ตั้ง Webhook ของ Telegram ให้ชี้มาที่ Worker
หลังจาก `wrangler deploy` คุณจะได้ Worker URL เช่น:
`https://expense-telegram-bot.your-subdomain.workers.dev`

ให้เปิด Browser หรือใช้ `curl` รันคำสั่งนี้:
```text
https://api.telegram.org/bot<TELEGRAM_BOT_TOKEN>/setWebhook?url=https://expense-telegram-bot.your-subdomain.workers.dev
```

หากสำเร็จ Telegram จะตอบกลับว่า:
```json
{
  "ok": true,
  "result": true,
  "description": "Webhook was set"
}
```

---

### 4. กำหนดค่าบน Render (Go Backend)
ในหน้าแดชบอร์ดของ Render (Environment Variables ของ Go Backend):
* `TELEGRAM_BOT_SECRET`: รหัส Secret เดียวกับที่ใส่ใน Worker
* `TELEGRAM_BOT_TOKEN`: Token ของ Bot (เพื่อให้ Go Backend ส่งข้อความแจ้งเตือนเมื่อมีการบันทึกผ่านเว็บได้)

---

## 📱 วิธีเริ่มใช้งานในกลุ่ม Telegram
1. ดึง Bot เข้ากลุ่ม Telegram ครอบครัวหรือกลุ่มเพื่อน
2. ล็อกอินเข้าหน้าเว็บ เข้าไปที่เมนู **Group (กลุ่ม)**
3. ในการ์ด **"🤖 เชื่อมต่อ Telegram Bot"** กดปุ่ม **"สร้างรหัสเชื่อมต่อ Telegram"**
4. จะได้คำสั่ง เช่น `/link TG-839210`
5. คัดลอกคำสั่งนั้นไปส่งในแชทกลุ่ม Telegram ที่บอทอยู่
6. บอทจะตอบกลับยืนยันการเชื่อมต่อ และพร้อมรับรูปภาพสลิปทันที!

## ตรวจสอบก่อน Deploy

```bash
npm test
npx tsc --noEmit
npm run deploy
```

ชุดทดสอบ replay ครอบคลุมการรับรูปและกดยืนยันแยก Worker instance, การแนบรูปทั้งสองเส้นทาง, การหยุดบันทึกเมื่อรูปหายหรือดาวน์โหลดล้มเหลว และการยกเลิก โดยไม่เรียก Telegram/Gemini หรือเขียนข้อมูลจริง

การแก้นี้เปลี่ยนเฉพาะ Worker ใช้ฟิลด์ `receiptImage` และหน้าดูสลิปที่ Backend/เว็บรองรับอยู่แล้ว ไม่ต้องเพิ่ม schema
