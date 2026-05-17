# GridShare - Distributed Computing Power Sharing Platform

[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL%203.0-green.svg)](LICENSE)
[![Commercial License](https://img.shields.io/badge/License-Commercial%20License-blue.svg)](LICENSE-COMMERCIAL)

English | [简体中文](README.zh-CN.md)

GridShare is an open-source distributed computing power sharing platform. Users can share their idle CPU/GPU resources by installing the client, making them available for others who need computing power.

## 🌟 Features

- **Distributed Computing**: Share and rent computing resources across the network
- **Docker Sandbox**: Secure task execution with isolated containers
- **Real-time Monitoring**: WebSocket-based real-time log streaming
- **Points System**: Built-in incentive mechanism with points economy
- **Multi-platform Support**: Windows, macOS, Linux support
- **Web Console**: Modern React-based management interface
- **CLI Tool**: Powerful command-line interface for automation

## 🏗️ Architecture

```
GridShare/
├── server/          # Go backend service (Gin + GORM + Redis)
├── web/             # React Web console (Vite + MUI + Tailwind)
├── cli/             # Go CLI tool (Cobra)
├── shared/          # Shared type definitions and protobufs
└── docs/            # Documentation
```

## 🚀 Quick Start

### Prerequisites

- Go 1.22+
- Node.js 20+ LTS
- pnpm 8+
- Docker 25.0+
- PostgreSQL 16+
- Redis 7+

### Local Development

1. **Clone the repository**
```bash
git clone https://github.com/gridshare/gridshare.git
cd gridshare
```

2. **Start infrastructure services**
```bash
docker-compose up -d
```

3. **Configure environment**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run the server**
```bash
cd server
go mod download
go run main.go
```

5. **Run the web console**
```bash
cd web
pnpm install
pnpm dev
```

6. **Build the CLI**
```bash
cd cli
go mod download
go build -o gridshare
```

## 📚 Documentation

- [Architecture Design](docs/ARCHITECTURE.md) - System architecture and design documents
- [API Documentation](docs/API.md) - REST API reference
- [Development Guide](docs/DEVELOPMENT.md) - Development setup and guidelines
- [Deployment Guide](docs/DEPLOYMENT.md) - Production deployment instructions

## 🔧 Configuration

Key environment variables (see `.env.example` for full list):

| Variable | Description | Default |
|----------|-------------|---------|
| `GRIDSHARE_SERVER_PORT` | Server listen port | `8080` |
| `GRIDSHARE_DB_HOST` | PostgreSQL host | `localhost` |
| `GRIDSHARE_REDIS_HOST` | Redis host | `localhost` |
| `GRIDSHARE_JWT_SECRET` | JWT signing key | (required) |

## 🧪 Testing

```bash
# Run server tests
cd server && go test ./...

# Run web tests
cd web && pnpm test

# Run integration tests
cd server && go test -tags=integration ./...
```

## 📦 Building

```bash
# Build all components
./scripts/build-all.sh

# Build specific platform
cd cli && make build-linux-amd64
```

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) first.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Commit Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/):
- `feat`: New features
- `fix`: Bug fixes
- `docs`: Documentation updates
- `style`: Code style (no functional changes)
- `refactor`: Code refactoring
- `test`: Test-related changes
- `chore`: Build/tooling changes

## 📄 License

This project uses a **dual licensing** model:

- **Non-Commercial / Open Source**: [GNU Affero General Public License v3.0 (AGPL-3.0)](LICENSE) — Free for personal, educational, and research use. Commercial users must comply with AGPL-3.0 obligations (including source code disclosure) or obtain a commercial license.
- **Commercial**: [Commercial License](LICENSE-COMMERCIAL) — Required for commercial use without AGPL-3.0 obligations. Contact [andykoko](https://github.com/andykoko) for licensing.

> **What counts as commercial use?** Using GridShare in a commercial SaaS product, integrating it into a paid product/service, or providing paid computing services powered by GridShare.

## 🙏 Acknowledgments

- [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [GORM](https://gorm.io/) - ORM library for Go
- [React](https://react.dev/) - UI library
- [MUI](https://mui.com/) - React component library
- [Tailwind CSS](https://tailwindcss.com/) - Utility-first CSS framework

## 📧 Contact

- GitHub Issues: [Report bugs or request features](https://github.com/gridshare/gridshare/issues)
- Discussions: [Join the conversation](https://github.com/gridshare/gridshare/discussions)

---

Made with ❤️ by the GridShare community
