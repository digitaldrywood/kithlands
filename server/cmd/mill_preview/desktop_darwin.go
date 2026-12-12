package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// Set only for the app's launcher. Normal development and web builds use flags.
var desktopBuild string

func init() {
	if desktopBuild == "yes" {
		desktopLaunch = desktop
	}
}

func desktop() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	resources := filepath.Join(filepath.Dir(dir), "Resources")
	home, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	profile := filepath.Join(home, "Kithlands")
	if os.Getenv("FIELD_PROOF") != "" {
		profile, err = os.MkdirTemp("", "kithlands-proof-*")
		if err != nil {
			return err
		}
		log.Printf("Separate desktop QA profile %s", profile)
	}
	if err = os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(profile, "desktop.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("desktop profile already in use: %w", err)
	}
	output, err := os.Create(filepath.Join(profile, "desktop.log"))
	if err != nil {
		return err
	}
	defer func() { _ = output.Close() }()
	log.SetOutput(output)
	defer log.SetOutput(os.Stderr)
	err = runDesktop(dir, resources, profile, output)
	if err != nil {
		log.Print(err)
	}
	return err
}

func runDesktop(dir, resources, profile string, output *os.File) error {
	var lc net.ListenConfig
	listener, err := lc.Listen(context.Background(), "tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() { _ = listener.Close() }()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		return err
	}
	shared := filepath.Join(resources, "shared")
	g, err := loadGame(shared)
	if err != nil {
		return err
	}
	g.chooseFounder = true
	h, err := g.fieldHandler(shared, filepath.Join(profile, "desktop.json"))
	if err != nil {
		return err
	}
	server := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	// #nosec G204 -- fixed sibling inside the locally signed bundle, no supplied arguments.
	cmd := exec.CommandContext(context.Background(), filepath.Join(dir, "KithlandsRenderer"), "--rendering-method", "forward_plus", "--rendering-driver", "metal")
	cmd.Env = append(os.Environ(), "FIELD_PORT="+port, "FIELD_PROFILE=")
	cmd.Stdout, cmd.Stderr = output, output
	log.Print("Kithlands desktop ready")
	renderErr := cmd.Run()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stopErr := server.Shutdown(ctx)
	if err = <-done; errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	log.Print("Kithlands desktop closed")
	return errors.Join(renderErr, stopErr, err)
}
