package main

import "fmt"

func hitung() {
	var harga int
	var uang int

	fmt.Print("Harga Barang: ")
	fmt.Scan(&harga)

	fmt.Print("Uang Pembeli: ")
	fmt.Scan(&uang)

	if uang < harga {
		kekurangan := harga - uang
		fmt.Printf("[SISTEM]: Transaksi Ditolak! Uang kurang %d.\n", kekurangan)
	} else {
		kembalian := uang - harga
		fmt.Printf("[SISTEM]: Transaksi Berhasil. Kembalian Anda: %d.\n", kembalian)
	}
	fmt.Print("------------------------------------------------------- \n")

}

func main() {
	for {
		hitung()

		var input string
		fmt.Printf("[SISTEM]: Lanjutkan Mencatat Transaksi? [y/N]: ")
		fmt.Scan(&input)

		if input != "y" && input != "Y" {
			fmt.Println("[SISTEM]: Berhenti Mencatat Transaksi.")
			break
		}

		fmt.Print("------------------------------------------------------- \n")
	}
}
