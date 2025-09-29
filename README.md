# ระบบจัดการเบอร์มือถือ

ระบบจัดการโปรโมชั่นเบอร์มือถือ ที่สามารถติดตามวันหมดอายุ แจ้งเตือนผ่าน Telegram และส่งออกข้อมูลได้

## 🚀 Features

- ✅ จัดการข้อมูลเบอร์มือถือและโปรโมชั่น (CRUD)
- ✅ คำนวณวันหมดอายุโปรอัตโนมัติ (เพิ่ม 30 วัน)
- ✅ ระบบแจ้งเตือน Telegram เมื่อโปรใกล้หมดอายุ
- ✅ Export ข้อมูล (CSV/JSON)
- ✅ แยกหมวดหมู่ (10 หมวด พร้อมขยายได้)
- ✅ ค้นหาและกรองข้อมูล
- ✅ Dashboard แสดงโปรที่ใกล้หมดอายุ

## 🛠 Tech Stack

**Backend:**
- Go 1.20 + Fiber Framework
- MongoDB
- Telegram Bot API

**Frontend:**
- Nuxt.js 3
- Tailwind CSS
- TypeScript

**DevOps:**
- Docker & Docker Compose
- Multi-stage builds

## 📦 Project Structure

```
mobile-subscription-system/
├── backend/                  # Golang Fiber API
│   ├── cmd/main.go          # Application entry point
│   ├── config/              # Database configuration
│   ├── controllers/         # API controllers
│   ├── models/              # Data models
│   ├── routes/              # Route definitions
│   ├── services/            # Business logic (Telegram)
│   └── utils/               # Utility functions
│
├── frontend/                 # Nuxt.js Frontend
│   ├── components/          # Vue components
│   ├── pages/               # Route pages
│   ├── composables/         # API composables
│   ├── types/               # TypeScript types
│   └── assets/              # Static assets
│
├── docker/                   # Docker configuration
│   ├── backend.Dockerfile
│   ├── frontend.Dockerfile
│   ├── docker-compose.yml
│   └── docker-compose.dev.yml
│
├── .env.example
└── README.md
```

## 🚀 Quick Start

### 1. Clone & Setup

```bash
git clone <repository-url>
cd mobile-subscription-system
cp .env.example .env
```

### 2. Configure Environment

Edit `.env` file:

```env
MONGO_URI=mongodb://localhost:27017/claude
PORT=8080
TELEGRAM_BOT_TOKEN=your_bot_token
TELEGRAM_CHAT_ID=your_chat_id
API_BASE_URL=http://localhost:8080/api
```

### 3. Run with Docker (Recommended)

**Production:**
```bash
docker-compose -f docker/docker-compose.yml up -d
```

**Development:**
```bash
docker-compose -f docker/docker-compose.dev.yml up -d
```

### 4. Manual Setup (Alternative)

**Backend:**
```bash
cd backend
go mod download
go run cmd/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

## 🔗 Access Points

- **Frontend:** http://localhost:3000
- **Backend API:** http://localhost:8080/api
- **MongoDB Admin:** http://localhost:8081 (dev mode)

## 📊 API Endpoints

### Subscriptions
- `GET /api/subscriptions` - Get all subscriptions
- `POST /api/subscriptions` - Create subscription
- `GET /api/subscriptions/:id` - Get subscription by ID
- `PUT /api/subscriptions/:id` - Update subscription
- `DELETE /api/subscriptions/:id` - Delete subscription
- `GET /api/subscriptions/expiring` - Get expiring subscriptions
- `GET /api/subscriptions/export` - Export data

### Reference Data
- `GET /api/categories` - Get all categories
- `GET /api/carriers` - Get all carriers

## 🔔 Telegram Setup

1. Create a bot via [@BotFather](https://t.me/botfather)
2. Get your chat ID from [@userinfobot](https://t.me/userinfobot)
3. Add credentials to `.env` file

## 📤 Data Export

Support for CSV and JSON export with filtering options:
- Category filter
- Date range filter
- Format selection (CSV/JSON)

## 🏗 Development

### Backend Development

```bash
cd backend
go mod tidy
go run cmd/main.go
```

### Frontend Development

```bash
cd frontend
npm install
npm run dev
```

### Docker Development

```bash
# Start development environment
docker-compose -f docker/docker-compose.dev.yml up -d

# View logs
docker-compose -f docker/docker-compose.dev.yml logs -f

# Stop services
docker-compose -f docker/docker-compose.dev.yml down
```

## 📱 Categories (หมวดหมู่)

1. เบอร์หลัก
2. เบอร์สำรอง
3. เบอร์ลูกค้า
4. เบอร์ใช้งานแคมเปญ
5. เบอร์ขาย
6. เบอร์โปรเสริม
7. เบอร์ IoT
8. เบอร์แอดมิน
9. เบอร์ซัพพอร์ต
10. เบอร์ทดลอง

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `MONGO_URI` | MongoDB connection string | `mongodb://localhost:27017/claude` |
| `PORT` | Backend server port | `8080` |
| `TELEGRAM_BOT_TOKEN` | Telegram bot token | - |
| `TELEGRAM_CHAT_ID` | Telegram chat ID for notifications | - |
| `API_BASE_URL` | Frontend API base URL | `http://localhost:8080/api` |

## 📈 Production Deployment

1. **Prepare Environment:**
   ```bash
   cp .env.example .env
   # Edit .env with production values
   ```

2. **Deploy with Docker:**
   ```bash
   docker-compose -f docker/docker-compose.yml up -d
   ```

3. **Monitor Services:**
   ```bash
   docker-compose -f docker/docker-compose.yml ps
   docker-compose -f docker/docker-compose.yml logs -f
   ```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Troubleshooting

### Common Issues

**MongoDB Connection:**
- Ensure MongoDB is running
- Check connection string in `.env`

**Telegram Notifications:**
- Verify bot token and chat ID
- Test bot permissions

**Docker Issues:**
- Check Docker is running
- Verify port availability
- Review Docker logs

### Support

For technical support or questions, please create an issue in the repository.# Auto-push enabled via post-commit hook
