package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func timedShelf(t *testing.T, s *shelf) []saveCard {
	t.Helper()
	w := httptest.NewRecorder()
	start := time.Now()
	s.list(w, s.sessions[0], "", true)
	var cards []saveCard
	if err := json.Unmarshal(w.Body.Bytes(), &cards); err != nil {
		t.Fatal(err)
	}
	t.Logf("list=%s", time.Since(start))
	return cards
}

func TestEarnedShelfOpen(t *testing.T) {
	src := os.Getenv("KITHLANDS_SHELF_REPLAY")
	if src == "" {
		t.Skip("requires copied fresh trial roster")
	}
	g, dir := trialGame20(t), trialBandDir(t)
	path := filepath.Join(t.TempDir(), "fresh.json")
	s := newShelf(g, dir, path, nil)
	for i := range 4 {
		data, err := os.ReadFile(filepath.Join(src, filepath.Base(s.path(i))))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.path(i), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	s.sessions[0] = f
	cold := timedShelf(t, s)
	for _, card := range cold[:4] {
		if card.Unavailable || card.Hero == "" {
			t.Fatal(card)
		}
	}
	prepared := newShelf(g, dir, path, f)
	start := time.Now()
	prepared.warm(t.Context(), new(sync.Mutex))
	t.Logf("serial preparation=%s", time.Since(start))
	for i := 1; i < 4; i++ {
		if prepared.sessions[i] != nil || prepared.previews[i].file == nil {
			t.Fatalf("invalid preview for company %d", i+1)
		}
	}
	warm := timedShelf(t, prepared)
	cold[0].DeleteRevision, warm[0].DeleteRevision = "", ""
	if !slices.Equal(cold, warm) {
		t.Fatal("prepared cards differ from cold list")
	}
}

func TestShelfPreparation(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f := fresh(t)
	s := newShelf(g, fieldShared, filepath.Join(t.TempDir(), "first.json"), f)
	for _, i := range []int{1, 2, 3, 4, companyPageSize} {
		if err := f.save(s.path(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(s.path(1), s.path(5)); err != nil {
		t.Fatal(err)
	}
	original, err := os.Lstat(s.path(1))
	if err != nil {
		t.Fatal(err)
	}
	s.conflicts[3] = true
	s.sessions[4] = f
	var lock sync.Mutex
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	s.warm(ctx, &lock)
	if s.previews[1].file != nil {
		t.Fatal("prepared after cancellation")
	}
	done := make(chan struct{})
	go func() { s.warm(t.Context(), &lock); close(done) }()
	lock.Lock()
	active := s.card(0)
	lock.Unlock()
	<-done
	if active.Hero == "" {
		t.Fatal("no active hero")
	}
	for i := range s.previews {
		if (s.previews[i].file != nil) != (i == 1 || i == 2) {
			t.Fatalf("unexpected preparation for slot %d", i+1)
		}
	}
	for _, i := range []int{1, 2} {
		got := s.card(i)
		active.Slot = i + 1
		if got != active || s.sessions[i] != nil || got.DeleteRevision != "" {
			t.Fatalf("incorrect preview %d: %+v want %+v", i+1, got, active)
		}
	}
	after, err := os.Lstat(s.path(1))
	if err != nil || !samePreview(after, original) || !s.card(3).Unavailable || !s.card(5).Unavailable {
		t.Fatal("preview modified a file or exposed a conflict or link")
	}
	replacement := s.path(1) + ".changed"
	if err := os.WriteFile(replacement, make([]byte, original.Size()), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(replacement, original.ModTime(), original.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, s.path(1)); err != nil {
		t.Fatal(err)
	}
	if got := s.card(1); !got.Unavailable || got.Hero != "" {
		t.Fatal("served old hero after replacement", got)
	}
	concurrent := newShelf(g, fieldShared, s.base, f)
	result := make(chan saveCard, 1)
	go func() { result <- concurrent.preview(2, make(previewCopies)) }()
	if got := concurrent.card(2); got != <-result || got.Hero == "" {
		t.Fatal("simultaneous preparation and lookup disagree")
	}
}
