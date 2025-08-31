# DITIKETIN - Event Management & Ticketing System

Ditiketin is an online platform for event management and ticket sales designed to simplify the ticketing process and provide analytical insights for administrators. This system serves as a bridge between organizers and their audience, ensuring every transaction is secure, efficient, and transparent.

**Problem**

The main problem Ditiketin aims to solve is inefficiency in event management and ticket sales. Many organizers struggle with real-time ticket tracking, leading to issues like overselling and inaccurate data. Furthermore, the lack of analytics for evaluation and the risk of counterfeit tickets are significant drawbacks.

**Goal**
Ditiketin's goal is to build a robust backend system to:

- Simplify Ticket Sales: Make the ticket purchasing process easy and transparent for users.

- Empower Admins: Provide reliable tools for admins to manage events and automate event status updates.

- Ensure Data Integrity: Implement strong validation and transaction security to prevent race conditions and guarantee accurate sales data.

- Provide Business Insights: Offer analytical reports that help organizers evaluate event performance.

## Table of Contents

- [Main Features](#main-features)
- [Technology Used](#technology-used)
- [Installation](#installation)
- [API Usage](#usage)
- [Project Structure](#project-structure)

---

## Main Features

* User Management (Registration, Login, Authentication using JWT)
* Event Management: Empowers administrators to easily create, manage, and update event details, including name, description, date, and capacity.
* Ticket Management: Allows users to instantly purchase and, if needed, cancel tickets according to strict business rules.
* Transaction Security: Implements secure database transactions and a locking mechanism to prevent race conditions when many users try to purchase tickets simultaneously.
* Analytics Reports: Provides reports that turn sales data into valuable business insights, such as total revenue and sales analysis per event.

---

## Technology Used

* **Backend**: Go (Gin), GORM
* **Database**: MySQL
* **Caching**: Redis
* **Authentication**: JWT

---

## Instalation

Follow these steps to run this project on your local machine.

### Prerequisite

Make sure you have [Go](https://golang.org/doc/install) version 1.22 or higher and [Docker](https://docs.docker.com/get-docker/) installed.

### Steps

1.  Clone this repository:
    ```bash
    git clone [https://github.com/firriyalbinyahya/ditiketin-be.git](https://github.com/firriyalbinyahya/ditiketin-be.git)
    cd ditiketin-be
    ```

2.  Create a `.env` file from `.env.example` and fill in the required variables (such as database and Redis credentials).

3.  Run the project using Docker Compose:
    ```bash
    docker-compose up --build
    ```
    Or run it manually:
    ```bash
    go mod tidy
    go run main.go
    ```

---

## API Usage & Documentation
Here are some cURL examples to interact with the API. Ensure your server is running at http://localhost:8080.

* 1. Example `cURL` for login:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
-H "Content-Type: application/json" \
-d '{
    "email": "user@example.com",
    "password": "validpassword"
}'
```

Example of a successful response:
```json
{
  "code": "SUCCESS",
  "message": "Login successful",
  "data": {
    "name": "Test User",
    "email": "test@example.com",
    "role": "user",
    "access_token": "eyJhbGciOiJIUzI1Ni...",
    "access_expired": "2025-08-21T15:00:00Z",
    "refresh_token": "eyJhbGciOiJIUzI1Ni...",
    "refresh_expired": "2025-08-28T15:00:00Z"
  }
}
```

* 2. Create event
To create a new event, send a valid admin access token.

```bash
curl -X POST http://localhost:8080/api/v1/events \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
-d '{
    "name": "Tech Conference",
    "description": "An annual conference about technology innovation.",
    "start_date": "2026-10-25T09:00:00Z",
    "end_date": "2026-10-25T17:00:00Z",
    "location": "Convention Center",
    "total_capacity": 500,
    "price": 250000.00
}'
```


* 3. Purchasing a Ticket
After logging in as a user, use the access token to purchase a ticket.

```bash
# Replace <USER_ID> and <EVENT_ID> with valid IDs.
curl -X POST http://localhost:8080/api/v1/tickets \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <USER_ACCESS_TOKEN>" \
-d '{
    "event_id": 1,
}'
```

* 4. Retrieving an Event Sales Report
This report can only be accessed by an administrator.

```bash
# Replace <EVENT_ID> with a valid event ID.
curl -X GET http://localhost:8080/api/v1/report/event/1 \
-H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>"
```

| Method | Endpoint | Description | Query Parameters / Request Body | Success Response |
| :--- | :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/events` | Membuat event baru. | **Request Body:** `{<br>&nbsp;&nbsp;"name": "Event Name",<br>&nbsp;&nbsp;"description": "...",<br>&nbsp;&nbsp;"start_date": "...",<br>&nbsp;&nbsp;"end_date": "...",<br>&nbsp;&nbsp;"location": "...",<br>&nbsp;&nbsp;"total_capacity": 100,<br>&nbsp;&nbsp;"price": 50000<br>}` | `201 Created` dengan objek event yang baru dibuat. |
| `GET` | `/api/v1/events` | Mengambil daftar event yang tersedia. | **Opsional:** `?search=music`, `?limit=10`, `?page=1` | `200 OK` dengan array objek event dan metadata. |
| `GET` | `/api/v1/events/:id` | Mengambil detail satu event berdasarkan ID. | N/A | `200 OK` dengan objek event. |
| `PUT` | `/api/v1/events/:id` | Memperbarui detail event. | **Request Body (Opsional):** `{<br>&nbsp;&nbsp;"name": "New Name",<br>&nbsp;&nbsp;"total_capacity": 120,<br>&nbsp;&nbsp;"status": "upcoming"<br>}` | `200 OK` dengan objek event yang diperbarui. |
| `DELETE` | `/api/v1/events/:id` | Menghapus sebuah event. | N/A | `200 OK` dengan pesan sukses. |
| `POST` | `/api/v1/tickets` | Melakukan proses pembelian tiket. | **Request Body:** `{<br>&nbsp;&nbsp;"event_id": 1,<br>&nbsp;&nbsp;"user_id": 10<br>}` | `201 Created` dengan objek tiket yang baru dibuat. |
| `GET` | `/api/v1/tickets` | Mengambil daftar tiket. | **Opsional:** `?user_id=10`, `?event_id=1`, `?status=sold` | `200 OK` dengan array objek tiket dan metadata. |
| `GET` | `/api/v1/tickets/:id` | Mengambil detail tiket berdasarkan ID. | N/A | `200 OK` dengan objek tiket lengkap. |
| `PATCH` | `/api/v1/tickets/:id` | Membatalkan tiket yang sudah dibeli. | N/A | `200 OK` dengan pesan sukses dan objek tiket yang statusnya telah diperbarui. |
| `GET` | `/api/v1/report/summary` | Menyajikan laporan ringkasan penjualan global. | N/A | `200 OK` dengan objek laporan ringkasan. |
| `GET` | `/api/v1/report/event` | Menyajikan laporan detail untuk event tertentu. | **Query Parameters:** `?event_id=1` | `200 OK` dengan objek laporan detail event. |

## Project Structure
This project follows a clean, layered architecture to separate concerns.
```
dibantuin-be/
├── .github/             # GitHub workflows for CI/CD
│   └── workflows/
├── config/              # Configuration files (e.g., database, Redis)
├── constants/           # Constants used throughout the application
├── controller/          # Layer for handling HTTP requests and responses
├── entity/              # Database models and DTOs
├── middleware/          # Middleware such as authentication and authorization
├── repository/          # Layer for database interaction
├── routes/              # API route definitions
├── service/             # Layer for business logic
├── utils/               # General utility functions
├── .env                 # Environment variables file
├── .gitignore           # List of ignored files for Git
├── Dockerfile           # Docker image definition
├── README.md            # Project overview and documentation
├── docker-compose.yml   # Docker configuration for services
├── go.mod               # Go module dependencies
├── go.sum               # Go module checksums
└── main.go              # Application entry point
```

