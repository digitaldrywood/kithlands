package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPilotMoonrush(t *testing.T) {
	source := os.Getenv("KITHLANDS_DRAUGHT_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_DRAUGHT_REPLAY to a solo post-Mint save with unselected trades")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	p := &pilgrimage{campaign: c, path: path}
	proof := func(label string) {
		p.checkpoint(label)
		if dir := os.Getenv("KITHLANDS_DRAUGHT_PROOF"); dir != "" {
			if err := p.f.save(filepath.Join(dir, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	start, gold := p.f.Elapsed, p.f.Gold
	p.visit("camp")
	pilotAlchemy(c)
	p.route("market", "buy:mint", "buy:sage", "distillery", "make:brew")
	l, q := pilotDiscovery(t, p, "guild_mireoil", 0, proof)
	for _, site := range []string{"well", "fern", "moss", "mint", "redcap"} {
		if p.f.count("dewheart") > 0 {
			break
		}
		p.visit(site)
	}
	p.visit(q.To)
	proof("bench")
	held := p.f.count(l.unlock.Output)
	for _, r := range p.v.Recipes {
		if r.ID != l.unlock.ID {
			continue
		}
		if !r.Learned || !r.CanMake {
			p.fail("missing learned recipe " + r.ID)
		}
		action := "make:" + r.ID
		if r.BatchReview != nil {
			action = r.BatchReview.Command
		}
		p.turn(action)
		break
	}
	if p.f.count(l.unlock.Output) != held+1 {
		p.fail("no draught")
	}
	proof("bottle")
	t.Logf("Moonrush %s %.1fs L%d %d→%d gold %d kills", q.Name, p.f.Elapsed-start, p.v.Level, gold, p.f.Gold, p.kills)
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	pierChoice(c, mintLift, ":descend")
	p.visit("mint_camp")
	target := p.f.foe("mint_gilt")
	if target == nil {
		p.fail("no Gilt sludge")
	}
	drank := false
	for range 180 {
		if p.downs > 0 {
			p.fail("unsafe")
		}
		switch {
		case p.v.Combat:
			if !drank && p.f.Mana[0] <= 68 && !p.f.channeling(0) && p.f.Cooldowns["potion"] <= 0 {
				before := p.f.Mana[0]
				p.tick("consume:" + l.unlock.Output)
				if p.f.Mana[0] < before+31 || p.f.count(l.unlock.Output) != held || p.f.Cooldowns["potion"] <= 0 {
					p.fail("no recovery")
				}
				t.Logf("Moonrush drink mana %.1f→%.1f lockout %.1fs", before, p.f.Mana[0], p.f.Cooldowns["potion"])
				drank = true
			} else {
				p.fight()
			}
		case target.HP <= 0:
			if !drank {
				p.fail("no opportunity to drink")
			}
			proof("spent")
			return
		case len(p.f.path) > 0 || p.f.engaging != "":
			p.turn("")
		case target.dist(p.f.anchor()) <= engageRange:
			p.turn("engage:" + target.ID)
		default:
			p.input(fieldCommand{Go: true, point: target.point})
		}
	}
	p.fail("fight stalled")
}

func TestMoonrushLockout(t *testing.T) {
	f := marchingTrio(t)
	const id = "fen_draught"
	f.give(id, 3)
	f.Progress.Potions = 2
	for i := range f.Progress.Size {
		f.Mana[i] = 100
	}
	block := func() string {
		for _, item := range f.frame(false).Inventory {
			if item.ID == id {
				return item.UseBlock
			}
		}
		t.Fatal("missing bottle")
		return ""
	}
	if block() != "Mana full" {
		t.Fatal("wrong full mana hint", block())
	}
	f.startSupply(id)
	if f.count(id) != 3 || f.Cooldowns["potion"] > 0 {
		t.Fatal("spent at full mana")
	}
	f.Foes[0].Chasing = true
	f.Mana[0] = 15
	f.Progress.HP[1]--
	f.startSupply(id)
	if f.count(id) != 2 || f.Mana[0] != 47 || f.Cooldowns["potion"] <= 0 {
		t.Fatal("missing draught", f.Progress.Message)
	}
	if block() != "Potion 12s" {
		t.Fatal("wrong cooldown hint", block())
	}
	f.cast("potion")
	if f.Progress.Potions != 2 {
		t.Fatal("potion bypass")
	}
	f.Leader = 1
	f.Mana[1] = 60
	f.startSupply(id)
	if f.count(id) != 2 || f.Mana[1] != 60 {
		t.Fatal("handoff bypass")
	}
	delete(f.Cooldowns, "potion")
	f.cast("potion")
	if f.Progress.Potions != 1 {
		t.Fatal("potion failed", f.Progress.Message)
	}
	f.startSupply(id)
	if f.count(id) != 2 || f.Mana[1] != 60 {
		t.Fatal("draught bypass")
	}
	delete(f.Cooldowns, "potion")
	f.startSupply(id)
	if f.count(id) != 1 || f.Mana[1] != 92 {
		t.Fatal("striker blocked")
	}
	delete(f.Cooldowns, "potion")
	f.Leader = 2
	f.Mana[2] = 85
	f.startSupply(id)
	if f.count(id) != 0 || f.Mana[2] != 100 {
		t.Fatal("healer overfill")
	}
}

func TestMoonrushDiscovery(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	l := workshopAssignment(t, f, "guild_mireoil")
	r := l.unlock
	if r.Icon == "" || r.Icon != f.material(r.Output).Icon {
		t.Fatal("recipe and bag icons disagree")
	}
	id := f.Lineup[0]
	f.Studies[id] = heroStudy{Primaries: []string{r.Profession}, Practice: map[string]int{r.Profession: 5}}
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("skipped the miller")
	}
	f.questItem("done:"+l.Discovery.Prior+"_"+id, 1)
	f.Progress.XP = f.rules.Levels[8] - f.XPCredit
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("offered before level ten")
	}
	f.Progress.XP = f.rules.Levels[9] - f.XPCredit
	f.Studies[id].Practice[r.Profession] = 4
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("rank one offered")
	}
	f.Studies[id].Practice[r.Profession] = 5
	q, ok := f.workshopQuest(l)
	if !ok {
		t.Fatal("missing eligible offer", f.heroLevel(id), f.tradeLevel(r.Profession))
	}
	f.warp(f.place(q.To).point)
	for item, n := range r.Needs {
		f.setCount(item, n)
	}
	f.commerce("make:" + r.ID)
	if f.count(r.Output) != 0 || !f.stocked(r) || f.canMake(r, r.Station) || f.Progress.Message != r.Source {
		t.Fatal("early craft", f.Progress.Message)
	}
	f.questItem("done:"+q.ID, 1)
	if !f.canMake(r, r.Station) {
		t.Fatal("locked after turn-in")
	}
	f.Leader = 1
	if f.knowsPattern(r) {
		t.Fatal("shared recipe knowledge")
	}
	f.Leader = 0
	f.setCount("dewheart", 0)
	f.commerce("make:" + r.ID)
	if f.count(r.Output) != 0 || f.count("blossom") != 1 {
		t.Fatal("missing reagent consumed stock")
	}
}

func pilotDiscovery(t *testing.T, p *pilgrimage, recipe string, answer int, proof func(string)) (*workshopLesson, questDef) {
	t.Helper()
	l := workshopAssignment(t, p.f, recipe)
	q, ok := p.f.workshopQuest(l)
	if !ok {
		p.fail("missing discovery order")
	}
	p.turn("recipe-pin:" + l.unlock.ID)
	p.acceptQuest(q.ID)
	proof("accepted")
	l = workshopAssignment(t, p.f, recipe)
	pilotWorkshopBatch(p.campaign, l, q)
	if l.Spare != "" && !p.f.workshopReady(l) {
		pilotWorkshopBatch(p.campaign, l, q)
	}
	if p.f.progress(q) != 1 || !p.f.workshopReady(l) {
		p.fail("missing batch")
	}
	p.visit(l.Post)
	card := p.v.Council
	if card == nil || len(card.Replies) != 2 {
		p.fail("missing discovery")
	}
	held := p.f.count(l.pattern.Output)
	p.turn("reply:" + card.Replies[1-answer].ID)
	if p.v.Council == nil || !strings.Contains(p.v.Council.Question, l.Discovery.Retry) || p.f.count(l.pattern.Output) != held || p.f.progress(q) != 1 {
		p.fail("lost material on retry")
	}
	proof("retry")
	p.visit(l.Post)
	card = p.v.Council
	if card == nil || !strings.Contains(card.Question, l.Discovery.Retry) {
		p.fail("lost clue")
	}
	p.turn("reply:" + card.Replies[answer].ID)
	if p.f.progress(q) != 2 || p.f.count(l.pattern.Output) != held-1 {
		p.fail("delivery failed")
	}
	p.visit(l.Source)
	if p.f.progress(q) != q.Goal {
		p.fail("did not harvest a fresh sample")
	}
	p.visit(q.NPC)
	if p.f.knowsPattern(l.unlock) {
		p.fail("premature unlock")
	}
	p.claim(q.ID)
	proof("learned")
	l = workshopAssignment(t, p.f, recipe)
	if !p.f.knowsPattern(l.unlock) {
		p.fail("lost recipe")
	}
	return l, q
}
