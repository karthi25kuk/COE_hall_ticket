
# CoE Hall Ticket Generation and Eligibility Portal

A web-based hall ticket management system that automates examination eligibility verification, hall ticket generation, release, revocation and regeneration.

## Technology Stack

- **Frontend:** React, Vite, Tailwind CSS
- **Backend:** Go, Gin Framework
- **Database:** MySQL 8.0
- **Authentication:** JWT and bcrypt

## Project Structure

```text
coe-hall-ticket/
├── backend/
├── frontend/
├── database/
│   ├── schema.sql
│   └── seed.sql
├── docs/
│   └── api-demos.md
└── README.md
```

## Prerequisites

- Go
- Node.js and npm
- MySQL 8.0

## Database Setup

1. Create the database:

```sql
CREATE DATABASE coe_hall_ticket;
```

2. Import the schema:

```bash
mysql -u root -p coe_hall_ticket < database/schema.sql
```

3. Import sample data:

```bash
mysql -u root -p coe_hall_ticket < database/seed.sql
```

## Backend Setup

1. Open the backend directory:

```bash
cd backend
```

2. Create a `.env` file:

```env
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=coe_hall_ticket
JWT_SECRET=your_secret_key
```

3. Install dependencies and start:

```bash
go mod tidy
go run .
```

Backend runs at:

`http://localhost:8080`

## Frontend Setup

Open another terminal:

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at:

`http://localhost:5173`

## Sample Login Credentials

| Role | Email | Password |
|---|---|---|
| CoE Admin | admin@coe.com | Admin@123 |
| Student | karthi@bit.com | Student@1 |
| Student | arun@bit.com | Student@2 |
| Student | siva@bit.com | Student@3 |
| Student | abi@bit.com | Student@4 |
| Faculty | faculty@bit.com | Faculty@123 |

## Main Features

### CoE Admin
- Create examination sessions.
- Add examination papers.
- Configure attendance eligibility threshold.
- Generate hall tickets automatically.
- Calculate eligibility using attendance and pending dues.
- Release generated hall tickets.
- Revoke and regenerate individual tickets.
- Maintain ticket audit records.

### Student
- Secure login using JWT.
- View personal hall tickets.
- Access tickets only after release and eligibility verification.
- Download hall tickets as PDF.

## Eligibility Rules

A student is eligible when:

- Attendance percentage is greater than or equal to the session threshold.
- No pending dues exist.

Ineligible students receive a hall ticket record with the reason for ineligibility, but cannot access a released hall ticket.

## Security

- JWT authentication.
- Role-based access control.
- Server-side eligibility calculation.
- Student ownership verification.
- Soft deletion using status fields.
- Audit logging for ticket operations.
- Invalid workflow transitions are rejected.
