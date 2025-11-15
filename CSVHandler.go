package main

import (
	"encoding/csv"
	"log"
	"os"
)

var data = [][]string{{"Line1", "Hello"}, {"Line2", "golang"}}

func writeCSV(file *os.File, value []string) {
	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, value := range data {
		err := writer.Write(value)
		checkError("Cannot write to file", err)
	}

}

func readCSV(file *os.File) [][]string {
	var stringArray [][]string


	reader := csv.NewReader(file)
	stringArray, err := reader.ReadAll()
	if err != nil{
		log.Fatal("ReadFile readCSV")
	}

	return stringArray
}
func openCSV(userfile string) {
	var usersfile *os.File
	var usersList [][]string

	//usersfile, err := os.Create("users.csv")
	//checkError("Cannot create file", err)
	//defer usersfile.Close()
	usersfile, err := os.Open(userfile)
	checkError("Cannot open file", err)
	log.Println(usersList)
	usersList = readCSV(usersfile)
	for _, usersList := range usersList {
		log.Println(usersList)
	}
}
