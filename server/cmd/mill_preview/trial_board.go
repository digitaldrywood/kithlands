package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Trial states are short character strings. Reload, undo and the instructor
// all use the same legal transitions as the player's moves.
type trialDef struct {
	Mastery int    `json:"mastery"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Task    string `json:"task"`
	Tint    string `json:"tint"`
	Start   string `json:"start"`
	Goal    string `json:"goal"`
	Vessels string `json:"vessels"`
	Cargo   string `json:"cargo,omitempty"`
}

func readTrials(dir string, stories []storyDef) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_trials.json"))
	if err != nil {
		return err
	}
	var catalog map[string][]trialDef
	if err = json.Unmarshal(data, &catalog); err != nil {
		return err
	}
	if len(catalog) != len(stories) {
		return fmt.Errorf("wrong number of trial pairs")
	}
	for i, s := range stories {
		stages := catalog[s.ID]
		if len(stages) != 2 || stages[0].Kind == stages[1].Kind {
			return fmt.Errorf("missing distinct trials for %s", s.ID)
		}
		for _, d := range stages {
			if !d.valid() || d.complete(d.Start) {
				return fmt.Errorf("invalid trial %q", d.Title)
			}
		}
		stories[i].Trials = stages
	}
	return nil
}
func (d trialDef) valid() bool {
	if _, err := strconv.ParseUint(d.Tint, 16, 24); err != nil || len(d.Tint) != 6 || d.Mastery < 1 || d.Mastery > 10 || d.Task == "" || d.Title == "" {
		return false
	}
	match := func(s, alphabet string, n int) bool { return len(s) == n && strings.Trim(s, alphabet) == "" }
	switch d.Kind {
	case "gears":
		return match(d.Start, "0123", 4) && d.Goal == "0000"
	case "signal":
		return d.Start == "" && len(d.Goal) >= 2 && len(d.Goal) <= 6 && strings.Trim(d.Goal, "0123456") == ""
	case "lamps":
		return match(d.Start, "01", 9) && (d.Goal == "111111111" || d.Goal == "000000000")
	case "pour":
		if !match(d.Vessels, "123456789", 3) || !match(d.Start, "0123456789", 3) || !match(d.Goal, "0123456789", 3) {
			return false
		}
		for i := range 3 {
			if d.Start[i] > d.Vessels[i] || d.Goal[i] > d.Vessels[i] {
				return false
			}
		}
		return true
	case "trail", "push":
		if strings.Count(d.Start, "@") != 1 {
			return false
		}
		if d.Kind == "trail" {
			return match(d.Start, "#@.", 25) && d.Goal == ""
		}
		spot, err := strconv.Atoi(d.Goal)
		return match(d.Start, "#@.*", 25) && strings.Count(d.Start, "*") == 1 && err == nil && spot >= 0 && spot < 25 && d.Start[spot] == '.'
	}
	return false
}
func (d trialDef) complete(state string) bool {
	switch d.Kind {
	case "trail":
		return !strings.Contains(state, ".")
	case "push":
		return strconv.Itoa(strings.IndexByte(state, '*')) == d.Goal
	default:
		return state == d.Goal
	}
}
func (d trialDef) status(board string) string {
	switch d.Kind {
	case "trail":
		total := strings.Count(d.Start, ".") + 1
		return fmt.Sprintf("%d/%d tiles visited", total-strings.Count(board, "."), total)
	case "push":
		at := strings.IndexByte(board, '*')
		goal, _ := strconv.Atoi(d.Goal)
		var parts []string
		for i, delta := range []int{goal%5 - at%5, goal/5 - at/5} {
			if delta > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", delta, []string{"east", "south"}[i]))
			} else if delta < 0 {
				parts = append(parts, fmt.Sprintf("%d %s", -delta, []string{"west", "north"}[i]))
			}
		}
		return "Load to target · " + strings.Join(parts, ", ")
	case "signal":
		return fmt.Sprintf("%d/%d caught", len(board), len(d.Goal))
	}
	matches := 0
	for i := range board {
		if board[i] == d.Goal[i] {
			matches++
		}
	}
	label := "aligned"
	switch d.Kind {
	case "lamps":
		label = "lit"
		if d.Goal[0] == '0' {
			label = "out"
		}
	case "pour":
		label = "at the mark"
	}
	return fmt.Sprintf("%d/%d %s", matches, len(board), label)
}

func (d trialDef) controls() int {
	switch d.Kind {
	case "lamps":
		return 9
	case "pour":
		return 6
	case "signal":
		return 1
	default:
		return 4
	}
}
func (d trialDef) move(state string, k int) string {
	if k < 0 || k >= d.controls() || d.complete(state) {
		return state
	}
	b := []byte(state)
	switch d.Kind {
	case "gears":
		for i := k; i < min(4, k+2); i++ {
			b[i] = '0' + (b[i]-'0'+1)%4
		}
	case "signal":
		return d.Goal[:len(state)+1]
	case "lamps":
		for i := range b {
			if i == k || i/3 == k/3 && (i == k-1 || i == k+1) || i == k-3 || i == k+3 {
				b[i] ^= 1
			}
		}
	case "pour":
		a, z := [6]int{0, 0, 1, 1, 2, 2}[k], [6]int{1, 2, 0, 2, 0, 1}[k]
		amount := min(b[a]-'0', d.Vessels[z]-b[z])
		b[a] -= amount
		b[z] += amount
	case "trail", "push":
		i := strings.IndexByte(state, '@')
		step := [4]int{-5, 1, 5, -1}[k]
		legal := func(x int) bool {
			return x >= 0 && x < 25 && b[x] != '#' && (step != 1 || x%5 != 0) && (step != -1 || x%5 != 4)
		}
		to := i + step
		if !legal(to) || b[to] == '+' {
			return state
		}
		if b[to] == '*' {
			if !legal(to + step) {
				return state
			}
			b[to+step] = '*'
		}
		b[i] = '.'
		if d.Kind == "trail" {
			b[i] = '+'
		}
		b[to] = '@'
	}
	return string(b)
}

// Breadth first search over reachable boards. Bound the queue even for a
// malformed custom trail. A dead end has no hint and can always be undone.
func (d trialDef) solution(start string) string {
	type vertex struct{ board, path string }
	queue := []vertex{{board: start}}
	seen := map[string]bool{start: true}
	for i := 0; i < len(queue) && i < 24000; i++ {
		v := queue[i]
		for k := range d.controls() {
			board := d.move(v.board, k)
			if seen[board] {
				continue
			}
			path := v.path + strconv.Itoa(k+1)
			if d.complete(board) {
				return path
			}
			seen[board] = true
			queue = append(queue, vertex{board, path})
		}
	}
	return ""
}
