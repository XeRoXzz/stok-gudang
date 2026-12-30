# stok-gudang

program yang saya buat untuk memudahkan penghitungan stok barang di gudang penyimpanan

algoritma dan pseuducode

================================
   PROGRAM PENGHITUNG STOK
       GUDANG BARANG
================================
Masukkan nama barang: Laptop
Masukkan stok awal: 20

================================
          MENU GUDANG
================================
1. Barang Masuk
2. Barang Keluar
3. Lihat Stok
4. Keluar
================================
Pilih menu: 1
Jumlah barang masuk: 5

Barang berhasil ditambahkan!

Pilih menu: 2
Jumlah barang keluar: 8

Barang berhasil dikeluarkan!

Pilih menu: 3

================================
       LAPORAN STOK GUDANG
================================
Nama Barang    : Laptop
Barang Masuk   : 5
Barang Keluar  : 8
Stok Akhir     : 17
Status         : Stok Aman
================================



algoritma :

1. Mulai program.
2. Masukkan nama barang.
3. Masukkan jumlah stok awal.
4. Tampilkan menu gudang.
5. Pengguna memilih menu.
6. Jika memilih barang masuk, tambahkan stok.
7. Jika memilih barang keluar, kurangi stok jika mencukupi.
8. Jika memilih lihat stok, tampilkan laporan.
9. Jika memilih keluar, program berhenti.
10. Selesai.




pseudocode : PROGRAM HITUNG STOK GUDANG PENYIMPANAN

kamus:
    namaBarang : STRING
    stokAwal : INTEGER
    barangMasuk : INTEGER
    barangKeluar : INTEGER
    stokAkhir : INTEGER
    pilihan : INTEGER
    jumlah : INTEGER

algoritma : 

 
	input(namaBarang)
 	input(stokAwal)

 	barangMasuk = 0
 	barangKeluar = 0
 	pilihan = 0

 	while pilihan != 4 DO
    	tampilkan "MENU GUDANG"
    	tampilkan "1. Barang Masuk"
    	tampilkan "2. Barang Keluar"
    	tampilkan "3. Lihat Stok"
    	tampilkan "4. Keluar"

    input(pilihan)

     if pilihan == 1 then

        input(jumlah)

        if jumlah > 0 then
            barangMasuk = barangMasuk + jumlah
            stokAwal = stokAwal + jumlah
            tampilkan "Barang berhasil ditambahkan"
        else
            tampilkan "Jumlah barang tidak valid"
        endif

    else if pilihan == 2 then

        input(jumlah)

        if jumlah > 0 then

            if jumlah <= stokAwal then
                barangKeluar = barangKeluar + jumlah
                stokAwal = stokAwal - jumlah
                tampilkan "Barang berhasil dikeluarkan"
            else
                tampilkan "Stok tidak mencukupi"
            endif

        else
            tampilkan "Jumlah barang tidak valid"
        endif

    else if pilihan == 3 THEN

        stokAkhir = stokAwal

        tampilkan namaBarang
        tampilkan barangMasuk
        tampilkan barangKeluar
        tampilkan stokAkhir

        if stokAkhir > 10 THEN
            tampilkan "Stok Aman"
        else if stokAkhir > 0 THEN
            tampilkan "Stok Menipis"
        else
            tampilkan "Stok Habis"
        endif

    else if pilihan == 4 THEN

        tampilkan "Program selesai"

    else

        tampilkan "Pilihan tidak tersedia"

    endif

endwhile

	selesai


