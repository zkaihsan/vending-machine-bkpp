# Simulasi Vending Machine Berbasis Go

Tugas Proyek Mata Kuliah **Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)**
Program Studi S1 Teknologi Informasi

![Go](https://img.shields.io/badge/Go-1.20%2B-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)
![Interface](https://img.shields.io/badge/interface-CLI-informational)

---

## Daftar Isi
- [Deskripsi Singkat](#deskripsi-singkat)
- [Fitur Program](#fitur-program)
- [Daftar Produk](#daftar-produk)
- [Struktur Proyek](#struktur-proyek)
- [Persyaratan](#persyaratan)
- [Cara Menjalankan Program](#cara-menjalankan-program)
- [Contoh Penggunaan](#contoh-penggunaan)
- [Alur Program](#alur-program)
- [Konsep Pemrograman yang Diterapkan](#konsep-pemrograman-yang-diterapkan)
- [Catatan](#catatan)

---

## Deskripsi Singkat
Aplikasi simulasi vending machine sederhana berbasis antarmuka command line (terminal) yang dibuat menggunakan bahasa pemrograman Go. Pengguna dapat memilih produk, menentukan jumlah pembelian, melakukan pembayaran, dan menerima uang kembalian. Saat program selesai, ditampilkan laporan penjualan akhir.

Program ini menerapkan konsep dasar pemrograman seperti:
- Tipe data (integer, string)
- Percabangan (`if`, `else if`, dan `else`)
- Perulangan (`for` sebagai while loop)
- Operasi aritmatika dan logika

## Fitur Program
1. Menampilkan daftar produk beserta harga satuan dan sisa stok.
2. Validasi input pilihan nomor produk.
3. Pemeriksaan ketersediaan stok produk sebelum transaksi.
4. Validasi jumlah pembelian (tidak boleh nol/negatif dan tidak boleh melebihi stok).
5. Perhitungan total biaya pembelian secara otomatis.
6. Pemeriksaan kecukupan uang pembayaran dan perhitungan uang kembalian.
7. Pembatalan otomatis apabila nominal pembayaran tidak mencukupi.
8. Akumulasi data penjualan dan pembaruan stok secara realtime.
9. Laporan penjualan akhir yang menyajikan rincian unit terjual tiap produk, sisa stok, dan total omzet pendapatan saat program selesai.

## Daftar Produk
| No | Nama Produk   | Harga (Rp) | Stok Awal |
|----|---------------|------------|-----------|
| 1  | Air Mineral   | 5.000      | 10 unit   |
| 2  | Teh Botol     | 7.000      | 8 unit    |
| 3  | Kopi Kaleng   | 8.000      | 6 unit    |
| 4  | Roti Cokelat  | 10.000     | 5 unit    |

## Struktur Proyek
```
vending-machine-bkpp/
├── vending.go   # Source code program beserta pseudocode (di bagian bawah file)
└── README.md    # Dokumentasi proyek
```

## Persyaratan
- [Go](https://go.dev/dl/) versi 1.20 atau lebih baru

Cek apakah Go sudah terinstal:
```bash
go version
```

Jika belum terinstal di Windows, Go dapat dipasang melalui:
```bash
winget install GoLang.Go
```
Setelah instalasi, tutup lalu buka kembali terminal agar perintah `go` dikenali.

## Cara Menjalankan Program
1. Clone repositori ini:
   ```bash
   git clone https://github.com/zkaihsan/vending-machine-bkpp.git
   cd vending-machine-bkpp
   ```
2. Jalankan program:
   ```bash
   go run vending.go
   ```
3. (Opsional) Build menjadi file executable:
   ```bash
   go build -o vending.exe vending.go
   ./vending.exe
   ```

## Contoh Penggunaan
Contoh transaksi membeli 2 Air Mineral dengan uang Rp 20.000:
```
========================================
        SIMULASI VENDING MACHINE
========================================
1. Air Mineral - Rp 5000 (Stok: 10)
2. Teh Botol - Rp 7000 (Stok: 8)
3. Kopi Kaleng - Rp 8000 (Stok: 6)
4. Roti Cokelat - Rp 10000 (Stok: 5)
----------------------------------------
Pilih nomor produk (1-4): 1
Produk dipilih: Air Mineral - Rp 5000
Masukkan jumlah pembelian: 2
Total pembayaran: Rp 10000
Masukkan uang pembayaran: Rp 20000
----------------------------------------
           TRANSAKSI BERHASIL
----------------------------------------
Produk    : Air Mineral
Jumlah    : 2 unit
Total     : Rp 10000
Bayar     : Rp 20000
Kembalian : Rp 10000
----------------------------------------
Apakah ingin membeli lagi? (y/n): n

========================================
        LAPORAN PENJUALAN AKHIR
========================================
1. Air Mineral | Terjual: 2 | Sisa stok: 8
2. Teh Botol | Terjual: 0 | Sisa stok: 8
3. Kopi Kaleng | Terjual: 0 | Sisa stok: 6
4. Roti Cokelat | Terjual: 0 | Sisa stok: 5
----------------------------------------
Total produk terjual : 2 unit
Total pendapatan     : Rp 10000
========================================
```

## Alur Program
```mermaid
flowchart TD
    A([Mulai]) --> B[Inisialisasi produk, harga, stok]
    B --> C[Tampilkan daftar produk]
    C --> D[/Input nomor produk/]
    D --> E{Pilihan 1-4?}
    E -- Tidak --> F[Pilihan tidak valid]
    E -- Ya --> G{Stok > 0?}
    G -- Tidak --> H[Stok habis]
    G -- Ya --> I[/Input jumlah/]
    I --> J{Jumlah valid?}
    J -- Tidak --> K[Jumlah tidak valid / melebihi stok]
    J -- Ya --> L[Hitung total harga]
    L --> M[/Input uang/]
    M --> N{Uang >= total?}
    N -- Tidak --> O[Uang kurang, transaksi dibatalkan]
    N -- Ya --> P[Kurangi stok, catat penjualan, hitung kembalian]
    P --> Q[Tampilkan struk transaksi]
    F --> R{Beli lagi? y/n}
    H --> R
    K --> R
    O --> R
    Q --> R
    R -- y --> C
    R -- n --> S[Tampilkan laporan penjualan akhir]
    S --> T([Selesai])
```

## Konsep Pemrograman yang Diterapkan
| Konsep | Penerapan di Program |
|--------|----------------------|
| Variabel & tipe data | `string` untuk nama produk, `int` untuk harga, stok, dan uang |
| Input/Output | `fmt.Scan` untuk input, `fmt.Println` / `fmt.Printf` untuk output |
| Percabangan | Validasi pilihan produk, stok, jumlah pembelian, dan kecukupan uang |
| Perulangan | `for ulang == "y" \|\| ulang == "Y"` untuk mengulang transaksi |
| Aritmatika | Perhitungan total harga, kembalian, sisa stok, dan total pendapatan |
| Pseudocode | Tersedia dalam bentuk komentar di bagian bawah `vending.go` (KAMUS & ALGORITMA) |

## Catatan
- Masukkan **angka** untuk nomor produk, jumlah, dan uang pembayaran. Input berupa huruf tidak akan dibaca dengan benar oleh `fmt.Scan`.
- Ketik `y` atau `Y` untuk melanjutkan transaksi. Input lain akan mengakhiri program dan menampilkan laporan penjualan.
- Data stok dan penjualan hanya tersimpan selama program berjalan (tidak disimpan ke file).
