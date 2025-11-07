#!/bin/bash

# Script để generate Ent code từ schema
# Usage: ./scripts/ent-generate.sh [service]
# Example: ./scripts/ent-generate.sh trainer

set -e

SERVICE=${1:-trainer}

if [ "$SERVICE" != "trainer" ] && [ "$SERVICE" != "trainings" ] && [ "$SERVICE" != "users" ]; then
    echo "Error: Service must be one of: trainer, trainings, users"
    exit 1
fi

SCHEMA_DIR="internal/${SERVICE}/adapters/ent/schema"

if [ ! -d "$SCHEMA_DIR" ]; then
    echo "Error: Schema directory not found: $SCHEMA_DIR"
    echo "Please create schema files first"
    exit 1
fi

echo "Generating Ent code for $SERVICE service..."
echo "Schema directory: $SCHEMA_DIR"

cd "internal/${SERVICE}/adapters/ent"

# Check if ent CLI is installed
if ! command -v ent &> /dev/null; then
    echo "Ent CLI not found. Installing..."
    go install entgo.io/ent/cmd/ent@latest
fi

# Generate code
ent generate ./schema

echo "✅ Ent code generated successfully!"
echo ""
echo "Next steps:"
echo "1. Review generated code in internal/${SERVICE}/adapters/ent/"
echo "2. Update go.mod: go mod tidy"
echo "3. Run tests to verify everything works"
