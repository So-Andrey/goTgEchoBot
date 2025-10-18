package main

import (
	"fmt"
	"log"
	"os"
	"github.com/joho/godotenv"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Need .env with BOT_TOKEN")
	}

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("Need BOT_TOKEN in .env")
	}

	bot, err := tgbotapi.NewBotAPI(botToken)
	
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	bot.Debug = true

	log.Printf("Authorized as %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID

		msg := tgbotapi.NewCopyMessage(chatID, chatID, update.Message.MessageID)
		if _, err := bot.CopyMessage(msg); err != nil {
			log.Println(err)
		}
	}
}
