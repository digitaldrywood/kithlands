package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

func trialPreviewPath(root, converted, freshRun string) (string, error) {
	if (converted == "") == (freshRun == "") {
		return "", errors.New("select exactly one of KITHLANDS_TRIAL_RUN or KITHLANDS_TRIAL_FRESH")
	}
	if converted != "" {
		dir, err := trialOutputParent(root, converted)
		if err != nil || !strings.HasPrefix(filepath.Base(dir), "trial20-") {
			return "", errors.New("select the converted trial20 folder")
		}
		return filepath.Join(dir, "trial.json"), nil
	}
	parent := filepath.Join(root, "level20")
	if freshRun == "new" {
		if err := os.Mkdir(parent, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
	}
	parent, err := trialOutputParent(root, parent)
	if err != nil {
		return "", err
	}
	const marker = "fresh20-v1"
	if freshRun == "new" {
		dir, err := os.MkdirTemp(parent, "fresh20-")
		if err != nil {
			return "", err
		}
		if err = os.WriteFile(filepath.Join(dir, marker), nil, 0600); err != nil {
			os.Remove(dir)
			return "", err
		}
		return filepath.Join(dir, "fresh.json"), nil
	}
	dir, err := trialOutputParent(parent, freshRun)
	if err != nil || filepath.Dir(dir) != parent || !strings.HasPrefix(filepath.Base(dir), "fresh20-") {
		return "", errors.New("select the fresh20 folder under client/tmp/level20")
	}
	if info, err := os.Lstat(filepath.Join(dir, marker)); err != nil || !info.Mode().IsRegular() {
		return "", errors.New("missing fresh trial marker")
	}
	for _, name := range []string{"trial.json", "reserve.json"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			return "", errors.New("keep converted and fresh saves separate")
		}
	}
	slots := shelf{base: filepath.Join(dir, "fresh.json")}
	for i := range maxCompanies {
		path := slots.path(i)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("invalid fresh trial slot %d", i+1)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		var header struct {
			Version        int
			TrialReserveID string      `json:"trial_reserve_id"`
			Talents        *talentPlan `json:"talent_plan"`
		}
		if json.Unmarshal(raw, &header) != nil || header.Version != 2 || header.TrialReserveID != "" || header.Talents == nil || header.Talents.OpenThrough != 20 {
			return "", fmt.Errorf("slot %d requires a fresh level 20 save", i+1)
		}
	}
	return slots.base, nil
}

func convertedTrialReport(t *testing.T, g *game, rules, path string) {
	t.Helper()
	dir := filepath.Dir(path)
	for _, name := range []string{path, filepath.Join(dir, "reserve.json")} {
		if info, err := os.Lstat(name); err != nil || !info.Mode().IsRegular() {
			t.Fatal("invalid trial file", name, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "reserve.json"))
	if err != nil {
		t.Fatal(err)
	}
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
}

var lockTrialRoster func(*testing.T, string)

func TestPlayTrial20(t *testing.T) {
	folder, assets := os.Getenv("KITHLANDS_TRIAL_RUN"), os.Getenv("KITHLANDS_TRIAL_WEB")
	freshRun := os.Getenv("KITHLANDS_TRIAL_FRESH")
	if folder == "" && assets == "" && freshRun == "" {
		t.Skip("set KITHLANDS_TRIAL_WEB with KITHLANDS_TRIAL_RUN or KITHLANDS_TRIAL_FRESH")
	}
	if mode := os.Getenv("KITHLANDS_PLAY_CLOCK"); mode != "" && mode != "manual" && mode != "scripted" {
		t.Fatal("use manual or scripted for KITHLANDS_PLAY_CLOCK")
	}
	const root = "../../../client/tmp"
	web, err := trialOutputParent(root, assets)
	if err != nil || filepath.Base(web) != "web" {
		t.Fatal("select a browser build's web directory", err)
	}
	for _, name := range []string{"index.html", "index.pck", "index.wasm", "index.js"} {
		if info, err := os.Lstat(filepath.Join(web, name)); err != nil || !info.Mode().IsRegular() {
			t.Fatal("missing browser resource", name, err)
		}
	}
	path, err := trialPreviewPath(root, folder, freshRun)
	if err != nil {
		t.Fatal(err)
	}
	g := trialGame20(t)
	rules := trialBandDir(t)
	if freshRun == "" {
		convertedTrialReport(t, g, rules, path)
	} else {
		if lockTrialRoster != nil {
			lockTrialRoster(t, path)
		}
		t.Logf("Resume with KITHLANDS_TRIAL_FRESH=%q", filepath.Dir(path))
	}
	h, err := g.fieldHandler(rules, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go h.warmShelf(ctx)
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
