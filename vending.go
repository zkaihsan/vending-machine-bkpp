package main

import "fmt"

func main() {
	var nama1, nama2, nama3, nama4, namaPilihan string
	var harga1, harga2, harga3, harga4, hargaPilihan int
	var stok1, stok2, stok3, stok4, stokPilihan int
	var terjual1, terjual2, terjual3, terjual4 int
	var pilihan, jumlah, totalHarga, uang, kurang, kembalian int
	var totalUnit, totalPendapatan int
	var ulang string

	nama1 = "Air Mineral"
	harga1 = 5000
	stok1 = 10
	terjual1 = 0

	nama2 = "Teh Botol"
	harga2 = 7000
	stok2 = 8
	terjual2 = 0

	nama3 = "Kopi Kaleng"
	harga3 = 8000
	stok3 = 6
	terjual3 = 0

	nama4 = "Roti Cokelat"
	harga4 = 10000
	stok4 = 5
	terjual4 = 0

	totalPendapatan = 0
	ulang = "y"

	for ulang == "y" || ulang == "Y" {
		fmt.Println("========================================")
		fmt.Println("        SIMULASI VENDING MACHINE")
		fmt.Println("========================================")
		fmt.Printf("1. %s - Rp %d (Stok: %d)\n", nama1, harga1, stok1)
		fmt.Printf("2. %s - Rp %d (Stok: %d)\n", nama2, harga2, stok2)
		fmt.Printf("3. %s - Rp %d (Stok: %d)\n", nama3, harga3, stok3)
		fmt.Printf("4. %s - Rp %d (Stok: %d)\n", nama4, harga4, stok4)
		fmt.Println("----------------------------------------")

		fmt.Print("Pilih nomor produk (1-4): ")
		fmt.Scan(&pilihan)

		if pilihan < 1 || pilihan > 4 {
			fmt.Println("Pilihan produk tidak valid.")
		} else {
			if pilihan == 1 {
				namaPilihan = nama1
				hargaPilihan = harga1
				stokPilihan = stok1
			} else if pilihan == 2 {
				namaPilihan = nama2
				hargaPilihan = harga2
				stokPilihan = stok2
			} else if pilihan == 3 {
				namaPilihan = nama3
				hargaPilihan = harga3
				stokPilihan = stok3
			} else {
				namaPilihan = nama4
				hargaPilihan = harga4
				stokPilihan = stok4
			}

			if stokPilihan <= 0 {
				fmt.Printf("Maaf, stok %s sudah habis.\n", namaPilihan)
			} else {
				fmt.Printf("Produk dipilih: %s - Rp %d\n", namaPilihan, hargaPilihan)
				fmt.Print("Masukkan jumlah pembelian: ")
				fmt.Scan(&jumlah)

				if jumlah <= 0 {
					fmt.Println("Jumlah pembelian harus lebih dari 0.")
				} else if jumlah > stokPilihan {
					fmt.Printf("Jumlah pembelian melebihi stok tersedia (%d).\n", stokPilihan)
				} else {
					totalHarga = hargaPilihan * jumlah
					fmt.Println("Total pembayaran: Rp", totalHarga)

					fmt.Print("Masukkan uang pembayaran: Rp ")
					fmt.Scan(&uang)

					if uang < totalHarga {
						kurang = totalHarga - uang
						fmt.Printf("Uang kurang Rp %d. Transaksi dibatalkan.\n", kurang)
					} else {
						kembalian = uang - totalHarga

						if pilihan == 1 {
							stok1 = stok1 - jumlah
							terjual1 = terjual1 + jumlah
						} else if pilihan == 2 {
							stok2 = stok2 - jumlah
							terjual2 = terjual2 + jumlah
						} else if pilihan == 3 {
							stok3 = stok3 - jumlah
							terjual3 = terjual3 + jumlah
						} else {
							stok4 = stok4 - jumlah
							terjual4 = terjual4 + jumlah
						}

						totalPendapatan = totalPendapatan + totalHarga

						fmt.Println("----------------------------------------")
						fmt.Println("           TRANSAKSI BERHASIL")
						fmt.Println("----------------------------------------")
						fmt.Println("Produk    :", namaPilihan)
						fmt.Println("Jumlah    :", jumlah, "unit")
						fmt.Println("Total     : Rp", totalHarga)
						fmt.Println("Bayar     : Rp", uang)
						fmt.Println("Kembalian : Rp", kembalian)
						fmt.Println("----------------------------------------")
					}
				}
			}
		}

		fmt.Print("Apakah ingin membeli lagi? (y/n): ")
		fmt.Scan(&ulang)
		fmt.Println()
	}

	totalUnit = terjual1 + terjual2 + terjual3 + terjual4

	fmt.Println("========================================")
	fmt.Println("        LAPORAN PENJUALAN AKHIR")
	fmt.Println("========================================")
	fmt.Printf("1. %s | Terjual: %d | Sisa stok: %d\n", nama1, terjual1, stok1)
	fmt.Printf("2. %s | Terjual: %d | Sisa stok: %d\n", nama2, terjual2, stok2)
	fmt.Printf("3. %s | Terjual: %d | Sisa stok: %d\n", nama3, terjual3, stok3)
	fmt.Printf("4. %s | Terjual: %d | Sisa stok: %d\n", nama4, terjual4, stok4)
	fmt.Println("----------------------------------------")
	fmt.Println("Total produk terjual :", totalUnit, "unit")
	fmt.Println("Total pendapatan     : Rp", totalPendapatan)
	fmt.Println("========================================")
}

