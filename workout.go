package main

import (
	"fmt"
	"os"
)

const MAX_DATA = 100

type Workout struct {
	ID      int
	Tanggal string
	Jenis   string
	Durasi  int
	Kalori  int
}

var dataWorkout [MAX_DATA]Workout
var jumlahData int = 0
var nextID int = 1

// kredensial statis untuk autentikasi sistem
const USERNAME_VALID = "dosen"
const PASSWORD_VALID = "salamhei123"

var statusLogin bool = false

func main() {
	muatData()

	var pilihan int

	for {
		// validasi status login sebelum mengakses menu utama
		if !statusLogin {
			statusLogin = prosesLogin()
			if !statusLogin {
				var cobaLagi string
				fmt.Print("Apakah Anda ingin mencoba lagi? (y/n): ")
				fmt.Scan(&cobaLagi)
				if cobaLagi == "n" || cobaLagi == "N" {
					fmt.Println("Terima kasih. Program dihentikan.")
					return
				}
				continue
			}
		}

		fmt.Println("\n==============================================")
		fmt.Println("         APLIKASI MANAJEMEN WORKOUT")
		fmt.Println("==============================================")
		fmt.Println("1. Tambah Data")
		fmt.Println("2. Ubah Data")
		fmt.Println("3. Hapus Data")
		fmt.Println("4. Tampilkan Semua Data")
		fmt.Println("5. Tampilkan Rekomendasi")
		fmt.Println("6. Cari Data (Sequential Search)")
		fmt.Println("7. Cari Data (Binary Search)")
		fmt.Println("8. Urutkan Data Workout")
		fmt.Println("9. Laporan Aktivitas Workout")
		fmt.Println("10. Logout")
		fmt.Println("0. Keluar Aplikasi")
		fmt.Print("Masukkan pilihan menu: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahData()
		case 2:
			ubahData()
		case 3:
			hapusData()
		case 4:
			tampilkanSemuaData()
		case 5:
			tampilkanRekomendasi()
		case 6:
			pencarianSekuensial()
		case 7:
			pencarianBiner()
		case 8:
			menuUrutkanData()
		case 9:
			menuLaporan()
		case 10:
			statusLogin = false
			fmt.Println("Anda telah berhasil logout.")
		case 0:
			simpanData()
			fmt.Println("Data berhasil disimpan. Terima kasih telah menggunakan aplikasi ini.")
			return
		default:
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
		}

		// jeda penahan layar agar tidak langsung balik ke menu utama
		if pilihan >= 1 && pilihan <= 9 {
			var dummy string
			fmt.Print("\n[Ketik sembarang huruf/angka lalu tekan Enter untuk kembali ke menu utama]...")
			fmt.Scan(&dummy)
		}
	}
}

// fungsi yang menangani proses autentikasi sistem dengan mencocokkan input pengguna terhadap kredensial statis
func prosesLogin() bool {
	var username, password string
	fmt.Println("\n==============================================")
	fmt.Println("                HALAMAN LOGIN")
	fmt.Println("==============================================")
	fmt.Print("Username: ")
	fmt.Scan(&username)
	fmt.Print("Password: ")
	fmt.Scan(&password)

	if username == USERNAME_VALID && password == PASSWORD_VALID {
		fmt.Println("\nLogin berhasil! Selamat datang,", username)
		return true
	}

	fmt.Println("\nLogin gagal! Username atau password salah.")
	return false
}

// fungsi yang menambahkan data workout baru ke dalam array berdasarkan input dari pengguna
func tambahData() {
	if jumlahData >= MAX_DATA {
		fmt.Println("Kapasitas penyimpanan penuh!")
		return
	}

	var w Workout
	w.ID = nextID

	fmt.Print("Masukkan Tanggal (mm-dd-yyyy): ")
	fmt.Scan(&w.Tanggal)
	fmt.Print("Masukkan Jenis Olahraga (Tanpa Spasi): ")
	fmt.Scan(&w.Jenis)
	fmt.Print("Masukkan Durasi (menit): ")
	fmt.Scan(&w.Durasi)
	fmt.Print("Masukkan Kalori terbakar: ")
	fmt.Scan(&w.Kalori)

	dataWorkout[jumlahData] = w
	jumlahData++
	nextID++
	fmt.Println("Data berhasil ditambahkan!")
}

