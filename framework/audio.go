package framework

// helped by gpt, still lacks understanding and performance.
//song played has consistent "tiny paused" will fix later
import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/bwmarrin/discordgo"
	"layeh.com/gopus"
)

const (
	sampleRate = 48000
	channels   = 2
	frameMs    = 20
	frameSize  = sampleRate * frameMs / 1000 // 960
	maxPacket  = 4000
	prebuffer  = 6  // ~120ms of audio to absorb jitter
	bufCap     = 64 // encoded-packet buffer capacity
)

var discordSilence = []byte{0xF8, 0xFF, 0xFE} // known “silence” frame used by many Discord bots

// PlayOncePaced: MP3 -> PCM -> Opus, paced at 20ms, pushing to vc.OpusSend.
func PlayOncePaced(vc *discordgo.VoiceConnection, mp3Path string) error {
	if vc == nil || vc.OpusSend == nil {
		return fmt.Errorf("voice connection or OpusSend is nil")
	}

	// 1) Decode MP3 to raw PCM with ffmpeg (no -re; we want fast decode)
	cmd := exec.Command("ffmpeg",
		"-hide_banner", "-loglevel", "error",
		"-i", mp3Path,
		"-f", "s16le",
		"-acodec", "pcm_s16le",
		"-ac", fmt.Sprint(channels),
		"-ar", fmt.Sprint(sampleRate),
		"-",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() { _ = cmd.Wait() }()

	reader := bufio.NewReaderSize(stdout, frameSize*channels*2*8) // bigger read buffer

	// 2) Opus encoder (tune complexity down a bit to reduce CPU spikes)
	enc, err := gopus.NewEncoder(sampleRate, channels, gopus.Audio)
	if err != nil {
		_ = cmd.Process.Kill()
		return err
	}
	enc.SetBitrate(128000)
	enc.SetVbr(true)
	// _ = enc.SetVBRConstraint(true)
	// _ = enc.SetComplexity(5) // 0..10; 5 is a good latency/CPU balance for bots

	// 3) Producer: read+encode as fast as possible into a channel buffer
	type pktT = []byte
	encoded := make(chan pktT, bufCap)
	done := make(chan struct{})

	go func() {
		defer close(encoded)
		bytesPerSample := 2
		frameBytes := frameSize * channels * bytesPerSample
		raw := make([]byte, frameBytes)
		int16Frame := make([]int16, frameSize*channels)

		for {
			n, rerr := io.ReadFull(reader, raw)
			if rerr == io.EOF {
				break
			}
			if rerr != nil && rerr != io.ErrUnexpectedEOF {
				break
			}
			// pad last partial frame with zeros
			if n < len(raw) {
				for i := n; i < len(raw); i++ {
					raw[i] = 0
				}
			}
			if err := binary.Read(bytes.NewReader(raw), binary.LittleEndian, int16Frame); err != nil {
				break
			}
			pkt, eerr := enc.Encode(int16Frame, frameSize, maxPacket)
			if eerr != nil {
				break
			}
			encoded <- pkt

			if rerr == io.ErrUnexpectedEOF {
				break
			}
		}
		close(done)
	}()

	// 4) Wait for a small prebuffer so we don’t start “on empty”
	for i := 0; i < prebuffer; i++ {
		select {
		case <-encoded:
			// we consumed one; but we want to send later, so keep it around
			// Re-insert by caching locally:
			// simple: store them into an array, then push back before ticking.
		default:
			// not enough yet, block until we get one
			p, ok := <-encoded
			if !ok {
				// file ended before prebuffer; fall through
				break
			}
			// push to a temp slice
			pre := append([][]byte{}, p)
			// drain up to prebuffer-1 more (non-blocking)
			for len(pre) < prebuffer {
				select {
				case p2, ok := <-encoded:
					if !ok {
						break
					}
					pre = append(pre, p2)
				default:
					break
				}
			}
			// push them back into encoded in order so sender sees them first
			go func(preq [][]byte) {
				for _, x := range preq {
					encoded <- x
				}
			}(pre)
			break
		}
	}

	// 5) Sender: strict 20ms cadence with silence on underrun
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	// We exit when producer is done AND buffer is empty
	for {
		select {
		case <-ticker.C:
			select {
			case pkt, ok := <-encoded:
				if ok {
					vc.OpusSend <- pkt
				} else {
					// channel closed & drained: stop playback
					return nil
				}
			default:
				// underrun: keep cadence with a silence frame
				vc.OpusSend <- discordSilence
			}
		case <-done:
			// producer finished; keep looping until encoded drains (handled by <-encoded above)
			// no action; loop continues until encoded is closed and drained
		}
	}
}

func (connection *Connection) sendPCM() {
	// will implement later
	// send Opus packet
}

func (connection *Connection) Play(ffmpeg *exec.Cmd) error {
	// will implement later
	// Unlock the mutex and handle state to playing
	// execute a ffmpeg command
	// open PCM and send OPUS packet with go chan
	// accept and read the packet through buffer
	return nil
}

func (connection *Connection) Stop() {
	connection.stopRunning = true
	connection.playing = false
}
