# 99-BE-EXEC - Backend Microservices System

A microservices-based system for managing users and property listings (rent/sale). Built with **Go (Echo framework)** for user and public API services, and **Python (Tornado)** for the listing service.

## 🏗️ Architecture

This system comprises 3 independent microservices:

- **Listing Service** (Python/Tornado): Manages property listings data
- **User Service** (Go/Echo): Manages user data with SQLite database
- **Public API** (Go/Echo): Public-facing API layer that aggregates data from other services

### Architecture Principles

Services are backed by their own databases and expose REST APIs. **No direct database access** between services - all communication happens through REST APIs. The Public API layer orchestrates calls to backend services and presents unified data to external clients.

---

## 📋 Prerequisites

### Required Software

- **Go 1.25.4+** - For user_service and public_api
- **Python 3.x** - For listing_service
- **pip** - Python package manager
- **virtualenv** - Python virtual environment manager
- **Git** - Version control

### Install Go

**macOS (Homebrew):**
```bash
brew install go
```

**Or download from:** https://go.dev/dl/

Verify installation:
```bash
go version  # Should show go1.25.4 or higher
```

### Install Python Dependencies

**Install pip** (if not already installed):
```bash
# macOS/Linux
curl https://bootstrap.pypa.io/get-pip.py -o get-pip.py
python3 get-pip.py
```

**Install virtualenv:**
```bash
pip install virtualenv
# or
pip3 install virtualenv
```

---

## 🚀 Installation & Setup

### 1. Clone the Repository

```bash
git clone git@github.com:jonatanlaksamanapurnomo/99-be-exec.git
cd 99-be-exec
```

### 2. Install Go Dependencies

```bash
# Install all Go dependencies and tools
make deps
```

This will:
- Run `go mod tidy` to download dependencies
- Install `mockgen` for generating test mocks

### 3. Generate Mocks (Optional - for development/testing)

```bash
make mocks
```

### 4. Set Up Python Virtual Environment (for Listing Service)

```bash
# Find Python 3 path
which python3

# Create virtual environment
virtualenv env --python=$(which python3)

# Activate virtual environment
source env/bin/activate

# Install Python dependencies
pip install -r python-libs.txt

# Verify installation
pip freeze  # Should show tornado==6.1
```

---

## 🏃 Running the Services

### Option 1: Using Makefile (Recommended)

**Terminal 1 - Listing Service:**
```bash
make run-listing
# Runs on: http://localhost:6002
```

**Terminal 2 - User Service:**
```bash
make run-user
# Runs on: http://localhost:6001
```

**Terminal 3 - Public API:**
```bash
make run-public
# Runs on: http://localhost:8080
```

### Option 2: Manual Start

**Listing Service:**
```bash
python3 listing_service.py --port=6002 --debug=true
```

**User Service:**
```bash
go run ./user_service --port=6001 --debug=true
```

**Public API:**
```bash
go run ./public_api --port=8080 --debug=true
```

---

## 🧪 Testing

### Run All Tests

```bash
make test
```

This runs tests for both `user_service` and `public_api`.

### Run Tests for Specific Service

```bash
# User service only
go test -v ./user_service/...

# Public API only
go test -v ./public_api/...
```

---

## 🔨 Building

### Build All Services

```bash
make build
```

Binaries will be created in the `bin/` directory:
- `bin/user_service`
- `bin/public_api`

### Run Built Binaries

```bash
./bin/user_service --port=6001 --debug=true
./bin/public_api --port=8080 --debug=true
```

---

## 📚 API Documentation

### 1. Listing Service (Port 6002)

#### Get All Listings
```bash
GET /listings?page_num=1&page_size=10&user_id=1

curl "http://localhost:6002/listings?page_num=1&page_size=10"
```

#### Create Listing
```bash
POST /listings
Content-Type: application/x-www-form-urlencoded

curl -X POST http://localhost:6002/listings \
  -d "user_id=1" \
  -d "listing_type=rent" \
  -d "price=5000"
```

#### Health Check
```bash
GET /listings/ping

curl http://localhost:6002/listings/ping
```

---

### 2. User Service (Port 6001)

#### Get All Users
```bash
GET /users?page_num=1&page_size=10

curl "http://localhost:6001/users?page_num=1&page_size=10"
```

#### Get User by ID
```bash
GET /users/:id

curl http://localhost:6001/users/1
```

