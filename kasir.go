package main

import (
	"fmt"
)

func main() {
	var produk string
	var gram, qty int
	var lagi bool = true

	var totalHarga float64
	var totalBerat float64

	fmt.Println("===== PROGRAM KASIR SNACK KILOAN =====")

	for lagi {
		fmt.Println("\nMasukkan nama produk (cimol/basreng/kwripik/makaroni/stik/usus): ")
		fmt.Scan(&produk)

		fmt.Println("Masukkan berat (250 / 500 / 1000 gram): ")
		fmt.Scan(&gram)

		fmt.Println("Masukkan jumlah (qty): ")
		fmt.Scan(&qty)

		var harga float64

		if produk == "cimol" || produk == "basreng" || produk == "keripik" {
			if gram == 250 {
				harga = 12000
			} else if gram == 500 {
				harga = 20000
			} else if gram == 1000 {
				harga = 35000
			} else {
				fmt.Println("Berat tidak valid!")
				continue
			}

		} else if produk == "makaroni" || produk == "stik" {
			if gram == 250 {
				harga = 10000
			} else if gram == 500 {
				harga = 20000
			} else if gram == 1000 {
				harga = 30000
			} else {
				fmt.Println("Berat tidak valid!")
				continue
			}

		} else if produk == "usus" {
			if gram == 250 {
				harga = 15000
			} else if gram == 500 {
				harga = 25000
			} else if gram == 1000 {
				harga = 40000
			} else {
				fmt.Println("Berat tidak valid!")
				continue
			}
		} else {
			fmt.Println("Produk tidak tersedia!")
			continue
		}

		// hitung subtotal
		subtotal := harga * float64(qty)
		totalHarga += subtotal
		totalBerat += float64(gram*qty) / 1000.0

		fmt.Println("Subtotal ", produk, gram, " gram x ", qty, " = Rp ", subtotal)

		// boolean loop
		fmt.Println("\nInput barang lagi? (true/false): ")
		fmt.Scan(&lagi)
	}

	// hitung diskon
	var diskonPersen float64
	if totalBerat >= 1 {
		diskonPersen = totalBerat * 0.05
	}

	potongan := totalHarga * diskonPersen
	totalBayar := totalHarga - potongan

	fmt.Println("\n============= STRUK PEMBELIAN =============")
	fmt.Println("Total Berat: ", totalBerat, " kg")
	fmt.Println("Total Harga: Rp ", totalHarga)
	fmt.Println("Diskon: ", diskonPersen*100, "%")
	fmt.Println("Potongan: Rp ", potongan)
	fmt.Println("Total Bayar: Rp ", totalBayar)
	fmt.Println("============================================")
	fmt.Println("Terimakasih telah berbelanja 😊")
}
