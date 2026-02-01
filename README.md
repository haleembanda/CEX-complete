# Fusion Observatory 🚀

**Fusion Observatory** is a high-performance **Centralized Exchange (CEX)** matching engine and trading interface. It is built to demonstrate ultra-low latency order matching, real-time data updates, and a premium user experience.

![Project Status](https://img.shields.io/badge/status-active-success)
![Go Version](https://img.shields.io/badge/go-1.22-blue)
![Next.js](https://img.shields.io/badge/next.js-14-black)

## 🏗 Architecture

The system is composed of two main services designed for scalability and performance:

- **Backend (Go)**: A custom Matching Engine using price-time priority (FIFO). It exposes a REST API for order management and handles the in-memory order book.
- **Frontend (Next.js)**: A responsive, dark-mode Trading UI built with Tailwind CSS. It connects to the backend via a proxy to display the real-time order book and submit orders.

### Tech Stack

| Component | Technology | Description |
|-----------|------------|-------------|
| **Core Engine** | **Go (Golang)** | High-concurrency matching logic |
| **API Framework** | **Gin** | Fast HTTP web framework for Go |
| **Frontend** | **Next.js 14** | React framework for production |
| **Styling** | **Tailwind CSS** | Utility-first CSS framework |
| **Database** | **PostgreSQL** | (Planned) Persistent user/ledger storage |
| **Cache** | **Redis** | (Planned) Market data caching |

---

## ✨ Features

- **Limit & Market Orders**: Complete support for `Buy`/`Sell` Limit and Market orders.
- **In-Memory Matching**: Ultra-fast order matching engine.
- **Real-Time Order Book UI**: Visual representation of the current Bids and Asks.
- **Interactive Order Entry**: Easy-to-use form for placing trades.
- **Vendor-Ready Architecture**: Interfaces prepared for KYC (Sumsub) and Custody (Fireblocks) integration.

---

## 🚀 Getting Started

Follow these instructions to set up the project locally.

### Prerequisites

- **Go** (1.21 or higher)
- **Node.js** (18 or higher) & **npm**

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/shinvauh/fusion-observatory.git
   cd fusion-observatory
   ```

2. **Start the Stack**
   We have included a helper script to launch both the Backend and Frontend concurrently.
   ```bash
   chmod +x start_stack.sh
   ./start_stack.sh
   ```

   This will start:
   - Backend API at `http://localhost:8080`
   - Frontend UI at `http://localhost:3000`

### Manual Startup

If you prefer to run services individually:

**Backend:**
```bash
cd backend
go mod tidy
go run cmd/engine/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

---

## 📡 API Reference

The backend exposes a simple REST API.

| Method | Endpoint | Description | Payload Example |
|--------|----------|-------------|-----------------|
| `GET` | `/orderbook` | Get current Bids/Asks | N/A |
| `POST` | `/orders` | Place a new order | `{"side":"buy", "type":"limit", "price":50000, "amount":1}` |

---

## 🛣 Roadmap

- [x] **Phase 1**: Architecture & Matching Engine Core
- [x] **Phase 2**: Basic Trading UI & API
- [ ] **Phase 3**: User Authentication (JWT)
- [ ] **Phase 4**: PostgreSQL Persistence
- [ ] **Phase 5**: TradingView Chart Integration
- [ ] **Phase 6**: Admin Dashboard & KYC Mocking

---

## 🤝 Contributing

Contributions are welcome! Please fork the repository and open a Pull Request.

## 📄 License

This project is licensed under the MIT License.
