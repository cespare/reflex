package main

import (
	"os/exec"
	"sync"
	"testing"
	"time"
)

// Regression for #105: after a failed service start, running can stay true while
// cmd has a nil Process. terminate must not panic on tty/Process nil.
func TestTerminateNilSafeAfterFailedStart(t *testing.T) {
	r := &Reflex{
		id:       0,
		done:     make(chan struct{}),
		mu:       &sync.Mutex{},
		running:  true,
		timeout:  20 * time.Millisecond,
		cmd:      exec.Command("true"), // Process is nil until Start
		tty:      nil,
		killed:   false,
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		r.terminate()
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("terminate hung")
	}

	if r.Running() {
		t.Fatal("expected running=false after terminate")
	}
}

func TestRunCommandFailedStartClearsRunning(t *testing.T) {
	r := &Reflex{
		id:        0,
		done:      make(chan struct{}),
		mu:        &sync.Mutex{},
		running:   true,
		timeout:   50 * time.Millisecond,
		command:   []string{"definitely-not-a-real-reflex-binary-105"},
		subSymbol: "{}",
	}

	r.runCommand("", make(chan OutMsg, 4))

	if r.Running() {
		t.Fatal("expected running=false after failed start")
	}
	if r.cmd != nil && r.cmd.Process == nil && r.Running() {
		t.Fatal("inconsistent failed-start state")
	}
}
