package main

import (
	"context"
	"testing"
	"time"
)

// The background loops must return when the gateway stops, instead of running
// through a stream teardown they no longer have a manager for.
func TestIntegrationLoopStopsOnCancel(t *testing.T) {
	sm := NewStreamManager(nil, "rtsp://127.0.0.1:8554", "http://127.0.0.1:8888", nil, false, "")
	defer sm.CloseAll()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		runIntegrationLoop(ctx, sm)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runIntegrationLoop kept running after its context was cancelled")
	}
}

// privacyAutoSyncLoop reads the profile manager on a 30 s ticker, so a
// cancelled context must win the select instead of waiting for the tick.
func TestPrivacyAutoSyncLoopStopsOnCancel(t *testing.T) {
	sm := NewStreamManager(nil, "rtsp://127.0.0.1:8554", "http://127.0.0.1:8888", nil, false, "")
	defer sm.CloseAll()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		privacyAutoSyncLoop(ctx, sm)
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("privacyAutoSyncLoop returned before its context was cancelled")
	case <-time.After(50 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("privacyAutoSyncLoop kept running after its context was cancelled")
	}
}
