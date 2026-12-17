# Product Requirements Document (PRD): AETERNA

**Versi Dokumen:** 1.0
**Tanggal:** 17 Desember 2026
**Repositori GitHub:** `https://github.com/troybhareswara/aeterna-fashion.git` (Public)
**Domain Produksi Target:** `https://aeterna.bhareswara.site`
**Target Infrastruktur:** Azure Virtual Machine (Free Tier, 1 GiB RAM, 64 GB Premium SSD P6)

---

## 1. Identitas & Visi Produk

**AETERNA** adalah platform e-commerce untuk brand fashion luxury yang terinspirasi oleh estetika rumah mode Saint Laurent (YSL): tegas, monokrom, dan bergaya *Brutalist Parisian Editorial*. Seluruh antarmuka menempatkan fotografi produk dan kampanye sebagai fokus visual utama, sementara elemen UI ditahan dalam palet akromatik murni.

### 1.1 Arah Visual & Sistem Desain
- **Acuan Utama:** [DESIGN.md](./DESIGN.md) dipadukan dengan filter kualitas **`antislop` (Mode: DURING)** sejak tahap perencanaan hingga verifikasi akhir.
- **Keputusan Pemilik Produk (`R-37`):** Mengikuti spesifikasi [DESIGN.md](./DESIGN.md) semirip mungkin, termasuk mempertahankan label CTA editorial asli (`DISCOVER`, `EXPLORE`, `VIEW`), estetika input garis bawah murni tanpa cincin fokus berwarna, serta token `#767676` pada area putih `#FFFFFF`, sambil tetap melarang karakter *em dash* pada teks baru dan menjaga seluruh kontrol tetap dapat dioperasikan lewat keyboard.
- **Identitas Visual Inti:**
  - Palet akromatik: `#FFFFFF` (canvas), `#000000` (tinta utama dan tombol primer), `#F6F5F3` (latar studio produk `4:5`), serta panel kaca buram `rgba(255, 255, 255, 0.90)` dengan `backdrop-filter: blur(24px)` sesuai batas dosis (*max 1-2 permukaan aktif bersamaan*).
  - Geometri datar dan ortogonal: `border-radius: 0px` dan `box-shadow: none` pada seluruh kartu, tombol, input, mega-menu, dan drawer (pengecualian khusus hanya untuk radio button `14px` dan kontrol jeda media `32px`).
  - Skala tipografi mikro uppercase `10px-14px` (`HelveticaNeueLTStd` / `Helvetica Neue`) dengan spasi huruf `0.04em-0.06em`.
  - Wordmark brand **`AETERNA`** dirender sebagai inline SVG custom (`fill="currentColor"`) agar berubah presisi antara `#FFFFFF` di atas media gelap dan `#000000` di atas permukaan terang.
  - Aset tahap awal menggunakan foto dummy studio/editorial yang terkurasi (rasio exact `4:5`) dan dapat langsung diganti oleh Admin melalui Dashboard.
- **Parameter Liveliness (`antislop`):** `ENERGY 2 / RHYTHM 3 / MOTION 2` (komposisi bergantian antara frame kampanye `100vh` sticky, galeri editorial berjarak lebar `68px`, dan grid katalog edge-to-edge dengan garis pemisah putih `4px`; transisi arsitektural `250ms` tanpa efek *bounce*).
- **Mata Uang:** Rupiah Indonesia (**IDR / `Rp`**) dengan spasi wajib setelah simbol mata uang (contoh: `Rp 4.200.000`, `font-variant-numeric: tabular-nums`). Di database, seluruh nilai harga disimpan dalam bilangan bulat (`INTEGER`) rupiah penuh untuk mencegah galat pembulatan *floating-point*.

---

## 2. Peran Pengguna & Hak Akses (RBAC)

Aeterna memisahkan akses sistem menjadi tiga peran tegas yang divalidasi di tingkat middleware backend Go:

### 2.1 Guest (Pengunjung Publik)
- Menjelajahi Homepage editorial (`100vh` sticky campaign frames dan galeri koleksi).
- Membuka Mega-Menu kategori 6 kolom, Product Listing Page (PLP `4:5` grid dengan mode 3 kolom / 6 kolom), Search Drawer instan, dan Filter Drawer (gender, kategori, warna, material, rentang harga).
- Melihat Product Detail Page (PDP): galeri foto `4:5`, deskripsi editorial, komposisi material, dimensi, instruksi perawatan, serta pemilih varian ukuran/warna dengan status stok aktual.
- Mengelola Shopping Bag sementara di browser (tersimpan lokal dan otomatis digabung ke akun saat login).

