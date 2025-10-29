//ini tugas punya stephen wgtik

package main

import (
	"fmt"
	"strings"
)

// Struktur untuk menyimpan informasi barang
type Barang struct {
	Nama   string
	Kode   string
	Jenis  string
	Harga  int
	Jumlah int
}

const maxBarang = 100

var inventaris [maxBarang]Barang
var count int

func main() {
	for {
		var pilihan int

		fmt.Println("\nMenu:")
		fmt.Println("1. Tambah Barang.")
		fmt.Println("2. Barang Terjual(Kurangi Stok).")
		fmt.Println("3. Cari Barang berdasarkan Kode.")
		fmt.Println("4. Tampilkan Semua Barang.")
		fmt.Println("5. Hitung Total Stok dan Total Harga.")
		fmt.Println("6. Urutkan Barang berdasarkan Harga.")
		fmt.Println("7. Urutkan Barang berdasarkan Nama.")
		fmt.Println("8. Urutkan Barang berdasarkan Kode.")
		fmt.Println("9. Hapus Barang.")
		fmt.Println("10. Keluar.")
		fmt.Print("Pilih aksi (1/2/3/.../10): ")
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			var nama, kode, jenis string
			var harga, jumlah int
			fmt.Print("Masukkan nama barang: ")
			fmt.Scanln(&nama)
			fmt.Print("Masukkan kode barang: ")
			fmt.Scanln(&kode)
			fmt.Print("Masukkan jenis barang: ")
			fmt.Scanln(&jenis)
			fmt.Print("Masukkan harga barang: ")
			fmt.Scanln(&harga)
			fmt.Print("Masukkan jumlah barang yang tersedia: ")
			fmt.Scanln(&jumlah)
			tambahBarang(nama, kode, jenis, harga, jumlah)
		case 2:
			var kode string
			var jumlahTerjual int
			fmt.Print("Masukkan kode barang yang terjual: ")
			fmt.Scanln(&kode)
			fmt.Print("Masukkan jumlah barang yang terjual: ")
			fmt.Scanln(&jumlahTerjual)
			barangTerjual(kode, jumlahTerjual)
		case 3:
			var kode string
			fmt.Print("Masukkan kode barang yang ingin dicari: ")
			fmt.Scanln(&kode)
			sortByKode()
			index := binarySearchByKode(kode)
			if index != -1 {
				barang := inventaris[index]
				fmt.Printf("Barang ditemukan: Nama: %s, Kode: %s, Jenis: %s, Harga: %d, Jumlah: %d\n",
					barang.Nama, barang.Kode, barang.Jenis, barang.Harga, barang.Jumlah)
			} else {
				fmt.Println("Barang dengan kode tersebut tidak ditemukan.")
			}
		case 4:
			tampilkanBarang(inventaris)
		case 5:
			hitungTotal()
		case 6:
			selectionSortByHarga()
			tampilkanBarang(inventaris)
		case 7:
			insertionSortByNama()
			tampilkanBarang(inventaris)
		case 8:
			sortByKode()
			tampilkanBarang(inventaris)
		case 9:
			var kode string
			fmt.Print("Masukkan kode barang yang ingin dihapus: ")
			fmt.Scanln(&kode)
			hapusBarang(kode)
		case 10:
			terimakasih()
			return
		default:
			fmt.Println("Pilihan tidak valid, coba lagi.")
		}
	}
}

// Fungsi untuk menambah barang ke inventaris
func tambahBarang(nama, kode, jenis string, harga, jumlah int) {
	if count >= maxBarang {
		fmt.Println("Inventaris sudah penuh!")
		return
	}
	inventaris[count] = Barang{Nama: nama, Kode: kode, Jenis: jenis, Harga: harga, Jumlah: jumlah}
	count++
	fmt.Println("Barang berhasil ditambahkan!")
}

