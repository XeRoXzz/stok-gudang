package main

import "fmt"

func main() {
	var namaBarang string
	var stokAwal, barangMasuk, barangKeluar int
	var stokAkhir int
	var pilihan int

	fmt.Println("================================")
	fmt.Println("   PROGRAM PENGHITUNG STOK")
	fmt.Println("       GUDANG BARANG")
	fmt.Println("================================")

	fmt.Print("Masukkan nama barang: ")
	fmt.Scan(&namaBarang)

	fmt.Print("Masukkan stok awal: ")
	fmt.Scan(&stokAwal)

	barangMasuk = 0
	barangKeluar = 0

	for pilihan != 4 {
		fmt.Println("S================================")
		fmt.Println("          MENU GUDANG")
		fmt.Println("================================")
		fmt.Println("1. Barang Masuk")
		fmt.Println("2. Barang Keluar")
		fmt.Println("3. Lihat Stok")
		fmt.Println("4. Keluar")
		fmt.Println("================================")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			var jumlah int

			fmt.Print("Jumlah barang masuk: ")
			fmt.Scan(&jumlah)

			if jumlah > 0 {
				barangMasuk = barangMasuk + jumlah
				stokAwal = stokAwal + jumlah

				fmt.Println("Barang berhasil ditambahkan!")
			} else {
				fmt.Println("Jumlah barang tidak valid!")
			}

		} else if pilihan == 2 {
			var jumlah int

			fmt.Print("Jumlah barang keluar: ")
			fmt.Scan(&jumlah)

			if jumlah > 0 {
				if jumlah <= stokAwal {
					barangKeluar = barangKeluar + jumlah
					stokAwal = stokAwal - jumlah

					fmt.Println("Barang berhasil dikeluarkan!")
				} else {
					fmt.Println("Stok tidak mencukupi!")
				}
			} else {
				fmt.Println("Jumlah barang tidak valid!")
			}

		} else if pilihan == 3 {
			stokAkhir = stokAwal

			fmt.Println("\n================================")
			fmt.Println("       LAPORAN STOK GUDANG")
			fmt.Println("================================")
			fmt.Println("Nama Barang    :", namaBarang)
			fmt.Println("Barang Masuk   :", barangMasuk)
			fmt.Println("Barang Keluar  :", barangKeluar)
			fmt.Println("Stok Akhir     :", stokAkhir)

			if stokAkhir > 10 {
				fmt.Println("Status         : Stok Aman")
			} else if stokAkhir > 0 {
				fmt.Println("Status         : Stok Menipis")
			} else {
				fmt.Println("Status         : Stok Habis")
			}

			fmt.Println("================================")

		} else if pilihan == 4 {
			fmt.Println("Program selesai. Terima kasih!")

		} else {
			fmt.Println("Pilihan tidak tersedia!")
		}
	}
}
