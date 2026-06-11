#!/bin/bash

# ===================================================
# Portfolio App — Setup & Run Script
# ===================================================

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${CYAN}"
echo "╔══════════════════════════════════════╗"
echo "║     🚀 Portfolio App Setup           ║"
echo "║     Golang + SvelteKit               ║"
echo "╚══════════════════════════════════════╝"
echo -e "${NC}"

# Check Go
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go tidak ditemukan. Install Go 1.22+ dari https://golang.org/dl/${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Go: $(go version | awk '{print $3}')${NC}"

# Check Node
if ! command -v node &> /dev/null; then
    echo -e "${RED}❌ Node.js tidak ditemukan. Install dari https://nodejs.org${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Node: $(node --version)${NC}"

echo ""
echo -e "${YELLOW}📦 Menginstall backend dependencies...${NC}"
cd backend
go mod tidy
cd ..

echo -e "${YELLOW}📦 Menginstall frontend dependencies...${NC}"
cd frontend
npm install
cd ..

echo ""
echo -e "${GREEN}✅ Setup selesai!${NC}"
echo ""
echo -e "${CYAN}Cara menjalankan:${NC}"
echo ""
echo "  Terminal 1 (Backend):"
echo -e "  ${YELLOW}cd backend && go run cmd/main.go${NC}"
echo ""
echo "  Terminal 2 (Frontend):"
echo -e "  ${YELLOW}cd frontend && npm run dev${NC}"
echo ""
echo "  Buat admin pertama (sekali saja):"
echo -e "  ${YELLOW}curl -X POST http://localhost:8080/api/auth/register -H 'Content-Type: application/json' -d '{\"username\":\"admin\",\"password\":\"admin123\"}'${NC}"
echo ""
echo -e "${CYAN}URL:${NC}"
echo "  🌐 Website  : http://localhost:5173"
echo "  🔐 Admin    : http://localhost:5173/admin/login"
echo "  🔧 API      : http://localhost:8080/api"
echo ""
