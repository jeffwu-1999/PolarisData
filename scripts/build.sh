#!/bin/bash
set -e

echo "=== Building Polaris Frontend ==="
cd web
npm install
npm run build
echo "=== Frontend built to web/dist/ ==="

echo "=== Copying frontend assets for Go embed ==="
cd ..
rm -rf cmd/polaris-api/frontend_dist
cp -r web/dist cmd/polaris-api/frontend_dist
echo "=== Copied to cmd/polaris-api/frontend_dist/ ==="

echo "=== Building Polaris Go Binary ==="
go build -o polaris ./cmd/polaris-api/
echo "=== Build complete: polaris binary ==="

echo "=== Cleaning up embed copy ==="
rm -rf cmd/polaris-api/frontend_dist
echo "=== Done ==="