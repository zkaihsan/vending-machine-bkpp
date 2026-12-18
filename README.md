# Simulasi Vending Machine Berbasis Go

Tugas Proyek Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)
Program Studi S1 Teknologi Informasi

## Deskripsi Singkat
Aplikasi simulasi vending machine sederhana berbasis antarmuka command line (terminal) yang dibuat menggunakan bahasa pemrograman Go. Program ini menerapkan konsep dasar pemrograman seperti:
- Tipe data (integer, string)
- Percabangan (if, else if, dan else)
- Perulangan (for / while loop)
- Operasi aritmatika dan logika

## Fitur Program
1. Menampilkan daftar produk beserta harga satuan dan sisa stok.
2. Validasi input pilihan nomor produk.
3. Pemeriksaan ketersediaan stok produk sebelum transaksi.
4. Validasi jumlah pembelian (tidak boleh nol/negatif dan tidak boleh melebihi stok).
5. Perhitungan total biaya pembelian secara otomatis.
6. Pemeriksaan kecukupan uang pembayaran dan perhitungan uang kembalian.
7. Pembatalan otomatis dan pengembalian uang apabila nominal pembayaran tidak mencukupi.
8. Akumulasi data penjualan dan pembaruan stok secara realtime.
9. Laporan penjualan akhir yang menyajikan rincian unit terjual tiap produk, sisa stok, dan total omzet pendapatan saat program selesai.

## Daftar Produk
| No | Nama Produk   | Harga (Rp) | Stok Awal |
|----|---------------|------------|-----------|
| 1  | Air Mineral   | 5.000      | 10 unit   |
| 2  | Teh Botol     | 7.000      | 8 unit    |
| 3  | Kopi Kaleng   | 8.000      | 6 unit    |
| 4  | Roti Cokelat  | 10.000     | 5 unit    |

## Cara Menjalankan Program
Pastikan Go sudah terinstal pada komputer Anda, kemudian jalankan:
```bash
go run vending.go
```
