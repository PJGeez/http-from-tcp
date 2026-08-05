#!/usr/bin/env bash

# End-to-End Microservices Health Check Script using curl

set -e

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "====================================================="
echo " 🔍 Running StreamPulse E2E Microservices Health Check"
echo "====================================================="

check_endpoint() {
    local name="$1"
    local url="$2"
    local expected_code="${3:-200}"

    echo -n "Checking $name ($url)... "
    HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$url" || echo "000")

    if [ "$HTTP_CODE" -eq "$expected_code" ]; then
        echo -e "${GREEN}PASSED ($HTTP_CODE)${NC}"
    else
        echo -e "${RED}FAILED (Got $HTTP_CODE, Expected $expected_code)${NC}"
        return 1
    fi
}

# 1. API Gateway (Port 8000)
check_endpoint "1. API Gateway Health" "http://localhost:8000/api/gateway/health" 200
check_endpoint "   API Gateway Metrics" "http://localhost:8000/metrics" 200
check_endpoint "   API Gateway Dashboard UI" "http://localhost:8000/" 200

# 2. Upload Microservice (Port 8081)
check_endpoint "2. Upload Service Health" "http://localhost:8081/health" 200
check_endpoint "   Upload Service Metrics" "http://localhost:8081/metrics" 200

# 3. Transcoder Worker (Port 8082)
check_endpoint "3. Transcoder Worker Health" "http://localhost:8082/health" 200
check_endpoint "   Transcoder Worker Metrics" "http://localhost:8082/metrics" 200

# 4. HLS Stream Service (Port 8083)
check_endpoint "4. Streaming Service Health" "http://localhost:8083/health" 200
check_endpoint "   Streaming Service Metrics" "http://localhost:8083/metrics" 200

# 5. Analytics Service (Port 8084)
check_endpoint "5. Analytics Service Health" "http://localhost:8084/health" 200
check_endpoint "   Analytics Service Metrics" "http://localhost:8084/metrics" 200
check_endpoint "   Analytics Recommendations API" "http://localhost:8084/api/recommendations" 200
check_endpoint "   Analytics Video Catalog API" "http://localhost:8084/api/videos" 200

# 6. Prometheus Scraper Dashboard (Port 9090)
check_endpoint "6. Prometheus Scraper UI" "http://localhost:9090/-/healthy" 200

echo "====================================================="
echo -e "${GREEN}🎉 All Microservice & Prometheus Metrics Endpoints Are Operational!${NC}"
echo "====================================================="
