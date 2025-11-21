package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/aiyyra/discord/framework"
)

func DownloadPlaylist(ctx framework.Context) {

	fmt.Println("Download playlist")
	// url := ctx.Args[0]

	playlistName := strings.Join(ctx.Args, "")
	ctx.Playlist = playlistName
}

func SetPlaylist(ctx framework.Context) {

	fmt.Println("set playlist")
	playlistName := strings.Join(ctx.Args, "")
	ctx.Playlist = playlistName
}

func PlaySong(ctx framework.Context, mp3Path string) {
	// mp3Path := "playlist/tempPlaylist/[MV] TAEYEON (태연) - 그대라는 시 (All About You) (호텔 델루나 OST Part. 3).mp3"
	vc := ctx.Discord.VoiceConnections[ctx.Guild.ID]
	if err := framework.PlayOncePaced(vc, mp3Path); err != nil {
		fmt.Println("playback error:", err)
	}
}

func PlayPlaylist(ctx framework.Context) {
	playlistName := ctx.Playlist
	folderPath := ctx.PathtoPlaylist + "/" + playlistName

	entries, err := os.ReadDir(folderPath)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}
	fmt.Println(folderPath + "/")
	for _, entry := range entries {
		fmt.Println(entry.Name())
		PlaySong(ctx, folderPath+"/"+entry.Name())
	}

	// mp3Path := "playlist/tempPlaylist/[MV] TAEYEON (태연) - 그대라는 시 (All About You) (호텔 델루나 OST Part. 3).mp3"
	// vc := ctx.Discord.VoiceConnections[ctx.Guild.ID]
	// if err := framework.PlayOncePaced(vc, mp3Path); err != nil {
	// 	fmt.Println("playback error:", err)
	// }
}
