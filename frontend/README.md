# Whiz Frontend

React frontend for the Whiz messaging app.

## Local setup

1. Copy `.env.example` to `.env`.
2. Set the backend URLs:

```env
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080/ws
```

3. Install dependencies:

```powershell
npm install
```

4. Run the frontend:

```powershell
npm run dev
```

The app will run at:

```text
http://localhost:5173
```

## Backend expectation

The Go backend should be running on port `8080`, or the `.env` values should be changed to match the backend host and port.