// fungsi untuk mencetak seluruh isi dari array data workout ke dalam format tabel
func tampilkanSemuaData() {
	if jumlahData == 0 {
		fmt.Println("Belum ada data workout.")
		return
	}
	fmt.Println("+-----------------------------------------------------------------+")
	fmt.Printf("| %-5s | %-12s | %-15s | %-8s | %-8s |\n", "ID", "Tanggal", "Jenis", "Durasi", "Kalori")
	fmt.Println("+-----------------------------------------------------------------+")
	for i := 0; i < jumlahData; i++ {
		cetakBaris(dataWorkout[i])
	}
	fmt.Println("+-----------------------------------------------------------------+")
}

// fungsi untuk melakukan pembaruan nilai pada atribut data workout berdasarkan input ID
func ubahData() {
	tampilkanSemuaData()
	if jumlahData == 0 {
		return
	}

	var idUbah int
	fmt.Print("Masukkan ID yang ingin diubah: ")
	fmt.Scan(&idUbah)

	idx := cariIndeks(idUbah)
	if idx == -1 {
		fmt.Println("ID tidak ditemukan.")
		return
	}

	fmt.Print("Masukkan Tanggal baru (mm-dd-yyyy): ")
	fmt.Scan(&dataWorkout[idx].Tanggal)
	fmt.Print("Masukkan Jenis Olahraga baru (Tanpa Spasi): ")
	fmt.Scan(&dataWorkout[idx].Jenis)
	fmt.Print("Masukkan Durasi baru (menit): ")
	fmt.Scan(&dataWorkout[idx].Durasi)
	fmt.Print("Masukkan Kalori baru: ")
	fmt.Scan(&dataWorkout[idx].Kalori)

	fmt.Println("Data berhasil diubah.")
}

// fungsi ini menghapus elemen dari array dengan menimpa data pada indeks yang ditentukan lalu menggeser sisa elemen ke kiri
func hapusData() {
	tampilkanSemuaData()
	if jumlahData == 0 {
		return
	}

	var idHapus int
	fmt.Print("Masukkan ID yang ingin dihapus: ")
	fmt.Scan(&idHapus)

	idx := cariIndeks(idHapus)
	if idx == -1 {
		fmt.Println("ID tidak ditemukan.")
		return
	}

	// looping pergeseran elemen array untuk menutup celah data yang dihapus
	for i := idx; i < jumlahData-1; i++ {
		dataWorkout[i] = dataWorkout[i+1]
	}
	jumlahData--
	fmt.Println("Data berhasil dihapus.")
}

// fungsi mencari posisi indeks dari sebuah ID data workout menggunakan pencarian linier
func cariIndeks(id int) int {
	for i := 0; i < jumlahData; i++ {
		if dataWorkout[i].ID == id {
			return i
		}
	}
	return -1
}

// procedure pembantu untuk mencetak baris tabel
func cetakBaris(w Workout) {
	fmt.Printf("| %-5d | %-12s | %-15s | %-8d | %-8d |\n", w.ID, w.Tanggal, w.Jenis, w.Durasi, w.Kalori)
}