// PROGRAM SimulasiVendingMachine
// KAMUS
//    nama1, nama2, nama3, nama4, namaPilihan : string
//    harga1, harga2, harga3, harga4, hargaPilihan : integer
//    stok1, stok2, stok3, stok4, stokPilihan : integer
//    terjual1, terjual2, terjual3, terjual4 : integer
//    pilihan, jumlah, totalHarga, uang, kurang, kembalian : integer
//    totalUnit, totalPendapatan : integer
//    ulang : string
// ALGORITMA
//    nama1 <- "Air Mineral"; harga1 <- 5000; stok1 <- 10; terjual1 <- 0
//    nama2 <- "Teh Botol"; harga2 <- 7000; stok2 <- 8; terjual2 <- 0
//    nama3 <- "Kopi Kaleng"; harga3 <- 8000; stok3 <- 6; terjual3 <- 0
//    nama4 <- "Roti Cokelat"; harga4 <- 10000; stok4 <- 5; terjual4 <- 0
//    totalPendapatan <- 0
//    ulang <- "y"
//    while ulang = "y" or ulang = "Y" do
//        output(daftar produk, harga, dan stok)
//        input(pilihan)
//        if pilihan < 1 or pilihan > 4 then
//            output("Pilihan produk tidak valid.")
//        else
//            if pilihan = 1 then
//                namaPilihan <- nama1; hargaPilihan <- harga1; stokPilihan <- stok1
//            else if pilihan = 2 then
//                namaPilihan <- nama2; hargaPilihan <- harga2; stokPilihan <- stok2
//            else if pilihan = 3 then
//                namaPilihan <- nama3; hargaPilihan <- harga3; stokPilihan <- stok3
//            else
//                namaPilihan <- nama4; hargaPilihan <- harga4; stokPilihan <- stok4
//            endif
//            if stokPilihan <= 0 then
//                output("Maaf, stok", namaPilihan, "sudah habis.")
//            else
//                input(jumlah)
//                if jumlah <= 0 then
//                    output("Jumlah pembelian harus lebih dari 0.")
//                else if jumlah > stokPilihan then
//                    output("Jumlah pembelian melebihi stok tersedia.")
//                else
//                    totalHarga <- hargaPilihan * jumlah
//                    output("Total pembayaran: Rp", totalHarga)
//                    input(uang)
//                    if uang < totalHarga then
//                        kurang <- totalHarga - uang
//                        output("Uang kurang Rp", kurang, ". Transaksi dibatalkan.")
//                    else
//                        kembalian <- uang - totalHarga
//                        if pilihan = 1 then
//                            stok1 <- stok1 - jumlah
//                            terjual1 <- terjual1 + jumlah
//                        else if pilihan = 2 then
//                            stok2 <- stok2 - jumlah
//                            terjual2 <- terjual2 + jumlah
//                        else if pilihan = 3 then
//                            stok3 <- stok3 - jumlah
//                            terjual3 <- terjual3 + jumlah
//                        else
//                            stok4 <- stok4 - jumlah
//                            terjual4 <- terjual4 + jumlah
//                        endif
//                        totalPendapatan <- totalPendapatan + totalHarga
//                        output(namaPilihan, jumlah, totalHarga, uang, kembalian)
//                    endif
//                endif
//            endif
//        endif
//        input(ulang)
//    endwhile
//    totalUnit <- terjual1 + terjual2 + terjual3 + terjual4
//    output(laporan penjualan akhir, totalUnit, totalPendapatan)
// ENDPROGRAM
