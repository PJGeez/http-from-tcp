#!/usr/bin/env bash

set -e

echo "====================================================="
echo " 🚀 Running Postman CLI (Newman) E2E Test Suite"
echo "====================================================="

npx -y newman run backend/tests/postman_collection.json

echo "====================================================="
echo " 🎉 Newman E2E Test Execution Completed Successfully!"
echo "====================================================="
