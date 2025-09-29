#!/bin/bash

# Mobile Phone Subscription Management System - Startup Script
# This script sets up and starts the complete system with persistent database

set -e

echo "🚀 เริ่มระบบจัดการเบอร์มือถือ"
echo "================================"

# Create necessary directories
echo "📁 สร้างโฟลเดอร์ที่จำเป็น..."
mkdir -p data/mongodb data/mongodb-config backups scripts logs

# Set permissions
chmod +x start.sh
chmod 755 data/mongodb data/mongodb-config backups

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker ไม่ได้ทำงาน กรุณาเปิด Docker Desktop ก่อน"
    exit 1
fi

echo "✅ Docker พร้อมใช้งาน"

# Stop any existing containers
echo "🛑 หยุดคอนเทนเนอร์เดิม (ถ้ามี)..."
docker-compose down --remove-orphans 2>/dev/null || true

# Remove any existing containers and networks
echo "🗑️  ลบคอนเทนเนอร์เดิม..."
docker system prune -f 2>/dev/null || true

# Build and start services
echo "🏗️  สร้างและเริ่มบริการ..."
docker-compose up --build -d

# Wait for services to start
echo "⏳ รอให้บริการเริ่มทำงาน..."
sleep 10

# Check service health
echo "🔍 ตรวจสอบสถานะบริการ..."

# Check MongoDB
if docker-compose exec -T mongodb mongosh --eval "db.runCommand('ping')" --quiet > /dev/null 2>&1; then
    echo "✅ MongoDB: ทำงานปกติ"
else
    echo "❌ MongoDB: มีปัญหา"
    echo "📝 ตรวจสอบล็อก: docker-compose logs mongodb"
fi

# Check Backend
if curl -s http://localhost:8080/api/health > /dev/null 2>&1; then
    echo "✅ Backend API: ทำงานปกติ"
else
    echo "❌ Backend API: มีปัญหา"
    echo "📝 ตรวจสอบล็อก: docker-compose logs backend"
    echo "⏳ รออีก 10 วินาที..."
    sleep 10
    if curl -s http://localhost:8080/api/health > /dev/null 2>&1; then
        echo "✅ Backend API: ทำงานปกติแล้ว"
    else
        echo "❌ Backend API: ยังมีปัญหา"
    fi
fi

# Check Frontend
if curl -s http://localhost:3000 > /dev/null 2>&1; then
    echo "✅ Frontend: ทำงานปกติ"
else
    echo "❌ Frontend: มีปัญหา"
    echo "📝 ตรวจสอบล็อก: docker-compose logs frontend"
fi

echo ""
echo "🎉 ระบบพร้อมใช้งาน!"
echo "================================"
echo "🌐 Frontend: http://localhost:3000"
echo "🔧 Backend API: http://localhost:8080"
echo "📊 Health Check: http://localhost:8080/api/health"
echo "🗄️  MongoDB: localhost:27017"
echo ""
echo "📋 คำสั่งที่มีประโยชน์:"
echo "  - ดูสถานะ: docker-compose ps"
echo "  - ดูล็อก: docker-compose logs [service]"
echo "  - หยุดระบบ: docker-compose down"
echo "  - รีสตาร์ท: docker-compose restart [service]"
echo "  - เข้า MongoDB: docker-compose exec mongodb mongosh"
echo ""
echo "💾 ข้อมูลจะถูกเก็บไว้ในโฟลเดอร์ data/ และ backups/"
echo "🔄 ระบบสำรองข้อมูลอัตโนมัติเวลา 02:00 น."
echo ""
echo "✨ ใช้งานได้เลย!"