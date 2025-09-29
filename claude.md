# Claude Web Application Structure

## 🧱 Project Structure Overview

```
claude-app/
├── backend/                  # Golang Fiber server
│   ├── cmd/                  # Main application entry point
│   ├── config/               # Configuration files
│   ├── controllers/          # Route handlers
│   ├── models/               # MongoDB models
│   ├── routes/               # Route definitions
│   ├── services/             # Business logic (e.g., Telegram alert)
│   ├── utils/                # Utility functions (e.g., date calculations)
│   └── main.go
│
├── frontend/                 # Nuxt.js Frontend
│   ├── components/
│   ├── pages/
│   ├── layouts/
│   ├── plugins/
│   └── nuxt.config.ts
│
├── docker/
│   ├── backend.Dockerfile
│   ├── frontend.Dockerfile
│   └── docker-compose.yml
│
├── .env
└── README.md
```

## 🧾 MongoDB Schema Design (models/subscription.go)

```go
// Subscription represents user subscription data
type Subscription struct {
    ID             primitive.ObjectID `bson:"_id,omitempty"`
    PhoneNumber    string             `bson:"phone_number"`
    Category       string             `bson:"category"`
    Carrier        string             `bson:"carrier"`
    Promotion      string             `bson:"promotion"`
    Price          float64            `bson:"price"`
    StartDate      time.Time          `bson:"start_date"`
    ExpiryDate     time.Time          `bson:"expiry_date"`
    SimExpiryDate  time.Time          `bson:"sim_expiry_date"`
    CreatedAt      time.Time          `bson:"created_at"`
}
```

> `ExpiryDate` = `StartDate + 30 days` (calculated automatically)

## ⚙️ Features

- ✅ CRUD เบอร์มือถือพร้อมหมวดหมู่ / โปร / ค่ายมือถือ
- ✅ คำนวณวันหมดอายุโปรอัตโนมัติ (เพิ่ม 30 วัน)
- ✅ ระบบแจ้งเตือน Telegram เมื่อโปรใกล้หมดอายุ
- ✅ Export ข้อมูล (CSV/JSON)
- ✅ แยกระบบตามหมวด (รองรับเพิ่มอีก 10 หมวดในอนาคต)

## 📦 หมวดหมู่หลัก (เริ่มต้น 10 หมวด)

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

> หมวดหมู่สามารถเพิ่มได้แบบ dynamic ผ่าน frontend

## 📤 Export Functionality

- Export to CSV / JSON โดยเลือกช่วงเวลา / หมวดหมู่

## 🔔 Telegram Notification Logic

- ใช้ Telegram Bot API
- รัน scheduler (cron) เพื่อตรวจสอบทุกวันว่าโปรใกล้หมดหรือยัง (ภายใน 5 วัน)
- ถ้าใช่ -> ส่งข้อความแจ้งเตือน

## 🐳 Docker Setup

### docker/backend.Dockerfile
```dockerfile
FROM golang:1.20-alpine

WORKDIR /app

COPY backend/go.mod .
COPY backend/go.sum .
RUN go mod download

COPY backend .

RUN go build -o main ./cmd/main.go

CMD ["./main"]
```

### docker/frontend.Dockerfile
```dockerfile
FROM node:18-alpine

WORKDIR /app
COPY frontend .

RUN npm install
RUN npm run build

EXPOSE 3000
CMD ["npm", "run", "start"]
```

### docker/docker-compose.yml
```yaml
version: '3.8'

services:
  backend:
    build:
      context: ..
      dockerfile: docker/backend.Dockerfile
    ports:
      - "8080:8080"
    env_file:
      - ../.env
    depends_on:
      - mongo

  frontend:
    build:
      context: ..
      dockerfile: docker/frontend.Dockerfile
    ports:
      - "3000:3000"
    depends_on:
      - backend

  mongo:
    image: mongo:5
    ports:
      - "27017:27017"
    volumes:
      - mongo_data:/data/db

volumes:
  mongo_data:
```

## 📝 .env Example
```env
MONGO_URI=mongodb://mongo:27017/claude
PORT=8080
TELEGRAM_BOT_TOKEN=your_bot_token
TELEGRAM_CHAT_ID=your_chat_id
```

---

หากต้องการเริ่มต้นพัฒนา สามารถระบุว่าให้ช่วยเขียนส่วน backend / frontend / บางส่วนของ feature ได้เลย

