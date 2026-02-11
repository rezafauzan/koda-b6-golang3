package main

import (
	"fmt"
	. "koda-b6-golang3/lib"
)

func main(){
	names := []string{
	"Reza Fauzan",
	"John Smith",
	"Akira Tanaka",
	"Li Wei",
	"Lo Wei",
	"Lu Wei",
	"Le Wei",
	"Mohammed Ali",
	"Hans Müller",
	"Jean Dupont",
	"Victor Dupont",
	"Parse Dupont",
	"String Dupont",
	"Ivan Petrov",
	"Min-jun Kim",
}

	for true {
		fmt.Println("Masukan keyword untuk mencari nama : ")
		var input string
		fmt.Scan(&input)
		fmt.Printf("berikut nama-nama yang ditemukan dengan keyword %s: \n", input)
		fmt.Println(FindTextArray(names, input))
	}
	// fmt.Println(FindTextArray(names, "ReZa"))
	// fmt.Println(FindTextArray(names, "AKiRA"))
	// fmt.Println(FindTextArray(names, "weI"))
	// fmt.Println(FindTextArray(names, "Pont"))
}