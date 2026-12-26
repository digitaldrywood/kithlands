package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type crossingShrine struct {
	Site, Region, Formation, Line, Note, Token string
}
type crossingTale struct {
	ID, Title, Intro, Interlude, Showdown, Finish string
	Brief, Release, Map, Seal, Guardian           string
	Level, XP, Gold, Quality                      int
	Keeper                                        foeSpec
	Shrines                                       []crossingShrine
	Gates, Voices                                 map[string]string
}

func (f *fieldSession) initCrossing(dir string) (realmLayer, error) {
	data, err := os.ReadFile(filepath.Join(dir, "field_crossing.json"))
	if err != nil {
		return realmLayer{}, err
	}
	var ext struct{ Tale crossingTale }
	if err = json.Unmarshal(data, &ext); err != nil {
		return realmLayer{}, err
	}
	t := &ext.Tale
	if _, exists := f.rules.Foes[t.Guardian]; exists || t.Guardian == "" {
		return realmLayer{}, fmt.Errorf("invalid crossing guardian %q", t.Guardian)
	}
	f.wild.Crossing = t
	f.wild.Foes[t.Guardian] = t.Keeper
	f.rules.Foes[t.Guardian] = t.Keeper
	return realmLayer{"crossing", data}, nil
}
func (f *fieldSession) tollKeeper() *foeState {
	for i := range f.Foes {
		if f.Foes[i].ID == f.wild.Crossing.Guardian {
			return &f.Foes[i]
		}
	}
	return nil
}

func (f *fieldSession) checkCrossing() error {
	t := f.wild.Crossing
	if t.ID == "" || t.Title == "" || t.Brief == "" || t.Release == "" || t.Level < 1 || t.XP <= 0 || t.Gold <= 0 || t.Quality < 1 || t.Quality >= len(f.economy.Rarities) || len(t.Shrines) != 3 || len(t.Gates) < 2 {
		return fmt.Errorf("invalid crossing rules")
	}
	ids := []string{t.Map, t.Seal}
	for _, s := range t.Shrines {
		if s.Token == "" || s.Line == "" || s.Region == "" || !slices.Contains([]string{"column", "spread", "wedge"}, s.Formation) {
			return fmt.Errorf("invalid crossing shrine %s", s.Site)
		}
		ids = append(ids, s.Site, s.Note)
	}
	for id, target := range t.Gates {
		if id == target || t.Gates[target] != id {
			return fmt.Errorf("unpaired passage %s", id)
		}
		ids = append(ids, id)
	}
	for i, id := range ids {
		site := f.place(id)
		if slices.Contains(ids[:i], id) || !strings.HasPrefix(id, "relay_") || site.Kind != "wild" || !f.wild.Wilderness.inside(site.point) {
			return fmt.Errorf("invalid crossing site %s", id)
		}
	}
	for _, h := range f.heroes {
		if t.Voices[h.ID] == "" {
			return fmt.Errorf("missing witness %s", h.ID)
		}
	}
	e := f.tollKeeper()
	if e == nil || e.Kind != t.Guardian || t.Keeper.Boss || len(t.Keeper.Phases) < 2 {
		return fmt.Errorf("invalid toll collector")
	}
	// Preserve patrol indices, including when migrating a save without the keeper.
	e.HP = 0
	return nil
}

const (
	readings = "crossing:readings"
	bells    = "crossing:notes"
	passage  = "crossing:passage"
)

// A seed selects one of six orders. The clues and physical bells read
// the same permutation, including after a cold reload.
func (f *fieldSession) song() [3]crossingShrine {
	t := f.wild.Crossing
	start := int(uint64(f.Seed) % 3)
	stride := 1 + int(uint64(f.Seed)/3%2)
	return [3]crossingShrine{t.Shrines[start], t.Shrines[(start+stride)%3], t.Shrines[(start+2*stride)%3]}
}
func (f *fieldSession) crossingClue(index int) string {
	s := f.song()
	switch index {
	case 0:
		return s[0].Token + " sounds before " + s[1].Token + "."
	case 1:
		return s[2].Token + " follows " + s[1].Token + "."
	default:
		return s[0].Token + " and " + s[2].Token + " have one bell between them."
	}
}

func (f *fieldSession) crossingAvailable(id string) bool {
	t := f.wild.Crossing
	if f.Marks[passage] > 0 {
		return t.Gates[id] != ""
	}
	if f.Progress.Size != 3 {
		return false
	}
	n := f.Marks[readings]
	if n >= 0 && n < len(t.Shrines) {
		return id == t.Shrines[n].Site
	}
	if f.Marks[bells] < 3 {
		return id == t.Map || slices.ContainsFunc(t.Shrines, func(s crossingShrine) bool { return id == s.Note })
	}
	return id == t.Seal
}

func (f *fieldSession) crossingHost() (string, string) {
	t := f.wild.Crossing
	if f.Progress.Size != 3 || f.Marks[passage] > 0 {
		return "", ""
	}
	if f.Marks[readings] == 0 && f.Marks["accepted:"+t.ID] == 0 {
		return t.Shrines[0].Site, "offer"
	}
	if f.Marks[readings] == len(t.Shrines) && f.Marks[bells] == len(t.Shrines) && f.Marks["guardian:"+t.Guardian] > 0 {
		return t.Seal, "ready"
	}
	return "", ""
}

func (f *fieldSession) crossingOffer(status string) (questDef, string, int) {
	t := f.wild.Crossing
	q := questDef{ID: t.ID, Name: t.Title, Level: t.Level, Description: t.Intro, Objective: t.Brief, Goal: 2*len(t.Shrines) + 1, XP: t.XP, Gold: t.Gold, Quality: t.Quality}
	if status == "ready" {
		q.Description = t.Release
		return q, status, q.Goal
	}
	return q, status, 0
}

