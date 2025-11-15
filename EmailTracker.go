package main

import (
	"log"
)


/*
func test() {
	var telegramChatID int64
	telegramChatID = -1001230845445 //-1001463747519 This code is for the CodingChannel
	//usersfilename  := "users.csv"
	//openCSV(usersfilename)

	bot, err := runTelegramSetup(telegramChatID)
	checkError("runTelegramSetup Failed!", err)
	log.Println(bot)

}
*/
func checkError(message string, err error) {
	if err != nil {
		log.Fatal(message, err)
	}
}