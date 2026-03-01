#!/bin/bash
set -e

echo "🐙 Quick Deploy - ApiKraken"
echo "============================"

# Check if .env exists
if [ ! -f .env ]; then
    echo "❌ .env file not found. Creating from template..."
    cat > .env << 'EOF'
# ApiKraken Production Environment
APIKRAKEN_ENV=production
APIKRAKEN_LOG_LEVEL=info
GRAFANA_PASSWORD=change-me-in-production
EOF
    echo "⚠️  Please edit .env file with your settings"
    exit 1
fi

# Load environment
export $(cat .env | grep -v '^#' | xargs)

echo "🏗️  Building and starting services..."
docker compose -f docker-compose.prod.yml build --no-cache
docker compose -f docker-compose.prod.yml up -d

echo "⏳ Waiting for services to be healthy..."
sleep 30

echo "📊 Service status:"
docker compose -f docker-compose.prod.yml ps

echo ""
echo "✅ ApiKraken is running!"
echo ""
echo "📍 Access URLs:"
echo "   API:        http://localhost:8080"
echo "   Web UI:     http://localhost"
echo "   Kibana:     http://localhost:5601"
echo "   Grafana:    http://localhost:3000"
echo "   Prometheus: http://localhost:9090"
echo ""
echo "🔧 Useful commands:"
echo "   View logs:  docker compose -f docker-compose.prod.yml logs -f"
echo "   Stop:       docker compose -f docker-compose.prod.yml down"
echo "   Restart:    docker compose -f docker-compose.prod.yml restart"
