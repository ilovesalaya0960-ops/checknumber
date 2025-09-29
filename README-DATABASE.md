# 📱 ระบบจัดการเบอร์มือถือ - คู่มือฐานข้อมูล

## 🎯 ระบบฐานข้อมูลแบบถาวร (Persistent Database)

ระบบนี้ได้รับการออกแบบให้มีการจัดเก็บข้อมูลแบบถาวรบน localhost เพื่อใช้งานจริง พร้อมระบบสำรองข้อมูลและการกู้คืนแบบครบครัน

## 🏗️ โครงสร้างระบบ

```
web check number/
├── 📁 data/                     # ข้อมูลถาวร
│   ├── mongodb/                 # ข้อมูล MongoDB
│   └── mongodb-config/          # การตั้งค่า MongoDB
├── 📁 backups/                  # ไฟล์สำรองข้อมูล
├── 📁 scripts/                  # สคริปต์เริ่มต้น
│   └── init-mongo.js           # สคริปต์สร้างฐานข้อมูล
├── 🐳 docker-compose.yml        # การตั้งค่า Docker
├── 🚀 start.sh                  # สคริปต์เริ่มระบบ
└── 📄 .env                     # การตั้งค่าสภาพแวดล้อม
```

## 🚀 การเริ่มใช้งาน

### วิธีที่ 1: ใช้สคริปต์อัตโนมัติ (แนะนำ)

```bash
cd "/Users/chakkapong/Desktop/web check number"
chmod +x start.sh
./start.sh
```

### วิธีที่ 2: เริ่มด้วยตนเอง

```bash
# สร้างโฟลเดอร์ข้อมูล
mkdir -p data/mongodb data/mongodb-config backups

# เริ่มบริการ
docker-compose up --build -d

# ตรวจสอบสถานะ
docker-compose ps
```

## 🗄️ ข้อมูลฐานข้อมูล

### การเข้าถึง MongoDB

```bash
# เชื่อมต่อผ่าน Docker
docker-compose exec mongodb mongosh

# เชื่อมต่อจากภายนอก
mongosh "mongodb://admin:password123@localhost:27017/mobile_subscription?authSource=admin"
```

### โครงสร้างฐานข้อมูล

```javascript
// Collection: subscriptions
{
  _id: ObjectId,
  phone_number: String,     // เบอร์มือถือ (unique)
  category: String,         // หมวดหมู่
  carrier: String,          // ค่ายมือถือ (AIS, TRUE, DTAC, NT)
  promotion: String,        // ชื่อโปรโมชั่น
  price: Number,           // ราคา
  start_date: Date,        // วันเริ่มโปร
  expiry_date: Date,       // วันหมดอายุโปร (start_date + 30 วัน)
  sim_expiry_date: Date,   // วันหมดอายุซิม
  created_at: Date         // วันที่สร้างข้อมูล
}

// Collection: settings
{
  _id: "telegram_config",
  bot_token: String,
  chat_id: String,
  notification_enabled: Boolean,
  notification_days_before: Number,
  daily_check_time: String
}

// Collection: audit_logs
{
  _id: ObjectId,
  action: String,
  user_id: String,
  timestamp: Date,
  details: Object
}
```

## 💾 ระบบสำรองข้อมูล

### การสำรองข้อมูลแบบอัตโนมัติ

```bash
# API Endpoint สำหรับสำรองข้อมูล
POST http://localhost:8080/api/backup

# การตั้งค่าในไฟล์ .env
AUTO_BACKUP_ENABLED=true
AUTO_BACKUP_TIME=02:00
BACKUP_RETENTION_DAYS=30
```

### การสำรองข้อมูลด้วยตนเอง

```bash
# ผ่าน API
curl -X POST http://localhost:8080/api/backup

# ผ่าน MongoDB Tools
docker-compose exec mongodb mongodump --db mobile_subscription --out /data/backup/
```

### การกู้คืนข้อมูล

```bash
# ดูรายการไฟล์สำรอง
curl http://localhost:8080/api/backups

# กู้คืนข้อมูล
curl -X POST http://localhost:8080/api/restore \
  -H "Content-Type: application/json" \
  -d '{"backup_file": "backup_20240928_140000.json", "overwrite": true}'
```

