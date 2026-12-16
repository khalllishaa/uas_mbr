package main

import "fmt"

func main() {

	var daftarNim [20]string
	var daftarNama [20]string
	var daftarTugas [20]float64
	var daftarUts [20]float64
	var daftarUas [20]float64
	var daftarHadir [20]float64
	var daftarAkhir [20]float64
	var daftarHuruf [20]string
	var daftarStatus [20]string

	jumlahData := 0
	pilihan := -1
	var masukanMenu string

	for pilihan != 0 {
		fmt.Println("\n")
		fmt.Println(" SISTEM PENILAIAN AKADEMIK MAHASISWA")
		fmt.Println("\n")
		fmt.Println("1. Tambah Data Mahasiswa")
		fmt.Println("2. Tampilkan Semua Data Mahasiswa")
		fmt.Println("3. Cari Mahasiswa Berdasarkan NIM")
		fmt.Println("4. Statistik Kelas")
		fmt.Println("5. Evaluasi Akademik")
		fmt.Println("0. Keluar")
		fmt.Println("\n")
		fmt.Print("Masukkan pilihan: ")

		fmt.Scan(&masukanMenu)

		if masukanMenu == "0" {
			pilihan = 0
		} else if masukanMenu == "1" {
			pilihan = 1
		} else if masukanMenu == "2" {
			pilihan = 2
		} else if masukanMenu == "3" {
			pilihan = 3
		} else if masukanMenu == "4" {
			pilihan = 4
		} else if masukanMenu == "5" {
			pilihan = 5
		} else {
			pilihan = 99
		}

		// TAMBAH DATA MAHASISWA

		if pilihan == 1 {
			fmt.Println("\n--- TAMBAH DATA MAHASISWA ---")

			if jumlahData >= len(daftarNim) {
				fmt.Println("Data mahasiswa sudah penuh!")
				continue
			}

			var nim string
			var nama string

			fmt.Print("Masukkan NIM: ")
			fmt.Scan(&nim)

			duplikat := false

			for i := 0; i < jumlahData; i++ {
				if daftarNim[i] == nim {
					duplikat = true
					break
				}
			}

			if duplikat {
				fmt.Println("NIM sudah terdaftar!")
				continue
			}

			fmt.Print("Masukkan Nama: ")
			fmt.Scan(&nama)

			var tugas, uts, uas, hadir float64

			fmt.Print("Masukkan Nilai Tugas (0-100): ")
			fmt.Scan(&tugas)

			for tugas < 0 || tugas > 100 {
				fmt.Println("Nilai harus berada pada rentang 0-100!")
				fmt.Print("Masukkan Nilai Tugas: ")
				fmt.Scan(&tugas)
			}

			fmt.Print("Masukkan Nilai UTS (0-100): ")
			fmt.Scan(&uts)

			for uts < 0 || uts > 100 {
				fmt.Println("Nilai harus berada pada rentang 0-100!")
				fmt.Print("Masukkan Nilai UTS: ")
				fmt.Scan(&uts)
			}

			fmt.Print("Masukkan Nilai UAS (0-100): ")
			fmt.Scan(&uas)

			for uas < 0 || uas > 100 {
				fmt.Println("Nilai harus berada pada rentang 0-100!")
				fmt.Print("Masukkan Nilai UAS: ")
				fmt.Scan(&uas)
			}

			fmt.Print("Masukkan Persentase Kehadiran (0-100): ")
			fmt.Scan(&hadir)

			for hadir < 0 || hadir > 100 {
				fmt.Println("Kehadiran harus berada pada rentang 0-100!")
				fmt.Print("Masukkan Persentase Kehadiran: ")
				fmt.Scan(&hadir)
			}

			nilaiAkhir := (3*tugas + 3*uts + 4*uas) / 10

			var huruf string

			if nilaiAkhir >= 80 {
				huruf = "A"
			} else if nilaiAkhir >= 70 {
				huruf = "B"
			} else if nilaiAkhir >= 60 {
				huruf = "C"
			} else if nilaiAkhir >= 50 {
				huruf = "D"
			} else {
				huruf = "E"
			}

			var status string

			if nilaiAkhir >= 60 && hadir >= 75 {
				status = "LULUS"
			} else if nilaiAkhir >= 60 && hadir < 75 {
				status = "TIDAK LULUS (Kehadiran Kurang)"
			} else if nilaiAkhir >= 50 {
				status = "BERISIKO (Nilai Kurang)"
			} else {
				status = "TIDAK LULUS"
			}

			daftarNim[jumlahData] = nim
			daftarNama[jumlahData] = nama
			daftarTugas[jumlahData] = tugas
			daftarUts[jumlahData] = uts
			daftarUas[jumlahData] = uas
			daftarHadir[jumlahData] = hadir
			daftarAkhir[jumlahData] = nilaiAkhir
			daftarHuruf[jumlahData] = huruf
			daftarStatus[jumlahData] = status

			jumlahData++

			fmt.Println("\nData mahasiswa berhasil ditambahkan!")
			fmt.Printf("Nilai Akhir : %.2f\n", nilaiAkhir)
			fmt.Println("Nilai Huruf : ", huruf)
			fmt.Println("Status      : ", status)

		} else if pilihan == 2 {
			fmt.Println("\n--- DAFTAR SELURUH MAHASISWA ---")

			if jumlahData == 0 {
				fmt.Println("Belum ada data mahasiswa.")
			} else {
				for i := 0; i < jumlahData; i++ {
					fmt.Println("\n--------------------------------")
					fmt.Println("Data Mahasiswa ke-", i+1)
					fmt.Println("NIM         :", daftarNim[i])
					fmt.Println("Nama        :", daftarNama[i])
					fmt.Printf("Nilai Akhir : %.2f\n", daftarAkhir[i])
					fmt.Println("Nilai Huruf :", daftarHuruf[i])
					fmt.Println("Status      :", daftarStatus[i])
				}
				fmt.Println("\nTotal mahasiswa:", jumlahData)
			}

		} else if pilihan == 3 {
			fmt.Println("\n--- CARI DATA MAHASISWA ---")

			var cariNim string

			fmt.Print("Masukkan NIM yang dicari: ")
			fmt.Scan(&cariNim)

			indeksKetemu := -1

			// Sequential search
			for i := 0; i < jumlahData; i++ {
				if daftarNim[i] == cariNim {
					indeksKetemu = i
					break
				}
			}

			if indeksKetemu != -1 {
				fmt.Println("\nData mahasiswa ditemukan!")
				fmt.Println("--------------------------------")
				fmt.Println("NIM         :", daftarNim[indeksKetemu])
				fmt.Println("Nama        :", daftarNama[indeksKetemu])
				fmt.Printf("Nilai Tugas : %.2f\n", daftarTugas[indeksKetemu])
				fmt.Printf("Nilai UTS   : %.2f\n", daftarUts[indeksKetemu])
				fmt.Printf("Nilai UAS   : %.2f\n", daftarUas[indeksKetemu])
				fmt.Printf("Kehadiran   : %.2f%%\n", daftarHadir[indeksKetemu])
				fmt.Printf("Nilai Akhir : %.2f\n", daftarAkhir[indeksKetemu])
				fmt.Println("Nilai Huruf :", daftarHuruf[indeksKetemu])
				fmt.Println("Status      :", daftarStatus[indeksKetemu])
			} else {
				fmt.Println("Data mahasiswa dengan NIM tersebut tidak ditemukan.")
			}

		} else if pilihan == 4 {

			fmt.Println("\n--- STATISTIK KELAS ---")

			// Memeriksa apakah data mahasiswa tersedia
			if jumlahData == 0 {
				fmt.Println("Belum ada data mahasiswa.")

			} else {

				// Inisialisasi variabel statistik
				var totalNilai float64

				nilaiTertinggi := daftarAkhir[0]
				nilaiTerendah := daftarAkhir[0]

				jumlahLulus := 0
				jumlahTidakLulus := 0
				jumlahBerisiko := 0

				// Melakukan perulangan untuk seluruh data mahasiswa
				for i := 0; i < jumlahData; i++ {

					// Menghitung total nilai akhir
					totalNilai += daftarAkhir[i]

					// Mencari nilai tertinggi
					if daftarAkhir[i] > nilaiTertinggi {
						nilaiTertinggi = daftarAkhir[i]
					}

					// Mencari nilai terendah
					if daftarAkhir[i] < nilaiTerendah {
						nilaiTerendah = daftarAkhir[i]
					}

					// Menghitung jumlah mahasiswa berdasarkan status
					if daftarStatus[i] == "LULUS" {
						jumlahLulus++

					} else if daftarStatus[i] == "BERISIKO (Nilai Kurang)" {
						jumlahBerisiko++

					} else {
						jumlahTidakLulus++
					}
				}

				// Menghitung rata-rata nilai akhir
				rataRata := totalNilai / float64(jumlahData)

				// Menampilkan hasil statistik kelas
				fmt.Println("-----------------------------------")
				fmt.Println("Total Mahasiswa :", jumlahData)
				fmt.Printf("Rata-rata Nilai : %.2f\n", rataRata)
				fmt.Printf("Nilai Tertinggi : %.2f\n", nilaiTertinggi)
				fmt.Printf("Nilai Terendah  : %.2f\n", nilaiTerendah)
				fmt.Println("-----------------------------------")
				fmt.Println("Jumlah Lulus       :", jumlahLulus)
				fmt.Println("Jumlah Tidak Lulus :", jumlahTidakLulus)
				fmt.Println("Jumlah Berisiko    :", jumlahBerisiko)
				fmt.Println("-----------------------------------")
			}

		} else if pilihan == 5 {
			fmt.Println("\nMenu 5: Evaluasi Akademik")

			ditemukan := false

			for i := 0; i < jumlahData; i++ {
				if daftarStatus[i] == "TIDAK LULUS" ||
				daftarStatus[i] == "TIDAK LULUS (Kehadiran Kurang)" ||
				daftarStatus[i] == "BERISIKO (Nilai Kurang)" {

				fmt.Println("-----------------------------------")
				fmt.Println("NIM 			:", daftarNim[i])
				fmt.Println("Nama 			:", daftarNama[i])
				fmt.Println("Nilai Akhir 	:", daftarAkhir[i])
				fmt.Println("Nilai Huruf 	:", daftarHuruf[i])
				fmt.Println("Status  		:", daftarStatus[i])

				ditemukan = true 
				}
			}

			if ! ditemukan {
				fmt.Println("Tidak ada mahasiswa yang perlu dievaluasi.")
			}
		}
		
}
}