# Fisky

Croatian e-Račun (e-invoicing) and Fiskalizacija 2.0 compliance platform for modern businesses.

## Overview

Fisky is a comprehensive SaaS platform that handles Croatia's electronic invoicing requirements, including:

- **e-Račun**: Electronic invoice exchange via the national AS4 gateway
- **Fiskalizacija 2.0**: Tax authority fiscalization for both issuers and recipients
- **EN16931 Compliance**: Full support for EU invoice standard
- **Multi-tenant**: SaaS architecture supporting multiple organizations

## Architecture

```
fisky/
├── src/
│   ├── cmd/           # CLI entrypoints
│   ├── internal/
│   │   ├── config/    # Configuration management
│   │   ├── models/    # Domain models
│   │   ├── repo/      # Repository interfaces
│   │   └── service/   # Business logic
│   └── pkg/
│       ├── ai/        # AI-powered features (KPD classification)
│       ├── ams/       # Access Point Metadata Service (DNS/NAPTR)
│       ├── as4/       # AS4 messaging client
│       ├── fina/      # Fina fiscalization client
│       ├── storage/   # S3-compatible storage
│       └── ubl/       # UBL Invoice 2.1 (generate/parse)
```

## Key Features

### Inbound Processing
- AS4 message reception from national gateway
- UBL Invoice 2.1 parsing
- Automatic KPD code classification via AI
- Recipient fiscalization with SLA tracking
- Rejection workflow for non-compliant invoices

### Outbound Processing
- UBL Invoice 2.1 generation
- AS4 message submission to national gateway
- Issuer fiscalization (JIR tracking)
- Delivery status tracking
- Bulk invoice sending

### Fiscalization
- **Issuer**: Automatic fiscalization before invoice delivery
- **Recipient**: Scheduled fiscalization within SLA (5 days)
- **Dashboard**: Real-time SLA monitoring and risk alerts

### AI Features
- KPD code suggestion from invoice line descriptions
- Line drafting from natural language
- EU residency detection for data privacy

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.23+ |
| Database | PostgreSQL |
| Storage | S3-compatible (MinIO/AWS) |
| Queue | Job queue with priorities |
| AI | OpenAI, Anthropic, Mistral |
| Messaging | AS4 (EbXml) |
| DNS | NAPTR queries for AMS |

## Setup

### Prerequisites

```bash
# Install Go 1.23+
go version

# Install PostgreSQL
psql --version

# Install MinIO (for local development)
minio --version
```

### Development

```bash
# Clone repository
git clone https://github.com/yourusername/fisky.git
cd fisky

# Install dependencies
go mod download

# Run tests
go test ./...

# Run with hot reload
air
```

### Configuration

Create `config/development.yaml`:

```yaml
server:
  port: 8080
  host: localhost

database:
  host: localhost
  port: 5432
  database: fisky_dev
  user: fisky
  password: changeme

storage:
  endpoint: http://localhost:9000
  bucket: fisky-documents
  access_key: minioadmin
  secret_key: minioadmin

as4:
  gateway_url: https://ciss.razum.hr/as4
  gateway_oib: "12345678901"

fina:
  base_url: https://ciss.razum.hr/fina
  certificate: /path/to/cert.p12
```

## Documentation

- [PROJECT.md](PROJECT.md) - Full technical specification
- [SPECS.md](SPECS.md) - Jira-ready backlog

## License

Proprietary - All rights reserved
