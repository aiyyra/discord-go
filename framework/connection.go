package framework

import (
	"sync"

	"github.com/bwmarrin/discordgo"
)

type Connection struct {
	voiceConnection *discordgo.VoiceConnection
	send            chan []int16
	lock            sync.Mutex
	sendpcm         bool
	stopRunning     bool
	playing         bool
}

func NewConnection(voiceConnection *discordgo.VoiceConnection) Connection {
	return Connection{
		voiceConnection: voiceConnection,
		send:            nil,
		lock:            sync.Mutex{},
		sendpcm:         false,
		stopRunning:     false,
		playing:         false,
	}
}

func (connection *Connection) Disconnect() {
	connection.voiceConnection.Disconnect()
}
