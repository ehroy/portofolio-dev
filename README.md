# 🚀 Portfolio App — Golang + Svelte

Website portfolio profesional dengan fitur admin panel lengkap. Dibangun dengan **Golang (Gin)** di backend dan **SvelteKit** di frontend.

---

## ✨ Fitur

### Public (Pengunjung)
- 🏠 **Homepage** — Hero section dengan profil, statistik, portfolio unggulan, & artikel terbaru
- 🎨 **Portfolio** — Filter berdasarkan kategori, tampilkan semua proyek
- 📝 **Artikel/Blog** — Daftar artikel & halaman detail dengan Markdown support
- 📄 **Download CV** — Tombol download CV langsung dari website
- 📱 **Responsive** — Tampil sempurna di semua device

### Admin Panel
- 🔐 **Autentikasi** — Login JWT yang aman
- 👤 **Manajemen Profil** — Edit nama, bio, skills, social links, upload foto & CV
- 🎨 **Manajemen Portfolio** — CRUD lengkap, upload gambar, tandai unggulan, urutkan
- 📝 **Manajemen Artikel** — CRUD, editor Markdown, publish/draft, auto-slug
- 📊 **Dashboard** — Statistik & aksi cepat

---

## 🛠 Tech Stack

| Layer | Teknologi |
|-------|-----------|
| Backend | Go 1.22, Gin, GORM, SQLite, JWT |
| Frontend | SvelteKit, TypeScript |
| Database | SQLite (mudah pindah ke PostgreSQL) |
| Deploy | Docker, Docker Compose, Nginx |

---

## 🚀 Cara Menjalankan (Development)

### Prasyarat
- Go 1.22+
- Node.js 18+
- npm

### 1. Clone & Install

```bash
git clone <repo-url>
cd portfolio

# Install semua dependencies sekaligus
make install
```

### 2. Jalankan Development Server

```bash
# Jalankan backend & frontend sekaligus
make dev

# Atau jalankan terpisah:
make backend   # Terminal 1 → http://localhost:8080
make frontend  # Terminal 2 → http://localhost:5173
```

### 3. Buat Admin Pertama

Setelah server berjalan, jalankan perintah ini **sekali saja**:

```bash
make seed
# Username: admin | Password: admin123
```

Atau manual via curl:
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

> ⚠️ Endpoint register hanya bisa dipakai **satu kali** (saat belum ada admin). Setelah itu otomatis ditutup.

### 4. Akses

| URL | Keterangan |
|-----|-----------|
| http://localhost:5173 | Website public |
| http://localhost:5173/admin/login | Login admin |
| http://localhost:5173/admin | Dashboard admin |
| http://localhost:8080/api | API backend |

---

## 🐳 Deploy dengan Docker

```bash
# Build & jalankan semua service
docker-compose up -d --build

# Akses di http://localhost (port 80)
```

---

## 📁 Struktur Project

```
portfolio/
├── backend/
│   ├── cmd/
│   │   └── main.go              # Entry point & router
│   ├── internal/
│   │   ├── handlers/
│   │   │   ├── auth.go          # Login, register, JWT
│   │   │   ├── profile.go       # CRUD profil, upload foto/CV
│   │   │   ├── portfolio.go     # CRUD portfolio, upload gambar
│   │   │   └── article.go       # CRUD artikel, slugify
│   │   ├── middleware/
│   │   │   └── auth.go          # JWT middleware
│   │   ├── models/
│   │   │   └── models.go        # Database models (GORM)
│   │   └── repository/
│   │       └── database.go      # DB connection & migration
│   ├── Dockerfile
│   └── go.mod
│
├── frontend/
│   └── src/
│       ├── lib/
│       │   ├── api/index.ts     # API client functions
│       │   └── stores/auth.ts   # Auth state management
│       └── routes/
│           ├── +layout.svelte   # Root layout + navbar
│           ├── +page.svelte     # Homepage
│           ├── portfolio/       # Portfolio public pages
│           ├── articles/        # Article public pages
│           └── admin/           # Admin panel pages
│               ├── +layout.svelte
│               ├── +page.svelte (dashboard)
│               ├── login/
│               ├── profile/
│               ├── portfolios/
│               └── articles/
│
├── Makefile                     # Shortcut commands
├── docker-compose.yml
├── nginx.conf
└── README.md
```

---

## 🔌 API Endpoints

### Auth
| Method | Endpoint | Keterangan |
|--------|----------|-----------|
| POST | `/api/auth/register` | Buat admin (sekali saja) |
| POST | `/api/auth/login` | Login, dapat JWT token |
| GET | `/api/auth/me` | Info user login |
| PUT | `/api/auth/change-password` | Ganti password |

### Profile
| Method | Endpoint | Auth |
|--------|----------|------|
| GET | `/api/profile` | Public |
| PUT | `/api/admin/profile` | ✅ Admin |
| POST | `/api/admin/profile/avatar` | ✅ Admin |
| POST | `/api/admin/profile/cv` | ✅ Admin |
| GET | `/api/cv/download` | Public |

### Portfolio
| Method | Endpoint | Auth |
|--------|----------|------|
| GET | `/api/portfolios` | Public |
| GET | `/api/portfolios/:id` | Public |
| POST | `/api/admin/portfolios` | ✅ Admin |
| PUT | `/api/admin/portfolios/:id` | ✅ Admin |
| DELETE | `/api/admin/portfolios/:id` | ✅ Admin |
| POST | `/api/admin/portfolios/:id/image` | ✅ Admin |

### Artikel
| Method | Endpoint | Auth |
|--------|----------|------|
| GET | `/api/articles` | Public (hanya published) |
| GET | `/api/articles/:slug` | Public |
| POST | `/api/admin/articles` | ✅ Admin |
| PUT | `/api/admin/articles/:id` | ✅ Admin |
| DELETE | `/api/admin/articles/:id` | ✅ Admin |

---

## 🔐 Keamanan

- Password di-hash menggunakan **bcrypt**
- Autentikasi dengan **JWT token** (expire 24 jam)
- CORS hanya mengizinkan origin yang terdaftar
- File upload dibatasi jenis dan ukurannya
- Endpoint register otomatis ditutup setelah admin dibuat

---

## 🗄 Pindah ke PostgreSQL

Di `repository/database.go`, ganti:

```go
// SQLite (default)
DB, err = gorm.Open(sqlite.Open("portfolio.db"), &gorm.Config{})

// PostgreSQL
import "gorm.io/driver/postgres"
dsn := "host=localhost user=postgres password=secret dbname=portfolio port=5432 sslmode=disable"
DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
```

Dan di `go.mod`, ganti `gorm.io/driver/sqlite` dengan `gorm.io/driver/postgres`.

---

## 📝 Lisensi

MIT License — bebas digunakan dan dimodifikasi.
