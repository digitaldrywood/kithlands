package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Opt in to the long, joined-up expedition independently of the shorter
// component gates. Each seed gets its own company and a fresh save directory.
// KITHLANDS_PILGRIMAGE=2048,2048/manual,7331 go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1
func TestPilgrimage(t *testing.T) {
	seeds := os.Getenv("KITHLANDS_PILGRIMAGE")
	if seeds == "" {
		t.Skip("set KITHLANDS_PILGRIMAGE to comma-separated world seeds")
	}
	for _, raw := range strings.Split(seeds, ",") {
		option, mode, hasMode := strings.Cut(strings.TrimSpace(raw), "/")
		if hasMode && mode != "manual" {
			t.Fatalf("unknown companion setting %q", mode)
		}
		seed, err := strconv.ParseInt(option, 10, 64)
		if err != nil || seed < 1 || seed > 1<<52 {
			t.Fatalf("invalid world seed %q", raw)
		}
		if !hasMode {
			mode = "assisted"
		}
		t.Run(fmt.Sprintf("seed_%d_%s", seed, mode), func(t *testing.T) { runPilgrimage(t, seed, mode == "manual") })
	}
}

type pilgrimage struct {
	*campaign
	path        string
	saves       int
	bytes       int64
	load, write time.Duration
	previous    float64
	manual      bool
}

func runPilgrimage(t *testing.T, seed int64, manual bool) {
	start := time.Now()
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "pilgrim.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	first := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	if !first.Creating || len(first.Party) != 0 {
		t.Fatal("expected empty founder selection")
	}
	created := pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	if created.Creating || len(created.Party) != 1 || created.Level != 1 || created.Story.ID != "alden" || created.Gold != 0 || created.XP != 0 || len(created.Inventory) != 0 {
		t.Fatal("invalid starting state", created.Message)
	}

	// Production chooses a random layout before the creation screen. Retain the
	// exact creation result, set the test seed and let the normal loader build
	// that seed's initial patrols before any movement or combat is simulated.
	header := f.expedition
	header.Seed = seed
	header.Foes = nil
	data, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Seed != seed || len(loaded.Foes) != len(loaded.world.Patrols) || len(loaded.Foes) == 0 {
		t.Fatal("seed or patrol initialization")
	}
	for _, e := range loaded.Foes {
		if e.HP > 0 && e.HP != e.MaxHP {
			t.Fatal("damaged starting patrol", e.ID)
		}
	}
	p := &pilgrimage{manual: manual, campaign: &campaign{t: t, f: loaded, v: loaded.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}, path: path}
	p.turn("guide:seen")
	p.origins()
	p.vale()
	p.vaults()
	p.farRoads()
	p.contracts(1)
	p.rescue()
	p.checkpoint("Confluence")
	p.contracts(2)
	for i := range p.f.rescue.Return.Tiers {
		p.returnVoyage(i)
	}
	p.contracts(3)

	if p.f.Rescue.Active || p.f.Rescue.Clears != len(p.f.rescue.Return.Tiers) || !p.f.canSwap() {
		p.fail("not safely home")
	}
	for _, q := range p.f.questBook {
		if !p.f.done(q.ID) {
			p.fail("unfinished " + q.ID)
		}
	}
	for _, h := range p.f.heroes {
		if !p.f.unlocked(h.ID) || p.f.Chapters[h.ID] != len(p.f.story(h.ID).Steps) || p.f.Marks["contract:"+h.ID] < 3 {
			p.fail("incomplete hero " + h.ID)
		}
	}
	for _, r := range p.f.wild.Regions {
		if !p.f.roadCleared(r.ID) || p.f.Marks["cache:"+r.ID+"_cache"] != 1 {
			p.fail("incomplete road " + r.ID)
		}
	}
	for _, trade := range p.v.Professions {
		if trade.Level == 1 && trade.XP == 0 {
			p.fail("unused " + trade.Name)
		}
	}
	for _, hero := range p.f.heroes {
		track := p.f.Masteries[hero.ID]
		t.Logf("%s • personal level %d, training %d, mastery XP %d, path %s", hero.ID, p.f.heroLevel(hero.ID), track.Training, track.XP, track.Path)
	}
	elapsed := time.Since(start)
	t.Logf("TOTAL seed=%d ticks=%d wall=%v ticks/s=%.1f save_count=%d largest_save=%d bytes save_total=%v reload_total=%v combat=%.1f%%", seed, p.ticks, elapsed.Round(time.Millisecond), float64(p.ticks)/elapsed.Seconds(), p.saves, p.bytes, p.write.Round(time.Millisecond), p.load.Round(time.Millisecond), 100*float64(p.combat)/float64(p.ticks))
}

