package main

import (
	"os/exec"
	"strings"
	"sync"
)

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
		return &mp3Notifier{}
	default:
		return terminalBellNotifier{}
	}
}

type mp3Notifier struct {
	mu   sync.Mutex
	proc *exec.Cmd
}

func (n *mp3Notifier) Play() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.proc != nil && n.proc.Process != nil {
		return
	}
	proc := exec.Command("ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", "alert.mp3")
	if err := proc.Start(); err != nil {
		return
	}
	n.proc = proc
	go func() {
		_ = proc.Wait()
		n.mu.Lock()
		if n.proc == proc {
			n.proc = nil
		}
		n.mu.Unlock()
	}()
}

func (n *mp3Notifier) Stop() {
	n.mu.Lock()
	proc := n.proc
	n.proc = nil
	n.mu.Unlock()
	if proc != nil && proc.Process != nil {
		_ = proc.Process.Kill()
	}
}
