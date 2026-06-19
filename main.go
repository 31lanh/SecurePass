package main

import "fmt"

const NMAX = 100

type Akun struct {
	Layanan  string
	Email    string
	Username string
	Password string
	tanggal  int
	Bulan    int
	Tahun    int
}

type tabAkun [NMAX]Akun

func main() {
	var data tabAkun
	var n int
	var pilih int
	var found bool
	found = false
	for found == false {
		fmt.Println("")
		fmt.Println("===================================")
		fmt.Println(" SecurePass - Pengelola Kata Sandi ")
		fmt.Println("===================================")
		fmt.Println("1. Tambah Akun")
		fmt.Println("2. Ubah Akun")
		fmt.Println("3. Hapus Akun")
		fmt.Println("4. Tampilkan Semua")
		fmt.Println("5. Cari Sequential Search")
		fmt.Println("6. Cari Binary Search")
		fmt.Println("7. Urutkan Selection Sort (Alfabetis)")
		fmt.Println("8. Urutkan Insertion Sort (Alfabetis)")
		fmt.Println("9. Urutkan Selection Sort (Waktu input)")
		fmt.Println("10. Urutkan Insertion Sort(waktu input)")
		fmt.Println("11. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			tambahAkun(&data, &n)
		case 2:
			ubahAkun(&data, n)
		case 3:
			hapusAkun(&data, &n)
		case 4:
			tampilSemua(data, n)
		case 5:
			cariSequential(data, n)
		case 6:
			cariBinary(data, n)
		case 7:
			var pilih int
			fmt.Println("1. Ascending")
			fmt.Println("2. Descending")
			fmt.Print("Pilih: ")
			fmt.Scan(&pilih)

			if pilih == 1 {
				selectionSortASC(&data, n)
			} else if pilih == 2 {
				selectionSortDESC(&data, n)
			} else {
				fmt.Println("Pilihan tidak valid.")
			}
		case 8:
			var pilih int
			fmt.Println("1. Ascending")
			fmt.Println("2. Descending")
			fmt.Print("Pilih: ")
			fmt.Scan(&pilih)

			if pilih == 1 {
				insertionSortASC(&data, n)
			} else if pilih == 2 {
				insertionSortDESC(&data, n)
			} else {
				fmt.Println("Pilihan tidak valid.")
			}

		case 9:
			var pilih int
			fmt.Println("1. Ascending")
			fmt.Println("2. Descending")
			fmt.Print("Pilih: ")
			fmt.Scan(&pilih)

			if pilih == 1 {
				selectionSortWASC(&data, n)
			} else if pilih == 2 {
				selectionSortWDESC(&data, n)
			} else {
				fmt.Println("Pilihan tidak valid.")
			}
		case 10:
			var pilih int
			fmt.Println("1. Ascending")
			fmt.Println("2. Descending")
			fmt.Print("Pilih: ")
			fmt.Scan(&pilih)

			if pilih == 1 {
				insertionSortWASC(&data, n)
			} else if pilih == 2 {
				insertionSortWDESC(&data, n)
			} else {
				fmt.Println("Pilihan tidak valid.")
			}
		case 11:
			statistik(data, n)
		case 0:
			fmt.Println("Program selesai.")
			found = true
		default:
			fmt.Println("Menu tidak tersedia.")
		}
	}
}

func tambahAkun(A *tabAkun, n *int) {
	var akun Akun

	if *n >= NMAX {
		fmt.Println("Data penuh.")
	} else {

		fmt.Print("Nama layanan : ")
		fmt.Scan(&akun.Layanan)

		fmt.Print("Email : ")
		fmt.Scan(&akun.Email)

		fmt.Print("Username : ")
		fmt.Scan(&akun.Username)

		fmt.Print("Password : ")
		fmt.Scan(&akun.Password)

		fmt.Print("Waktu Input (DD MM YYYY) : ")
		fmt.Scan(&akun.tanggal, &akun.Bulan, &akun.Tahun)

		A[*n] = akun
		*n++

		fmt.Println("Data berhasil ditambahkan.")
	}
}

