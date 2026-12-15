package main

import "strings"

import "os/exec"

type notifier interface {
	Play()
}

type noopNotifier struct{}

func (noopNotifier) Play() {}

type terminalBellNotifier struct{}

func (terminalBellNotifier) Play() {
	print("\a")
}

func newNotifier(mode string) notifier {
	mode = strings.TrimSpace(mode)
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "terminal", "bell":
		return terminalBellNotifier{}
	case "off", "mute", "silent", "none":
		return noopNotifier{}
	case "pc-speaker", "pcspeaker", "speaker":
		return newPCSpeakerNotifier()
	case "mp3":
		return mp3Notifier{}
	default:
		return terminalBellNotifier{}
	}
}

type mp3Notifier struct{}

func (mp3Notifier) Play() {
	_ = exec.Command("ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", "alert.mp3").Start()
}