### 2.2 Client (Pelanggan Terdaftar: `/account` & `/checkout`)
- **Autentikasi:** Registrasi, login, dan logout aman menggunakan hash password **Argon2id**, session cookie (`HttpOnly`, `Secure`, `SameSite=Lax`), serta proteksi token CSRF untuk setiap request mutasi.
- **Client Dashboard (`/account`):**
  1. **Profil & Akun:** Mengubah sapaan (`MR`, `MS`, `MX`, `I'D RATHER NOT SAY`), nama lengkap, nomor telepon, dan ganti password.
  2. **Buku Alamat (Address Book):** Menyimpan banyak alamat pengiriman Indonesia (label alamat, nama penerima, telepon, provinsi, kota/kabupaten, kecamatan, kode pos, alamat jalan, penanda alamat utama).
  3. **Wishlist Tersimpan:** Menyimpan dan menghapus produk favorit yang tersinkronisasi di database lintas perangkat.
  4. **Checkout (`/checkout`):** Validasi ketersediaan stok varian secara *real-time* (dengan penguncian stok sementara pada transaksi), ringkasan ongkos kirim, serta metode pembayaran MVP **Transfer Bank Manual + Unggah Bukti Bayar**. Backend menyediakan antarmuka `PaymentProvider` modular agar integrasi payment gateway (Midtrans / Xendit) dapat ditambahkan tanpa mengubah alur order.
  5. **Riwayat & Pelacakan Pesanan:** Daftar order lengkap, status progres (`PENDING_PAYMENT`, `PAYMENT_REVIEW`, `PAID`, `PROCESSING`, `SHIPPED`, `COMPLETED`, `CANCELLED`), informasi kurir & nomor resi, unggah bukti transfer, dan ringkasan invoice siap cetak.

### 2.3 Admin (Pengelola Brand: `/admin`)
- **Proteksi Akses:** Rute `/admin` dan seluruh endpoint `/api/admin/*` dilindungi middleware khusus role `ADMIN` di backend Go, dengan pencatatan setiap aksi perubahan ke tabel `audit_logs`.
- **Admin Dashboard (`/admin`):**
  1. **Manajemen Katalog Produk Detail:**
     - Data inti: Nama produk, slug URL, SKU induk (`sku_base`), koleksi/musim (misal `AUTUMN 26`), gender (`WOMEN`, `MEN`, `UNISEX`), kategori, harga IDR, status ketersediaan (`AVAILABLE`, `PRE-ORDER`, `ONLINE EXCLUSIVE`, `JOIN THE WAITLIST`, `ARCHIVED`), dan status publikasi (`DRAFT`, `PUBLISHED`).
     - Detail teknis fashion: Deskripsi editorial, komposisi material, dimensi produk, dan instruksi perawatan (*care instructions*).
     - **Matriks Varian & Stok per SKU:** Tambah/edit/hapus varian berdasarkan ukuran (`XS`, `S`, `M`, `L`, `XL`, ukuran sepatu, atau `ONE SIZE`), warna, material spesifik, override harga (opsional), `stock_on_hand`, `stock_reserved`, dan batas peringatan stok menipis (`low_stock_threshold`).
     - **Manajemen Multi-Foto (`4:5`):** Unggah, hapus, dan atur urutan foto per produk: 1 foto utama `STUDIO_CUTOUT` (tampil saat diam di atas `#F6F5F3`) serta hingga 4 foto `EDITORIAL_MODEL` (untuk *hover/swipe carousel* di PLP dan galeri PDP). Validasi ukuran file, cek *magic bytes* MIME (JPEG/PNG/WebP), dan penamaan file acak aman.
  2. **Manajemen Koleksi & Kampanye Homepage:** Mengatur urutan koleksi aktif, judul kampanye `100vh`, label tautan aksi, dan media hero.
  3. **Manajemen Pesanan & Verifikasi Pembayaran:** Filter pesanan per status, meninjau gambar bukti transfer pelanggan, menyetujui (`Approve`) atau menolak (`Reject`, yang otomatis mengembalikan stok tertahan ke `stock_on_hand`), serta mengisi nama kurir dan nomor resi.
  4. **Manajemen Pelanggan & Ringkasan Operasional:** Daftar pelanggan terdaftar beserta riwayat belanjanya, serta panel metrik nyata langsung dari database (pesanan menunggu verifikasi, total penjualan terverifikasi, dan daftar SKU dengan stok menipis).

