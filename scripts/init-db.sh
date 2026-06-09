#!/bin/bash

echo "Initializing PostgreSQL database..."

docker-compose up -d

sleep 5

echo "Database is ready. Running migrations..."

cd backend
go run main.go migrate

echo "Migrations completed. Importing seed data..."

go run main.go seed

echo "Seed data imported successfully."
echo "Database initialization completed."