// Fungsi untuk mencari barang menggunakan binary search
func binarySearchByKode(kode string) int {
	low := 0
	high := count - 1
	kode = strings.ToLower(kode)

	for low <= high {
		mid := (low + high) / 2
		midKode := strings.ToLower(inventaris[mid].Kode)

		if midKode == kode {
			return mid
		} else if kode < midKode {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return -1
}

// Fungsi untuk mengurutkan barang berdasarkan kode
func sortByKode() {
	for i := 1; i < count; i++ {
		key := inventaris[i]
		j := i - 1
		for j >= 0 && strings.ToLower(inventaris[j].Kode) > strings.ToLower(key.Kode) {
			inventaris[j+1] = inventaris[j]
			j--
		}
		inventaris[j+1] = key
	}
}

// Fungsi untuk mengurangi stok barang berdasarkan kode dan jumlah terjual
func barangTerjual(kode string, jumlahTerjual int) {
	index := cariBarangByKode(kode)
	if index == -1 {
		fmt.Println("Barang dengan kode tersebut tidak ditemukan.")
		return
	}
	if jumlahTerjual > inventaris[index].Jumlah {
		fmt.Println("Jumlah barang yang terjual melebihi stok!")
		return
	}
	inventaris[index].Jumlah -= jumlahTerjual
	fmt.Printf("Sisa stok barang %s adalah %d\n", inventaris[index].Nama, inventaris[index].Jumlah)
}

// Fungsi untuk menghapus barang berdasarkan kode
func hapusBarang(kode string) {
	index := cariBarangByKode(kode)
	if index == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}
	for i := index; i < count-1; i++ {
		inventaris[i] = inventaris[i+1]
	}
	count--
	fmt.Println("Barang berhasil dihapus!")
}

// Fungsi sequential search (masih dipakai untuk pengurangan stok dan hapus)
func cariBarangByKode(kode string) int {
	for i := 0; i < count; i++ {
		if strings.ToLower(inventaris[i].Kode) == strings.ToLower(kode) {
			return i
		}
	}
	return -1
}

// Fungsi untuk menampilkan semua barang
func tampilkanBarang(barangList [maxBarang]Barang) {
	if count == 0 {
		fmt.Println("Tidak ada barang di inventaris.")
		return
	}
	fmt.Println("\nDaftar Barang:")
	fmt.Println("-----------------------------------------------------------------------")
	fmt.Printf("%-5s %-20s %-10s %-15s %-10s %-10s\n", "No", "Nama", "Kode", "Jenis", "Harga", "Jumlah")
	fmt.Println("-----------------------------------------------------------------------")
	for i := 0; i < count; i++ {
		barang := barangList[i]
		fmt.Printf("%-5d %-20s %-10s %-15s %-10d %-10d\n", i+1, barang.Nama, barang.Kode, barang.Jenis, barang.Harga, barang.Jumlah)
	}
}

// Fungsi untuk menghitung total stok dan harga
func hitungTotal() {
	var totalStok, totalHarga int
	for i := 0; i < count; i++ {
		totalStok += inventaris[i].Jumlah
		totalHarga += inventaris[i].Harga * inventaris[i].Jumlah
	}
	fmt.Printf("\nTotal stok barang: %d\n", totalStok)
	fmt.Printf("Total harga barang: Rp.%d\n", totalHarga)
}

// Fungsi sort berdasarkan harga (selection sort)
func selectionSortByHarga() {
	for pass := 0; pass < count-1; pass++ {
		minIdx := pass
		for i := pass + 1; i < count; i++ {
			if inventaris[i].Harga < inventaris[minIdx].Harga {
				minIdx = i
			}
		}
		inventaris[pass], inventaris[minIdx] = inventaris[minIdx], inventaris[pass]
	}
}

// Fungsi sort berdasarkan nama (insertion sort)
func insertionSortByNama() {
	for pass := 1; pass < count; pass++ {
		temp := inventaris[pass]
		i := pass
		for i > 0 && temp.Nama < inventaris[i-1].Nama {
			inventaris[i] = inventaris[i-1]
			i--
		}
		inventaris[i] = temp
	}
}

func terimakasih() {
	fmt.Println("@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@#=*@@@%#+*%%%%%%@@@@@@@@%=*%@@@@#++#@@@@@@@@@@@@@@@@@@%*#%@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@@@@@@@@@@@@@@@#%@@@@@%%@@@@@%%%@%%%%%%###%%%%%%%@@@@@#++@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@%#@@@@@@@@@@@@@@@@@@@@@@@@@@@%%##################%%@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@%@@@@@@@@@@@@@@@@@@@@@@@@@%%########################%%%@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@%###@@@@@@#%@%@@@@@@@@@%%##############################%%@@@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@%@@@@@@@@@@@@@###%@@@%@@@@@@@@@@@@@%##################################%%@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@%%%@@@@@@@@%@@@@@%@%%#%@@@@@%%#############*########################%%@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@%%%%%%%%@@@@@@@@@@@@@@@@@@@%@@%############**##*########################%%@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@%%%%@@@@@@@@@@@@@@@@@@@@@@%##########*#********#######################%%@@@@%%@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@%%%%@@@@@@@@@@@@@@@@@@@@@%#########*********++++****###################%@@@@%%@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@%@@@@@@@@@@@@@@@@@@@@@%##########******+=--------=****################%@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@@%@@@@@%@@@@@@@@#########**##*+=-----:::::::--=***###############%@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@@@@@@@@%@@%@@@@%########*###+-----:::::::::::::--+*****###########%@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@@@@@@@@%%@%@@@@%##########+-------::::::::::::-----+***###########%@@@@@@@@@@@@@@@@@@@")
	fmt.Println("@@@@@@@@@@@@@@@@@@@@@%@@@@@@%########*+==-------------::-----------+#*#########%%%@@@@@@@@@@@@@@@@@@")
	fmt.Println("%@@@@@@@@@@@@@@@@@@@@@@@@@@@%#######+====----------::---------------=*########%%%%@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%@@@@@@@@@@@@@@@@@@@@@@@@%######+====-------------------------------+######%%%%%@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%@@@@@@@@@@@@@@@@@@@@@@%%###%*++==---------::::-::--:---------------+#####%%%%%@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%@@@@@@@@@@@@@@@@@@@@@%###%%*+++=====-----------::::::--------------=+####%%%%@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%@@@@@@@@@@@@@@@@@@@@%##%@@%*++=======++++===---::---------------=-===+##%%%%%@@@@@@@%@@@@@@@@@@@")
	fmt.Println("%%%%@@@@@@@@@@@@@@@@@@@%#%%@%%%*++====-----======--:--====+++=============+#%%%%%@@@@@@%@@@@@@@@@@@@")
	fmt.Println("%%%%%@@@@@@@@@@@@@@@@@@%#%%%%%%*+===++===--======--:-=====-----===========+*#%%%@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%@@@@@@@@@@@@@@@@@@%%%%%%%%*=---=+*******++==----=======----=====-====+*#%%%@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%@@@@@@@@@@@@@@@@@%@@@@%%@%%#######*+++======---==-=+++=-============+*%%%%@@@@@@%@@@@%@@@@@@@@")
	fmt.Println("%%%%%%%@@@@@@@@@@@@@@@@@@@#-.#%+:+##%%%%%%%%%%%##*++======++*#***++==--==++#%%%%@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%@@@@@@@@@@@@@@@@@@@%%#--===+*%%%%%%%%%%%#####%%%%%%####*++==----==+*%%%%%@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%@@@@@@@@@@@@@@@@@@@@@@%%*+=+=:-#%%%%%%%%%%+---=#+--%#++#%%%%%%%%######%%#%@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%@@@@@@@@@@@@@@@@@@@@@@@@%%+:+#+:=#%%%%%#+*=---+%#*=++:.*%%%%%%%%%%%%@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%@@@@@@@@@@@@@@@@@@@@@@@@@%%#*######%%*=++=----=++%=:=%#.:*%%%%%%%%%@@@@@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%@@@@@@@@@@@@@@@@@@@@@@@@@%#+===------------:-==+**#=:=%*--#%%%%%%%@@%%@@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%@@@@@@@@@@@@@@@@@@@@@@@@@%#====------====-===-=+=**##%#==%%%%%%%%%%%%%@@@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("##%%%%%%@@@@@@@@@@@@@@@@@@@@@@@@@%*====------=--======--------==+**#*+*%%#++==+%@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%%@@@@@@@@@@@@@@@@@@@@%%%%+====----------------------===++++#%@#======++#@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%@@@@@@@@@@@@@@@@@@@%%%%%%#++===============--------==+++++#%%#=---=====*@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%%%%%@@@@@@@@@@@@%%####*#%%#+=====+========+========++++++#%%*-------=*@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%%@@@@@@@@@@@%%####*****+*%%*+====++++==+++++======+++++*%%#=-::----*%@@@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%@@@@@@@%%%####*##******+-#%#+=======++++++++++==+++++*#%#=::::::-+%%%%%@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%%@@@@###**+:=***####****=-#%#+===========++++==+++++#%%*::::::-*%%%%%%%@@@@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%@@@@#*#%%#****+=+###*****+*%%#====+====+++++=+++++*%%#=:::::-*%%%%%%%%%%%%@@@@@@@@@@@@@@@@")
	fmt.Println("%%%%%%%%%%@@@@#+#%%#*#%%**####*******#*+#=============++++#%%%*-::::=#%%%%%%%%%%%%%%@%%%%@@@@@@@@@%%")
	fmt.Println("%%%%%%%%%%%@%%%*-**++#%#######****+++*%+=#===--===-==+**%%%%#=:::-+#%%%%%%%%%%%%%%%%%%%%@@@@@@@@@%%%")
	fmt.Println("%%%%%%%%%%%%%%%%#***#########****+++++#%==#*+======+*%%%%%%#-:-=*%%%%%%%%%%%%%%%%%%%%%%%@@@@@@@@@%%%")
	fmt.Println("%%%%%%%%%%%%%%%%%#######**#####*+=--=**#%=+%%#####%%%%%%%%*-=*+-*%%%%%%%%%%%%%%%%%%%%%%%%%@@@@@@@@%%")
	fmt.Println("%%%%%%%%%%%%%%%%%%###*+*#######+--:-=**#%#*%%%%%#%%%%%%%%**#%*::#%%%%%%%%%%%%%%%%%%%%%%%%%@@@@@@@@@%")
	fmt.Println("%%%%%%%%%%%%%%%%%%%##**#######=----=#*+*#%%%%#=---*%%%%%%%%%%+:=%%%%%%%%%%%%%%%%%%%%%%%%%%@@@%@@@@@@")
	fmt.Println("%%%%%%%%%%%%%%%%%%%%#######*+----=+%****##%*=----=+%%%%%%%%%%+:+%%%%%%%%%%%%%%%%%%%%%%%%%@@%%%@@@@@@")
	fmt.Println("%%%%%%%%%%%%%%%%%%%%%%####*=----=*#******+=----=+#**%%%%%%%%%+-*%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%@@@@%@")
	fmt.Println("%%%%%%%%%%%%%%%%%%%%%%##**=----=***#++=-----==+*+=-=#%%%%%%%%=-#%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%")
	fmt.Println("%%%%%%%%%%#%%%%%%%%%%*#%*----==*****==-----+++++++*#%%%%%%%%%-=#%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%")
	fmt.Println("#%%%%%%%%%%#%%%%%%%%+-==----=+#***=--=--==-.-+++*%%%%%%%%%%%#-+%%%%%%%%%%%%%%%%%@%%%%%%%%%@%%%%%%%%%")
	fmt.Println("##%%%%%%%%%%%%%%%%%*-------===+*=----===+=::====*%%%%%%%%%%%+-+%%%%%%%%%%%%%%%%@%%%%%%%@@%%%%@%%%%%%")
	fmt.Println("##%%%%%%%%%%#%%%%%%*=---------------===---=====*%%%%%%%%%%%%=-*%%%%%%%%%%%%%%%%%%%%%%@%%%%%@@%%%%%%%")
	fmt.Println("%##%%%%%%%%%%%%%%%%*=-----:::----===---+#####*#%%#**+==+#%%#-=#%%%%%%%%%%%%%%%@%%%%%%%%%%@@%%%%%%%%%")
	fmt.Println("#####%@%%%%%%%%%%%#*=----------===---==#%%%###=---------=*%#-=%%%%%%%%%%%%%%%%@@%%%%%%%%%%%%%%%%%%%%")
	fmt.Println("#####%%%%%%%%%%%%%#*====-----====---===##*+###-:::-----:-+*###%%%%%%%%%%%%%%%@@%%%%%%%@%%%%%@%%%%%%%")
	fmt.Println("#####%%%%%%%%%%%%%#*=====---==-----====**##%##+-:-------=++++*%%%%%#%%@%%%%%%@%%%%%%%%%%%@@@%%%%%%%%")
	fmt.Println("####%%%%%%%%%%%%%%##============-======+=**++*****++==========*#%%%%%%%%@@%%%%%%%%%%%%@@@%%%%%%%%%%%")
	fmt.Println("%%%%%%%%%%%%%%%%%%##*===========+++=-==*==**+++*%@%#===------=+*#%%%%%#%%%@%%%%%@@@@@%%%%%%%%%%%%%%%")
	fmt.Println("%%%%%%%%%%%%%%#%%%%%#*+=======+++==-----==+=+**#%#*+===------=+*##%%#%%#%%%@@@@@%%%%%%%@@%%%%%%%%%%%")
	fmt.Println("*#%%%%%%%%%%##%%%%%%%##*+==========-:::::::::-------------====+*##%%%#%#%%%%@@%%%%%%%%%%%%%%%%%%%%%%")
	fmt.Println("#%%%%%%%%%%####%%%%%%%%%###*+=====-::::::::.::::::::::::--==++++##%%%#%#%%%%%@@@@@@@@@@@@@@%%%%%%%%%")
	fmt.Println("@@@%%%%%%%####%%%%%%%%%%%%%%%%#*-------:::::::::::::::::--=+++++##%%%#%#%%%%%%%@@@@@@@@@@@@@@@%%%%%%")
	fmt.Println("@@@@%%%%%#%###%%%%%%%%%%%%%%%%#-::::-------------:::::::-=+++++*#%%%%#%##%%%%%%%%@@@%%%%@@@@@@@@@%%%")
	fmt.Println("@@@@%%%%%#%####%%%%%%%%%%%%%%%#--::::::::::--------------=+++++##%%%%#%#%%%%%%%%%@%@@@@@@@%%%%%%@@@%")
	fmt.Println("@@@@@@%%%%#%####%%%%%%%%%%%%%%%*=----:::::::::::::::----=+**+*#%%%%##%##%%%%%%%%%%%%@@@%%%@@@@%%%%@@")
	fmt.Println("@@@@@%%%%%#######%%%%%%%%%%%%%%#=::-====-----:::::::----=+**+*#%%%%##%##%%%%%%%%%%%%@%%@@@@%%@@@@@@@")
	fmt.Println("@@@@@@%%%%%##%####%%%%%%%%%%%%%#+--::::::::--=--------=+++++*#%%%%#####%%%%%%%%%@%%%@%%%@@@%%%%@@@@@")
	fmt.Println("@@@@@@%%%%%%##%###########%%%%###*+==--::::::--===--==++++*##%%%%######%%%%%%%%@@%%%@%@%%%@@@@%%@@@@")
	fmt.Println("@@@@@@@%%%%%%%#%%##############%%%%%#++===---------===++**##%%%##%####%%%%%%%%@@%%%%@%%@%%%%@@@@%%@@")
	fmt.Println("@@@@@@@@@%%%%%%%%##%%%####%%%%%%%%%%%*=#%#=--=-------=+**##%%%%%%####%%%%%%%%%@%%%%%%@%%@%%%%@@@@@@%@")
	fmt.Println("@@@@@@@@@@%%%%%%%%%%#########%%%%%%%%*=#%%%%#+======+*###%%##%######%%%@%%%%%@%%%%%%%@@%%%%%%@@@%@@%@")
	fmt.Println("@@@@@@@@@@%%%%%%%%%%%%%%%%%%%%%%%%%@%*+#%%%%%%%#*++*#%%##########%%%%%%%%%%@@%%%%%%%%@@%%%%%%@@@%%%%%")
	fmt.Println("@@@@@@@@@@%%%%%%%%%%%%%%%%%%%%%%%@%%*+#%%%%%%%%%%%%##########%%%%%%%%%%%%@@%%%%%%%%%@@%%%%%%@@@@@%%%")
}
