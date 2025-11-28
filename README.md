# WhatsApp Gateway Multi-Device

A production-ready WhatsApp Gateway service with multi-device support built with Golang, Echo framework, PostgreSQL, and whatsmeow library.

## Features

- 🔐 **API Key Authentication** - Secure API access with unique keys per WhatsApp number
- 📱 **Multi-Device Support** - Manage multiple WhatsApp accounts simultaneously
- 🚀 **Rate Limiting** - Configurable message rate limits per device
- 🪝 **Webhooks** - Receive real-time notifications for incoming messages
- 💾 **Message History** - Store and retrieve message history
- 🔄 **Session Persistence** - Automatic session restoration on server restart
- 📊 **PostgreSQL Database** - Reliable data storage with raw SQL queries

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Echo v4
- **Database**: PostgreSQL 15
- **WhatsApp**: whatsmeow library
- **Containerization**: Docker Compose

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL 15 (or use Docker Compose)

## Installation

1. **Clone the repository**
```bash
cd sage-wa-gateway
```

2. **Copy environment file**
```bash
cp .env.example .env
```

3. **Edit `.env` file and set your configuration**
```bash
# Generate a 32-byte encryption key
SESSION_ENCRYPTION_KEY=your-32-character-encryption-key
```

4. **Start PostgreSQL database**
```bash
docker-compose up -d
```

5. **Install Go dependencies**
```bash
go mod download
```

6. **Run the server**
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## API Documentation

### Authentication

Most endpoints require API key authentication. Include the API key in the request header:

```
X-API-Key: your-api-key-here
```

Or use Bearer token:

```
Authorization: Bearer your-api-key-here
```

### Endpoints

#### 1. Register New Device

```http
POST /api/v1/devices
Content-Type: application/json

{
  "phone_number": "6281234567890"
}
```

**Response:**
```json
{
  "id": "uuid",
  "phone_number": "6281234567890",
  "api_key": "generated-api-key",
  "status": "pending",
  "qr_code": "data:image/png;base64,...",
  "created_at": "2025-11-28T14:00:00Z"
}
```

Scan the QR code with WhatsApp mobile app to connect the device.

#### 2. List All Devices

```http
GET /api/v1/devices
```

#### 3. Get Device Details

```http
GET /api/v1/devices/:phone
```

#### 4. Get QR Code for Pairing

```http
GET /api/v1/devices/:phone/qr
```

#### 5. Delete Device

```http
DELETE /api/v1/devices/:phone
```

#### 6. Send Message

```http
POST /api/v1/messages/send
X-API-Key: your-api-key
Content-Type: application/json

{
  "to_number": "6281234567890",
  "message_type": "text",
  "content": "Hello from WhatsApp Gateway!"
}
```

**Response:**
```json
{
  "message_id": "whatsapp-message-id",
  "status": "sent",
  "to_number": "6281234567890"
}
```

#### 7. Get Message History

```http
GET /api/v1/messages/history?limit=50&offset=0&direction=inbound
X-API-Key: your-api-key
```

Query Parameters:
- `limit` (default: 50, max: 100)
- `offset` (default: 0)
- `direction` (optional: `inbound`, `outbound`)
- `status` (optional: `pending`, `sent`, `delivered`, `read`, `failed`)

#### 8. Configure Webhook

```http
POST /api/v1/webhook
X-API-Key: your-api-key
Content-Type: application/json

{
  "url": "https://your-server.com/webhook",
  "secret": "your-webhook-secret",
  "events": ["message.received", "message.sent", "message.status"],
  "is_active": true
}
```

#### 9. Get Webhook Configuration

```http
GET /api/v1/webhook
X-API-Key: your-api-key
```

#### 10. Update Webhook

```http
PUT /api/v1/webhook
X-API-Key: your-api-key
Content-Type: application/json

{
  "url": "https://new-url.com/webhook",
  "is_active": true
}
```

#### 11. Delete Webhook

```http
DELETE /api/v1/webhook
X-API-Key: your-api-key
```

### Webhook Payload Format

When a message is received, the gateway will send a POST request to your webhook URL:

```json
{
  "event": "message.received",
  "timestamp": "2025-11-28T14:00:00Z",
  "device": "6281234567890",
  "data": {
    "message_id": "whatsapp-msg-id",
    "from_number": "6289876543210",
    "to_number": "6281234567890",
    "message_type": "text",
    "content": "Hello!",
    "timestamp": "2025-11-28T14:00:00Z"
  }
}
```

**Webhook Signature Verification**

Each webhook request includes an `X-Webhook-Signature` header with HMAC-SHA256 signature:

```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
)

func verifySignature(payload []byte, signature, secret string) bool {
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(payload)
    expectedSig := hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(signature), []byte(expectedSig))
}
```

## Rate Limiting

Rate limiting is enforced per device. Default limits:
- **100 messages per minute** per WhatsApp number

Rate limit headers are included in responses:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 60
```

When rate limit is exceeded, you'll receive a `429 Too Many Requests` response.

## Configuration

Edit `.env` file to configure:

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | Server port | 8080 |
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `RATE_LIMIT_MESSAGES_PER_MINUTE` | Messages per minute per device | 100 |
| `WEBHOOK_TIMEOUT_SECONDS` | Webhook HTTP timeout | 10 |
| `WEBHOOK_MAX_RETRIES` | Max webhook retry attempts | 3 |
| `SESSION_ENCRYPTION_KEY` | 32-byte encryption key | **Required** |

## Development

### Project Structure

```
sage-wa-gateway/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and queries
│   ├── handlers/        # API handlers
│   ├── middleware/      # Authentication and rate limiting
│   ├── models/          # Data models
│   ├── webhook/         # Webhook delivery
│   └── whatsapp/        # WhatsApp client integration
├── migrations/          # Database migrations
├── docker-compose.yml
├── .env.example
└── README.md
```

### Build

```bash
go build -o sage-wa-gateway cmd/server/main.go
```

### Run with Docker

```bash
docker-compose up
```

## License

MIT License

## Support

For issues and questions, please open an issue on GitHub.