## 🔧 การตั้งค่าขั้นสูง

### การเปลี่ยนพอร์ต

แก้ไขไฟล์ `docker-compose.yml`:
```yaml
ports:
  - "27017:27017"  # MongoDB
  - "8080:8080"    # Backend
  - "3000:3000"    # Frontend
```

### การเปลี่ยนรหัสผ่านฐานข้อมูล

1. แก้ไขไฟล์ `.env`:
```env
MONGO_URI=mongodb://admin:NEW_PASSWORD@localhost:27017/mobile_subscription?authSource=admin
```

2. แก้ไขไฟล์ `docker-compose.yml`:
```yaml
environment:
  MONGO_INITDB_ROOT_PASSWORD: NEW_PASSWORD
```

3. ลบข้อมูลเดิมและสร้างใหม่:
```bash
docker-compose down -v
sudo rm -rf data/mongodb/*
docker-compose up --build -d
```

## 📊 การตรวจสอบและบำรุงรักษา

### คำสั่งที่มีประโยชน์

```bash
# ตรวจสอบสถานะระบบ
curl http://localhost:8080/api/health

# ดูการใช้พื้นที่ข้อมูล
du -sh data/mongodb

# ดูล็อกระบบ
docker-compose logs mongodb
docker-compose logs backend
docker-compose logs frontend

# รีสตาร์ทบริการ
docker-compose restart mongodb
docker-compose restart backend
docker-compose restart frontend

# ทำความสะอาดระบบ
docker system prune -f
```

### การปรับแต่งประสิทธิภาพ

```bash
# เพิ่ม Memory สำหรับ MongoDB
echo 'MONGO_OPTS="--wiredTigerCacheSizeGB 2"' >> .env

# เพิ่ม CPU Limit
# แก้ไขใน docker-compose.yml
resources:
  limits:
    cpus: '2.0'
    memory: 4G
```

## 🔒 ความปลอดภัย

### การตั้งค่าไฟร์วอลล์

```bash
# อนุญาตเฉพาะ localhost
sudo ufw allow from 127.0.0.1 to any port 27017
sudo ufw allow from 127.0.0.1 to any port 8080
sudo ufw allow from 127.0.0.1 to any port 3000
```

### การเข้ารหัสข้อมูล

แก้ไขไฟล์ `docker-compose.yml`:
```yaml
command: --auth --storageEngine wiredTiger --wiredTigerCollectionConfig blockCompressor=zstd
```

## 🆘 การแก้ไขปัญหา

### MongoDB ไม่เริ่มทำงาน

```bash
# ตรวจสอบสิทธิ์โฟลเดอร์
sudo chown -R 999:999 data/mongodb

# ลบข้อมูลเสียหายและเริ่มใหม่
docker-compose down -v
rm -rf data/mongodb/*
docker-compose up --build -d
```

### Backend เชื่อมต่อฐานข้อมูลไม่ได้

```bash
# ตรวจสอบการเชื่อมต่อ
docker-compose exec backend ping mongodb

# ตรวจสอบ DNS
docker-compose exec backend nslookup mongodb
```

### ข้อมูลหายหลังรีสตาร์ท

```bash
# ตรวจสอบ Volume
docker volume ls
docker volume inspect "web check number_mongodb_data"

# ตรวจสอบการ Mount
docker-compose exec mongodb df -h
```

## 📞 การสนับสนุน

- 📧 รายงานปัญหา: [GitHub Issues](https://github.com/your-repo/issues)
- 📚 เอกสาร: ดูไฟล์ README.md หลัก
- 🔧 การตั้งค่า: ดูไฟล์ CLAUDE.md

---

## ✨ คุณสมบัติเด่น

- ✅ ข้อมูลถาวรไม่หายหลังรีสตาร์ท
- ✅ ระบบสำรองข้อมูลอัตโนมัติ
- ✅ การกู้คืนข้อมูลง่ายดาย
- ✅ ความปลอดภัยสูง
- ✅ ตรวจสอบสถานะระบบแบบเรียลไทม์
- ✅ รองรับการขยายระบบ

**🎉 พร้อมใช้งานระบบจัดการเบอร์มือถือแบบ Production!**