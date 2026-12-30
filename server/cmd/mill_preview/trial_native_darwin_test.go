package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func init() {
	lockTrialRoster = func(t *testing.T, path string) {
		t.Helper()
		lock, err := openTrialRoster(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = lock.Close() })
	}
}

func openTrialRoster(path string) (*os.File, error) {
	marker := "fresh20-v1"
	if filepath.Base(path) == "trial.json" {
		marker = "reserve.json"
	}
	lockPath := filepath.Join(filepath.Dir(path), marker)
	info, err := os.Lstat(lockPath)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("missing or unsafe trial roster marker")
	}
	file, err := os.Open(lockPath)
	if err != nil {
		return nil, err
	}
	if opened, err := file.Stat(); err != nil || !os.SameFile(info, opened) {
		_ = file.Close()
		return nil, errors.New("trial roster marker changed")
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		return nil, errors.New("close the other Mac trial or stop its browser server with Ctrl+C before opening this roster")
	}
	return file, nil
}

func nativeTrialOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Mode") != "" {
			http.Error(w, "This private trial is open on Mac.", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func disposableMacRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func macTrialPath(root, run string) (string, error) {
	if strings.HasPrefix(filepath.Base(run), "trial20-") {
		return trialPreviewPath(root, run, "")
	}
	return trialPreviewPath(root, "", run)
}

func launchMacTrial(t *testing.T, root, run, source string) (string, error) {
	t.Helper()
	if run != "--copy" {
		return macTrialPath(root, run)
	}
	if !filepath.IsAbs(source) {
		return "", errors.New("choose an absolute path to an ordinary save")
	}
	parent := filepath.Join(root, "level20")
	if err := os.Mkdir(parent, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	parent, err := trialOutputParent(root, parent)
	if err != nil {
		return "", err
	}
	folder, _, err := convertTrial20(t, source, parent, trialBandDir(t))
	if err != nil {
		return "", err
	}
	return macTrialPath(root, folder)
}

func TestPlayTrial20Mac(t *testing.T) {
	run := os.Getenv("KITHLANDS_TRIAL_MAC")
	if run == "" {
		t.Skip("use scripts/trial20-mac.command")
	}
	app := os.Getenv("KITHLANDS_TRIAL_APP")
	if !filepath.IsAbs(app) {
		t.Fatal("choose the signed Kithlands.app")
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", app).CombinedOutput(); err != nil {
		t.Fatalf("could not verify Kithlands.app: %v %s", err, out)
	}
	smoke := run == "--headless"
	root := "../../../client/tmp"
	if smoke {
		root, run = disposableMacRoot(t), "new"
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("cannot start the private level 20 server: %v", err)
	}
	defer listener.Close()
	path, err := launchMacTrial(t, root, run, os.Getenv("KITHLANDS_TRIAL_MAC_COPY"))
	if err != nil {
		t.Fatal(err)
	}
	lockTrialRoster(t, path)
	if !smoke {
		t.Logf("Resume with ./scripts/trial20-mac.command %q", filepath.Dir(path))
	}
	g, rules := trialGame20(t), trialBandDir(t)
	if filepath.Base(path) == "trial.json" {
		convertedTrialReport(t, g, rules, path)
	}
	h, err := g.fieldHandler(rules, path)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: nativeTrialOnly(h), ReadHeaderTimeout: 5 * time.Second}
	ctx, cancel := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if !smoke {
		go h.warmShelf(ctx)
	}
	done := make(chan error, 1)
	go func() {
		done <- server.Serve(listener)
		cancel()
	}()
	args := []string{"--rendering-method", "forward_plus", "--rendering-driver", "metal"}
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "FIELD_") })
	if smoke {
		var stop context.CancelFunc
		ctx, stop = context.WithTimeout(ctx, 90*time.Second)
		defer stop()
		args = []string{"--headless", "--max-fps", "30", "--audio-driver", "Dummy"}
		env = append(env, "HOME="+root, "FIELD_FOUNDER=1", "FIELD_SMOKE_ORIGIN=alden", "FIELD_PROOF="+filepath.Join(root, "arrival"))
	}
	renderer := exec.CommandContext(ctx, filepath.Join(app, "Contents/MacOS/KithlandsRenderer"), args...)
	renderer.Env = append(env, "FIELD_PORT="+strconv.Itoa(listener.Addr().(*net.TCPAddr).Port))
	renderer.Stdout, renderer.Stderr = os.Stdout, os.Stderr
	var output bytes.Buffer
	if smoke {
		renderer.Stdout, renderer.Stderr = &output, &output
	}
	launchErr := renderer.Run()
	closeCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if err := server.Shutdown(closeCtx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		t.Fatal(err)
	}
	if launchErr != nil {
		t.Fatal(launchErr, output.String())
	}
	if smoke {
		if bytes.Contains(output.Bytes(), []byte("ERROR:")) || !bytes.Contains(output.Bytes(), []byte("Kithlands headless arrival passed")) {
			t.Fatal(output.String())
		}
		if _, err := trialPreviewPath(root, "", filepath.Dir(path)); err != nil {
			t.Fatal(err)
		}
		f, err := g.newField(rules, path)
		if err != nil {
			t.Fatal(err)
		}
		if f.creating || f.Founder != "alden" || f.Progress.Size != 1 || f.Chapters[f.Founder] != 1 || f.Marks["opening:"+f.Founder] != directOpening {
			t.Fatal("no solo trial founder after reload")
		}
		t.Logf("Reloaded %s after headless arrival in a disposable trial", f.Founder)
	}
}