func ubahAkun(A *tabAkun, n int) {
	var nama string
	var i int
	var ketemu bool

	fmt.Print("Masukkan layanan yang ingin diubah: ")
	fmt.Scan(&nama)

	ketemu = false

	for i = 0; i < n; i++ {

		if A[i].Layanan == nama {

			fmt.Print("Email baru : ")
			fmt.Scan(&A[i].Email)

			fmt.Print("Username baru : ")
			fmt.Scan(&A[i].Username)

			fmt.Print("Password baru : ")
			fmt.Scan(&A[i].Password)

			fmt.Println("Data berhasil diubah.")
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func hapusAkun(A *tabAkun, n *int) {
	var layanan, email string
	var i, j int
	var ketemu bool

	fmt.Print("Masukkan layanan : ")
	fmt.Scan(&layanan)

	fmt.Print("Masukkan email : ")
	fmt.Scan(&email)

	ketemu = false

	for i = 0; i < *n; i++ {

		if A[i].Layanan == layanan &&
			A[i].Email == email {

			for j = i; j < *n-1; j++ {
				A[j] = A[j+1]
			}

			*n--
			ketemu = true
		}
	}

	if ketemu {
		fmt.Println("Data berhasil dihapus.")
	} else {
		fmt.Println("Data tidak ditemukan.")
	}
}

func tampilSemua(A tabAkun, n int) {
	var i int

	if n == 0 {
		fmt.Println("Belum ada data.")
	} else {

		for i = 0; i < n; i++ {

			fmt.Println("---------------------------")
			fmt.Println("Layanan :", A[i].Layanan)
			fmt.Println("Email   :", A[i].Email)
			fmt.Println("Username:", A[i].Username)
			fmt.Println("Password:", A[i].Password)

			fmt.Printf("Tanggal : %02d/%02d/%04d\n",
				A[i].tanggal,
				A[i].Bulan,
				A[i].Tahun)
		}
	}
}

func cariSequential(A tabAkun, n int) {
	var nama string
	var i int
	var ketemu bool

	fmt.Print("Cari layanan: ")
	fmt.Scan(&nama)

	ketemu = false

	for i = 0; i < n; i++ {

		if A[i].Layanan == nama {

			ketemu = true

			fmt.Println("----------------")
			fmt.Println("Layanan :", A[i].Layanan)
			fmt.Println("Email :", A[i].Email)
			fmt.Println("Username :", A[i].Username)
			fmt.Println("Password :", A[i].Password)
			fmt.Printf("Tanggal : %02d/%02d/%04d\n",
				A[i].tanggal,
				A[i].Bulan,
				A[i].Tahun)
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func cariBinary(A tabAkun, n int) {
	var nama string
	var kiri, kanan, tengah int
	var awal, akhir, i int
	var ketemu bool

	insertionSortBinary(&A, n)

	fmt.Print("Cari layanan: ")
	fmt.Scan(&nama)

	kiri = 0
	kanan = n - 1
	ketemu = false

	for kiri <= kanan && !ketemu {

		tengah = (kiri + kanan) / 2

		if A[tengah].Layanan == nama {

			awal = tengah
			akhir = tengah

			for awal > 0 && A[awal-1].Layanan == nama {
				awal--
			}

			for akhir < n-1 && A[akhir+1].Layanan == nama {
				akhir++
			}

			fmt.Println("Data ditemukan:")

			for i = awal; i <= akhir; i++ {

				fmt.Println("---------------------------")
				fmt.Println("Layanan :", A[i].Layanan)
				fmt.Println("Email   :", A[i].Email)
				fmt.Println("Username:", A[i].Username)
				fmt.Println("Password:", A[i].Password)

				fmt.Printf("Tanggal : %02d/%02d/%04d\n",
					A[i].tanggal,
					A[i].Bulan,
					A[i].Tahun)
			}

			ketemu = true

		} else if nama < A[tengah].Layanan {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func selectionSortASC(A *tabAkun, n int) {
	var i, j, min int
	var temp Akun

	for i = 0; i < n-1; i++ {

		min = i

		for j = i + 1; j < n; j++ {
			if A[j].Layanan < A[min].Layanan {
				min = j
			}
		}

		temp = A[i]
		A[i] = A[min]
		A[min] = temp
	}

	fmt.Println("Data berhasil diurutkan dengan Selection Sort (ASCENDING).")
}

func selectionSortDESC(A *tabAkun, n int) {
	var i, j, min int
	var temp Akun

	for i = 0; i < n-1; i++ {

		min = i

		for j = i + 1; j < n; j++ {
			if A[j].Layanan > A[min].Layanan {
				min = j
			}
		}

		temp = A[i]
		A[i] = A[min]
		A[min] = temp
	}

	fmt.Println("Data berhasil diurutkan dengan Selection Sort (DESCENDING).")
}

func insertionSortASC(A *tabAkun, n int) {
	var i, j int
	var key Akun

	for i = 1; i < n; i++ {

		key = A[i]
		j = i - 1

		for j >= 0 && A[j].Layanan > key.Layanan {
			A[j+1] = A[j]
			j--
		}

		A[j+1] = key
	}

	fmt.Println("Data berhasil diurutkan dengan Insertion Sort (ASCENDING).")
}

func insertionSortDESC(A *tabAkun, n int) {
	var i, j int
	var key Akun

	for i = 1; i < n; i++ {

		key = A[i]
		j = i - 1

		for j >= 0 && A[j].Layanan < key.Layanan {
			A[j+1] = A[j]
			j--
		}

		A[j+1] = key
	}

	fmt.Println("Data berhasil diurutkan dengan Insertion Sort (DESCENDING).")
}

func insertionSortBinary(A *tabAkun, n int) {
	var i, j int
	var key Akun

	for i = 1; i < n; i++ {

		key = A[i]
		j = i - 1

		for j >= 0 && A[j].Layanan > key.Layanan {
			A[j+1] = A[j]
			j--
		}

		A[j+1] = key
	}
}

func selectionSortWASC(A *tabAkun, n int) {
	var i, j, max int
	var temp Akun

	for i = 0; i < n-1; i++ {

		max = i

		for j = i + 1; j < n; j++ {

			if A[j].Tahun < A[max].Tahun ||
				(A[j].Tahun == A[max].Tahun &&
					A[j].Bulan < A[max].Bulan) ||
				(A[j].Tahun == A[max].Tahun &&
					A[j].Bulan == A[max].Bulan &&
					A[j].tanggal < A[max].tanggal) {

				max = j
			}
		}

		temp = A[i]
		A[i] = A[max]
		A[max] = temp
	}

	fmt.Println("Data berhasil diurutkan berdasarkan tanggal input (ASCENDING).")
}

func selectionSortWDESC(A *tabAkun, n int) {
	var i, j, max int
	var temp Akun

	for i = 0; i < n-1; i++ {

		max = i

		for j = i + 1; j < n; j++ {

			if A[j].Tahun > A[max].Tahun ||
				(A[j].Tahun == A[max].Tahun &&
					A[j].Bulan > A[max].Bulan) ||
				(A[j].Tahun == A[max].Tahun &&
					A[j].Bulan == A[max].Bulan &&
					A[j].tanggal > A[max].tanggal) {

				max = j
			}
		}

		temp = A[i]
		A[i] = A[max]
		A[max] = temp
	}

	fmt.Println("Data berhasil diurutkan berdasarkan tanggal input (DESCENDING).")
}

func insertionSortWASC(A *tabAkun, n int) {
	var i, j int
	var key Akun

	for i = 1; i < n; i++ {

		key = A[i]
		j = i - 1

		for j >= 0 &&
			(key.Tahun < A[j].Tahun ||
				(key.Tahun == A[j].Tahun &&
					key.Bulan < A[j].Bulan) ||
				(key.Tahun == A[j].Tahun &&
					key.Bulan == A[j].Bulan &&
					key.tanggal < A[j].tanggal)) {

			A[j+1] = A[j]
			j--
		}

		A[j+1] = key
	}

	fmt.Println("Data berhasil diurutkan berdasarkan tanggal input (ASCENDING).")
}

func insertionSortWDESC(A *tabAkun, n int) {
	var i, j int
	var key Akun

	for i = 1; i < n; i++ {

		key = A[i]
		j = i - 1

		for j >= 0 &&
			(key.Tahun > A[j].Tahun ||
				(key.Tahun == A[j].Tahun &&
					key.Bulan > A[j].Bulan) ||
				(key.Tahun == A[j].Tahun &&
					key.Bulan == A[j].Bulan &&
					key.tanggal > A[j].tanggal)) {

			A[j+1] = A[j]
			j--
		}

		A[j+1] = key
	}

	fmt.Println("Data berhasil diurutkan berdasarkan tanggal input (DESCENDING).")
}

func statistik(A tabAkun, n int) {
	var i int
	var lemah, sedang, kuat int

	for i = 0; i < n; i++ {

		if len(A[i].Password) < 6 {
			lemah++
		} else if len(A[i].Password) < 10 {
			sedang++
		} else {
			kuat++
		}
	}

	fmt.Println("Jumlah akun :", n)
	fmt.Println("Password Lemah  :", lemah)
	fmt.Println("Password Sedang :", sedang)
	fmt.Println("Password Kuat   :", kuat)
	akunTerlama(A, n)
	akunTerbaru(A, n)

}

func akunTerlama(A tabAkun, n int) {
	var i, idx int

	if n == 0 {
		fmt.Println("Belum ada data")
	} else {

		idx = 0

		for i = 1; i < n; i++ {

			if A[i].Tahun < A[idx].Tahun ||
				(A[i].Tahun == A[idx].Tahun &&
					A[i].Bulan < A[idx].Bulan) ||
				(A[i].Tahun == A[idx].Tahun &&
					A[i].Bulan == A[idx].Bulan &&
					A[i].tanggal < A[idx].tanggal) {

				idx = i
			}
		}

		fmt.Println("==== AKUN TERLAMA ====")
		fmt.Println("Layanan :", A[idx].Layanan)
		fmt.Printf("Tanggal : %02d/%02d/%04d\n",
			A[idx].tanggal,
			A[idx].Bulan,
			A[idx].Tahun)
	}
}

func akunTerbaru(A tabAkun, n int) {
	var i, idx int

	if n == 0 {
		fmt.Println("Belum ada data")
	} else {

		idx = 0

		for i = 1; i < n; i++ {

			if A[i].Tahun > A[idx].Tahun ||
				(A[i].Tahun == A[idx].Tahun &&
					A[i].Bulan > A[idx].Bulan) ||
				(A[i].Tahun == A[idx].Tahun &&
					A[i].Bulan == A[idx].Bulan &&
					A[i].tanggal > A[idx].tanggal) {

				idx = i
			}
		}

		fmt.Println("==== AKUN TERBARU ====")
		fmt.Println("Layanan :", A[idx].Layanan)
		fmt.Printf("Tanggal : %02d/%02d/%04d\n",
			A[idx].tanggal,
			A[idx].Bulan,
			A[idx].Tahun)
	}
}
