package main

import "fmt"

type DataNilai struct {
	Nama  string
	SKS   int
	Nilai float64
	Huruf string
	Bobot float64
}

func main() {
	var transkrip []DataNilai

	daftarMatkul := [7]string{
		"Algoritma Pemrograman",
		"Matematika Diskrit",
		"Pengantar TIK",
		"Kalkulus I",
		"Bahasa Inggris",
		"Dasar Logika",
		"Pendidikan Karakter",
	}

	fmt.Println("     ACADEMIC SCORE TRACKER     ")

	for {
		fmt.Println("\n=== PILIH MATA KULIAH ===")

		for i, mk := range daftarMatkul {
			fmt.Printf("%d. %s\n", i+1, mk)
		}

		var nomor int
		var sks int
		var nilai float64
		var nama string

		fmt.Print("\nMasukkan Nomor Matkul (1-7): ")
		fmt.Scan(&nomor)

		if nomor < 1 || nomor > 7 {
			fmt.Println("⚠️  Nomor salah! Harap pilih 1-7.")
			continue
		}

		nama = daftarMatkul[nomor-1]
		fmt.Printf(">> Anda memilih: %s\n", nama)

		fmt.Print("Masukkan Jumlah SKS: ")
		fmt.Scan(&sks)

		for {
			fmt.Print("Masukkan Nilai (0-100): ")
			fmt.Scan(&nilai)

			if nilai >= 0 && nilai <= 100 {
				break
			}
			fmt.Println("Nilai tidak valid! Harap masukkan angka 0-100.")
		}

		huruf := ""
		bobot := 0.0

		if nilai >= 80 {
			huruf = "A"
			bobot = 4.0
		} else if nilai >= 70 {
			huruf = "B"
			bobot = 3.0
		} else if nilai >= 60 {
			huruf = "C"
			bobot = 2.0
		} else if nilai >= 50 {
			huruf = "D"
			bobot = 1.0
		} else {
			huruf = "E"
			bobot = 0.0
		}

		transkrip = append(transkrip, DataNilai{
			Nama: nama, SKS: sks, Nilai: nilai, Huruf: huruf, Bobot: bobot,
		})

		var lagi string
		fmt.Print("\nInput mata kuliah lain? (y/n): ")
		fmt.Scan(&lagi)

		if lagi != "y" && lagi != "Y" {
			break
		}
	}

	fmt.Println("\n===============================")
	fmt.Println("       KARTU HASIL STUDI        ")
	fmt.Println("===============================")

	totalSKS := 0
	totalBobot := 0.0

	for i, mk := range transkrip {
		fmt.Printf("%d. %-25s | Nilai: %s (%.0f) | SKS: %d\n",
			i+1, mk.Nama, mk.Huruf, mk.Nilai, mk.SKS)

		totalSKS += mk.SKS
		totalBobot += mk.Bobot * float64(mk.SKS)
	}

	fmt.Println("-------------------------------")

	if totalSKS > 0 {
		ipk := totalBobot / float64(totalSKS)
		fmt.Printf("Total SKS yang diambil : %d\n", totalSKS)
		fmt.Printf("IPK Semester ini       : %.2f\n", ipk)
	}
	fmt.Println("===============================")
}
