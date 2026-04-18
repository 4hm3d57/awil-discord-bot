package handler

import (
	"github.com/bwmarrin/discordgo"
	"strings"
)

func HandleHello(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if strings.EqualFold(m.Content, "hello") {
		s.ChannelMessageSend(m.ChannelID, "Hello "+m.Author.Username+"! How can I help you")
	}
}
