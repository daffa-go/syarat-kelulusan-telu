package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Batas dan syarat kelulusan
const maxSemester = 14
const batasNilai = 70.0
const batasTAK = 60
const batasHadir = 80.0

// Data mahasiswa (disimpan dalam variabel global, nilai per semester dalam array)
var reader = bufio.NewReader(os.Stdin)

var nama string
var nim string
var daftarNilai [maxSemester]float64
var jumlahSemester int
var tak int
var kehadiran float64

// penanda data sudah diisi atau belum
var sudahNilai bool
var sudahTAK bool
var sudahHadir bool

// inputTeks meminta teks sampai tidak kosong
func inputTeks(pesan string) string {
	for {
		fmt.Print(pesan)
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		if teks == "" {
			fmt.Println("Error: input tidak boleh kosong. Coba lagi.")
		} else {
			return teks
		}
	}
}

// inputAngka meminta bilangan bulat sampai valid dan berada di rentang min..max
func inputAngka(pesan string, min int, max int) int {
	for {
		fmt.Print(pesan)
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		angka, err := strconv.Atoi(teks)
		if err != nil {
			fmt.Println("Error: input harus berupa angka. Coba lagi.")
		} else if angka < min || angka > max {
			fmt.Println("Error: angka di luar rentang. Coba lagi.")
		} else {
			return angka
		}
	}
}

// inputDesimal meminta bilangan desimal sampai valid dan berada di rentang min..max
func inputDesimal(pesan string, min float64, max float64) float64 {
	for {
		fmt.Print(pesan)
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		teks = strings.Replace(teks, ",", ".", 1)
		angka, err := strconv.ParseFloat(teks, 64)
		if err != nil {
			fmt.Println("Error: input harus berupa angka. Coba lagi.")
		} else if angka < min || angka > max {
			fmt.Println("Error: angka di luar rentang. Coba lagi.")
		} else {
			return angka
		}
	}
}

func tampilMenu() {
	fmt.Println()
	fmt.Println("===== CEK SYARAT KELULUSAN - TELKOM UNIVERSITY =====")
	fmt.Println("1. Isi data mahasiswa")
	fmt.Println("2. Isi nilai tiap semester")
	fmt.Println("3. Isi poin TAK")
	fmt.Println("4. Isi persentase kehadiran")
	fmt.Println("5. Cek kelulusan")
	fmt.Println("0. Keluar")
}

func isiDataMahasiswa() {
	nama = inputTeks("Nama mahasiswa: ")
	nim = inputTeks("NIM: ")
	fmt.Println("Data tersimpan.")
}

func isiNilaiSemester() {
	jumlahSemester = inputAngka("Jumlah semester yang sudah ditempuh (1-14): ", 1, maxSemester)
	for i := 0; i < jumlahSemester; i++ {
		daftarNilai[i] = inputDesimal("Nilai semester "+strconv.Itoa(i+1)+" (0-100): ", 0, 100)
	}
	sudahNilai = true
	fmt.Println("Nilai semester tersimpan.")
}

func isiTAK() {
	tak = inputAngka("Poin TAK (0-999): ", 0, 999)
	sudahTAK = true
	fmt.Println("Poin TAK tersimpan.")
}

func isiKehadiran() {
	kehadiran = inputDesimal("Persentase kehadiran (0-100): ", 0, 100)
	sudahHadir = true
	fmt.Println("Kehadiran tersimpan.")
}

func cekKelulusan() {
	// validasi: semua data harus sudah diisi
	if nama == "" {
		fmt.Println("Error: data mahasiswa belum diisi (menu 1).")
		return
	} else if sudahNilai == false {
		fmt.Println("Error: nilai semester belum diisi (menu 2).")
		return
	} else if sudahTAK == false {
		fmt.Println("Error: poin TAK belum diisi (menu 3).")
		return
	} else if sudahHadir == false {
		fmt.Println("Error: kehadiran belum diisi (menu 4).")
		return
	}

	fmt.Println()
	fmt.Println("Nama :", nama)
	fmt.Println("NIM  :", nim)

	// Syarat 1: nilai setiap semester harus >= 70
	syaratNilai := true
	fmt.Println()
	fmt.Println("--- Syarat 1: Nilai tiap semester (minimal 70) ---")
	for i := 0; i < jumlahSemester; i++ {
		if daftarNilai[i] >= batasNilai {
			fmt.Printf("Semester %d: %.2f -> LULUS\n", i+1, daftarNilai[i])
		} else {
			fmt.Printf("Semester %d: %.2f -> TIDAK LULUS\n", i+1, daftarNilai[i])
			syaratNilai = false
		}
	}

	// Syarat 2: poin TAK harus >= 60
	syaratTAK := false
	fmt.Println()
	fmt.Println("--- Syarat 2: Poin TAK (minimal 60) ---")
	if tak >= batasTAK {
		syaratTAK = true
		fmt.Printf("TAK: %d -> LULUS\n", tak)
	} else {
		fmt.Printf("TAK: %d -> TIDAK LULUS (kurang %d poin)\n", tak, batasTAK-tak)
	}

	// Syarat 3: kehadiran harus >= 80%
	syaratHadir := false
	fmt.Println()
	fmt.Println("--- Syarat 3: Kehadiran (minimal 80%) ---")
	if kehadiran >= batasHadir {
		syaratHadir = true
		fmt.Printf("Kehadiran: %.2f%% -> LULUS\n", kehadiran)
	} else {
		fmt.Printf("Kehadiran: %.2f%% -> TIDAK LULUS\n", kehadiran)
	}

	// Keputusan akhir: harus memenuhi ketiga syarat
	fmt.Println()
	fmt.Println("===== HASIL AKHIR =====")
	if syaratNilai && syaratTAK && syaratHadir {
		fmt.Println("SELAMAT, " + nama + " DINYATAKAN LULUS.")
	} else {
		fmt.Println(nama + " DINYATAKAN TIDAK LULUS.")
		fmt.Println("Alasan:")
		if syaratNilai == false {
			fmt.Println("- Ada nilai semester di bawah 70.")
		}
		if syaratTAK == false {
			fmt.Println("- Poin TAK belum mencapai 60.")
		}
		if syaratHadir == false {
			fmt.Println("- Kehadiran kurang dari 80%.")
		}
	}
}

func main() {
	var pilih int
	var selesai bool = false

	for selesai == false {
		tampilMenu()
		pilih = inputAngka("Pilih menu: ", 0, 5)
		if pilih == 1 {
			isiDataMahasiswa()
		} else if pilih == 2 {
			isiNilaiSemester()
		} else if pilih == 3 {
			isiTAK()
		} else if pilih == 4 {
			isiKehadiran()
		} else if pilih == 5 {
			cekKelulusan()
		} else if pilih == 0 {
			selesai = true
		}
	}
	fmt.Println("Terima kasih. Selesai.")
}
