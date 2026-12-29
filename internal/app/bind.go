package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"res-downloader/internal/httpapi"
	shared "res-downloader/internal/model"
	"res-downloader/internal/server"
)

const (
	maxFrontendErrorRunes   = 16 * 1024
	startupProgressInterval = time.Second
)

type Bind struct {
	runtime *Runtime
}

func NewBind(appRuntime *Runtime) *Bind {
	return &Bind{runtime: appRuntime}
}

func (b *Bind) Config() *httpapi.ResponseData {
	return httpapi.NewResponse(1, "ok", b.runtime.Config.Snapshot())
}

// Long-poll the same startup attempt. Release the call immediately when the
// backend settles, or return only progress while services are still mutating.
func (b *Bind) pendingStartup(interval time.Duration) *httpapi.ResponseData {
	ctx, cancel := context.WithTimeout(context.Background(), interval)
	defer cancel()
	if b.runtime.awaitStartup(ctx) == nil {
		return nil
	}
	b.runtime.startupMu.Lock()
	stage := b.runtime.startupStage
	b.runtime.startupMu.Unlock()
	return httpapi.NewResponse(0, "Application services are starting", map[string]any{
		"starting": true,
		"stage":    stage,
	})
}

func (b *Bind) AppInfo() *httpapi.ResponseData {
	if pending := b.pendingStartup(startupProgressInterval); pending != nil {
		return pending
	}
	return httpapi.NewResponse(1, "ok", b.runtime.App)
}

func (b *Bind) APISession() *httpapi.ResponseData {
	// Bind calls can arrive while backend startup is still running. Do not let the
	// frontend probe a port that this instance failed to acquire.
	if pending := b.pendingStartup(startupProgressInterval); pending != nil {
		return pending
	}
	if b.runtime.startupErr != nil {
		return httpapi.NewResponse(0, b.runtime.startupErr.Error(), map[string]bool{
			"restartRequired": true,
			"portUnavailable": server.IsPortUnavailable(b.runtime.startupErr),
		})
	}
	return httpapi.NewResponse(1, "ok", map[string]string{"token": b.runtime.HTTP.SessionToken()})
}

func (b *Bind) OpenLogDirectory() error {
	logDirectory := filepath.Join(b.runtime.App.UserDir, "logs")
	if err := os.MkdirAll(logDirectory, 0750); err != nil {
		return err
	}
	return shared.OpenDirectory(logDirectory)
}

func (b *Bind) RestartWithNewPort() error {
	if err := b.runtime.App.preparePortRestart(); err != nil {
		return err
	}
	b.runtime.App.desktop.Quit()
	return nil
}

func (b *Bind) LogFrontendError(message string) {
	message = strings.TrimSpace(message)
	if message == "" || b == nil || b.runtime == nil || b.runtime.Logger == nil {
		return
	}
	runes := []rune(message)
	if len(runes) > maxFrontendErrorRunes {
		message = string(runes[:maxFrontendErrorRunes]) + "…"
	}
	b.runtime.Logger.Error().Str("source", "frontend").Msg(message)
}

func (b *Bind) PrepareReset(password string) error {
	ctx, cancel := context.WithTimeout(context.Background(), startupWaitTimeout)
	defer cancel()
	if err := b.runtime.awaitStartup(ctx); err != nil {
		return err
	}
	return b.runtime.App.PrepareReset(password)
}

func (b *Bind) ResetApp() {
	a := b.runtime.App
	a.exitMu.Lock()
	reset := a.IsReset && !a.closing
	a.exitMu.Unlock()
	if !reset {
		return
	}
	b.runtime.App.desktop.Quit()
}