// A cold reload constructs a new game and reads only the shared catalogues and
// serialized expedition. No path, target assistance or in-memory cache is copied.
func (p *pilgrimage) checkpoint(label string) {
	p.t.Helper()
	p.report(fmt.Sprintf("%s (+%.1fs)", label, p.f.Elapsed-p.previous))
	p.previous = p.f.Elapsed
	a := p.f
	begin := time.Now()
	if err := a.save(p.path); err != nil {
		p.t.Fatal(label, err)
	}
	p.write += time.Since(begin)
	info, err := os.Stat(p.path)
	if err != nil {
		p.t.Fatal(err)
	}
	p.bytes = max(p.bytes, info.Size())
	p.saves++
	begin = time.Now()
	g := testGame(p.t)
	g.chooseFounder = true
	b, err := g.newField(fieldShared, p.path)
	if err != nil {
		p.t.Fatal(label, err)
	}
	p.load += time.Since(begin)
	if b.Seed != a.Seed || b.FounderName != a.FounderName || b.Lineup != a.Lineup || b.Leader != a.Leader || b.Formation != a.Formation || b.Members != a.Members || b.Progress.HP != a.Progress.HP || b.Progress.XP != a.Progress.XP || b.Gold != a.Gold || b.Elapsed != a.Elapsed {
		p.t.Fatalf("%s changed party, position, growth or clock at reload: %v / %v, HP %v / %v", label, a.Members, b.Members, a.Progress.HP, b.Progress.HP)
	}
	if !maps.Equal(a.Chapters, b.Chapters) || !maps.Equal(a.Marks, b.Marks) || !maps.Equal(a.Priorities, b.Priorities) || !maps.Equal(a.Doctrine, b.Doctrine) || !maps.Equal(a.Masteries, b.Masteries) || !maps.Equal(a.Goods, b.Goods) || !maps.Equal(a.Trades, b.Trades) || !slices.Equal(a.Equipment, b.Equipment) {
		p.t.Fatal(label, "lost progress on reload")
	}
	if a.Support != b.Support || !maps.Equal(a.ClassChoices, b.ClassChoices) || !maps.Equal(a.Unlocked, b.Unlocked) || a.Founder != b.Founder || a.Mana != b.Mana || !maps.Equal(a.Cooldowns, b.Cooldowns) {
		p.t.Fatal(label, "lost a cast, training, cooldown, mana or hero on reload")
	}
	if a.Rescue.Index != b.Rescue.Index || a.Rescue.Active != b.Rescue.Active || a.Rescue.Clears != b.Rescue.Clears || !maps.Equal(a.Rescue.Secured, b.Rescue.Secured) {
		p.t.Fatal(label, "lost rescue")
	}
	p.f = b
	p.v = b.step(fieldCommand{Init: true}, time.Unix(1, 0))
}

func (p *pilgrimage) route(destinations ...string) {
	p.t.Helper()
	for _, step := range destinations {
		if q, ok := strings.CutPrefix(step, "quest:"); ok {
			p.claim(q)
		} else if strings.Contains(step, ":") {
			p.turn(step)
		} else {
			p.visit(step)
		}
	}
}

