#!/usr/bin/env bash

# Script to start the React + TypeScript Frontend Development Server (Vite)

set -e

echo "====================================================="
echo " 🚀 Starting StreamPulse React TypeScript Frontend (Vite)"
echo "====================================================="

cd frontend

if [ ! -d "node_modules" ]; then
    echo "Installing frontend dependencies..."
    npm install
fi

echo "Starting Vite Dev Server on http://localhost:3000/ ..."
npm run dev
