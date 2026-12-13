package main

import "fmt"

func main() {
	// Deklarasi seluruh tipe data dasar sesuai ketentuan tugas
	var namaMhs, nim, namaMatkul, nilaiHuruf, predikat, ulang string
	var jumlahMatkul, sks, totalSKS, sksMaksimal, matkulTidakLulus int
	var nilaiTugas, nilaiUTS, nilaiUAS, nilaiAkhir, bobotNilai, totalMutu, ips float64
	var isLulus bool

	ulang = "y"

	// Perulangan utama untuk menghitung IP mahasiswa[cite: 1, 3]
	for ulang == "y" || ulang == "Y" {
		fmt.Println("====================================================")
		fmt.Println("   APLIKASI PERHITUNGAN NILAI AKHIR & IP MAHASISWA  ")
		fmt.Println("====================================================")

		// Catatan: Gunakan tanda underscore (_) jika nama/matkul lebih dari 1 kata saat input dengan fmt.Scan
		fmt.Print("Masukkan Nama Mahasiswa (tanpa spasi, cth: Rusdi_Tampan) : ")
		fmt.Scan(&namaMhs)
		fmt.Print("Masukkan NIM Mahasiswa                                    : ")
		fmt.Scan(&nim)

		// Validasi jumlah mata kuliah harus > 0
		fmt.Print("Masukkan Jumlah Mata Kuliah Semester Ini                  : ")
		fmt.Scan(&jumlahMatkul)
		for jumlahMatkul <= 0 {
			fmt.Print("Error: Jumlah mata kuliah harus lebih dari 0. Masukkan lagi: ")
			fmt.Scan(&jumlahMatkul)
		}

		// Reset nilai akumulasi untuk setiap mahasiswa baru
		totalSKS = 0
		totalMutu = 0.0
		matkulTidakLulus = 0

		// Perulangan input per mata kuliah
		for i := 1; i <= jumlahMatkul; i++ {
			fmt.Printf("\n--- Data Mata Kuliah ke-%d ---\n", i)
			fmt.Print("Nama Mata Kuliah (tanpa spasi, cth: Kalkulus) : ")
			fmt.Scan(&namaMatkul)

			// Validasi SKS harus > 0[cite: 1]
			fmt.Print("Jumlah SKS                                     : ")
			fmt.Scan(&sks)
			for sks <= 0 {
				fmt.Print("Error: SKS harus lebih dari 0. Masukkan lagi   : ")
				fmt.Scan(&sks)
			}

			// Validasi Nilai Tugas (0 - 100)[cite: 1]
			fmt.Print("Nilai Tugas (0-100)                            : ")
			fmt.Scan(&nilaiTugas)
			for nilaiTugas < 0 || nilaiTugas > 100 {
				fmt.Print("Error: Nilai harus 0-100. Masukkan nilai Tugas : ")
				fmt.Scan(&nilaiTugas)
			}

			// Validasi Nilai UTS (0 - 100)[cite: 1]
			fmt.Print("Nilai UTS (0-100)                              : ")
			fmt.Scan(&nilaiUTS)
			for nilaiUTS < 0 || nilaiUTS > 100 {
				fmt.Print("Error: Nilai harus 0-100. Masukkan nilai UTS   : ")
				fmt.Scan(&nilaiUTS)
			}

			// Validasi Nilai UAS (0 - 100)[cite: 1]
			fmt.Print("Nilai UAS (0-100)                              : ")
			fmt.Scan(&nilaiUAS)
			for nilaiUAS < 0 || nilaiUAS > 100 {
				fmt.Print("Error: Nilai harus 0-100. Masukkan nilai UAS   : ")
				fmt.Scan(&nilaiUAS)
			}

			// Rumus perhitungan nilai akhir (Bobot: 30% Tugas, 35% UTS, 35% UAS)
			nilaiAkhir = (0.30 * nilaiTugas) + (0.35 * nilaiUTS) + (0.35 * nilaiUAS)

			// Percabangan penentuan Grade, Bobot Mutu, dan Status Kelulusan[cite: 1]
			if nilaiAkhir >= 80 {
				nilaiHuruf = "A"
				bobotNilai = 4.0
				isLulus = true
			} else if nilaiAkhir >= 70 {
				nilaiHuruf = "AB"
				bobotNilai = 3.5
				isLulus = true
			} else if nilaiAkhir >= 65 {
				nilaiHuruf = "B"
				bobotNilai = 3.0
				isLulus = true
			} else if nilaiAkhir >= 60 {
				nilaiHuruf = "BC"
				bobotNilai = 2.5
				isLulus = true
			} else if nilaiAkhir >= 50 {
				nilaiHuruf = "C"
				bobotNilai = 2.0
				isLulus = true
			} else if nilaiAkhir >= 40 {
				nilaiHuruf = "D"
				bobotNilai = 1.0
				isLulus = false
			} else {
				nilaiHuruf = "E"
				bobotNilai = 0.0
				isLulus = false
			}

			// Akumulasi SKS dan Total Mutu
			totalSKS = totalSKS + sks
			totalMutu = totalMutu + (float64(sks) * bobotNilai)

			// Output ringkasan per mata kuliah (pembulatan 2 angka di belakang koma)[cite: 1]
			fmt.Printf(">> Hasil [%s]: Nilai Akhir = %.2f | Grade = %s | ", namaMatkul, nilaiAkhir, nilaiHuruf)
			if isLulus {
				fmt.Println("Status = LULUS")
			} else {
				fmt.Println("Status = TIDAK LULUS (Wajib Mengulang)")
				matkulTidakLulus++
			}
		}

		// Perhitungan Indeks Prestasi Semester (IPS)
		ips = totalMutu / float64(totalSKS)

		// Fitur Improvisasi: Penentuan Predikat & Maksimal SKS Semester Depan[cite: 1]
		if ips >= 3.00 {
			sksMaksimal = 24
			if ips >= 3.50 {
				predikat = "Sangat Memuaskan (Kandidat Cum Laude)"
			} else {
				predikat = "Memuaskan"
			}
		} else if ips >= 2.50 {
			sksMaksimal = 21
			predikat = "Baik"
		} else if ips >= 2.00 {
			sksMaksimal = 18
			predikat = "Cukup"
		} else {
			sksMaksimal = 15
			predikat = "Kurang (Perlu Bimbingan Akademik)"
		}

		// Output Laporan Akhir (Kartu Hasil Studi)
		fmt.Println("\n====================================================")
		fmt.Println("              KARTU HASIL STUDI (KHS)               ")
		fmt.Println("====================================================")
		fmt.Printf("Nama Mahasiswa           : %s\n", namaMhs)
		fmt.Printf("NIM                      : %s\n", nim)
		fmt.Printf("Total SKS Diambil        : %d SKS\n", totalSKS)
		fmt.Printf("Total Poin Mutu          : %.2f\n", totalMutu)
		fmt.Printf("Indeks Prestasi (IPS)    : %.2f\n", ips)
		fmt.Printf("Predikat Sementara       : %s\n", predikat)
		fmt.Printf("Matkul Wajib Mengulang   : %d Mata Kuliah\n", matkulTidakLulus)
		fmt.Printf("Jatah SKS Semester Depan : Maksimal %d SKS\n", sksMaksimal)
		fmt.Println("====================================================")

		// Konfirmasi perulangan program[cite: 3]
		fmt.Print("\nApakah ingin menghitung IP mahasiswa lain? (y/n): ")
		fmt.Scan(&ulang)

		// Validasi input pilihan y/n
		for ulang != "y" && ulang != "Y" && ulang != "n" && ulang != "N" {
			fmt.Print("Input tidak valid. Ketik 'y' untuk lanjut atau 'n' untuk keluar: ")
			fmt.Scan(&ulang)
		}
		fmt.Println()
	}

	fmt.Println("Terima kasih telah menggunakan aplikasi ini. Program selesai.")
}