func TestMacTrialExclusion(t *testing.T) {
	root := disposableMacRoot(t)
	path, err := trialPreviewPath(root, "", "new")
	if err != nil {
		t.Fatal(err)
	}
	before := []byte(`{"Version":2,"talent_plan":{"OpenThrough":20}}`)
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	t.Run("browser", func(t *testing.T) {
		lockTrialRoster(t, path)
		resume, err := trialPreviewPath(root, "", filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		if duplicate, err := openTrialRoster(resume); err == nil {
			duplicate.Close()
			t.Fatal("two processes can drive the same roster")
		}
		if after, err := os.ReadFile(path); err != nil || !bytes.Equal(before, after) {
			t.Fatal("locked roster changed on failed resume")
		}
	})
	lockTrialRoster(t, path)
	h := nativeTrialOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for _, route := range []string{"/step", "/preferences"} {
		for header, status := range map[string]int{"Origin": 403, "Sec-Fetch-Mode": 403, "": 204} {
			r := httptest.NewRequest("POST", route, nil)
			if header != "" {
				r.Header.Set(header, "browser")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != status {
				t.Fatalf("POST %s %q returned %d", route, header, w.Code)
			}
		}
	}
}

func TestMacConvertedRosterLock(t *testing.T) {
	root := disposableMacRoot(t)
	dir := filepath.Join(root, "trial20-copy")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path, err := macTrialPath(root, dir)
	if err != nil || path != filepath.Join(dir, "trial.json") {
		t.Fatal(path, err)
	}
	ledger := filepath.Join(dir, "reserve.json")
	if err := os.WriteFile(ledger, []byte("immutable"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Run("browser", func(t *testing.T) {
		browser, err := trialPreviewPath(root, dir, "")
		if err != nil {
			t.Fatal(err)
		}
		lockTrialRoster(t, browser)
		if duplicate, err := openTrialRoster(path); err == nil {
			duplicate.Close()
			t.Fatal("two hosts opened converted company")
		}
	})
	lockTrialRoster(t, path)
	if data, err := os.ReadFile(ledger); err != nil || string(data) != "immutable" {
		t.Fatal("reserve changed", err)
	}
	if _, err := macTrialPath(root, filepath.Join(dir, "trial.json")); err == nil {
		t.Fatal("accepted individual file")
	}
}

func TestMacTrialCopyLaunch(t *testing.T) {
	root := disposableMacRoot(t)
	source := filepath.Join(t.TempDir(), "ordinary save.json")
	f := marchingTrio(t)
	f.awardXP(5617 - f.Progress.XP)
	if err := f.save(source); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	path, err := launchMacTrial(t, root, "--copy", source)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "trial.json" || filepath.Dir(filepath.Dir(path)) != filepath.Join(root, "level20") {
		t.Fatal(path)
	}
	lockTrialRoster(t, path)
	g, rules := trialGame20(t), trialBandDir(t)
	convertedTrialReport(t, g, rules, path)
	if _, err := g.fieldHandler(rules, path); err != nil {
		t.Fatal(err)
	}
	resumed, err := launchMacTrial(t, root, filepath.Dir(path), "")
	if err != nil || resumed != path {
		t.Fatal(resumed, err)
	}
	if _, err := launchMacTrial(t, root, "--copy", path); err == nil {
		t.Fatal("accepted a converted roster")
	}
	after, err := os.ReadFile(source)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("source changed", err)
	}
}
