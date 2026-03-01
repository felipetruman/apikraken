#!/bin/bash
set -e

echo "🐙 ApiKraken Production Deploy Script"
echo "======================================"

# Configuration
SERVER=${1:-"user@your-server.com"}
DEPLOY_DIR=${2:-"/opt/apikraken"}
VERSION=${3:-"latest"}

echo "📦 Building production image..."
docker build -f Dockerfile.prod -t apikraken:${VERSION} .
docker tag apikraken:${VERSION} apikraken:latest

echo "💾 Saving image..."
docker save apikraken:${VERSION} | gzip > apikraken-${VERSION}.tar.gz

echo "🚀 Deploying to ${SERVER}..."
scp apikraken-${VERSION}.tar.gz ${SERVER}:${DEPLOY_DIR}/
scp docker-compose.prod.yml ${SERVER}:${DEPLOY_DIR}/
scp -r configs ${SERVER}:${DEPLOY_DIR}/
scp -r nginx ${SERVER}:${DEPLOY_DIR}/
scp -r monitoring ${SERVER}:${DEPLOY_DIR}/

echo "🔄 Starting services on remote..."
ssh ${SERVER} << EOF
  cd ${DEPLOY_DIR}
  docker load < apikraken-${VERSION}.tar.gz
  docker compose -f docker-compose.prod.yml down
  docker compose -f docker-compose.prod.yml up -d
  docker compose -f docker-compose.prod.yml ps
EOF

echo "✅ Deploy completed successfully!"
echo ""
echo "🌐 Access points:"
echo "   - API: http://${SERVER}/api"
echo "   - Web UI: http://${SERVER}"
echo "   - Kibana: http://${SERVER}:5601"
echo "   - Grafana: http://${SERVER}:3000"
echo "   - Prometheus: http://${SERVER}:9090"
