package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Kendaraan struct {
	ID           int
	Kategori     string
	TarifPerHari float64
	DendaPerHari float64
}

func bacaTeks(reader *bufio.Reader, prompt string) string {
	for {
		fmt.Print(prompt)
		teks, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Terjadi kesalahan saat membaca input. Coba lagi.")
			continue
		}
		hasil := strings.TrimSpace(teks)
		if hasil == "" {
			fmt.Println("Input tidak boleh kosong!")
			continue
		}
		return hasil
	}
}

func bacaAngka(reader *bufio.Reader, prompt string, min, max int) int {
	for {
		teks := bacaTeks(reader, prompt)
		angka, err := strconv.Atoi(teks)
		if err != nil || angka < min || angka > max {
			fmt.Printf("Masukkan angka yang valid (%d - %d)!\n", min, max)
			continue
		}
		return angka
	}
}

func bacaAngkaMinimal(reader *bufio.Reader, prompt string, min int) int {
	for {
		teks := bacaTeks(reader, prompt)
		angka, err := strconv.Atoi(teks)
		if err != nil || angka < min {
			fmt.Printf("Masukkan angka bulat minimal %d!\n", min)
			continue
		}
		return angka
	}
}

func formatRupiah(nominal float64) string {
	negatif := nominal < 0
	s := strconv.FormatInt(int64(math.Round(math.Abs(nominal))), 10)

	var parts []string
	for len(s) > 3 {
		parts = append(parts, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	parts = append(parts, s)

	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}

	hasil := "Rp " + strings.Join(parts, ".")
	if negatif {
		return "-" + hasil
	}
	return hasil
}

func hitungSewa(tarif float64, durasi int) (subtotal, diskonPersen, nominalDiskon, totalSewa float64) {
	subtotal = tarif * float64(durasi)

	if durasi >= 3 {
		diskonPersen = 13
	} else if durasi >= 7 {
		diskonPersen = 13
	} else {
		diskonPersen = 0
	}

	nominalDiskon = subtotal * (diskonPersen / 100)
	totalSewa = subtotal - nominalDiskon
	return subtotal, diskonPersen, nominalDiskon, totalSewa
}

func hitungDenda(rencanaDurasi, aktualDurasi int, dendaPerHari float64) (hariTerlambat int, totalDenda float64) {
	if aktualDurasi > rencanaDurasi {
		hariTerlambat = aktualDurasi - rencanaDurasi
		totalDenda = float64(hariTerlambat) * dendaPerHari
	}
	return hariTerlambat, totalDenda
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	daftarKendaraan := []Kendaraan{
		{ID: 1, Kategori: "Motor <= 160cc", TarifPerHari: 100000, DendaPerHari: 35000},
		{ID: 2, Kategori: "Motor > 160cc", TarifPerHari: 175000, DendaPerHari: 80000},
		{ID: 3, Kategori: "Mobil City Car", TarifPerHari: 300000, DendaPerHari: 100000},
		{ID: 4, Kategori: "Mobil MPV", TarifPerHari: 400000, DendaPerHari: 125000},
		{ID: 5, Kategori: "Mobil SUV", TarifPerHari: 550000, DendaPerHari: 175000},
	}

	fmt.Println("=================================================")
	fmt.Println("   APLIKASI PENYEWAAN KENDARAAN & HITUNG DENDA  ")
	fmt.Println("=================================================")

	nama := bacaTeks(reader, "\nMasukkan Nama Penyewa       : ")

	fmt.Println("\nPilih Kategori Kendaraan:")
	fmt.Println("------------------------------------------------")
	for _, k := range daftarKendaraan {
		fmt.Printf("[%d] %-16s | Tarif: %s/hari | Denda: %s/hari\n",
			k.ID, k.Kategori,
			formatRupiah(k.TarifPerHari),
			formatRupiah(k.DendaPerHari))
	}
	fmt.Println("------------------------------------------------")
	pilihan := bacaAngka(reader, "Pilih nomor kategori (1-5)  : ", 1, len(daftarKendaraan))
	kendaraanDipilih := daftarKendaraan[pilihan-1]

	fmt.Println("\n*Promo: Sewa >= 3 hari diskon 13%, >= 7 hari diskon 17%")
	durasiRencana := bacaAngkaMinimal(reader, "Masukkan durasi sewa (hari) : ", 1)

	fmt.Println("\n--- Data Pengembalian Kendaraan ---")
	durasiAktual := bacaAngkaMinimal(reader, "Kendaraan dikembalikan di hari ke- (isi sesuai durasi jika tepat waktu): ", 1)

	subtotal, diskonPersen, nominalDiskon, totalSewa := hitungSewa(kendaraanDipilih.TarifPerHari, durasiRencana)
	hariTerlambat, totalDenda := hitungDenda(durasiRencana, durasiAktual, kendaraanDipilih.DendaPerHari)
	grandTotal := totalSewa + totalDenda

	fmt.Println("\n================================================")
	fmt.Println("               STRUK PENYEWAAN                  ")
	fmt.Println("================================================")
	fmt.Printf("Nama Penyewa       : %s\n", nama)
	fmt.Printf("Kategori Kendaraan : %s\n", kendaraanDipilih.Kategori)
	fmt.Printf("Tarif per Hari     : %s\n", formatRupiah(kendaraanDipilih.TarifPerHari))
	fmt.Printf("Durasi Sewa        : %d hari\n", durasiRencana)
	fmt.Printf("Subtotal Sewa      : %s\n", formatRupiah(subtotal))
	fmt.Printf("Diskon	 (%.0f%%)  : -%s\n",
		diskonPersen, formatRupiah(nominalDiskon))
	fmt.Printf("Total Sewa         : %s\n", formatRupiah(totalSewa))
	fmt.Println("------------------------------------------------")
	fmt.Printf("Dikembalikan Hari  : ke-%d\n", durasiAktual)
	if hariTerlambat > 0 {
		fmt.Printf("Keterlambatan      : %d hari\n", hariTerlambat)
		fmt.Printf("Denda Keterlambatan: %s (Rp%.s x %d hari)\n",
			formatRupiah(totalDenda), formatRupiah(kendaraanDipilih.DendaPerHari), hariTerlambat)
	} else {
		fmt.Println("Keterlambatan      : 0 hari (Tepat Waktu)")
		fmt.Println("Denda Keterlambatan: Rp0")
	}
	fmt.Println("================================================")
	fmt.Printf("TOTAL PEMBAYARAN   : %s\n", formatRupiah(grandTotal))
	fmt.Println("================================================")
}