// fungsi ini menganalisis frekuensi kemunculan tiap jenis olahraga dan menampilkan olahraga dengan frekuensi terbanyak
func tampilkanRekomendasi() {
	if jumlahData == 0 {
		fmt.Println("Belum ada data untuk dianalisis.")
		return
	}

	var jenisUnik [MAX_DATA]string
	var frekuensi [MAX_DATA]int
	var jumlahUnik int = 0

	// looping untuk mengelompokkan jenis olahraga beserta hitungan frekuensinya
	for i := 0; i < jumlahData; i++ {
		ditemukan := false
		for j := 0; j < jumlahUnik; j++ {
			if jenisUnik[j] == dataWorkout[i].Jenis {
				frekuensi[j]++
				ditemukan = true
				break
			}
		}
		if !ditemukan {
			jenisUnik[jumlahUnik] = dataWorkout[i].Jenis
			frekuensi[jumlahUnik] = 1
			jumlahUnik++
		}
	}

	palingSering := 0
	idxRekomendasi := 0
	for i := 0; i < jumlahUnik; i++ {
		if frekuensi[i] > palingSering {
			palingSering = frekuensi[i]
			idxRekomendasi = i
		}
	}

	fmt.Printf("\n>>> REKOMENDASI HARI INI <<<\n")
	fmt.Printf("Berdasarkan riwayat, Anda paling sering melakukan: %s (%d kali).\n", jenisUnik[idxRekomendasi], palingSering)
	fmt.Println("Saran: Lanjutkan aktivitas", jenisUnik[idxRekomendasi], "Anda, atau tambahkan durasi 10 menit untuk meningkatkan progres.")
}