#### Create User
```bash
POST /users
Content-Type: application/x-www-form-urlencoded

curl -X POST http://localhost:6001/users \
  -d "name=John Doe"
```

#### Health Check
```bash
GET /users/ping

curl http://localhost:6001/users/ping
```

---

### 3. Public API (Port 8080)

#### Get Listings with User Info
```bash
GET /public-api/listings?page_num=1&page_size=10&user_id=1

curl "http://localhost:8080/public-api/listings?page_num=1&page_size=10"
```

#### Create User
```bash
POST /public-api/users
Content-Type: application/json

curl -X POST http://localhost:8080/public-api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe"}'
```

#### Create Listing
```bash
POST /public-api/listings
Content-Type: application/json

curl -X POST http://localhost:8080/public-api/listings \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "listing_type": "rent", "price": 5000}'
```

#### Health Check
```bash
GET /public-api/ping

curl http://localhost:8080/public-api/ping
```

---

## 📮 Postman Collections

Import these collections into Postman for easy API testing:

1. **User Service API**: `user_service_postman_collection.json`
   - Includes all user service endpoints with examples
   - Pre-configured for localhost:6001

2. **Public API**: `public_api_postman_collection.json`
   - Includes all public API endpoints with examples
   - Pre-configured for localhost:8080

**To Import:**
1. Open Postman
2. Click **Import** → **Upload Files**
3. Select the JSON file
4. Start testing!

---

## 🛠️ Makefile Commands

| Command | Description |
|---------|-------------|
| `make deps` | Install Go dependencies and mockgen |
| `make mocks` | Generate mocks for testing |
| `make build` | Build both Go services |
| `make test` | Run all tests |
| `make run-listing` | Run listing service (Python) |
| `make run-user` | Run user service (Go) |
| `make run-public` | Run public API (Go) |
| `make clean` | Remove binaries and databases |

---

## 📁 Project Structure

```
99-be-exec/
├── user_service/           # User microservice (Go + Echo)
│   ├── handler/           # HTTP handlers
│   ├── usecase/          # Business logic
│   ├── repository/       # Data access layer
│   ├── interfaces/       # Interface definitions
│   ├── mocks/           # Generated mocks
│   └── main.go          # Entry point
├── public_api/            # Public API gateway (Go + Echo)
│   ├── handler/          # HTTP handlers
│   ├── usecase/         # Business logic
│   ├── repository/      # HTTP clients to other services
│   ├── interfaces/      # Interface definitions
│   └── main.go         # Entry point
├── listing_service.py     # Listing microservice (Python + Tornado)
├── Makefile              # Build and run commands
├── go.mod                # Go dependencies
├── go.sum                # Go dependency checksums
├── python-libs.txt       # Python dependencies
└── README.md            # This file
```

---

## 🔧 Technologies Used

- **Go 1.25.4** - Primary backend language
- **Echo v4** - High-performance Go web framework
- **SQLite3** - Embedded database for user service
- **Python 3** - Listing service
- **Tornado** - Python web framework
- **gomock** - Mock generation for testing

---

## 🧹 Cleanup

Remove build artifacts and databases:

```bash
make clean
```

This removes:
- `bin/` directory (compiled binaries)
- `users.db` (SQLite database)
- `listings.db` (if exists)

---

## 🐛 Troubleshooting

### "go: command not found"
- Install Go: `brew install go` (macOS) or download from go.dev
- Verify: `go version`

### "make: command not found"
- macOS: `xcode-select --install`
- Linux: `sudo apt-get install build-essential`

### "python3: command not found"
- Install Python 3 from python.org or use your package manager

### Port Already in Use
```bash
# Check what's using the port
lsof -i :6001  # or :6002, :8080

# Kill the process
kill -9 <PID>
```

### Virtual Environment Issues
```bash
# Deactivate current environment
deactivate

# Remove and recreate
rm -rf env
virtualenv env --python=$(which python3)
source env/bin/activate
pip install -r python-libs.txt
```

---

## 📄 License

This project is part of a technical assessment exercise.

---

## 👤 Author

**Jonathan Laksamana Purnomo**
GitHub: [@jonatanlaksamanapurnomo](https://github.com/jonatanlaksamanapurnomo)

---

## 🙏 Acknowledgments

Built as part of 99.co backend engineering assessment.
