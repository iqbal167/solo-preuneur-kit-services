#!/bin/bash

# Generate pgpassfile from environment variables
echo "🔐 Generating PgAdmin password file..."

# Load environment variables
if [ -f .env ]; then
    export $(grep -v '^#' .env | xargs)
fi

# Set defaults
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}

# Generate pgpassfile (simple format without comments)
echo "postgres:5432:*:${DB_USER}:${DB_PASSWORD}" > scripts/pgadmin/pgpassfile

echo "✅ Generated pgpassfile with user: ${DB_USER}"
echo "📁 File: scripts/pgadmin/pgpassfile"
