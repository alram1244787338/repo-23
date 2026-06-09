#!/bin/bash

echo "Starting backend server..."

cd backend
go run main.go serve &

echo "Backend server started on port 8080"

sleep 2

echo "Starting frontend development server..."

cd frontend
npm run dev &

echo "Frontend server started on port 5173"
echo "Application is ready. Open http://localhost:5173 in your browser."