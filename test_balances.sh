#!/bin/bash

# Configuration
BASE_URL="http://localhost:8080"  # Remplacez par l'URL réelle de votre backend
DRIVER_ID="driver1"
PERIOD="daily"  # Peut être "daily" ou "weekly"

# Requête GET
curl -X GET "$BASE_URL/balances?driver_id=$DRIVER_ID&period=$PERIOD"
echo ""

