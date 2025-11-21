package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/aiyyra/discord/cmd"
	"github.com/aiyyra/discord/framework"
	"github.com/bwmarrin/discordgo"
)

var (
	conf       *framework.Config
	CmdHandler *framework.CommandHandler
	// Sessions   *framework.SessionManager
	// youtube    *framework.Youtube
	botId  string
	PREFIX string
	path   string
)

func init() {
	conf = framework.LoadConfig("config.json")
	PREFIX = conf.Prefix

	folderPath := flag.String("path", "playlist", "playlist location")
	flag.Parse()
	path = *folderPath

}

func commandHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	user := m.Author
	if user.ID == botId || user.Bot {
		return
	}
	content := m.Content
	if len(content) <= len(PREFIX) {
		return
	}
	if content[:len(PREFIX)] != PREFIX {
		return
	}
	content = content[len(PREFIX):]
	if len(content) < 1 {
		return
	}

	args := strings.Fields(content)
	name := strings.ToLower(args[0])
	command, found := CmdHandler.Get(name)
	if !found {
		return
	}
	channel, err := s.Channel(m.ChannelID)
	if err != nil {
		fmt.Println("Error getting channel,", err)
		return
	}
	guild, err := s.State.Guild(channel.GuildID)
	if err != nil {
		fmt.Println("Error getting guild,", err)
		return
	}

	ctx := framework.NewContext(s, guild, channel, user, m, conf, CmdHandler, path)
	ctx.Args = args[1:]
	c := *command
	c(*ctx)
}

// Add functions here
func registerCommand() {
	CmdHandler.Register("hello", cmd.HelloCmd, "Hello world test")
	CmdHandler.Register("help", cmd.HelpCommand, "Gives you this help message")
	CmdHandler.Register("join", cmd.JoinVoiceChannel, "join my voice channel")
	CmdHandler.Register("quit", cmd.LeaveVoiceChannel, "List voice channels")
	CmdHandler.Register("play", cmd.PlayPlaylist, "Play a song")
}

func main() {
	CmdHandler = framework.NewCommandHandler()
	registerCommand()
	discord, err := discordgo.New("Bot " + conf.BotToken)
	if err != nil {
		fmt.Println("Error creating discord session,", err)
		return
	}

	usr, err := discord.User("@me")
	if err != nil {
		fmt.Println("Error obtaining account details,", err)
		return
	}
	botId = usr.ID
	discord.AddHandler(commandHandler)
	// discord.AddHandler(func(discord *discordgo.Session, ready *discordgo.Ready) {
	// 	discord.Update(1, conf.DefaultStatus)
	// 	guilds := discord.State.Guilds
	// 	fmt.Println("Ready with", len(guilds), "guilds.")
	// })

	err = discord.Open()
	if err != nil {
		fmt.Println("Error opening connection,", err)
		return
	}
	fmt.Println("Started")
	<-make(chan struct{})
}
