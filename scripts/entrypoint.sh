#!/bin/sh

# Exit immediately if a command exits with a non-zero status
set -e

# Construct DB_URL
DB_URL="postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=$DB_SSLMODE"

echo "Waiting for database to be ready at $DB_HOST:$DB_PORT..."

# Use a simple netcat check to wait for Postgres
while ! nc -z $DB_HOST $DB_PORT; do
  sleep 1
done

echo "Database is ready. Running migrations..."

# Run migrations using the migrate tool
/usr/local/bin/migrate -path ./migrations -database "$DB_URL" up

echo "Migrations completed successfully. Starting TaskFlow API..."

# Start the application
exec ./taskflow
