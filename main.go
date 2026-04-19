package main

import (
	"awil-bot/handler"
	"github.com/bwmarrin/discordgo"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	router := gin.Default()

	token := os.Getenv("TOKEN")
	dg, err := discordgo.New("Bot " + token)
	dg.AddHandler(handler.HandleHello)
	dg.AddHandler(handler.HandleQuotes)
	dg.AddHandler(handler.HandleChallenges)
	dg.AddHandler(handler.HandleListChallenges)
	dg.AddHandler(handler.AddChallenge)

	err = dg.Open()
	if err != nil {
		log.Fatal("Error opening connection")
	}

	log.Print("Bot is now online")

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	log.Printf("Server is running on http://localhost:%s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