---

## 3. Arsitektur Teknis (Optimasi VPS Azure Free Tier 1 GiB RAM)

Seluruh arsitektur dirancang agar berjalan cepat, stabil, dan bebas *Out-Of-Memory (OOM)* pada VM gratis Azure (`Standard_B1s` / seri burstable 1 GiB RAM).

### 3.1 Struktur Monorepo
```text
/
├── backend/              # API & business logic (Go single static binary)
├── frontend/             # Storefront & Dashboards (Astro + Svelte 5 Islands)
├── deploy/               # Caddyfile, systemd unit, script hardening VPS Ubuntu
├── .github/workflows/    # CI/CD build, deploy SSH, dan audit keamanan otomatis
├── DESIGN.md             # Spesifikasi token desain Brutalist Parisian Editorial
├── PRD.md                # Dokumen kebutuhan produk ini
└── .gitignore            # Daftar pengecualian file sensitif dan artefak build
```

### 3.2 Pilihan Teknologi & Alasan Performa
- **Backend (`/backend`):** **Go** (`net/http` standar + router `chi`, structured logging `log/slog`, driver SQLite murni tanpa CGO bila diperlukan untuk cross-compile cepat `CGO_ENABLED=0`). Dikompilasi menjadi 1 binary Linux mandiri yang mengonsumsi ~25-50 MB RAM.
- **Frontend (`/frontend`):** **Astro + Svelte 5 (`@astrojs/svelte`)**.
  - Halaman publik (Homepage, Koleksi, PLP, PDP) di-build sebagai aset statis ringan dengan beban JavaScript minimal.
  - Komponen interaktif kompleks (Mega-Menu, Search/Filter/Bag Drawers, Checkout, Client Dashboard, Admin Dashboard) dibangun menggunakan **Svelte 5 Islands** yang berkomunikasi langsung ke REST API Go (`/api/*`).
  - **Nol proses Node.js di VPS:** Seluruh hasil build Astro/Svelte adalah file statis (HTML/CSS/JS) yang disajikan langsung oleh Caddy.
- **Web Server & TLS (`/deploy/Caddyfile`):** **Caddy** berperan sebagai reverse proxy ke Go backend, penyaji aset statis frontend + media produk dengan kompresi `zstd`/`gzip`, dan penerbit otomatis sertifikat HTTPS Let's Encrypt untuk `aeterna.bhareswara.site` (dukungan HTTP/2 & HTTP/3).
- **Database:** **SQLite 3** dengan konfigurasi produksi:
  - `PRAGMA journal_mode = WAL;` (baca dan tulis berjalan paralel tanpa saling memblokir)
  - `PRAGMA synchronous = NORMAL;`
  - `PRAGMA foreign_keys = ON;`
  - `PRAGMA busy_timeout = 5000;`
  - Cadangan otomatis harian terkompresi via `systemd` timer.
- **Penyimpanan Media Produk:** Disimpan di SSD lokal VPS (`/var/lib/aeterna/media`, memanfaatkan alokasi gratis 64 GB Premium SSD P6 Azure) dan disajikan statis oleh Caddy dengan header `Cache-Control` panjang. Di kode Go, akses file diabstraksi melalui interface `StorageProvider` sehingga siap dipindah ke Cloudflare R2 atau S3 jika trafik dan katalog bertumbuh.

### 3.3 Anggaran Memori VPS (Total 1024 MB RAM + 2048 MB Swapfile)
| Komponen di VPS | Estimasi Konsumsi RAM | Catatan |
| :--- | :--- | :--- |
| Ubuntu Server Minimal + systemd + SSH | ~180 - 220 MB | Tanpa desktop/service tidak perlu |
| Caddy (Reverse Proxy + Static + Auto-TLS) | ~25 - 40 MB | Ditulis dengan Go, ringan |
| Aeterna Go Binary + SQLite WAL | ~25 - 50 MB | `MemoryMax=300M` di systemd |
| **Total Pemakaian Normal (Idle / Beban Ringan)** | **~230 - 310 MB** | **Sisa > 700 MB RAM bebas + 2 GB Swapfile** |

