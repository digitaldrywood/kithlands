package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTowropeRoute(t *testing.T) {
	const id = "alden"
	const pattern = "pattern_towrope"
	f := fresh(t)
	act := func(action string) { pulse(f, fieldCommand{Action: action}) }
	act("story:" + id)
	host := f.place(stopID(id, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:alden:accept")
	work := func(site string) {
		t.Helper()
		f.warp(f.place(site).point)
		act("use:" + site)
		if f.gathering != site {
			t.Fatalf("could not work at %s: %s", site, f.Progress.Message)
		}
		waitFor(t, f, func() bool { return f.gathering == "" })
	}
	flax, trout := f.count("flax"), f.count("trout")
	for _, island := range []int{2, 1, 3} {
		for range 3 {
			bed, _ := f.bakeryProgress(f.story(id))
			work(workID(id, bed))
		}
		work(workID(id, 2))
		work(workID(id, 3))
		stop := f.place(stopID(id, island))
		f.warp(stop.point)
		f.visitDetour(stop)
	}
	f.warp(host.point)
	f.visitDetour(host)
	card := f.detourCard()
	if card == nil || len(card.Errand.Choices) == 0 {
		t.Fatal("missing turn-in", f.Progress.Message)
	}
	f.reply("reply:detour:alden:complete:" + card.Errand.Choices[0].ID)
	if f.count("flax") != flax+1 || f.count("trout") != trout+2 {
		t.Fatal("missing Driftwood supplies", f.Goods)
	}
	f.warp(f.almanac.Places[id].center)
	act("trade:learn:Weaving")
	if !f.hasProfession("Herbalism") {
		t.Fatal("missing herbalism", f.Progress.Message)
	}
	act("sky:Dusk")
	act("sky:round:alden:2:join")
	f.Elapsed += 50
	walkToLesson(t, f)
	act("sky:round:alden:2:supply")
	if f.count("flax") != flax+2 || !hollowRecipe(t, f, pattern).Learned {
		t.Fatal("missing weaving lesson or second flax", f.Progress.Message)
	}
	work(hollowNode(id))
	reed := f.count("reed")
	if reed < 1 {
		t.Fatal("no reed", f.Progress.Message)
	}
	act("story:leave")
	if f.soloID() != "" || f.Lineup[f.Leader] != id {
		t.Fatal("Alden did not return to camp", f.Progress.Message)
	}
	use(t, f, "bench")
	before := len(f.Equipment)
	f.commerce("make:" + pattern)
	if len(f.Equipment) != before+1 || f.count("flax") != flax || f.count("trout") != trout+1 || f.count("reed") != reed-1 {
		t.Fatal("craft failed", f.Progress.Message, f.Goods)
	}
	piece := f.Equipment[before]
	if !strings.HasPrefix(piece.Name, "Towrope knot") {
		t.Fatal("wrong necklace", piece.Name)
	}
	_, base, _, _, _ := f.memberBonuses(f.Leader)
	f.commerce("equip:" + piece.ID)
	_, armor, _, _, _ := f.memberBonuses(f.Leader)
	if armor <= base {
		t.Fatal("no armor increase", f.Progress.Message)
	}
	path := filepath.Join(t.TempDir(), "towrope.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	_, restored, _, _, _ := loaded.memberBonuses(loaded.Leader)
	if restored != armor || !hollowRecipe(t, loaded, pattern).Learned {
		t.Fatal("lost necklace armor or lesson on reload", restored, armor)
	}
}
