package framework

import "os/exec"

type Song struct {
	Mp3Path  string
	Title    string
	Duration *string
	Id       string
}

func (song Song) Ffmpeg() *exec.Cmd {
	return exec.Command("ffmpeg", "-i", song.Mp3Path) // temp ffmpeg cmd for the time being
}

func NewSong(Mp3Path string, Title string, Id string) *Song {
	return &Song{
		Mp3Path: Mp3Path,
		Title:   Title,
		Id:      Id,
	}
}
