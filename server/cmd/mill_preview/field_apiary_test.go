package main

import (
	"strings"
	"testing"
)

func TestApiaryPaths(t *testing.T) {
	f := fresh(t)
	if f.foe(f.apiary.Hunter) != nil {
		t.Fatal("silk hunter active before both doors opened")
	}
	for _, site := range f.world.Sites {
		if site.Kind != "apiary" {
			continue
		}
		if _, ok := f.apiaryOption(site); ok {
			t.Fatal("hive work outside Briarwell", site.ID)
		}
		at := f.story("mira").Start
		for _, next := range f.mesh.route(at, site.point) {
			if !f.mesh.clear(at, next) {
				t.Errorf("blocked %s from %v to %v", site.ID, at, next)
			}
			at = next
		}
		if at.dist(site.point) > .01 {
			t.Errorf("cannot reach %s at %v from %v", site.ID, site.point, at)
		}
	}
}

func TestApiaryReturn(t *testing.T) {
	f := contractParty(t, "mira")
	f = reloadOrders(t, f)
	pulse(f, fieldCommand{Action: "story:visit:mira"})
	respond := func(site string, index int) string {
		t.Helper()
		s := f.place("apiary_" + site)
		f.warp(s.point)
		f.useSite(s.ID)
		f.interact()
		c := f.conversation()
		if c == nil || index >= len(c.Replies) || f.detourHost != s.ID {
			t.Fatalf("missing interaction %s: %+v", site, c)
		}
		action := "reply:" + c.Replies[index].ID
		f.reply(action)
		return action
	}
	respond("tray", 0)
	last := respond("wren", 2)
	f.reply(last)
	if v := f.apiaryState(); v.Tasted != 4 || v.Bland != 0 {
		t.Fatal("replayed tasting or premature solution", v)
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("mira")
	if row == nil || row.Progress != "1 / 3 cooks" || !strings.Contains(row.Description, "Thorn · Wren") {
		t.Fatal("missing tasting notes at camp", row)
	}
	if v := pulse(f, fieldCommand{Action: row.Action}); v.Guidance != "apiary_taste" || v.QuestHosts["apiary_tray"] != "active" || len(v.Path) != 0 {
		t.Fatal("journal return lost", v.Message)
	}
	respond("nera", 1)
	respond("pip", 0)
	sweet := f.apiarySweet()
	respond("tray", (sweet+1)%3)
	if f.apiaryState().Bland != 0 {
		t.Fatal("marked a sweet jar")
	}
	respond("tray", sweet)
	honey := f.count("honey")
	last = respond("tray", 0)
	f.reply(last)
	if f.count("honey") != honey+2 || !strings.Contains(f.PaidQuests["apiary_taste"].Loot, "veil") {
		t.Fatal("missing or doubled honey or veil")
	}
	respond("tray", 0)
	f.Leader = tank
	if f.Lineup[tank] == "mira" {
		t.Fatal("expected non-Mira leader")
	}
	f.Studies = map[string]heroStudy{}
	if f.apiaryDew() {
		t.Fatal("untrained visitor revived a sample")
	}
	f.Studies[f.Lineup[tank]] = heroStudy{Primaries: []string{"Herbalism"}}
	if !f.apiaryDew() {
		t.Fatal("trained herbalist could not revive a sample")
	}
	delete(f.Studies, f.Lineup[tank])
	labels := []string{"reed", "bell", "thorn"}
	if _, ok := f.apiaryOption(f.place("apiary_" + labels[sweet])); ok {
		t.Fatal("offered a sample at unaffected hive")
	}
	affected := []string{labels[(sweet+1)%3], labels[(sweet+2)%3]}
	for _, label := range affected {
		respond(label, 0)
	}
	respond("basin", 1)
	if f.apiaryState().Revived != 0 {
		t.Fatal("steamed petals accepted")
	}
	respond("basin", 0)
	respond("wall", 2)
	if f.apiaryState().Matched != 0 {
		t.Fatal("accepted incorrect flower")
	}
	last = respond("wall", 1)
	f.reply(last)
	if f.apiaryState().Matched == f.apiaryState().Bland {
		t.Fatal("replay matched both flowers")
	}
	respond("wall", 1)
	sage := f.count("sage")
	respond("tray", 0)
	if f.count("sage") != sage+2 || !strings.Contains(f.PaidQuests["apiary_pollen"].Loot, "mooncup") {
		t.Fatal("lost pressed flower or sage")
	}
	respond("tray", 0)
	respond("pot", 0)
	if f.Marks["apiary_packed"] != 0 {
		t.Fatal("smoke pot burning")
	}
	respond("pot", 1)
	smoke := func() {
		t.Helper()
		for i, label := range affected {
			index := 1
			if label == "reed" {
				index = 0
			}
			respond(label, 1-index)
			if i == 1 {
				checkKeeperHandoff(t, copyCareer(t, f))
			}
			if f.foe(f.apiary.Hunter) != nil {
				t.Fatal("hunter active on failed smoke")
			}
			respond(label, index)
			if i == 0 && (f.foe(f.apiary.Hunter) != nil || f.apiaryState().Seconds != 0) {
				t.Fatal("timer began after one door")
			}
		}
	}
	smoke()
	hunter := f.foe(f.apiary.Hunter)
	if hunter == nil {
		t.Fatal("silk hunter missing")
	}
	hunter.HP--
	hp := hunter.HP
	f.warp(f.story("mira").Start)
	f.journalAction("tracking:off")
	f = reloadOrders(t, f)
	if loaded := f.foe(f.apiary.Hunter); loaded == nil || loaded.HP != hp || f.apiaryState().Seconds != f.apiary.Window || !f.HideObjective {
		t.Fatal("reload changed the encounter", loaded, f.apiaryState())
	}
	xp := f.Progress.XP
	for range 10*f.apiary.Window + 2 {
		pulse(f, fieldCommand{})
	}
	if v := f.apiaryState(); v.Open != 0 || v.Seconds != 0 || v.Bees || f.foe(f.apiary.Hunter) != nil || f.Progress.XP != xp || f.Marks["apiary_packed"] != 1 {
		t.Fatal("timer did not reset just the doors", v)
	}
	smoke()
	hunter = f.foe(f.apiary.Hunter)
	if hunter == nil || hunter.HP != hunter.MaxHP {
		t.Fatal("hunter did not recover on retry")
	}
	f.hit(hunter, f.Leader, hunter.MaxHP*2, "strike")
	if f.apiaryState().Seconds != 0 || f.apiaryState().Bees {
		t.Fatal("kill should stop countdown and require pear bed visit")
	}
	respond("bed", 0)
	water := f.count("water")
	respond("tray", 0)
	if f.count("water") != water+1 || !f.done("apiary_quiet") {
		t.Fatal("missing final reward")
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	if next := f.pendingWatch("mira"); next == nil || next.ID != "swarm_eaves_job" || !next.Offer || next.Level != 4 || f.frame(false).Apiary != nil {
		t.Fatal("expected level four invitation after apiary closed")
	}
	v := pulse(f, fieldCommand{Action: "story:visit:mira"})
	if v.Apiary == nil || !v.Apiary.Bees || !v.Apiary.Drink || v.Apiary.Open != v.Apiary.Bland || !v.HideObjective || v.QuestHosts["apiary_tray"] != "" || f.foe(f.apiary.Hunter) != nil {
		t.Fatal("lost hive repairs or tracking preference", v.Message, v.Apiary)
	}
}

func checkKeeperHandoff(t *testing.T, f *fieldSession) {
	t.Helper()
	f.rest(&f.Progress)
	f.Leader = f.roleIndex(healer)
	card := f.apiaryCard()
	if card == nil || len(card.Replies) != 3 || f.injured(f.Progress) >= 0 {
		t.Fatal("healthy party could not aid the keeper")
	}
	action := "reply:" + card.Replies[2].ID
	mana := f.Mana
	f.Leader = tank
	f.reply(action)
	if f.Marks[apiaryNet] != 0 || f.Mana != mana || len(f.apiaryCard().Replies) != 2 {
		t.Fatal("a stale keeper offer spent a companion's mana")
	}
	f.Leader = f.roleIndex(healer)
	f.reply(action)
	if f.Marks[apiaryNet] != 1 || f.Mana[f.Leader] >= mana[f.Leader] || f.Mana[tank] != mana[tank] {
		t.Fatal("keeper did not charge the healer")
	}
}

func TestApiaryTea(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "mira"))
	pulse(f, fieldCommand{Action: "story:visit:mira"})
	f.warp(f.place(f.apiary.Host).point)
	f.visitApiary(f.place(f.apiary.Host))
	if c := f.apiaryCard(); c == nil || len(c.Replies) != 1 || strings.Contains(c.Replies[0].ID, ":tea:") {
		t.Fatal("tea before hive rescue", c)
	}
	for _, q := range f.apiary.Quests {
		f.questItem("done:"+q.ID, 1)
	}
	f.questItem("apiary_bees", 1)
	f = reloadOrders(t, f)
	f.visitApiary(f.place(f.apiary.Host))
	f.setCount("honey", 2)
	f.setCount("water", 0)
	price := f.economy.Vendor["water"]
	f.Gold = price
	card := f.apiaryCard()
	if card == nil || len(card.Replies) != 1 || !strings.Contains(card.Clue, f.apiary.Tea.Missing) || !strings.Contains(card.Replies[0].Label, "gold") {
		t.Fatal("missing water source", card)
	}
	xp := f.Progress.XP
	buy := "reply:" + card.Replies[0].ID
	f.reply(buy)
	f.reply(buy)
	card = f.apiaryCard()
	if f.count("water") != 1 || f.Gold != 0 || card == nil || len(card.Replies) != 2 || !strings.Contains(card.Replies[0].Label, "honey") {
		t.Fatal("bad refill", card)
	}
	brew := "reply:" + card.Replies[0].ID
	f.setCount("honey", 0)
	f.reply(brew)
	tea := f.apiary.Tea.Item
	if f.count("water") != 1 || f.count(tea) != 0 {
		t.Fatal("missing honey accepted")
	}
	f.setCount("honey", 2)
	f.reply("reply:" + card.Replies[1].ID)
	if f.count("water") != 1 || f.Gold != 0 {
		t.Fatal("free water")
	}
	f.reply(brew)
	f.reply(brew)
	if f.count("honey") != 1 || f.count("water") != 0 || f.count(tea) != 1 || f.Progress.XP != xp {
		t.Fatal("wrong tea exchange")
	}
	f = reloadOrders(t, f)
	use := "consume:" + tea
	f.Mana[f.Leader] = fieldMaxMana
	pulse(f, fieldCommand{Action: use})
	if f.count(tea) != 1 {
		t.Fatal("consumed tea at full mana")
	}
	f.Mana[f.Leader] = 0
	pulse(f, fieldCommand{Action: use})
	if f.supply.id != tea || f.supply.Duration != 6 || f.count(tea) != 0 {
		t.Fatal("wrong tea cast")
	}
	for range 59 {
		pulse(f, fieldCommand{})
	}
	if f.supply.Cast != "" || f.Mana[f.Leader] < 79.9 {
		t.Fatalf("incomplete drink: %.2f mana", f.Mana[f.Leader])
	}
	f.give(tea, 1)
	f.Mana[f.Leader] = 0
	pulse(f, fieldCommand{Action: use})
	pulse(f, fieldCommand{DX: 1})
	if f.supply.Cast != "" || f.count(tea) != 0 {
		t.Fatal("movement did not interrupt tea")
	}
}
