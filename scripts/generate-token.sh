#!/bin/bash
# Simple script to generate a JWT token for testing
# Requires: jq, openssl

SECRET="${JWT_SECRET:-your-secret-key-change-in-production}"
PAYLOAD='{"sub":"test-user","exp":'$(($(date +%s) + 3600))'}'

HEADER='{"alg":"HS256","typ":"JWT"}'
HEADER_B64=$(echo -n "$HEADER" | base64 | tr -d '=' | tr '/+' '_-' | tr -d '\n')
PAYLOAD_B64=$(echo -n "$PAYLOAD" | base64 | tr -d '=' | tr '/+' '_-' | tr -d '\n')

SIGNATURE=$(echo -n "$HEADER_B64.$PAYLOAD_B64" | openssl dgst -sha256 -hmac "$SECRET" -binary | base64 | tr -d '=' | tr '/+' '_-' | tr -d '\n')

TOKEN="$HEADER_B64.$PAYLOAD_B64.$SIGNATURE"
echo "Bearer $TOKEN"