// A roaming patrol can interrupt a hand-in between visiting the NPC
// and submitting the quest. Resolve combat and retry the same interaction.
func (p *pilgrimage) claim(id string) {
	p.t.Helper()
	for _, q := range p.f.questBook {
		if q.ID != id {
			continue
		}
		for range 60 {
			if p.v.Combat {
				p.fight()
				continue
			}
			if !p.f.near(p.f.place(q.NPC)) {
				p.visit(q.NPC)
				continue
			}
			p.turn("quest:" + id)
			if p.f.done(id) {
				return
			}
		}
		break
	}
	p.fail("unclaimed " + id)
}

func (p *pilgrimage) origins() {
	// Creation already opened the founder's first chapter.
	for turns := 0; turns < 480 && p.v.Story.ID != ""; turns++ {
		if p.v.Combat {
			p.fight()
		} else if p.v.Remaining > 0 || p.f.pending != "" {
			p.turn("")
		} else {
			p.turn(p.v.Story.Action)
		}
	}
	if p.f.Chapters["alden"] != len(p.f.story("alden").Steps) {
		p.fail("founder story")
	}
	p.checkpoint("Founder")
	p.route("plot", "mint")
	for _, h := range p.f.heroes[1:3] {
		p.visit("camp")
		p.mission("story", h.ID)
	}
	if len(p.v.Party) != 3 {
		p.fail("party recruitment")
	}
	p.orders()
	p.checkpoint("Founding party")
}

func (p *pilgrimage) orders() {
	for i := range p.f.Progress.Size {
		if i == p.f.Leader {
			continue
		}
		id := p.f.Lineup[i]
		if !p.manual && p.f.Doctrine[id] == 0 {
			p.v = pulse(p.f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: "tactics"}})
			p.ticks++
			p.actions++
		}
		mode := "caster"
		if i == healer {
			mode = "wounded"
		}
		p.v = pulse(p.f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: mode}, Formation: "column"})
		p.ticks++
		p.actions++
		if (p.v.Party[i].Tactic.Mode == 0) != p.manual || p.v.Party[i].Priority != mode || p.v.Formation != "column" {
			p.fail("companion orders " + id)
		}
	}
}

func (p *pilgrimage) vale() {
	p.route("plot", "mint", "bench", "make:coat")
	if p.f.Progress.Weave < 1 {
		p.fail("first weave")
	}
	p.route("mint", "millrace", "warden", "quest:letter", "quest:watch", "hearth", "make:broth", "warden", "quest:soup")
	p.route("market", "buy:mint", "buy:sage", "buy:iron", "buy:iron", "smith", "make:oreblade")
	if p.f.Trades["Blacksmithing"] == 0 || len(p.f.Equipment) == 0 {
		p.fail("first smithing")
	}
	p.turn("equip:" + p.f.Equipment[len(p.f.Equipment)-1].ID)
	p.route("distillery", "make:brew", "well", "farm", "orchard", "herbbed", "farmer", "quest:brew", "apiary", "apple", "moss", "abbey", "cache", "farm", "orchard", "herbbed", "hermit", "quest:nettle", "crossing", "iron", "shaft", "quest:mine", "quest:smith", "silver", "crystal")
	p.checkpoint("Valley trades")
}

func (p *pilgrimage) vaults() {
	p.route("gateway", "dawn", "strongbox", "dusk", "reliquary")
	p.checkpoint("Both bells")
	p.visit("vault_seal")
	for _, e := range p.v.Enemies {
		if e.Kind == "boss" {
			p.turn("engage:" + e.ID)
			break
		}
	}
	for i := 0; i < 180 && p.f.Progress.BossWins == 0; i++ {
		if p.v.Combat {
			p.fight()
		} else {
			p.turn("")
		}
	}
	if p.f.Progress.BossWins != 1 {
		p.fail("queen survived")
	}
	p.route("vault_return", "shaft", "quest:bells", "hermit", "quest:cache", "amber_gate")
	for i := 1; i <= 7 && p.f.lights() != 7; i++ {
		j := 0
		for n := i; n%2 == 0; n /= 2 {
			j++
		}
		p.visit(p.f.court.Wings[j].Site.ID)
	}
	p.checkpoint("Amber Court")
	p.route("amber_arch", "engage:vault_hound")
	for i := 0; i < 300 && p.f.Marks["kill:warden_hound"] == 0; i++ {
		p.fight()
	}
	if p.f.Marks["kill:warden_hound"] == 0 {
		p.fail("Vesper survived")
	}
	p.route("amber_return", "hermit", "quest:orchard", "quest:vesper", "warden", "quest:queen", "market", "buy:flax", "farmer", "quest:cloth", "camp")
	for _, h := range p.f.heroes[3:] {
		p.mission("story", h.ID)
	}
	p.checkpoint("All nine origins")
}