### 3.4 Topologi Domain & DNS
- Domain `bhareswara.site` dikelola di **Hostinger**.
- Subdomain **`aeterna.bhareswara.site`** diarahkan menggunakan **1 DNS `A` Record** menuju alamat IP Publik VPS Azure.
- Tidak ada proses build kode (`npm run build` / `go build`) di dalam VPS; seluruh kompilasi dilakukan di runner GitHub Actions.

---

## 4. Skema Database Inti (SQLite WAL)

| Tabel | Kolom Utama | Fungsi |
| :--- | :--- | :--- |
| `users` | `id`, `email` (UNIQUE), `password_hash`, `role` (`CLIENT`/`ADMIN`), `salutation`, `first_name`, `last_name`, `phone`, `created_at` | Data akun pelanggan dan administrator |
| `sessions` | `id_hash`, `user_id`, `expires_at`, `ip_address`, `user_agent`, `created_at` | Manajemen sesi login cookie terenkripsi |
| `addresses` | `id`, `user_id`, `label`, `recipient_name`, `phone`, `province`, `city`, `district`, `postal_code`, `street_address`, `is_default` | Buku alamat pengiriman pelanggan |
| `collections` | `id`, `slug`, `title`, `season_code`, `hero_media_url`, `cta_label`, `is_active`, `sort_order` | Koleksi musiman & frame kampanye Homepage |
| `categories` | `id`, `slug`, `name`, `gender`, `parent_id`, `sort_order` | Struktur navigasi Mega-Menu & filter kategori |
| `products` | `id`, `sku_base`, `slug`, `name`, `category_id`, `collection_id`, `price_idr`, `availability_status`, `publish_status`, `description`, `material_details`, `dimensions`, `care_instructions`, `created_at`, `updated_at` | Katalog produk fashion utama |
| `product_variants` | `id`, `product_id`, `sku` (UNIQUE), `size_label`, `color_label`, `material_label`, `price_override_idr`, `stock_on_hand`, `stock_reserved`, `low_stock_threshold` | Stok & varian detail per SKU |
| `product_media` | `id`, `product_id`, `role` (`STUDIO_CUTOUT`/`EDITORIAL_MODEL`), `file_path`, `alt_text`, `width`, `height`, `sort_order` | Galeri foto `4:5` produk |
| `wishlists` | `user_id`, `product_id`, `created_at` (Composite PK) | Daftar favorit pelanggan |
| `orders` | `id`, `order_number` (UNIQUE), `user_id`, `status`, `subtotal_idr`, `shipping_fee_idr`, `total_idr`, `shipping_snapshot_json`, `payment_method`, `payment_proof_path`, `courier_name`, `tracking_number`, `created_at`, `updated_at` | Transaksi pesanan, pembayaran, & pengiriman |
| `order_items` | `id`, `order_id`, `product_variant_id`, `product_name_snapshot`, `sku_snapshot`, `size_snapshot`, `unit_price_idr`, `quantity` | Snapshot rincian barang per pesanan |
| `audit_logs` | `id`, `actor_user_id`, `action`, `entity_type`, `entity_id`, `metadata_json`, `created_at` | Jejak audit aksi Admin dan keamanan |

---

## 5. Otomatisasi GitHub (CI/CD), Audit Keamanan, & Hardening VPS

Karena repositori `troybhareswara/aeterna-fashion` berstatus **Public**, seluruh fitur keamanan bawaan GitHub dapat diaktifkan gratis dan dikombinasikan dengan tool audit open-source:

### 5.1 Pipeline Audit Keamanan Otomatis (GitHub Actions)
1. **SAST (Static Application Security Testing):**
   - **GitHub CodeQL** untuk bahasa `go` dan `javascript-typescript` (berjalan setiap `push`, `pull_request`, dan jadwal mingguan).
   - **`gosec`** untuk mendeteksi pola kode berisiko khusus pada backend Go.
2. **Audit Dependensi & CVE (SCA):**
   - **`govulncheck`** (basis data kerentanan resmi tim Go).
   - **Dependabot** (`.github/dependabot.yml`) memantau pembaruan keamanan mingguan untuk ekosistem `gomod`, `npm`, dan `github-actions`.
   - **Dependency Review Action** di setiap Pull Request untuk memblokir dependensi dengan CVE tingkat tinggi/kritis.
