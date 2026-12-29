package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func trialGame20(t *testing.T) *game {
	t.Helper()
	source := fresh(t)
	proposeTwentyFromSave(t, source)
	g := testGame(t)
	g.chooseFounder = true
	g.talentBand = &source.rules.Mastery.Trees
	return g
}

func TestPlayTrial20(t *testing.T) {
	folder, assets := os.Getenv("KITHLANDS_TRIAL_RUN"), os.Getenv("KITHLANDS_TRIAL_WEB")
	if folder == "" && assets == "" {
		t.Skip("set KITHLANDS_TRIAL_RUN and KITHLANDS_TRIAL_WEB for a private browser session")
	}
	const root = "../../../client/tmp"
	dir, err := trialOutputParent(root, folder)
	if err != nil || !strings.HasPrefix(filepath.Base(dir), "trial20-") {
		t.Fatal("select the converted trial20 folder", err)
	}
	web, err := trialOutputParent(root, assets)
	if err != nil || filepath.Base(web) != "web" {
		t.Fatal("select a browser build's web directory", err)
	}
	for _, name := range []string{"index.html", "index.pck", "index.wasm", "index.js"} {
		if info, err := os.Lstat(filepath.Join(web, name)); err != nil || !info.Mode().IsRegular() {
			t.Fatal("missing browser resource", name, err)
		}
	}
	path := filepath.Join(dir, "trial.json")
	for _, name := range []string{path, filepath.Join(dir, "reserve.json")} {
		if info, err := os.Lstat(name); err != nil || !info.Mode().IsRegular() {
			t.Fatal("invalid trial file", name, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "reserve.json"))
	if err != nil {
		t.Fatal(err)
	}
	g := trialGame20(t)
	rules := trialBandDir(t)
	f, err := g.newField(rules, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.trialXPBalance(raw); err != nil {
		t.Fatal(err)
	}
	g.trialReport = func(current *fieldSession) *trialXPReport {
		report, err := current.trialXPBalance(raw)
		if err != nil {
			return nil
		}
		return &report
	}
	h, err := g.fieldHandler(rules, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	port := os.Getenv("KITHLANDS_TRIAL_PORT")
	if port == "" {
		port = "0"
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		t.Fatal(err)
	}
	host := &http.Server{Handler: withWeb(h, web)}
	exited := make(chan error, 1)
	go func() { exited <- host.Serve(listener) }()
	t.Logf("Private level 20 trial http://%s", listener.Addr())
	select {
	case err := <-exited:
		t.Fatal(err)
	case <-ctx.Done():
		if err := host.Shutdown(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}
