# DeFi Circuit Breaker Backend

High-performance Go backend for a DeFi circuit breaker system. Designed for the Chainlink hackathon to detect market anomalies (specifically USDC de-pegging) and trigger automated protocol pauses.

## Features

- **Health Monitoring**: Real-time USDC price monitoring from CoinGecko (primary), Binance, and CoinMarketCap.
- **Circuit Breaker**: Resilient external API handling with `sony/gobreaker`.
- **Chaos Engineering**: Built-in simulation mode to trigger artificial crash scenarios.
- **Security**: API Key auth, Rate limiting, Input validation, CORS.
- **Metrics**: Prometheus-ready metrics for monitoring.

## Setup

### Prerequisites

- Go 1.22+
- Docker

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and set your variables.

```bash
cp .env.example .env
```

3. Run locally

```bash
make run
```

4. Run with Docker

```bash
docker-compose up --build
```

## API Documentation

Swagger UI available at `http://localhost:8080/swagger/index.html` when running.

### Endpoints

- `GET /api/v1/health` - Check system health and USDC price.
- `GET /api/v1/metrics` - System stats.
- `POST /api/v1/simulate` - Trigger chaos simulation.

### Curl Examples

**Check Health:**
```bash
curl -H "X-API-Key: your-secret-key-here" http://localhost:8080/api/v1/health
```

**Trigger Simulation:**
```bash
curl -X POST http://localhost:8080/api/v1/simulate \
  -H "X-API-Key: your-secret-key-here" \
  -H "Content-Type: application/json" \
  -d '{"force_crash": true, "duration_seconds": 60, "custom_reason": "Testing de-peg"}'
```

## Architecture

- **Framework**: Gin
- **Structure**: Standard Go layout (`cmd`, `internal`, `pkg`)
- **Logging**: Logrus (JSON structured)
- **Configuration**: Environment variables via `godotenv`

## Testing

Run unit and integration tests:

```bash
make test
```
