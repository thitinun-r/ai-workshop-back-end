# Fiber Backend Server

## ตั้งค่า (Setup)

### ข้อกำหนด (Requirements)
- Go 1.21 หรือใหม่กว่า
- Fiber v2

### วิธีการติดตั้ง (Installation)

```bash
# 1. Clone repository (if from git)
git clone <repository-url>
cd back-end

# 2. ติดตั้ง dependencies
go mod download
go mod tidy

# 3. สร้างไฟล์ .env (สำหรับ environment variables)
cp .env.example .env

# 4. รันเซิร์ฟเวอร์
go run main.go
```

## API Endpoints

### Health Check
- **GET** `/health` - ตรวจสอบสถานะของเซิร์ฟเวอร์

### Users API (v1)
- **GET** `/api/v1/users` - ดึงข้อมูลผู้ใช้ทั้งหมด
- **GET** `/api/v1/users/:id` - ดึงข้อมูลผู้ใช้ตาม ID
- **POST** `/api/v1/users` - สร้างผู้ใช้ใหม่
- **PUT** `/api/v1/users/:id` - อัปเดตข้อมูลผู้ใช้
- **DELETE** `/api/v1/users/:id` - ลบผู้ใช้

## โครงสร้างโปรเจคต์ (Project Structure)

```
.
├── main.go                 # จุดเริ่มต้นของแอปพลิเคชัน
├── go.mod                  # Go module configuration
├── go.sum                  # Go dependencies checksums
├── README.md              # เอกสารโปรเจค
├── .env.example           # Environment variables template
├── .gitignore             # Git ignore file
├── config/
│   └── config.go          # Configuration management
├── middleware/
│   └── middleware.go      # Middleware setup (CORS, Logger, etc.)
├── routes/
│   └── routes.go          # Route definitions
├── handlers/              # (ไว้สำหรับ handlers ในอนาคต)
└── public/                # (ไว้สำหรับ static files)
```

## Middleware ที่ใช้
- **Logger** - บันทึกการร้องขอ (HTTP request logging)
- **CORS** - อนุญาตการร้องขอจากต้นทางอื่น

## Development

### โครงสร้างการพัฒนา
1. เพิ่ม routes ใน `routes/routes.go`
2. สร้าง handlers ใน `handlers/` directory
3. เพิ่ม middleware ใน `middleware/middleware.go`
4. ตั้งค่า environment variables ใน `.env`

## ดูเพิ่มเติม
- [Fiber Documentation](https://docs.gofiber.io/)
- [Go Documentation](https://golang.org/doc/)

