#!/bin/bash
# Setup GridShare development environment
set -e

echo "🛠️  Setting up GridShare development environment"
echo "================================================="

# Check prerequisites
echo ""
echo "Checking prerequisites..."

command -v go &> /dev/null && echo "✅ Go $(go version | awk '{print $3}')" || echo "❌ Go not found"
command -v node &> /dev/null && echo "✅ Node $(node --version)" || echo "❌ Node not found"
command -v pnpm &> /dev/null && echo "✅ pnpm $(pnpm --version)" || echo "❌ pnpm not found"
command -v docker &> /dev/null && echo "✅ Docker $(docker --version | awk '{print $3}')" || echo "❌ Docker not found"

# Start infrastructure services
echo ""
echo "🐳 Starting infrastructure services..."
docker-compose up -d

echo ""
echo "⏳ Waiting for PostgreSQL to be ready..."
until docker-compose exec -T postgres pg_isready -U gridshare &> /dev/null; do
    sleep 1
done
echo "✅ PostgreSQL is ready"

echo "⏳ Waiting for Redis to be ready..."
until docker-compose exec -T redis redis-cli ping &> /dev/null; do
    sleep 1
done
echo "✅ Redis is ready"

# Install web dependencies
echo ""
echo "📦 Installing web dependencies..."
cd web
pnpm install
cd ..

# Copy environment file
if [ ! -f .env ]; then
    echo ""
    echo "📄 Creating .env file..."
    cp .env.example .env
    echo "✅ .env created. Please review and update settings."
fi

echo ""
echo "✅ Development environment setup complete!"
echo ""
echo "To start the server:"
echo "  cd server && go run main.go"
echo ""
echo "To start the web console:"
echo "  cd web && pnpm dev"
echo ""
echo "To build the CLI:"
echo "  cd cli && make build"
