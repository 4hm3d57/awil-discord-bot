package handler

import (
	"encoding/json"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"math/rand/v2"
	"os"
	"strings"
)

type Quote struct {
	ID     int    `json:"id"`
	Author string `json:"author"`
	Quote  string `json:"quote"`
}

type QuoteResponse struct {
	Quotes []Quote `json:"quotes"`
	Total  int     `json:"total"`
	Skip   int     `json:"skip"`
	Limit  int     `json:"limit"`
}

type Challenge struct {
	Url  string `json:"url"`
	Name string `json:"name"`
}

type ChallengeResponse struct {
	Challenges []Challenge
}

func HandleHello(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if strings.EqualFold(m.Content, "hello") {
		s.ChannelMessageSend(m.ChannelID, "Hello "+m.Author.Username+"! How can I help you")
	}
}

func HandleQuotes(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if strings.ToLower(m.Content) == "!quote" {
		data, err := os.ReadFile("tests/quotes.json")
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Error opening json file")
			return
		}

		var response_data QuoteResponse
		err = json.Unmarshal(data, &response_data)
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Error parsing quotes")
			return
		}

		quotes := response_data.Quotes

		if len(quotes) == 0 {
			s.ChannelMessageSend(m.ChannelID, "No quotes found!")
			return
		}

		random_index := rand.IntN(len(quotes))
		q := quotes[random_index]

		response := fmt.Sprintf("\"%s\" - %s", q.Quote, q.Author)
		s.ChannelMessageSend(m.ChannelID, response)

	}
}

func HandleChallenges(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if strings.ToLower(m.Content) == "!challenge" {
		data, err := os.ReadFile("tests/challenges.json")
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Error opening challenges json file")
			return
		}

		var response_data ChallengeResponse
		err = json.Unmarshal(data, &response_data)
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Error parsing challenges")
			return
		}

		challenges := response_data.Challenges

		if len(challenges) == 0 {
			s.ChannelMessageSend(m.ChannelID, "No challenges found")
		}

		random_index := rand.IntN(len(challenges))
		q := challenges[random_index]

		response := fmt.Sprintf("\"%s\" - %s", q.Name, q.Url)
		s.ChannelMessageSend(m.ChannelID, response)
	}
}
