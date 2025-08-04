#!/bin/bash
set -e

DATA_DIR="./test"
DATA_NAME="test"

echo "POST ingestion JSON..."
curl -v -X POST -F "files=@$DATA_DIR/$DATA_NAME.json" http://localhost:8080/ingest
echo -e "\n"

echo "POST ingestion CSV..."
curl -v -X POST -F "files=@$DATA_DIR/$DATA_NAME.csv" http://localhost:8080/ingest
echo -e "\n"

echo "GET balance driver1 daily..."
curl -v "http://localhost:8080/balances?driver_id=driver1&period=daily"
echo -e "\n"

echo "GET balance driver2 daily..."
curl -v "http://localhost:8080/balances?driver_id=driver2&period=daily"
echo -e "\n"

