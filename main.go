package main

import (
	"bytes"
	_ "embed"
	"io"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

//go:embed 星座.mp3
var audioFile []byte

func main() {
	a := app.New()
	w := a.NewWindow("aPlay")
	w.Resize(fyne.NewSize(300, 100))

	statusLabel := widget.NewLabel("准备就绪")
	playButton := widget.NewButton("播放", nil)

	err := speaker.Init(44100, 44100/10)
	if err != nil {
		log.Fatal(err)
	}

	var currentStreamer beep.StreamSeekCloser
	var currentCtrl *beep.Ctrl
	var currentResampler *beep.Resampler

	isPlaying := false

	playButton.OnTapped = func() {
		speaker.Lock()
		defer speaker.Unlock()

		if isPlaying {
			if currentCtrl != nil {
				currentCtrl.Paused = true
			}
			statusLabel.SetText("已暂停")
			playButton.SetText("播放")
		} else {
			if currentStreamer != nil {
				currentStreamer.Close()
			}

			reader := bytes.NewReader(audioFile)
			var decodeErr error
			currentStreamer, _, decodeErr = mp3.Decode(io.NopCloser(reader))
			if decodeErr != nil {
				log.Fatal(decodeErr)
			}

			currentCtrl = &beep.Ctrl{Streamer: beep.Loop(-1, currentStreamer), Paused: false}
			currentResampler = beep.ResampleRatio(4, 1, currentCtrl)

			statusLabel.SetText("正在播放: 星座になれたら - 結束バンド")
			playButton.SetText("暂停")

			go func() {
				speaker.Play(currentResampler)
			}()
		}
		isPlaying = !isPlaying
	}

	w.SetContent(container.NewVBox(
		statusLabel,
		playButton,
	))

	w.SetOnClosed(func() {
		speaker.Close()
		if currentStreamer != nil {
			currentStreamer.Close()
		}
	})

	w.ShowAndRun()
}
