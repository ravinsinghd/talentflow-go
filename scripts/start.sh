#!/bin/bash

# Define paths to the docker-compose directories
BASE_DIR="/mnt/software/source-code"
KESTRA_DIR="$BASE_DIR/allwin-software/g15-infra/kestra"
ELASTIC_DIR="$BASE_DIR/allwin-software/g15-infra/elastic-search"
POSTGRES_DIR="$BASE_DIR/allwin-software/g15-infra/postgres"

# Check if docker is running
if ! docker info > /dev/null 2>&1; then
    echo "Error: Docker is not running. Please start Docker first."
    exit 1
fi

echo "🚀 Starting TalentFlow infrastructure containers..."

# 1. Start Elasticsearch
echo "----------------------------------------"
echo "🔍 Starting Elasticsearch..."
if [ -d "$ELASTIC_DIR" ]; then
    cd "$ELASTIC_DIR" || exit
    # Elasticsearch uses a dot in the filename
    docker compose -f docker.compose.yml up -d
else
    echo "Warning: Elasticsearch directory not found at $ELASTIC_DIR"
fi

# 2. Start Postgres
echo "----------------------------------------"
echo "🐘 Starting Postgres..."
if [ -d "$POSTGRES_DIR" ]; then
    cd "$POSTGRES_DIR" || exit
    # Postgres uses a dot in the filename
    docker compose -f docker.compose.yml up -d
else
    echo "Warning: Postgres directory not found at $POSTGRES_DIR"
fi

# 3. Start Kestra
echo "----------------------------------------"
echo "⚙️ Starting Kestra..."
if [ -d "$KESTRA_DIR" ]; then
    cd "$KESTRA_DIR" || exit
    docker compose up -d
else
    echo "Warning: Kestra directory not found at $KESTRA_DIR"
fi

echo "----------------------------------------"
echo "✅ All infrastructure services are starting up!"
echo "Elasticsearch: https://localhost:9200"
echo "Kestra: http://localhost:8222"
echo "Postgres: localhost:5432"
echo "----------------------------------------"
