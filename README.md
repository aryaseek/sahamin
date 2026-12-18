# Sahamin

Aplikasi analisis saham (demo, data dummy). Backend Go + PostgreSQL, menyediakan REST API untuk daftar saham dan harga harian (OHLCV), serta halaman web dengan candlestick chart.

> Semua data bersifat dummy dan hanya untuk pembelajaran. Bukan rekomendasi investasi.

## Fitur

- Daftar saham (kode, nama, sektor)
- Harga harian per saham (open, high, low, close, volume)
- Halaman chart: list saham + candlestick (sedang dikerjakan)
- Seeder untuk mengisi data saham dan harga
- AI agent untuk tanya-jawab seputar saham (rencana, lihat bagian AI agent)

## Tech stack

- Go 1.22+ (`net/http`, routing dengan method dan path value)
- PostgreSQL
- [pgx v5](https://github.com/jackc/pgx) (`pgxpool`)
- [godotenv](https://github.com/joho/godotenv) untuk membaca `.env`
- [TradingView Lightweight Charts](https://tradingview.github.io/lightweight-charts/) untuk chart di frontend
- [Ollama](https://ollama.com/) untuk menjalankan LLM lokal (rencana)

## Struktur project

```
sahamin/
├── main.go                 # entry point HTTP server
├── cmd/
│   └── seeder/main.go      # entry point seeder
├── internal/
│   ├── config/             # baca .env, rakit DSN
│   ├── database/           # koneksi database (pgxpool)
│   ├── model/              # struct data (Stock, Price, ...)
│   ├── repository/         # query ke database
│   └── handler/            # HTTP handler (API dan halaman)
├── templates/              # template HTML
├── data/
│   └── stocks.json         # data awal saham untuk seeder
├── schema.sql              # skema database
├── .env                    # konfigurasi lokal (jangan di-commit)
└── go.mod
```

Alur request: `handler` menerima request, memanggil `repository` untuk query ke DB, lalu mengirim hasilnya sebagai JSON.

## Persiapan

### 1. Prasyarat

- Go 1.22 atau lebih baru (`go version`)
- PostgreSQL yang sudah berjalan

### 2. Konfigurasi

Buat file `.env` di root project:

```env
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=test_stocks
DB_SSLMODE=disable
```

Pastikan `.env` ada di `.gitignore`.

### 3. Database

Buat database, lalu jalankan `schema.sql` (lewat `psql` atau Query Tool di pgAdmin):

```bash
psql -U postgres -c "CREATE DATABASE test_stocks;"
psql -U postgres -d test_stocks -f schema.sql
```

`schema.sql` aman dijalankan berulang kali.

### 4. Dependency

```bash
go mod tidy
```

### 5. Seeder

Mengisi tabel `stocks` dari `data/stocks.json` dan menggenerate data harga dummy:

```bash
go run ./cmd/seeder
```

Jalankan dari root project, karena path `data/stocks.json` relatif terhadap tempat program dijalankan.

### 6. Jalankan server

```bash
go run .
```

Buka `http://localhost:8080` (sesuaikan dengan `PORT` di `.env`).

## API

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/api/stocks` | Daftar semua saham |
| GET | `/api/stocks/{code}` | Detail satu saham. 404 jika tidak ada |
| GET | `/api/stocks/{code}/prices` | Harga harian satu saham |

Kode saham tidak case-sensitive (`bbca` dan `BBCA` sama).

### Query parameter `/prices`

| Parameter | Format | Default |
|---|---|---|
| `start` | `YYYY-MM-DD` | 1 bulan dari hari ini |
| `end` | `YYYY-MM-DD` | hari ini |

Format tanggal yang salah atau `start` setelah `end` menghasilkan status 400.

### Contoh

```bash
curl localhost:8080/api/stocks
curl localhost:8080/api/stocks/BBCA
curl "localhost:8080/api/stocks/BBCA/prices?start=2025-01-01&end=2025-03-31"
```

Contoh respons `/api/stocks/BBCA`:

```json
{
  "code": "BBCA",
  "name": "Bank Central Asia Tbk",
  "sector": "Financials",
  "has_prices": true
}
```

Catatan: harga dalam rupiah (bilangan bulat), volume dalam lot.

## Skema database

| Tabel | Isi |
|---|---|
| `users` | akun pengguna |
| `stocks` | master emiten (`code`, `name`, `sector`, `has_prices`) |
| `prices` | OHLCV harian per saham |
| `watchlist` | saham favorit per user |
| `brokers` | master kode broker |
| `broker_activity` | aktivitas broker per saham per hari (bandarmologi, mock) |

Detail lengkap ada di `schema.sql`.

## AI agent (rencana)

Agent tanya-jawab saham yang berjalan di LLM lokal lewat Ollama, memakai model kecil (model dipilih belakangan). Agent memakai pola tool use: LLM memilih tool, backend Go menjalankannya, hasilnya dikembalikan ke LLM sampai jawaban siap.

Tool yang direncanakan (memanggil repository yang sudah ada):

| Tool | Sumber data |
|---|---|
| Daftar dan cari saham | `stocks` |
| Detail saham | `stocks` |
| Harga historis | `prices` |
| Aktivitas broker | `broker_activity` |
| Watchlist user | `watchlist` |

Rencana awal: agent hanya membaca data (tidak mengubah apa pun), dan jawabannya menyebut bahwa data adalah dummy.

## Status

- [x] Koneksi database, config dari `.env`
- [x] Seeder saham
- [x] API: daftar saham, detail saham, harga harian
- [x] Halaman chart (list saham + candlestick)
- [ ] Autentikasi dan watchlist
- [ ] Bandarmologi (broker activity)
- [ ] AI agent (Ollama, model kecil)

## Catatan pengembangan

- Jalankan perintah `go run` dari root project agar path `templates/` dan `data/` terbaca.
- Template HTML memakai `html/template`, jadi hindari menulis `{{` di dalam JS atau CSS.
