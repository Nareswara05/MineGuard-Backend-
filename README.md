# 🛡️ MineGuard Backend (Go)

MineGuard is a robust, real-time monitoring and alert gateway backend designed for safety management in coal mining environments. Built in Go, it features real-time background polling, JWT-protected RESTful APIs, and live status caching for IoT-connected smartbands and environmental gateway devices.

## 🚀 Features

- **Real-Time Smartband Polling**: High-performance, concurrent background polling system (using Go goroutines) that fetches telemetry data from smartbands every second.
- **Robust Cache Layer**: Thread-safe in-memory caching (`sync.RWMutex`) keeping track of device metrics, falling back gracefully to the last known state if devices drop offline.
- **Gateway Telemetry**: Fetches gas levels (MQ-7 sensor), environment indicators (temperature/humidity from DHT), and safety indices from the main gateway system.
- **Actuator Controls**: Remotely trigger warning and alarm LEDs on both individual smartbands and the central gateway.
- **Secure Architecture**: Route protection utilizing robust JSON Web Tokens (JWT) for admin authentication.
- **SOS Detection**: Active monitoring for distress/SOS triggers from workers' smartbands.

## 🛠️ Technology Stack

*   **Core**: Go (Golang 1.26+)
*   **Web Framework**: [Fiber v2](https://github.com/gofiber/fiber) (High-performance, Express-inspired HTTP engine)
*   **Database**: MySQL (Client connection pooling, state persistence)
*   **Authentication**: JWT (JSON Web Tokens via `golang-jwt/jwt/v5`)
*   **IoT Protocols**: HTTP client polling, payload mapping to ESP32/Arduino microcontrollers

## 📦 Project Structure

```
mainguard-go/
├── cmd/
│   └── server/
│       └── main.go       # Application Entry Point & Router setup
├── config/
│   └── database.go   # MySQL connection initialization and configuration
├── internal/
│   ├── auth/         # Admin login, credential verification & JWT generation
│   ├── gateway/      # Gateway telemetry & alarm LED controllers
│   ├── middleware/   # JWT authentication middleware
│   └── smartband/    # Smartband polling, caching, handlers & DB repository
├── go.mod            # Dependency manager manifest
└── README.md         # Documentation
```

## 🗺️ API Reference

### Public Routes
*   `POST /api/login` - Authenticate admin credentials and generate access token.

### Protected Routes (Requires `Authorization: Bearer <token>`)

#### Central Gateway
*   `GET /api/admin/gateway` - Fetch live telemetry from the primary environmental gateway (gas levels, temperature, safety scores).
*   `POST /api/admin/gateway/led/on` - Turn on the gateway's alarm/warning LED.
*   `POST /api/admin/gateway/led/off` - Turn off the gateway's alarm/warning LED.
*   `GET /api/admin/gateway/sos` - Fetch active SOS status alerts from the field.

#### Smartband Management
*   `GET /api/admin/smartbands` - Retrieve real-time status and sensor summaries for all registered smartbands.
*   `GET /api/admin/smartbands/:id` - Fetch live detail metrics (Heart Rate, Temp, Accelerometer, Gyro) for a single smartband.
*   `PUT /api/admin/smartbands/:id/name` - Update a smartband's registered employee/identifier name.
*   `POST /api/admin/smartbands/:id/led` - Trigger the warning LED (`state=on` or `state=off`) on an individual smartband.

## 💾 Database Schema

The system integrates with a MySQL database. Ensure your database contains a table for smartbands and an administration users table.

```sql
CREATE DATABASE IF NOT EXISTS mine_guard;
USE mine_guard;

-- Table structure for smartbands
CREATE TABLE IF NOT EXISTS smartbands (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    device_url VARCHAR(255) NOT NULL
);

-- Table structure for administrative users
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL
);
```

## ⚡ Getting Started

### 1. Prerequisite Configuration

Make sure your database connection details are correctly configured. By default, the system will read environment variables or fall back to standard settings:

```bash
export DB_USER="root"
export DB_PASS=""
export DB_HOST="127.0.0.1"
export DB_PORT="3306"
export DB_NAME="mine_guard"
```

### 2. Download Dependencies

Download all required Go packages:

```bash
go mod download
```

### 3. Run the Application

Start the web server and the background polling routines:

```bash
go run cmd/server/main.go
```

The server will start listening at `http://localhost:8080`.