// fungsi untuk menampilkan data workout yang dicari dengan menyisir seluruh elemen array satu per satu
func pencarianSekuensial() {
	if jumlahData == 0 {
		fmt.Println("Data masih kosong.")
		return
	}
	var target string
	fmt.Print("Masukkan Jenis Olahraga yang dicari: ")
	fmt.Scan(&target)

	ketemu := false
	fmt.Println("Hasil Pencarian:")
	for i := 0; i < jumlahData; i++ {
		if dataWorkout[i].Jenis == target {
			cetakBaris(dataWorkout[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Println("Data olahraga tersebut tidak ditemukan.")
	}
}

// fungsi mencari data secara efisien dengan membelah array terurut menjadi dua bagian secara iteratif
func pencarianBiner() {
	if jumlahData == 0 {
		fmt.Println("Data masih kosong.")
		return
	}
	var target string
	fmt.Print("Masukkan Jenis Olahraga yang dicari: ")
	fmt.Scan(&target)

	var temp [MAX_DATA]Workout
	for i := 0; i < jumlahData; i++ {
		temp[i] = dataWorkout[i]
	}

	// persiapan array sementara (harus diurutkan untuk binary search)
	for i := 0; i < jumlahData-1; i++ {
		for j := 0; j < jumlahData-i-1; j++ {
			if temp[j].Jenis > temp[j+1].Jenis {
				temp[j], temp[j+1] = temp[j+1], temp[j]
			}
		}
	}

	kiri := 0
	kanan := jumlahData - 1
	idxKetemu := -1

	// penentuan rentang area pencarian
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if temp[tengah].Jenis == target {
			idxKetemu = tengah
			break
		} else if temp[tengah].Jenis < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	if idxKetemu != -1 {
		fmt.Println("Hasil Pencarian (Binary Search):")

		// deteksi duplikasi ke sisi kiri
		i := idxKetemu
		for i >= 0 && temp[i].Jenis == target {
			i--
		}
		awal := i + 1

		// deteksi duplikasi ke sisi kanan
		i = idxKetemu
		for i < jumlahData && temp[i].Jenis == target {
			i++
		}
		akhir := i - 1

		for j := awal; j <= akhir; j++ {
			cetakBaris(temp[j])
		}
	} else {
		fmt.Println("Data olahraga tersebut tidak ditemukan.")
	}
}

// fungsi untuk menampilkan sub-menu untuk memilih kategori pengurutan data workout
func menuUrutkanData() {
	if jumlahData == 0 {
		fmt.Println("Data kosong.")
		return
	}

	fmt.Println("\nPilih kategori pengurutan:")
	fmt.Println("1. Berdasarkan Durasi (Selection Sort)")
	fmt.Println("2. Berdasarkan Kalori (Insertion Sort)")
	fmt.Print("Pilihan (1/2): ")

	var pilihan int
	fmt.Scan(&pilihan)

	switch pilihan {
	case 1:
		urutkanDurasi()
	case 2:
		urutkanKalori()
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

// fungsi untuk menyortir data workout berdasarkan Durasi menggunakan algoritma Selection Sort
func urutkanDurasi() {
	fmt.Println("\nPilih urutan pengurutan:")
	fmt.Println("1. Ascending (Terkecil ke Terbesar)")
	fmt.Println("2. Descending (Terbesar ke Terkecil)")
	fmt.Print("Pilihan (1/2): ")

	var order int
	var valid = false
	for !valid {
		fmt.Scan(&order)
		if order == 1 || order == 2 {
			valid = true
		} else {
			fmt.Print("Pilihan tidak valid, silakan masukkan 1 atau 2: ")
		}
	}

	// proses penukaran posisi elemen ekstrem berdasarkan mode urutan
	for i := 0; i < jumlahData-1; i++ {
		minIdx := i
		for j := i + 1; j < jumlahData; j++ {
			if (order == 1 && dataWorkout[j].Durasi < dataWorkout[minIdx].Durasi) || (order == 2 && dataWorkout[j].Durasi > dataWorkout[minIdx].Durasi) {
				minIdx = j
			}
		}
		dataWorkout[i], dataWorkout[minIdx] = dataWorkout[minIdx], dataWorkout[i]
	}
	fmt.Println("Data berhasil diurutkan berdasarkan Durasi.")
	tampilkanSemuaData()
}

// fungsi untuk menyortir data workout berdasarkan Kalori menggunakan algoritma Insertion Sort
func urutkanKalori() {
	fmt.Println("\nPilih urutan pengurutan:")
	fmt.Println("1. Ascending (Terkecil ke Terbesar)")
	fmt.Println("2. Descending (Terbesar ke Terkecil)")
	fmt.Print("Pilihan (1/2): ")

	var order int
	var valid = false
	for !valid {
		fmt.Scan(&order)
		if order == 1 || order == 2 {
			valid = true
		} else {
			fmt.Print("Pilihan tidak valid, silakan masukkan 1 atau 2: ")
		}
	}

	// looping untuk proses penyisipan elemen ke posisi yang tepat pada bagian array yang terurut
	for i := 1; i < jumlahData; i++ {
		key := dataWorkout[i]
		j := i - 1

		for j >= 0 {
			if order == 1 && dataWorkout[j].Kalori > key.Kalori {
				dataWorkout[j+1] = dataWorkout[j]
				j--
			} else if order == 2 && dataWorkout[j].Kalori < key.Kalori {
				dataWorkout[j+1] = dataWorkout[j]
				j--
			} else {
				break
			}
		}
		dataWorkout[j+1] = key
	}
	fmt.Println("Data berhasil diurutkan berdasarkan Kalori.")
	tampilkanSemuaData()
}

// fungsi yang menampilkan sub-menu untuk memilih jenis laporan yang ingin dilihat pengguna
func menuLaporan() {
	if jumlahData == 0 {
		fmt.Println("Data kosong.")
		return
	}

	fmt.Println("\nPilih jenis laporan:")
	fmt.Println("1. 10 Aktivitas Terakhir")
	fmt.Println("2. Total Kalori Periode Tertentu")
	fmt.Print("Pilihan (1/2): ")

	var pilihan int
	fmt.Scan(&pilihan)

	switch pilihan {
	case 1:
		tampilkanLaporanTerakhir()
	case 2:
		tampilkanLaporanPeriode()
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

// fungsi untuk menampilkan kumpulan data aktivitas workout dari urutan yang paling baru ditambahkan
func tampilkanLaporanTerakhir() {
	if jumlahData == 0 {
		fmt.Println("Belum ada data.")
		return
	}

	fmt.Println("\n--- Laporan 10 Aktivitas Terakhir ---")
	batas := jumlahData - 10
	if batas < 0 {
		batas = 0
	}

	fmt.Println("+-----------------------------------------------------------------+")
	fmt.Printf("| %-5s | %-12s | %-15s | %-8s | %-8s |\n", "ID", "Tanggal", "Jenis", "Durasi", "Kalori")
	fmt.Println("+-----------------------------------------------------------------+")

	for i := jumlahData - 1; i >= batas; i-- {
		cetakBaris(dataWorkout[i])
	}
	fmt.Println("+-----------------------------------------------------------------+")
}

// fungsi yang menyaring aktivitas workout berdasarkan interval tanggal dan mentotalkan jumlah kalorinya
func tampilkanLaporanPeriode() {
	if jumlahData == 0 {
		fmt.Println("Data kosong.")
		return
	}

	var mulai, akhir string
	fmt.Print("Masukkan Tanggal Mulai (mm-dd-yyyy): ")
	fmt.Scan(&mulai)
	fmt.Print("Masukkan Tanggal Akhir (mm-dd-yyyy): ")
	fmt.Scan(&akhir)

	totalKalori := 0
	jumlahSesi := 0

	fmt.Println("\nAktivitas dalam periode tersebut:")
	fmt.Println("+-----------------------------------------------------------------+")
	fmt.Printf("| %-5s | %-12s | %-15s | %-8s | %-8s |\n", "ID", "Tanggal", "Jenis", "Durasi", "Kalori")
	fmt.Println("+-----------------------------------------------------------------+")

	mulaiFormat := formatTanggal(mulai)
	akhirFormat := formatTanggal(akhir)

	for i := 0; i < jumlahData; i++ {
		tanggalDataFormat := formatTanggal(dataWorkout[i].Tanggal)
		if tanggalDataFormat >= mulaiFormat && tanggalDataFormat <= akhirFormat {
			cetakBaris(dataWorkout[i])
			totalKalori += dataWorkout[i].Kalori
			jumlahSesi++
		}
	}
	fmt.Println("+-----------------------------------------------------------------+")

	fmt.Printf("\nTotal Sesi Olahraga : %d sesi\n", jumlahSesi)
	fmt.Printf("Total Kalori Terbakar : %d Kalori\n", totalKalori)
}

// fungsi pembantu re-formatting tanggal agar bisa dibandingkan nilainya
func formatTanggal(tgl string) string {
	if len(tgl) == 10 {
		return tgl[6:10] + tgl[0:2] + tgl[3:5]
	}
	return tgl
}

// fungsi yang mencetak State State seluruh isi array ke dalam file eksternal
func simpanData() {
	file, err := os.Create("data_workout.txt")
	if err != nil {
		fmt.Println("Gagal membuat file penyimpanan:", err)
		return
	}
	defer file.Close()

	fmt.Fprintf(file, "%d %d\n", jumlahData, nextID)

	for i := 0; i < jumlahData; i++ {
		w := dataWorkout[i]
		fmt.Fprintf(file, "%d %s %s %d %d\n", w.ID, w.Tanggal, w.Jenis, w.Durasi, w.Kalori)
	}
}

// fungsi yang menginisialisasi State variabel global dari file eksternal saat aplikasi pertama dijalankan
func muatData() {
	file, err := os.Open("data_workout.txt")
	if err != nil {
		return
	}
	defer file.Close()

	fmt.Fscanf(file, "%d %d\n", &jumlahData, &nextID)

	for i := 0; i < jumlahData; i++ {
		var w Workout
		fmt.Fscanf(file, "%d %s %s %d %d\n", &w.ID, &w.Tanggal, &w.Jenis, &w.Durasi, &w.Kalori)
		dataWorkout[i] = w
	}
}
