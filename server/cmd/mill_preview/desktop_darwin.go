package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
	smoke := slices.Contains(os.Args[1:], "--headless")
	origin, classID := "", ""
	for _, arg := range os.Args[1:] {
		if id, ok := strings.CutPrefix(arg, "--origin="); ok {
			if !smoke || id == "" || origin != "" {
				return errors.New("use --headless with one --origin=<hero> argument")
			}
			origin = id
		}
		if id, ok := strings.CutPrefix(arg, "--class="); ok {
			if !smoke || id == "" || classID != "" {
				return errors.New("use --headless with one --class=<id> argument")
			}
			classID = id
		}
	}
	if classID != "" && origin == "" {
		return errors.New("--class requires --origin")
	}
	if smoke || os.Getenv("FIELD_PROOF") != "" {
		profile, err = os.MkdirTemp("", "kithlands-proof-*")
		if err != nil {
			return err
		}
		if smoke {
			defer func() {
				if cleanupErr := os.RemoveAll(profile); cleanupErr != nil {
					log.Printf("Could not remove temporary desktop profile: %v", cleanupErr)
				}
			}()
		} else {
			log.Printf("Separate desktop QA profile %s", profile)
		}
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
	err = runDesktop(dir, resources, profile, output, smoke, origin, classID)
	if smoke {
		data, readErr := os.ReadFile(output.Name())
		if err != nil || readErr != nil || bytes.Contains(data, []byte("ERROR:")) || !bytes.Contains(data, []byte("Kithlands headless arrival passed")) {
			return errors.Join(err, readErr, fmt.Errorf("desktop check failed\n%s", data))
		}
		fmt.Println("Desktop hero creation, homeland arrival, first quest and save reload passed")
	} else if err != nil {
		log.Print(err)
	}
	return err
}

func runDesktop(dir, resources, profile string, output *os.File, smoke bool, origin, classID string) error {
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
	renderCtx, stop := context.WithCancel(context.Background())
	defer stop()
	if !smoke {
		go h.warmShelf(renderCtx)
	}
	args := []string{"--rendering-method", "forward_plus", "--rendering-driver", "metal"}
	env := os.Environ()
	if smoke {
		var cancel context.CancelFunc
		renderCtx, cancel = context.WithTimeout(renderCtx, 75*time.Second)
		defer cancel()
		args = []string{"--headless", "--max-fps", "30", "--audio-driver", "Dummy"}
		env = slices.DeleteFunc(env, func(v string) bool { return strings.HasPrefix(v, "FIELD_") })
		env = append(env, "HOME="+profile, "FIELD_PROOF="+filepath.Join(profile, "arrival"), "FIELD_FOUNDER=1", "FIELD_SMOKE_ORIGIN="+origin, "FIELD_SMOKE_CLASS="+classID)
	}
	// #nosec G204 -- fixed sibling inside the locally signed bundle, no supplied arguments.
	cmd := exec.CommandContext(renderCtx, filepath.Join(dir, "KithlandsRenderer"), args...)
	cmd.Env = append(env, "FIELD_PORT="+port, "FIELD_PROFILE=")
	cmd.Stdout, cmd.Stderr = output, output
	log.Print("Kithlands desktop ready")
	renderErr := cmd.Run()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stopErr := server.Shutdown(ctx)
	if err = <-done; errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	if smoke && renderErr == nil {
		saved, loadErr := g.newField(shared, filepath.Join(profile, "desktop.json"))
		if loadErr != nil {
			return loadErr
		}
		if saved.creating || saved.Founder == "" || saved.Progress.Size != 1 {
			return errors.New("missing desktop founder on reload")
		}
		if origin != "" && saved.Founder != origin {
			return fmt.Errorf("created %q instead of %q", saved.Founder, origin)
		}
		hero := saved.hero(saved.Founder)
		if classID != "" && hero.ClassID != classID {
			return fmt.Errorf("reloaded %q instead of %q for %s", hero.ClassID, classID, saved.Founder)
		}
		member := saved.frame(false).Party[0]
		if member.Level != 1 || member.ClassName != hero.Title || member.StarterWeapon == "" || member.StarterArmor != hero.StarterArmor {
			return fmt.Errorf("invalid starting kit for %s %s", hero.ID, hero.ClassID)
		}
		log.Printf("Reloaded %s %s with %s and %s", hero.ID, hero.ClassID, member.StarterWeapon, member.StarterArmor)
		if saved.soloID() != saved.Founder || saved.Chapters[saved.Founder] != 1 || saved.Marks["opening:"+saved.Founder] != directOpening {
			return fmt.Errorf("missing first quest for %s on reload", saved.Founder)
		}
	}
	log.Print("Kithlands desktop closed")
	return errors.Join(renderErr, stopErr, err)
}
