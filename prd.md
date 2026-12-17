Product Requirements Document (PRD)
Nama Proyek: Sistem Penyewaan Alat Berat, Maintenance, & Monitoring (heavy-equipment-app)
Platform Deployment: Vercel Serverless (Golang)
Modul Eksternal: [github.com/felinonino500-maker/felino-mod](https://github.com/felinonino500-maker/felino-mod)
Sumber Referensi: Notebook alat berat (sumber: Aplikasi Sewa Alat Berat Vercel).
1. Ringkasan Produk & Tujuan
Aplikasi backend berbasis Golang yang dijalankan sebagai Serverless Function di Vercel untuk mengelola operasional armada alat berat secara terpusat. Sistem ini mengintegrasikan modul felino-mod ke dalam arsitektur HTTP handler Go dan menyatukan tiga pilar utama: Inventaris & Penyewaan, Maintenance, serta Monitoring Telemetri.
2. Ruang Lingkup Fitur (MVP)
A. Manajemen Armada & Penyewaan
 * Melihat daftar unit alat berat beserta status terkini (available, rented, maintenance), kategori (seperti Excavator, Bulldozer, Crane), dan tarif sewa harian (daily_rate).
 * Membuat transaksi pemesanan/penyewaan baru (RentalOrder) untuk pelanggan dengan rentang tanggal (start_date, end_date), total biaya (total_cost), dan status awal active.
B. Manajemen Maintenance
 * Melihat daftar riwayat dan jadwal perawatan unit (MaintenanceLog).
 * Menjadwalkan/mencatat log maintenance baru dengan tipe preventive (servis berkala) atau corrective (perbaikan), deskripsi pekerjaan, waktu terjadwal (scheduled_at), dan status (scheduled, in_progress, done).
C. Monitoring Armada & Telemetri
 * Menyediakan endpoint ringkasan telemetri armada mencakup jumlah total unit (total_units), data telemetri per unit, dan stempel waktu (timestamp).
 * Memantau indikator operasional utama setiap unit: Hour Meter (hour_meter), level bahan bakar (fuel_level, 0–100), dan lokasi/site (location).
3. Arsitektur & Struktur Proyek
Proyek mengikuti konvensi Go Serverless di Vercel dengan satu entry point yang menangani perutean di bawah prefix /api:
 * api/index.go — Entry point serverless (func Handler(w http.ResponseWriter, r *http.Request)), pengaturan header CORS & JSON, integrasi felino-mod, serta routing endpoint.
 * models/types.go — Definisi struct data Equipment, RentalOrder, dan MaintenanceLog.
 * go.mod — Konfigurasi modul Go (heavy-equipment-app, Go 1.22) dan dependensi [github.com/felinonino500-maker/felino-mod](https://github.com/felinonino500-maker/felino-mod).
 * vercel.json — Aturan rewrite agar /api/(.*) diteruskan ke /api/index.go.
4. Spesifikasi API Endpoint
| Method & Endpoint | Fungsi | Catatan Implementasi Saat Ini |
|---|---|---|
| GET /api/equipments | Mengambil daftar unit alat berat beserta status dan telemetri dasar | Mengembalikan { "data": equipments } |
| GET /api/monitoring | Mengambil data telemetri (Hour Meter, BBM, lokasi) & ringkasan armada | Mengembalikan total_units, telemetry, dan timestamp (RFC3339) |
| GET /api/maintenance | Mengambil daftar jadwal dan log maintenance | Mengembalikan { "data": maintenances } |
| POST /api/maintenance | Menambahkan jadwal/log maintenance baru | Menghasilkan ID MT-<HHMMSS> dan mengembalikan status 201 Created |
| POST /api/rentals | Membuat order penyewaan alat berat baru | Menghasilkan ID RNT-<HHMMSS>, set status active, dan mengembalikan 201 Created |
5. Integrasi Modul felino-mod & Deployment
 * Akses Modul Privat: Jika [github.com/felinonino500-maker/felino-mod](https://github.com/felinonino500-maker/felino-mod) bersifat privat, konfigurasi GOPRIVATE=[github.com/felinonino500-maker/](https://github.com/felinonino500-maker/)* dan kredensial/PAT GitHub perlu disiapkan pada lingkungan build Vercel serta go get dijalankan secara lokal sebelum deploy.
 * Titik Integrasi di Handler: Fungsi helper, logger, middleware autentikasi, atau utilitas lain dari felino-mod dipanggil di dalam handler.Handler pada api/index.go (detail fungsi spesifik belum tercantum pada sumber dan perlu disesuaikan dengan API yang diekspor repositori).
 * Persistensi Data Produksi: Penyimpanan in-memory pada contoh awal hanya cocok untuk pengujian/prototipe; untuk lingkungan produksi di Vercel, data perlu dihubungkan ke database eksternal seperti Supabase, Neon, atau Firebase.
6. Batasan & Langkah Lanjutan (Out of Scope MVP Saat Ini)
 * Belum mencakup autentikasi/otorisasi pengguna, pembaruan status unit otomatis saat order sewa/maintenance dibuat, maupun notifikasi alert ambang batas Hour Meter/BBM secara otomatis.
 * Langkah berikutnya: Konfirmasikan fungsi/package yang diekspor oleh felino-mod dan tentukan database target (misalnya Supabase, Neon, atau Firebase) agar PRD ini bisa diturunkan menjadi spesifikasi teknis rinci.