3. **Secret Scanning & Supply-Chain Security:**
   - **`Gitleaks`** di GitHub Actions untuk mencegah kebocoran `.env`, token, atau kunci SSH ke riwayat Git.
   - **`Trivy`** memindai kerentanan pada filesystem dan file konfigurasi infrastruktur (`/deploy`).
   - Prinsip *least privilege* pada semua workflow (`permissions: contents: read` secara default) dan pembatasan versi action.

### 5.2 Pipeline CI/CD (Zero-Build-On-VPS)
1. Setiap `push` ke branch `main` memicu pengujian unit (`go test ./...`), linting, build frontend Astro/Svelte, dan kompilasi static binary Go (`GOOS=linux GOARCH=amd64 CGO_ENABLED=0`).
2. Jika seluruh tes dan security gate lulus, artefak binary + folder static `dist/` dikirim ke VPS Azure melalui user deploy SSH terbatas (tanpa akses root penuh).
3. Service `aeterna.service` di-restart dan diverifikasi dengan *healthcheck* otomatis (`GET /api/health`); jika gagal, sistem mempertahankan rilis sebelumnya.

### 5.3 Keamanan Aplikasi (OWASP) & Hardening VPS Azure
- **Aplikasi:** 100% *parameterized SQL queries*, hash password Argon2id, proteksi CSRF, *rate limiting* di endpoint autentikasi dan checkout, validasi *magic bytes* pada file unggahan (bukti bayar & foto produk), serta header keamanan HTTP ketat di Caddy (`Strict-Transport-Security`, `Content-Security-Policy`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`).
- **VPS Azure:** Firewall ganda (Azure NSG + `ufw`) hanya membuka port `80/tcp`, `443/tcp`, `443/udp`, dan `22/tcp` (khusus SSH key; `PasswordAuthentication no`, `PermitRootLogin no`), proteksi brute-force `fail2ban`, `unattended-upgrades` untuk patch OS otomatis, Swapfile 2 GB, dan **Azure Cost Budget Alert \$1** untuk mencegah tagihan di luar kuota gratis.

---

## 6. Tahapan Implementasi (Milestones)

1. **Tahap 1 (Fondasi Dokumen & Git Lokal):** Pembuatan `PRD.md`, `DESIGN.md`, `.gitignore`, serta inisialisasi Git lokal (`main`) terhubung ke remote GitHub.
2. **Tahap 2 (DevSecOps GitHub & Provisioning VPS Azure):** Konfigurasi workflow audit keamanan GitHub (`CodeQL`, `Gitleaks`, `gosec`, `govulncheck`, `Trivy`, `dependabot.yml`), *initial push* ke GitHub, pengecekan SKU VM gratis via Azure CLI, pembuatan VPS Azure + hardening + Caddy, serta konfigurasi DNS `aeterna.bhareswara.site` di Hostinger.
3. **Tahap 3 (Backend Go Core & Database):** Pembuatan skema & migrasi SQLite WAL, seed data katalog dummy + akun admin awal, sistem autentikasi RBAC, REST API storefront/client/admin, upload media `4:5`, dan unit test Go.
4. **Tahap 4 (Storefront Publik Editorial):** Implementasi UI Astro + Svelte 5 mengikuti `DESIGN.md` dan `antislop` (Mode DURING): wordmark SVG `AETERNA`, Header 3-zona, Mega-Menu, Hero `100vh`, PLP `4:5` grid, Filter/Search/Bag Drawers, dan PDP, lengkap dengan Delivery Gate.
5. **Tahap 5 (Client Dashboard, Checkout, & Admin Dashboard):** Pembuatan halaman `/account`, `/checkout`, dan `/admin` (manajemen produk detail, varian SKU, stok, multi-foto, serta verifikasi pembayaran & pengiriman) dengan seluruh state kosong, loading, dan error.
6. **Tahap 6 (Deploy Produksi & Audit Akhir):** Aktivasi workflow CI/CD deploy otomatis ke `https://aeterna.bhareswara.site`, pengujian end-to-end transaksi dan aksesibilitas, serta peninjauan hasil audit keamanan GitHub.
