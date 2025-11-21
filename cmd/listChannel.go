package cmd

import (
	"fmt"

	"github.com/aiyyra/discord/framework"
)

var VoiceChannel string = ""

func JoinVoiceChannel(ctx framework.Context) {

	// Join voice channel that the user are in
	for _, v := range ctx.Guild.VoiceStates {
		if v.UserID == ctx.User.ID {
			VoiceChannel = v.ChannelID
		}
	}

	ctx.Discord.ChannelVoiceJoin(ctx.Guild.ID, VoiceChannel, false, false)
}

func LeaveVoiceChannel(ctx framework.Context) {
	vc := ctx.Discord.VoiceConnections[ctx.Guild.ID]
	if vc == nil {
		ctx.Reply("not in a voice channel")
		return
	}
	err := vc.Disconnect()
	if err != nil {
		reply := fmt.Sprintf("error disconnecting: %s", err)
		ctx.Reply(reply)
		return
	}
}
