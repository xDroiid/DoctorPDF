# DoctorPDF

A lightning-fast, highly-concurrent, and beautifully animated PDF processing suite built with **Go**, **Redis**, and **Next.js**.

## Prerequisites

Before running the application, ensure you have the following installed on your local machine:
- **Go** (1.22+)
- **Node.js** (18+)
- **Redis** (Running on port `6379`)
- *(Optional but required for specific PDF tasks)*: `Ghostscript` and `LibreOffice` installed and accessible in your system's PATH.

---

## How to Run the Application

Because DoctorPDF is a decoupled full-stack application relying on background workers, you will need to run three separate services simultaneously (typically in three separate terminal windows).

### 1. Start the Redis Server
Redis is crucial. It powers the caching layer, the API rate-limiters, and the asynchronous background job queues (`asynq`).
- If you have Docker installed, you can start Redis instantly via:
  ```bash
  docker run -p 6379:6379 -d redis
  ```
- Alternatively, if you have Redis installed locally, start your `redis-server`.

### 2. Start the Go Backend
The backend handles authentication, rate-limiting, file streaming, and spins up the background worker pool for PDF manipulation.
1. Open a new terminal and navigate to the backend directory:
   ```bash
   cd backend-go
   ```
2. Download Go dependencies:
   ```bash
   go mod tidy
   ```
3. Start the server (runs on `http://localhost:8080`):
   ```bash
   go run main.go
   ```

### 3. Start the Next.js Frontend
The frontend features a stunning Dark Mode UI with Glassmorphism and Framer Motion animations.
1. Open a new terminal and navigate to the frontend directory:
   ```bash
   cd frontend-next
   ```
2. Install the required Node packages:
   ```bash
   npm install
   ```
3. Start the development server (runs on `http://localhost:3000`):
   ```bash
   npm run dev
   ```

---

## Using the App
Once everything is running, open your browser and navigate to:
**http://localhost:3000**

1. Create a new account or log in.
2. Navigate to the **Upload** page.
3. Drag and drop a PDF file (under 10MB) to watch the real-time upload progress bar.
4. Your uploaded and processed files will immediately appear in your **Dashboard**, pulled directly from the blazing-fast Redis cache!

## Running Tests
To verify the integrity of the backend API and ensure edge cases (like unauthorized access, fake PDF files, and memory limits) are handled correctly:
```bash
cd backend-go
go test ./handlers -v
```
