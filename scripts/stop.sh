#!/bin/bash

# Define paths to the docker-compose directories
BASE_DIR="/mnt/software/source-code"
KESTRA_DIR="$BASE_DIR/allwin-software/g15-infra/kestra"
ELASTIC_DIR="$BASE_DIR/allwin-software/g15-infra/elastic-search"
POSTGRES_DIR="$BASE_DIR/allwin-software/g15-infra/postgres"

echo "🛑 Stopping TalentFlow infrastructure containers..."

# 1. Stop Kestra
echo "----------------------------------------"
echo "⚙️ Stopping Kestra..."
if [ -d "$KESTRA_DIR" ]; then
    cd "$KESTRA_DIR" || exit
    docker compose down
else
    echo "Warning: Kestra directory not found at $KESTRA_DIR"
fi

# 2. Stop Postgres
echo "----------------------------------------"
echo "🐘 Stopping Postgres..."
if [ -d "$POSTGRES_DIR" ]; then
    cd "$POSTGRES_DIR" || exit
    # Postgres uses a dot in the filename
    docker compose -f docker.compose.yml down
else
    echo "Warning: Postgres directory not found at $POSTGRES_DIR"
fi

# 3. Stop Elasticsearch
echo "----------------------------------------"
echo "🔍 Stopping Elasticsearch..."
if [ -d "$ELASTIC_DIR" ]; then
    cd "$ELASTIC_DIR" || exit
    # Elasticsearch uses a dot in the filename
    docker compose -f docker.compose.yml down
else
    echo "Warning: Elasticsearch directory not found at $ELASTIC_DIR"
fi

echo "----------------------------------------"
echo "✅ All infrastructure services stopped."
echo "----------------------------------------"