func (p *pilgrimage) farRoads() {
	p.route("market", "buy:trout", "buy:sage", "buy:flax", "buy:mint", "buy:iron", "buy:sage", "bench", "make:guild_riverhide", "make:guild_flaxlinen", "make:guild_ironink")
	for lap := 0; lap < 8 && p.f.tradeLevel("Mining") < 5; lap++ {
		p.route("iron", "silver", "crystal", "barrow")
	}
	p.route("camp", "school:Mining:maker", "smith", "make:press_cargo_sky_alloy", "market", "order:local_cargo_sky_alloy")
	if p.f.Marks["seals"] < 1 || p.f.count("cargo_sky_alloy") < 2 {
		p.fail("first commission")
	}
	p.visit("roads")
	for _, r := range p.f.wild.Regions {
		for _, s := range r.Steps {
			if s.Source != "" {
				p.visit(s.Source)
			}
			p.visit(s.Site)
		}
		p.route(r.ID+"_hint", r.ID+"_cache", r.ID+"_camp")
		if r.ID == "clinker" {
			p.route("clinker_trade", "order:export_cargo_sky_alloy", "order:clinker_trade_barter0")
			if p.f.count("cargo_sky_alloy") != 0 || p.f.Marks["seals"] != 1 {
				p.fail("sky alloy shipment")
			}
		}
		p.checkpoint(r.Name)
	}
	p.visit("rime_back")
}

func (p *pilgrimage) contracts(round int) {
	for _, h := range p.f.heroes {
		p.route("camp", "swap:"+h.ID, "mastery:"+h.ID+":valor")
		p.mission("contract", h.ID)
		if p.f.Marks["contract:"+h.ID] != round {
			p.fail("contract " + h.ID)
		}
	}
	p.visit("camp")
	for _, h := range p.f.heroes[:3] {
		p.turn("swap:" + h.ID)
	}
	p.orders()
	if round == 3 {
		p.checkpoint("All third contracts · Home")
	} else {
		p.checkpoint(fmt.Sprintf("Contracts %d", round))
	}
}

func (p *pilgrimage) returnVoyage(tier int) {
	p.visit("camp")
	if p.v.Frontier.Action != "frontier:reckoning" {
		p.fail("return unavailable")
	}
	p.turn(p.v.Frontier.Action)
	resumed := false
	for i := 0; i < 1300 && p.f.Rescue.Active; i++ {
		switch {
		case p.v.Combat:
			if !resumed && p.f.frontierStage().ID == "cf13" {
				boss := p.f.frontierStage().Patrol
				enemy := p.f.foe(boss)
				if enemy == nil {
					p.fail("missing sentinel")
				}
				p.checkpoint(fmt.Sprintf("Voyage %d in combat", tier+1))
				if restored := p.f.foe(boss); restored == nil || restored.HP != enemy.HP || restored.MaxHP != enemy.MaxHP {
					p.fail("sentinel reset")
				}
				resumed = true
			}
			p.fight()
		case p.v.Remaining > 0 || p.f.pending != "" || p.f.engaging != "":
			p.turn("")
		default:
			p.turn(p.v.Frontier.Action)
		}
	}
	if !resumed || p.f.Rescue.Clears != tier+1 || p.f.Rescue.Active {
		p.fail("return incomplete")
	}
	reward := p.f.Equipment[len(p.f.Equipment)-1]
	if reward.TemplateID != p.f.rescue.Return.Rewards[tier].Base {
		p.fail("wrong voyage reward")
	}
	p.turn("equip:" + reward.ID)
	p.checkpoint(p.f.rescue.Return.TierNames[tier])
}
