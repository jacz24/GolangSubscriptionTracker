package main

import (
	"log"
	"os"
	"strconv"
	"time"

	tb "gopkg.in/tucnak/telebot.v2"
)


func runTelegramSetup(telegramChatID int64) (*tb.Bot, error) {
	b, err := tb.NewBot(tb.Settings{
		// You can also set custom API URL.
		// If field is empty it equals to "https://api.telegram.org".
		//URL: "http://195.129.111.17:8012",

		Token:  "", // TheMoneyCappersBot T
		Poller: &tb.LongPoller{Timeout: 10 * time.Second},
	})

	if err != nil {
		log.Fatal(err)
		os.Exit(24)
	}

	b.Handle("/hello", func(m *tb.Message) {
		b.Send(m.Sender, "Hello World!")
	})

	b.Handle(tb.OnChannelPost, func (m *tb.Message) {
		if telegramChatID == m.Chat.ID {
			channel, err := b.ChatByID(strconv.FormatInt(telegramChatID, 10))
			memlength, err1 := b.Len(channel) // Get Len of Members
			checkError("OnChannelPost ChatByID Failed", err)
			checkError("OnChannelPost getting b.Len Failed", err1)

			b.Send(channel, "The Bot Has Verified This is the Correct Channel! Getting User List: " + strconv.Itoa(memlength))
			log.Println(m.Chat.Username)
			for _, value := range m.UsersJoined {
				log.Println(value.Username)
			}




		} else {
			log.Println(m.Chat.ID, "Just Tried To Access The Bot From Another Chat!")
		}


		// channel posts only
	})

	b.Start()
	log.Println("Telegram Bot Started and Inited!")

	return b, err
}

func createUserBase(){

}
