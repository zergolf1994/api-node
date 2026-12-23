# Server API

VDOHide API server สำหรับ Remote file management, web scraping, และ file cloning สำหรับ [VDOHide](https://vdohide.com)

## Features

- **Remote API** — รับ URL จาก WordPress/external clients แล้วสร้าง/clone file อัตโนมัติ
- **Clone** — clone file + media records จาก file ที่มีอยู่ (with MongoDB transaction)
- **Scraping** — ดึง metadata จากเว็บไซต์ต่างๆ
- **Google Drive** — ดึง metadata ผ่าน OAuth2 API v3
- **HTML scraping** — เมื่อได้ 403 ใช้ Headless Chrome เฉพาะเว็บที่รองรับ ยกเว้น MissAV ซึ่งใช้ HTTP เท่านั้น
- **CORS** — รองรับ cross-origin requests
- **Remote block** — source URL ที่ import fail เกิน N ครั้ง → บล็อกชั่วคราว (cooldown) กันยิงซ้ำ
- **Realtime** — publish event ไป Ably (`space:{slug}` / `file:uploaded`) เมื่อสร้างไฟล์ใหม่ → สมาชิกที่ดู space รีเฟรชอัตโนมัติ (optional, ตั้ง `ABLY_API_KEY`)

### Supported Sources

| Source | Domains | Method |
|---|---|---|
| MissAV | missav.ai, missav.ws | HTTPS (HTTP-only) |
| XVideos | xvideos.com | HTML scraping |
| PornHub | pornhub.com | HTML scraping |
| Google Drive | drive.google.com | OAuth2 API v3 |
| Direct URL | *.mp4, *.m3u8, ... | HEAD request |

## Requirements

- **Chromium** หรือ **Google Chrome** (เฉพาะเว็บที่ใช้ browser fallback)
- **MongoDB** (required — สำหรับ API keys, files, OAuth)

---

## Installation (Linux Server)

### One-line install

```bash
curl -fsSL https://raw.githubusercontent.com/zergolf1994/api-node/main/install.sh | sudo -E bash
```

### Options

| Option | Default | คำอธิบาย |
|---|---|---|
| `-p, --port` | `8081` | HTTP port |
| `--mongodb-uri` | `""` | MongoDB connection string |
| `--ably-api-key` | `""` | Ably API key สำหรับ realtime (optional — ไม่ใส่ = ปิด) |
| `--uninstall` | — | ถอนการติดตั้ง |

### Examples

```bash
# Install with custom port + MongoDB
curl -fsSL https://raw.githubusercontent.com/zergolf1994/api-node/main/install.sh | sudo -E bash -s -- \
    --port 8081 \
    --mongodb-uri "mongodb+srv://user:pass@cluster.mongodb.net/vdohide"

# Uninstall
curl -fsSL https://raw.githubusercontent.com/zergolf1994/api-node/main/install.sh | sudo bash -s -- --uninstall
```

### After install

```bash
# ดู logs
journalctl -u api-node -f

# Restart
systemctl restart api-node

# Status
systemctl status api-node
```

---

## Download Latest Release

```bash
# Linux amd64
curl -L https://github.com/zergolf1994/api-node/releases/latest/download/linux -o api-node
chmod +x api-node

# Linux ARM64
curl -L https://github.com/zergolf1994/api-node/releases/latest/download/linux-arm64 -o api-node
chmod +x api-node
```

---

## API Endpoints

### `GET /health`
```json
{ "status": "ok", "service": "api-node" }
```

### `GET /parsers`
```json
{ "parsers": [...], "count": 5 }
```

### `POST /remote`
Remote file creation — สร้าง/clone file จาก URL

**Request:**
```json
{
  "source": "https://drive.google.com/file/d/xxx/view",
  "token": "vh_xxxx..."
}
```

**Response (สร้างใหม่):**
```json
{
  "success": true,
  "msg": "remoted",
  "slug": "abc123def45",
  "title": "Filename.mp4"
}
```

**Response (clone จาก file เดิม):**
```json
{
  "success": true,
  "msg": "cloned",
  "slug": "xyz789abc12",
  "title": "Filename.mp4"
}
```

**Response (URL ซ้ำในระบบ):**
```json
{
  "success": true,
  "msg": "cached",
  "slug": "abc123def45",
  "title": "Filename.mp4"
}
```

### `GET /scraper?url=<URL>`
### `POST /scraper` `{ "url": "<URL>" }`

สำหรับ MissAV ทั้ง `/scraper` และ `/remote` จะดึงผ่าน HTTPS แบบเดียวกับตัวทดสอบ `-http-only` เปิดการเชื่อมต่อใหม่ต่อการดึง ตรวจใบรับรอง TLS และไม่เปิด Chrome หรือ retry เมื่อได้ 403
ระบบใช้ภาษา `/en/` คงโดเมนและ query ที่ส่งมา ตัด fragment ออก และยังใช้คีย์เดิมที่ไม่รวม query สำหรับตรวจไฟล์ซ้ำใน `/remote`

ทดสอบโดยไม่สร้างไฟล์ (แทนที่ URL ตัวอย่างด้วยหน้าที่ต้องการตรวจ):

```bash
curl -sSG 'http://127.0.0.1:8081/scraper' --data-urlencode 'url=https://missav.ai/en/abcd-123'
journalctl -u api-node --since "3 minutes ago" --no-pager | grep 'missav go_http='
```

ค่า `go_http` ใน log คือสถานะจากเว็บต้นทาง ส่วน `challenge_header` ระบุว่าต้นทางส่งหน้า challenge หรือไม่

```json
{
  "success": true,
  "parser": "MissAV Parser",
  "url": "https://missav.ai/en/abcd-123",
  "data": {
    "title": "...",
    "poster": "https://...",
    "m3u8Url": "https://...",
    "duration": 3600
  },
  "timestamp": "2026-01-01T00:00:00Z"
}
```

---

## Configuration (.env)

```env
# HTTP port
HTTP_PORT=8081

# HTTP timeout in seconds (default: 30)
HTTP_TIMEOUT=30

# MongoDB URI (required)
MONGODB_URI=mongodb+srv://user:pass@cluster.mongodb.net/vdohide

# Ably API key (optional) — realtime publish เมื่อสร้างไฟล์จาก /remote
# ว่าง = ปิด realtime (no-op). ต้องเป็น key เดียวกับฝั่งเว็บ
ABLY_API_KEY=xxxx.yyyy:zzzzzzzz

# Remote block (optional) — source ที่ import fail เกิน THRESHOLD ครั้ง
# → บล็อก BLOCK_HOURS ชม. (cooldown, พ้นแล้วลองใหม่ได้เอง; สำเร็จ = ล้าง)
REMOTE_FAIL_THRESHOLD=3
REMOTE_BLOCK_HOURS=24
```

---

## Development

```bash
# Clone
git clone https://github.com/zergolf1994/api-node.git
cd api-node

# สร้าง .env
cp .env.example .env

# Run
go run ./cmd

# Build all platforms
./build.bat
```

---

## Release

```bash
git tag v1.0.0
git push origin v1.0.0
```

GitHub Actions จะ build และ release อัตโนมัติพร้อม:
- `linux` — Linux amd64 binary
- `linux-arm64` — Linux ARM64 binary
- `install.sh` — Installation script

> Google Drive ต้องการ `oauths` collection ใน MongoDB สำหรับ OAuth credentials