func (f *fieldSession) crossingReply(host, verb string) bool {
	site, status := f.crossingHost()
	if site == "" || site != host || !f.near(f.place(site)) || f.inBattle() {
		return false
	}
	t := f.wild.Crossing
	switch {
	case verb == "accept" && status == "offer":
		f.questItem("accepted:"+t.ID, 1)
		f.Progress.Message = t.Shrines[0].Line
	case verb == "complete" && status == "ready":
		f.questItem(passage, 1)
		f.payWildQuest(t.ID, t.Title, t.Level, t.XP, t.Gold, t.Quality)
	default:
		return false
	}
	return true
}

func (f *fieldSession) visitCrossing(id string) {
	t := f.wild.Crossing
	if !f.crossingAvailable(id) {
		f.Progress.Message = "Check " + t.Title + " in the journal."
		return
	}
	if host, _ := f.crossingHost(); host == id {
		f.openQuestHost(id)
		return
	}
	if dest := t.Gates[id]; dest != "" {
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = f.place(id).Name
		return
	}
	n := f.Marks[readings]
	if n >= 0 && n < len(t.Shrines) {
		s := t.Shrines[n]
		leader := f.Lineup[f.Leader]
		if f.Marks["witness:"+leader] > 0 {
			f.Progress.Message = "Change leaders. Each witness can read only once."
			return
		}
		if s.Formation != f.Formation {
			f.Progress.Message = "Choose " + s.Formation + " formation in Orders."
			return
		}
		f.questItem("witness:"+leader, n+1)
		f.questItem(readings, 1)
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: id})
		f.Progress.Message = f.hero(leader).Name + " • " + t.Voices[leader] + " " + f.crossingClue(n)
		if f.Pinned == "" {
			f.Pinned = t.ID
		}
		return
	}
	if id == t.Map {
		f.Progress.Message = t.Interlude
		return
	}
	if id == t.Seal {
		f.Progress.Message = t.Showdown
		return
	}
	i := f.Marks[bells]
	song := f.song()
	if i < 0 || i >= len(song) {
		return
	}
	if song[i].Note != id {
		f.questItem(bells, -i)
		f.Progress.Message = "A false note. The bells fall silent. Read the witness notes in the journal."
		return
	}
	f.questItem(bells, 1)
	f.Progress.Message = fmt.Sprintf("%s rings • %d / 3", song[i].Token, i+1)
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: id})
	if i == 2 {
		e := f.tollKeeper()
		e.disengage()
		e.Returning = false
		e.Status = ""
		f.Progress.Message = t.Showdown
	}
}

func (f *fieldSession) crossingFrame(frame *fieldFrame) {
	t := f.wild.Crossing
	n := f.Marks[readings]
	for i := range min(n, len(t.Shrines)) {
		frame.CrossingLit = append(frame.CrossingLit, t.Shrines[i].Site)
	}
	if count := f.Marks[bells]; count > 0 && n == len(t.Shrines) {
		song := f.song()
		for i := range min(count, len(song)) {
			frame.CrossingLit = append(frame.CrossingLit, song[i].Note)
		}
	}
	if f.Progress.Size != 3 && f.Marks[passage] == 0 {
		return
	}
	row := journalEntry{Region: f.wild.Wilderness.Name, Level: t.Level, ID: t.ID, Name: t.Title, Description: t.Intro, Reward: f.journalPrize(t.Level, t.XP, t.Gold, f.travelReward(t.ID, f.questGearLabel(t.ID, t.Quality))), Done: f.Marks[passage] > 0}
	f.previewQuestGear(&row, t.Quality)
	host, status := f.crossingHost()
	destination := t.Map
	switch {
	case row.Done:
		row.Description = t.Finish
		row.Progress = "Complete"
	case status == "offer":
		row.Offer = true
		destination = host
		row.Description += "\n\n" + t.Brief
		row.Progress = "Available"
		row.Objective = t.Shrines[0].Region + " · " + f.place(host).Name
	case n >= 0 && n < len(t.Shrines):
		s := t.Shrines[n]
		destination = s.Site
		row.Description += "\n\n" + s.Line
		row.Progress = fmt.Sprintf("%d / 3", n)
		row.Objective = s.Region + " · " + f.place(destination).Name + " · " + s.Formation
		if f.Marks["witness:"+f.Lineup[f.Leader]] > 0 {
			row.Objective = "Change leader · " + row.Objective
		}
	case f.Marks[bells] < 3:
		row.Description = t.Interlude
		row.Progress = fmt.Sprintf("%d / 3", f.Marks[bells])
		row.Objective = "Cloudbreak · Play the three bells"
	default:
		destination = t.Seal
		row.Description = t.Showdown
		row.Ready = status == "ready"
		row.Objective = f.guardianHint(t.Guardian)
		if row.Ready {
			row.Description = t.Release
			row.TurnIn = f.place(t.Seal).Name
			row.Objective = "Release the ferrymen"
		}
		row.Progress = "Last mooring"
	}
	if !row.Done {
		if f.Marks[bells] < 3 {
			for _, h := range f.heroes {
				if i := f.Marks["witness:"+h.ID]; i > 0 {
					row.Description += "\n\n" + f.hero(h.ID).Name + " · " + t.Voices[h.ID] + " " + f.crossingClue(i-1)
				}
			}
		}
		row.Action = "use:" + destination
		row.Label = f.place(destination).Name
		f.wildWaypoint(&row)
	}
	frame.Quests = append(frame.Quests, row)
}
