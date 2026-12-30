package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Opt in to the long, joined-up expedition independently of the shorter
// component gates. Each seed gets its own company and a fresh save directory.
// KITHLANDS_PILGRIMAGE=2048,2048/manual,7331/bonds,7331/bonds-alt go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1
func TestPilgrimage(t *testing.T) {
	seeds := os.Getenv("KITHLANDS_PILGRIMAGE")
	if seeds == "" {
		t.Skip("set KITHLANDS_PILGRIMAGE to comma-separated world seeds")
	}
	for _, raw := range strings.Split(seeds, ",") {
		option, mode, hasMode := strings.Cut(strings.TrimSpace(raw), "/")
		if hasMode && !slices.Contains([]string{
			"profiles", "profiles-open", "profiles-archivist", "profiles-trios", "profiles-hold", "profiles-relaxed", "profiles-only", "vesper-retry",
			"manual", "bonds", "bonds-alt", "tempest", "tempest-mobile", "tempest-retry",
			"techniques", "techniques-alt", "prepared", "fieldwork", "crossing", "works",
			"network", "toolsmith", "careers", "projects", "grand", "grand-alt", "grand-relaxed", "grand-alt-relaxed",
		}, mode) {
			t.Fatalf("unknown companion setting %q", mode)
		}
		seed, err := strconv.ParseInt(option, 10, 64)
		if err != nil || seed < 1 || seed > 1<<52 {
			t.Fatalf("invalid world seed %q", raw)
		}
		if !hasMode {
			mode = "assisted"
		}
		t.Run(fmt.Sprintf("seed_%d_%s", seed, mode), func(t *testing.T) { runPilgrimage(t, seed, mode) })
	}
}

type pilgrimage struct {
	fittings   *trialFittings
	specialize int
	*campaign
	path        string
	trialDir    string
	saves       int
	bytes       int64
	load, write time.Duration
	previous    float64
	mobile      bool
	prepared    bool
	retry       bool
	tempest     bool
	manual      bool
	profiles    bool
	holdBoss    bool
	vesperRetry bool
	skipBunks   bool
	roadStories bool
	directCoal  string
	shopAtShift bool
	continuous  bool
	bonds       int
}

func pilgrimWorld(t *testing.T, seed int64, founder string) (*fieldSession, string) {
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
	created := pulse(f, fieldCommand{Action: "create:" + founder + ":" + f.hero(founder).Trait + ":Rowan"})
	if created.Creating || len(created.Party) != 1 || created.Level != 1 || created.Story.ID != founder || created.Gold != 0 || created.XP != 0 {
		t.Fatal("invalid starting state", created.Message)
	}
	checkFounderInventory(t, created)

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
	checkFounderInventory(t, loaded.frame(false))
	if loaded.Seed != seed || len(loaded.Foes) != len(loaded.world.Patrols) || len(loaded.Foes) == 0 {
		t.Fatal("seed or patrol initialization")
	}
	for _, e := range loaded.Foes {
		if e.HP > 0 && e.HP != e.MaxHP {
			t.Fatal("damaged starting patrol", e.ID)
		}
	}
	return loaded, path
}

func TestBacklineFounderJourney(t *testing.T) {
	if testing.Short() {
		t.Skip("founder journeys to Amber Court")
	}
	for _, order := range [][3]string{{"mira", "rook", "alden"}, {"rook", "mira", "alden"}} {
		founder := order[0]
		t.Run(founder, func(t *testing.T) {
			f, path := pilgrimWorld(t, 2048, founder)
			p := &pilgrimage{
				campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true},
				profiles: true, path: path,
			}
			p.turn("guide:seen")
			team := [3]string{"alden", "rook", "mira"}
			lineups := [3][3]string{{founder}, {"rook", "mira"}, team}
			for i, id := range order {
				if i > 0 {
					p.visit("camp")
				}
				p.recruit(id)
				p.checkpoint("Recruited " + id)
				if p.f.Founder != founder || p.f.Lineup != lineups[i] || len(p.v.Party) != i+1 || p.v.Party[p.f.Leader].HeroID != founder || !p.v.CanSwap {
					t.Fatalf("after %s: founder %s, lineup %v, leader %d, can swap %t", id, p.f.Founder, p.f.Lineup, p.f.Leader, p.v.CanSwap)
				}
				if i == 0 {
					p.route("trade:learn:Weaving", "plot", "mint")
				}
			}
			p.orders()
			p.vale()
			p.dodgeWarnings = true
			p.followGuardHint = true
			p.reachCourt()
			if p.f.Founder != founder || p.f.Lineup != team || p.f.Lineup[p.f.Leader] != founder || p.f.Progress.BossWins != 1 || p.wipes != 0 {
				p.fail("backline founder journey")
			}
		})
	}
}

func pilgrimagePacing(mode string) (string, bool) {
	switch mode {
	case "grand-relaxed", "grand-alt-relaxed":
		return strings.TrimSuffix(mode, "-relaxed"), true
	default:
		return mode, mode == "profiles-relaxed"
	}
}

func runPilgrimage(t *testing.T, seed int64, setting string) {
	mode, relaxed := pilgrimagePacing(setting)
	start := time.Now()
	loaded, path := pilgrimWorld(t, seed, "alden")
	p := &pilgrimage{
		tempest:     strings.HasPrefix(mode, "tempest"),
		mobile:      mode == "tempest-mobile",
		prepared:    mode == "tempest-mobile" || mode == "tempest" || mode == "prepared",
		retry:       mode == "tempest-retry",
		manual:      mode == "manual",
		profiles:    strings.HasPrefix(mode, "profiles") || mode == "vesper-retry",
		vesperRetry: mode == "vesper-retry",
		campaign:    &campaign{t: t, f: loaded, v: loaded.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true},
		path:        path,
	}
	defer func() { t.Logf("Local quest approaches: %d", p.approaches) }()
	p.skipCounters = mode == "profiles-open"
	p.holdBoss = mode == "profiles-hold"
	p.relaxedParty = relaxed
	p.companionsOnly = mode == "profiles-only" || p.vesperRetry
	if p.profiles || relaxed {
		defer func() {
			t.Logf("IMPACTS seed=%d mode=%s guardian_targets=%d damage=%d peak=%d two_or_less=%d tank_damage=%d tank_healed=%d skipped_counters=%d", seed, setting, p.guardianHits, p.guardianDamage, p.guardianPeak, p.guardianSmall, p.tankHits, p.tankHeals, p.skippedCounters)
			t.Logf("PRESSURE seed=%d mode=%s encounters=%d downs=%d wipes=%d low=%d slow_turns=%d skipped_interrupts=%d", seed, setting, p.encounters, p.downs, p.wipes, p.low, p.slowTurns, p.skippedInterrupts)
		}()
	}
	switch mode {
	case "techniques", "techniques-alt":
		p.specialize = 1
		if mode == "techniques-alt" {
			p.specialize = 2
		}
		p.techniqueHits = map[string]int{}
	case "bonds", "grand":
		p.bonds = 1
	case "bonds-alt", "grand-alt":
		p.bonds = 2
	}
	p.turn("guide:seen")
	loot := os.Getenv("KITHLANDS_PILGRIMAGE_LOOT")
	switch loot {
	case "":
		if mode == "grand" {
			loot = "auto"
		}
	case "manual", "auto", "quest":
	default:
		t.Fatalf("unknown loot setting %q", loot)
	}
	p.collectNearby = loot == "manual" || loot == "auto"
	if loot == "auto" {
		p.turn("loot-auto:on")
		if !p.v.AutoLoot {
			p.fail("could not enable auto-loot")
		}
	}
	p.origins([3]string{"alden", "rook", "mira"})
	if mode == "crossing" {
		p.crossingJourney()
		return
	}
	p.vale()
	if mode == "works" {
		p.guildJourney()
		return
	}
	if mode == "projects" {
		p.tradeJourney()
		return
	}
	if mode == "fieldwork" {
		p.fieldwork()
		return
	}
	p.vaults()
	if p.vesperRetry {
		return
	}
	if p.specialize > 0 {
		p.visit("camp")
		for _, h := range p.f.heroes[:3] {
			p.trainCareer(h.ID)
		}
	}
	if p.bonds > 0 {
		p.memories()
	}
	p.farRoads()
	p.contracts(1)
	if mode == "profiles-trios" {
		p.archivistTrios()
		return
	}
	if mode == "profiles-archivist" {
		p.t.Log("Switching to basic attacks and Auto at the Confluence approach")
		p.companionsOnly = true
		p.archivistReplay()
		return
	}
	p.rescue()
	p.checkpoint("Confluence")
	// The next leg can require every hero to lead. Recover any casualties
	// after the save/reload checkpoint through the same camp action as a player.
	if slices.Contains(p.f.Progress.HP[:p.f.Progress.Size], 0) {
		p.visit("camp")
		if slices.Contains(p.f.Progress.HP[:p.f.Progress.Size], 0) {
			p.fail("camp failed to revive companions")
		}
		p.checkpoint("Recovered company")
	}
	if mode == "grand" || mode == "grand-alt" {
		p.crossingJourney()
		p.visit("camp")
		p.lastLock()
		p.visit("market")
		before := p.f.Gold
		for len(p.v.Surplus) > 0 {
			count := len(p.f.Equipment)
			p.turn("surplus:" + strings.Join(p.v.Surplus, ","))
			if len(p.f.Equipment) >= count {
				p.fail("surplus inventory")
			}
		}
		p.t.Logf("Equipment proceeds %d gold", p.f.Gold-before)
		p.t.Logf("Before workshops: %d gold, %d unclaimed piles, %d selected pickups worth %d gold", p.f.Gold, len(p.f.Drops), p.pilesTaken, p.lootGold)
		p.network(true)
		p.t.Logf("FIRST CLEARS %.1fs in %d encounters with %d actions", p.f.Elapsed, p.encounters, p.actions)
	}
	p.contracts(2)
	if p.specialize > 0 {
		p.turn("difficulty:tempest")
		if !p.f.tempestActive() {
			p.fail("no tempest challenge")
		}
	}
	for i := range p.f.rescue.Return.Tiers {
		p.returnVoyage(i)
	}
	p.contracts(3)
	if mode == "careers" {
		for _, style := range []string{"normal", "tempest"} {
			t.Run(style, func(t *testing.T) { replayCareerContracts(t, p.path, style) })
		}
	}
	if mode == "network" || mode == "toolsmith" {
		p.network(mode == "toolsmith")
	}

	if p.f.Rescue.Active || p.f.Rescue.Clears != len(p.f.rescue.Return.Tiers) || !p.f.canSwap() {
		p.fail("not safely home")
	}
	if p.bonds > 0 {
		for _, q := range p.f.memories {
			if p.f.done(q.ID) != (q.After != "" || q.ID == memoryID(q.Companion, p.bonds-1)) {
				p.fail("incorrect bond history " + q.ID)
			}
		}
	}
	for _, q := range p.f.questBook {
		if !p.f.done(q.ID) {
			p.fail("unfinished " + q.ID)
		}
	}
	for _, h := range p.f.heroes {
		if p.bonds > 0 && (p.f.Marks["kept:"+h.ID] != 3-p.bonds || p.f.Marks["vow:"+h.ID] != p.bonds) {
			p.fail("unkept promise " + h.ID)
		}
		if !p.f.unlocked(h.ID) || p.f.Chapters[h.ID] != len(p.f.story(h.ID).Steps) || p.f.Marks["contract:"+h.ID] < 3 {
			p.fail("incomplete hero " + h.ID)
		}
	}
	for _, r := range p.f.wild.Regions {
		if !p.f.roadCleared(r.ID) || p.f.Marks["cache:"+r.ID+"_cache"] != 1 {
			p.fail("incomplete road " + r.ID)
		}
	}
	// This run started with no inherited XP. Every trade must have been
	// practiced by a hero, including specialists who are now benched.
	for _, trade := range p.v.Professions {
		total := 0
		for id, study := range p.f.Studies {
			if len(study.Primaries) > p.v.PrimaryLimit {
				p.fail("too many professions for " + id)
			}
			total += study.Practice[trade.Name]
		}
		if total == 0 || total != p.f.Trades[trade.Name] {
			p.fail("missing personal practice for " + trade.Name)
		}
	}
	for _, hero := range p.f.heroes {
		track := p.f.Masteries[hero.ID]
		if p.specialize > 0 {
			v := p.f.talentFrame(hero.ID)
			chosen := v.Techniques[p.specialize-1]
			if !chosen.Learned {
				p.fail("untrained technique for " + hero.ID)
			}
			t.Logf("%s rank %d • %d activations", chosen.Name, v.TechniqueRank, p.techniqueHits[chosen.Name])
		}
		t.Logf("%s • personal level %d, training %d, mastery XP %d, path %s", hero.ID, p.f.heroLevel(hero.ID), track.Training, track.XP, track.Path)
	}
	elapsed := time.Since(start)
	t.Logf("TOTAL seed=%d ticks=%d wall=%v ticks/s=%.1f save_count=%d largest_save=%d bytes save_total=%v reload_total=%v combat=%.1f%%", seed, p.ticks, elapsed.Round(time.Millisecond), float64(p.ticks)/elapsed.Seconds(), p.saves, p.bytes, p.write.Round(time.Millisecond), p.load.Round(time.Millisecond), 100*float64(p.combat)/float64(p.ticks))
}

func samePartyOrders(a, b *fieldSession) bool {
	if !maps.Equal(a.Doctrine, b.Doctrine) {
		return false
	}
	if !maps.EqualFunc(a.Profiles, b.Profiles, func(x, y profilePair) bool { return reflect.DeepEqual(x, y) }) {
		return false
	}
	return maps.EqualFunc(a.CareerOrders, b.CareerOrders, func(x, y map[string]careerOrders) bool { return reflect.DeepEqual(x, y) })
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
	if p.continuous {
		return
	}
	begin = time.Now()
	g := testGame(p.t)
	g.chooseFounder = true
	g.talentBand = a.talentBand
	b, err := g.newField(cmp.Or(p.trialDir, fieldShared), p.path)
	if err != nil {
		p.t.Fatal(label, err)
	}
	p.load += time.Since(begin)
	if b.Tempest != a.Tempest || b.Seed != a.Seed || b.FounderName != a.FounderName || b.Lineup != a.Lineup || b.Leader != a.Leader || b.Formation != a.Formation || b.Members != a.Members || b.Progress.HP != a.Progress.HP || b.Progress.XP != a.Progress.XP || b.Gold != a.Gold || b.Elapsed != a.Elapsed {
		p.t.Fatalf("%s changed party, position, growth or clock at reload: %v / %v, HP %v / %v", label, a.Members, b.Members, a.Progress.HP, b.Progress.HP)
	}
	if !maps.Equal(a.Shelves, b.Shelves) || !maps.Equal(a.Prepared, b.Prepared) || !maps.Equal(a.Beds, b.Beds) {
		p.t.Fatal(label, "lost material shelves or fieldwork")
	}
	if !maps.Equal(a.Chapters, b.Chapters) || !maps.Equal(a.Marks, b.Marks) || !maps.Equal(a.Priorities, b.Priorities) || !maps.Equal(a.Masteries, b.Masteries) || !maps.Equal(a.Goods, b.Goods) || !maps.Equal(a.Trades, b.Trades) || !slices.Equal(a.Equipment, b.Equipment) {
		p.t.Fatal(label, "lost progress on reload")
	}
	if !samePartyOrders(a, b) || a.Support != b.Support || !maps.Equal(a.ClassChoices, b.ClassChoices) || !maps.Equal(a.Unlocked, b.Unlocked) || a.Founder != b.Founder || a.Mana != b.Mana || !maps.Equal(a.Cooldowns, b.Cooldowns) {
		p.t.Fatal(label, "lost a cast, training, cooldown, mana or hero on reload")
	}
	if !reflect.DeepEqual(a.Studies, b.Studies) {
		p.t.Fatal(label, "lost profession choices or personal practice")
	}
	if a.Rescue.Index != b.Rescue.Index || a.Rescue.Ready != b.Rescue.Ready || a.Rescue.Active != b.Rescue.Active || a.Rescue.Clears != b.Rescue.Clears || !maps.Equal(a.Rescue.Secured, b.Rescue.Secured) {
		p.t.Fatal(label, "lost rescue")
	}
	p.f = b
	p.v = b.step(fieldCommand{Init: true}, time.Unix(1, 0))
}

// A short skirmish can interrupt an approach and end within one decision
// interval. Confirm arrival before placing a trade, swap or crafting order.
func (p *pilgrimage) visit(id string) {
	p.t.Helper()
	site := p.f.place(id)
	for range 5 {
		p.campaign.visit(id)
		if site.Kind != "rest" && site.Kind != "merchant" && p.f.economy.Stations[site.Kind] == "" || p.f.near(site) {
			return
		}
	}
	p.fail("could not reach " + id)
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
	for _, q := range p.f.openBook() {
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
			p.questReply(id, "complete")
			if p.f.done(id) {
				return
			}
		}
		break
	}
	p.fail("unclaimed " + id)
}

func (p *pilgrimage) origins(team [3]string) {
	// Creation already opened the founder's first chapter.
	p.recruit(team[0])
	p.checkpoint("Founder")
	p.route("trade:learn:Weaving", "plot", "mint")
	for _, id := range team[1:] {
		p.visit("camp")
		p.recruit(id)
	}
	if len(p.v.Party) != 3 || p.f.Lineup != team {
		p.fail("party recruitment")
	}
	if !p.f.allAutomatic() {
		p.fail("recruited party missing default Auto profiles")
	}
	if p.tempest {
		p.turn("difficulty:tempest")
		if !p.v.Difficulty.Tempest {
			p.fail("difficulty did not activate")
		}
	}
	p.orders()
	p.checkpoint("Founding party")
}

func (p *pilgrimage) orders() {
	if p.profiles {
		p.enableProfiles()
		return
	}
	formation := "column"
	if p.prepared || p.specialize > 0 && p.f.level() >= 10 {
		formation = "spread"
	}
	for i := range p.f.Progress.Size {
		if i == p.f.Leader {
			continue
		}
		id := p.f.Lineup[i]
		if p.mobile {
			for range p.f.rules.Tactics[p.f.Company[i].Role] {
				if _, plan := p.f.plan(i); plan.Evade {
					break
				}
				p.v = pulse(p.f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: "tactics"}})
				p.ticks++
				p.actions++
			}
			if _, plan := p.f.plan(i); !plan.Evade {
				p.fail("no mobile plan for " + id)
			}
		}
		if !p.manual && p.f.Doctrine[id] == 0 {
			p.v = pulse(p.f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: "tactics"}})
			p.ticks++
			p.actions++
		}
		mode := "caster"
		if i == healer {
			if p.prepared && p.f.Doctrine[id] == 1 {
				p.v = pulse(p.f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: "tactics"}})
				p.ticks++
				p.actions++
			}
			mode = "wounded"
		}
		p.v = pulse(p.f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: mode}, Formation: formation})
		p.ticks++
		p.actions++
		if (p.v.Party[i].Tactic.Mode == 0) != p.manual || p.v.Party[i].Priority != mode || p.v.Formation != formation {
			p.fail("companion orders " + id)
		}
	}
}

// Visit a real rest site to release primaries. The client must still
// acquire each skill and every level through ordinary server commands.
func (p *pilgrimage) study(first, second string) {
	p.t.Helper()
	if p.v.RestArea == "" {
		p.visit("camp")
	}
	for _, name := range p.v.Party[p.f.Leader].Primaries {
		if name != first && name != second {
			p.turn("trade:forget:" + name)
		}
	}
	for _, name := range []string{first, second} {
		if !slices.Contains(p.v.Party[p.f.Leader].Primaries, name) {
			p.turn("trade:learn:" + name)
		}
		if !p.f.hasProfession(name) {
			p.fail("could not learn " + name)
		}
	}
}

func (p *pilgrimage) learnSecondary(name string) {
	p.t.Helper()
	if p.f.hasProfession(name) {
		return
	}
	for _, trade := range p.v.Professions {
		if trade.Name == name && trade.Train != "" {
			p.turn(trade.Train)
			break
		}
	}
	if !p.f.hasProfession(name) {
		p.fail("could not learn " + name)
	}
}

func (p *pilgrimage) vale() {
	p.study("Weaving", "Blacksmithing")
	p.route("plot", "mint", "bench", "make:coat")
	if p.f.Progress.Weave < 1 {
		p.fail("first weave")
	}
	p.route("mint", "millrace")
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	p.acceptQuest("soup")
	p.visit("hearth")
	p.learnSecondary("Cooking")
	p.route("make:broth", "warden", "quest:soup")
	p.acceptQuest("smith")
	p.acceptQuest("brew")
	p.route("market", "buy:mint", "buy:sage")
	p.forgeStonecut(p.visit)
	p.study("Alchemy", "Blacksmithing")
	p.route("distillery", "make:brew", "well")
	p.study("Leatherworking", "Blacksmithing")
	p.route("farm", "orchard", "herbbed", "farmer", "quest:brew")
	for _, id := range []string{"cloth", "nettle", "cache", "orchard"} {
		p.acceptQuest(id)
	}
	p.route("apiary", "apple")
	p.collectAbbeyNettle()
	p.route("abbey", "cache", "farm", "orchard", "herbbed", "hermit", "quest:nettle", "crossing", "iron")
	p.patrolQuests("mine")
	p.acceptQuest("bells")
	p.route("quarry_road", "quest:smith", "silver", "crystal")
	p.refit()
	p.checkpoint("Valley trades")
}

func (p *pilgrimage) reachCourt() {
	p.route("gateway", "dawn", "strongbox", "dusk", "reliquary", "vault_exit", "shaft", "quest:bells")
	p.acceptQuest("queen")
	p.visit("gateway")
	p.refit()
	p.checkpoint("Both bells")
	if p.retry {
		p.companionsOnly = true
	}
	p.queenFight()
	if p.retry {
		if p.f.Progress.BossWins != 0 || !p.f.canSwap() || !p.f.tempestActive() {
			p.fail("expected the unsupported party to wipe and regroup")
		}
		p.checkpoint("Queen defeat and recall")
		p.companionsOnly = false
		p.prepared = true
		p.orders()
		p.refit()
		p.visit("gateway")
		p.queenFight()
	}
	if p.f.Progress.BossWins != 1 {
		p.fail("queen survived")
	}
	p.route("vault_return", "hermit", "quest:cache", "amber_gate")
	p.followOrchard()
	p.route("hermit", "quest:orchard")
	p.acceptQuest("vesper")
	if p.vesperRetry {
		p.route("camp", "difficulty:tempest")
		if !p.f.tempestActive() {
			p.fail("could not enable Tempest for the Vesper rematch")
		}
	}
	p.visit("amber_gate")
	p.refit()
	p.checkpoint("Amber Court")
}

func (p *pilgrimage) vaults() {
	p.reachCourt()
	if p.vesperRetry {
		p.vesperRematch()
		return
	}
	p.fightVesper()
	if p.f.Marks["kill:warden_hound"] == 0 {
		p.fail("Vesper survived")
	}
	p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	p.patrolQuests("")
	p.visit("camp")
	for _, h := range p.f.heroes[3:] {
		p.recruit(h.ID)
	}
	p.checkpoint("All nine origins")
}

func (p *pilgrimage) fightVesper() {
	wipes := p.wipes
	p.route("amber_arch", "engage:vault_hound")
	for i := 0; i < 300 && p.f.Marks["kill:warden_hound"] == 0 && p.wipes == wipes; i++ {
		p.fight()
	}
}

// Run the opposite policy from the same disk checkpoint without carrying
// its progress, clocks, or casualties into the main journey.
func (p *pilgrimage) vesperControl(fromCamp bool) {
	g := testGame(p.t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, p.path)
	if err != nil {
		p.t.Fatal(err)
	}
	control := pilgrimage{campaign: &campaign{
		t: p.t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)),
		low: 100, companionsOnly: !p.companionsOnly,
	}}
	if f.Progress.HP != p.f.Progress.HP || f.Elapsed != p.f.Elapsed || f.Members != p.f.Members {
		p.t.Fatal("unmatched Vesper control")
	}
	if fromCamp {
		control.visit("amber_gate")
	}
	control.fightVesper()
	won := f.Marks["kill:warden_hound"] == 1
	p.t.Logf("CONTROL camp=%t hp=%v companions_only=%t won=%t downs=%d wipes=%d elapsed=%.1fs", fromCamp, p.f.Progress.HP, control.companionsOnly, won, control.downs, control.wipes, f.Elapsed-p.f.Elapsed)
	if !won || control.wipes != 0 {
		control.fail("Vesper control failed to clear from the matched checkpoint")
	}
}

func (p *pilgrimage) vesperRematch() {
	before := p.wipes
	p.vesperControl(false)
	p.fightVesper()
	if p.wipes != before+1 || p.f.Marks["kill:warden_hound"] != 0 {
		p.fail("expected defeat against Vesper before rematch")
	}
	p.checkpoint("Recovered at camp after Vesper")
	p.companionsOnly = false
	p.vesperControl(true)
	p.visit("amber_gate")
	p.fightVesper()
	if p.wipes != before+1 || p.f.Marks["kill:warden_hound"] != 1 {
		p.fail("active rematch failed")
	}
	p.visit("amber_return")
	p.checkpoint("Vesper rematch won")
}

func (p *pilgrimage) farRoads() {
	p.study("Leatherworking", "Blacksmithing")
	p.route("market", "buy:trout", "buy:sage", "buy:flax", "buy:mint", "buy:iron", "buy:sage", "buy:flax", "bench", "make:guild_riverhide")
	p.learnSecondary("First Aid")
	before := p.f.secondarySkill("First Aid")
	p.turn("make:bandage")
	if p.f.secondarySkill("First Aid") <= before {
		p.fail("did not gain First Aid skill at the workbench")
	}
	p.study("Tailoring", "Enchanting")
	p.route("bench", "make:guild_flaxlinen", "make:guild_ironink")
	for lap := 0; lap < 8 && (p.f.tradeLevel("Mining") < 5 || p.f.count("silver") < 3 || p.f.count("starslate") < 2); lap++ {
		p.route("iron", "silver", "crystal", "barrow")
	}
	p.route("camp", "school:Mining:maker", "smith", "make:press_cargo_sky_alloy", "market", "order:local_cargo_sky_alloy")
	shipment := p.f.count("cargo_sky_alloy")
	if p.f.Marks["seals"] < 1 || shipment < 2 {
		p.fail(fmt.Sprintf("first commission (cargo %d, mining %d, path %d, silver %d, slate %d)", shipment, p.f.tradeLevel("Mining"), p.f.artisanPath("Mining"), p.f.count("silver"), p.f.count("starslate")))
	}
	p.visit("roads")
	for _, r := range p.f.wild.Regions {
		// At high power an ambush can start and finish in the same input
		// interval. Confirm each story mark instead of assuming arrival.
		for n, s := range r.Steps {
			for attempt := 0; attempt < 4 && p.f.wildStep(r) == n; attempt++ {
				if attempt > 0 {
					p.t.Logf("retry %s after %s", s.Site, p.v.Message)
				}
				if s.Source != "" && (attempt == 0 || !p.f.hasRouteSupply(s)) {
					p.visit(s.Source)
				}
				p.visit(s.Site)
				p.answerWildStory(r, n)
			}
			if p.f.wildStep(r) != n+1 {
				p.fail("wild story " + s.Site)
			}
		}
		cache := r.ID + "_cache"
		for _, part := range []struct{ site, mark string }{{r.ID + "_hint", "clue:" + cache}, {cache, "cache:" + cache}} {
			for attempt := 0; attempt < 8 && p.f.Marks[part.mark] == 0; attempt++ {
				p.visit(part.site)
			}
			if p.f.Marks[part.mark] != 1 {
				p.fail("missing " + part.mark)
			}
		}
		p.visit(r.ID + "_camp")
		if r.ID == "clinker" {
			p.route("clinker_trade", "order:export_cargo_sky_alloy", "order:clinker_trade_barter0")
			if p.f.count("cargo_sky_alloy") != shipment-2 || p.f.Marks["seals"] != 1 {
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
		if p.specialize > 0 {
			p.trainCareer(h.ID)
		}
		if p.profiles {
			p.enableProfiles()
		}
		p.refit()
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
	p.refit()
	p.startFrontier("frontier:accept:voyage", "frontier:reckoning")
	resumed := false
	retried := false
	for i := 0; i < 1300; i++ {
		if !p.f.Rescue.Active {
			if retried || !p.f.Rescue.Reckoning || p.f.Rescue.Clears != tier || !p.f.canSwap() {
				break
			}
			// A wipe preserves secured stages. Reload at camp, fan out and try
			// once from the checkpoint, without granting gear, heals or XP.
			retried = true
			p.checkpoint(fmt.Sprintf("Voyage %d defeat", tier+1))
			p.v = pulse(p.f, fieldCommand{Formation: "spread"})
			p.ticks++
			p.actions++
			if p.v.Formation != "spread" || p.v.Frontier.Action != "frontier:reckoning" {
				p.fail("cannot regroup for voyage")
			}
			p.turn(p.v.Frontier.Action)
			continue
		}
		switch {
		case p.v.Combat:
			if !resumed && p.f.frontierStage().ID == "cf13" {
				boss := p.f.frontierStage().Patrol
				enemy := p.f.foe(boss)
				if enemy == nil {
					p.fail("missing sentinel")
				}
				p.checkpoint(fmt.Sprintf("Voyage %d in combat", tier+1))
				study := os.Getenv("KITHLANDS_SPAN_REPLAY")
				if (tier == 1 && study == "1") || (tier < 2 && study == "profiles") {
					for _, formation := range []string{"column", "wedge", "spread"} {
						p.replayWarnings(boss, formation, true, false)
						if study == "profiles" {
							p.replayWarnings(boss, formation, true, true)
						}
					}
				}
				if restored := p.f.foe(boss); restored == nil || restored.HP != enemy.HP || restored.MaxHP != enemy.MaxHP {
					p.fail("sentinel reset")
				}
				resumed = true
			}
			p.fight()
		case p.v.Remaining > 0 || p.f.pending != "" || p.f.engaging != "":
			p.turn("")
		default:
			p.followFrontier()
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

func (p *pilgrimage) recruit(id string) {
	if p.v.Story.ID == "" {
		p.turn("story:" + id)
	}
	if p.v.Story.ID != id {
		p.fail("cannot enter " + id)
	}
	for range 480 {
		switch {
		case p.v.Story.ID == "":
			if !p.f.completedOrigin(id) {
				p.fail("recruitment " + id)
			}
			return
		case p.v.Combat:
			p.fight()
		case p.f.pending != "" || p.v.Remaining > 0:
			p.turn("")
		case p.v.Trial != nil:
			p.turn(p.v.Trial.Serial + "guide")
		default:
			c := p.v.Council
			if p.bonds > 0 && c != nil && len(c.Replies) == 2 && strings.HasPrefix(c.Replies[0].ID, "pledge:") {
				p.turn("reply:" + c.Replies[p.bonds-1].ID)
			} else if p.bonds > 0 && c != nil && len(c.Replies) == 3 && strings.HasPrefix(c.Replies[0].ID, "vow:") {
				answer := p.f.vow(p.f.story(id)).Correct
				if p.bonds == 2 {
					answer = (answer + 1) % 3
				}
				p.turn("reply:" + c.Replies[answer].ID)
			} else {
				p.turn(p.storyCommand())
			}
		}
	}
	p.fail("recruitment timeout " + id)
}

func (p *pilgrimage) memories() {
	for _, h := range p.f.heroes {
		p.route("camp", "swap:"+h.ID)
		p.study("Alchemy", "Enchanting")
		if p.f.memoryBranch(h.ID) != p.bonds-1 || p.f.Marks[fmt.Sprintf("pledge:%s:%d", h.ID, p.bonds-1)] == 0 {
			p.fail("pledge missing " + h.ID)
		}
		chapters := 0
		for _, q := range p.f.memories {
			if q.Companion != h.ID || !p.f.memoryAvailable(q) {
				continue
			}
			p.t.Logf("Bond %s · %s", q.ID, q.Name)
			p.visit(q.NPC)
			p.acceptQuest(q.ID)
			if p.f.Marks["accepted:"+q.ID] != 1 || p.f.Pinned != q.ID {
				p.fail("did not accept " + q.ID)
			}
			switch {
			case q.Item != "":
				p.supply(q.Item, q.Goal)
				if p.f.needsInvestigation(q) {
					p.approachQuest("use:" + q.To)
					p.visit(q.To)
					if p.f.needsInvestigation(q) {
						p.fail("missing finding " + q.ID)
					}
				}
			case strings.HasPrefix(q.Event, "craft:"):
				recipe := strings.TrimPrefix(q.Event, "craft:")
				if recipe == "pie" {
					for p.f.tradeLevel("Cooking") < 2 {
						before := p.f.tradeXP("Cooking")
						p.supply("mint", 1)
						p.supply("brook", 1)
						p.route("hearth", "make:broth")
						if p.f.tradeXP("Cooking") <= before {
							p.fail("could not train Cooking for " + q.ID)
						}
					}
				}
				for _, r := range p.f.economy.Recipes {
					if r.ID != recipe {
						continue
					}
					for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
						p.supply(id, r.Needs[id]*q.Goal)
					}
					p.visit(q.To)
					for range q.Goal {
						p.turn("make:" + recipe)
					}
				}
			case strings.HasPrefix(q.Event, "kill:"):
				p.memoryHunt(q)
			}
			if p.f.progress(q) < q.Goal {
				p.fail("insufficient progress " + q.ID)
			}
			p.claim(q.ID)
			chapters++
		}
		if chapters != 3 {
			p.fail("wrong number of chapters " + h.ID)
		}
		p.checkpoint("Bonds " + h.ID)
	}
	p.visit("camp")
	for _, h := range p.f.heroes[:3] {
		p.turn("swap:" + h.ID)
	}
	p.orders()
}

func (p *pilgrimage) supply(item string, goal int) {
	if p.f.count(item) >= goal {
		return
	}
	if p.f.economy.Vendor[item] > 0 {
		p.visit("market")
		for range goal - p.f.count(item) {
			p.turn("buy:" + item)
		}
	} else {
		for _, id := range slices.Sorted(maps.Keys(p.f.economy.Nodes)) {
			if p.f.economy.Nodes[id].Item != item || !p.f.near(p.f.place(id)) && len(p.f.mesh.route(p.f.anchor(), p.f.place(id).point)) == 0 {
				continue
			}
			for range 500 {
				if p.f.count(item) >= goal {
					return
				}
				if p.v.Combat {
					p.fight()
				} else if p.f.Refill[id] > p.f.Elapsed {
					p.turn("")
				} else {
					p.visit(id)
				}
			}
		}
	}
	if p.f.count(item) < goal {
		p.fail("need " + item)
	}
}

func (p *pilgrimage) memoryHunt(q questDef) {
	if len(q.Patrols) > 0 {
		p.followPatrol(q)
		return
	}
	kind := strings.TrimPrefix(q.Event, "kill:")
	var exit string
	switch kind {
	case "boss":
		p.route("gateway", "vault_seal")
		exit = "vault_return"
	case "warden_hound":
		p.route("amber_gate", "amber_arch")
		exit = "amber_return"
	default:
		p.visit(q.To)
	}
	for range 500 {
		if p.v.Combat {
			p.fight()
			continue
		}
		if p.f.progress(q) >= q.Goal {
			if exit != "" {
				p.visit(exit)
			}
			return
		}
		action := ""
		if p.f.engaging == "" && p.f.pending == "" {
			for _, e := range p.v.Enemies {
				if e.Kind == kind && e.HP > 0 && e.dist(p.f.anchor()) < 26 {
					action = "engage:" + e.ID
					break
				}
			}
		}
		p.turn(action)
	}
	p.fail("hunt " + q.ID)
}

// Use only earned gear the satchel reports as a net upgrade. Re-read after
// each equip because crossing a set threshold can change the next comparison.
func (p *pilgrimage) refit() {
	if !p.prepared {
		return
	}
	for range 60 {
		best := ""
		score := 0
		for _, g := range p.v.Inventory {
			if g.GearDetails == nil || g.Change == nil {
				continue
			}
			d := g.Change
			if min(d.Power, d.Armor, d.Mana, d.Haste, d.Ward) >= 0 && d.Power+d.Armor+d.Mana+d.Haste+d.Ward > score {
				score = d.Power + d.Armor + d.Mana + d.Haste + d.Ward
				best = g.ID
			}
		}
		if best == "" {
			return
		}
		if p.v.Combat {
			p.fight()
			continue
		}
		p.turn("equip:" + best)
	}
	p.fail("gear selection stalled")
}

func (p *pilgrimage) queenFight() {
	p.visit("vault_seal")
	for _, e := range p.v.Enemies {
		if e.Kind == "boss" {
			p.turn("engage:" + e.ID)
			break
		}
	}
	for i := 0; i < 180 && p.f.Progress.BossWins == 0 && p.f.anchor().X > 150; i++ {
		if p.v.Combat {
			p.fight()
		} else {
			p.turn("")
		}
	}
}

// Both technique routes pick identical core talents. They differ only in
// their final choice, earned after reaching the individual training threshold.
func (p *pilgrimage) trainCareer(id string) {
	v := p.f.talentFrame(id)
	if v.TechniqueRank == 0 || v.Techniques[p.specialize-1].Learned {
		return
	}
	for _, n := range []int{0, 1, 4, 5} {
		if v.Choices[n].Action == "" {
			p.fail("unavailable core " + id)
		}
		p.turn(v.Choices[n].Action)
		v = p.f.talentFrame(id)
	}
	p.turn(v.Techniques[p.specialize-1].Action)
	if !p.f.talentFrame(id).Techniques[p.specialize-1].Learned {
		p.fail("technique failed " + id)
	}
}

func TestFounderInvestigations(t *testing.T) {
	mode := os.Getenv("KITHLANDS_INVESTIGATIONS")
	if mode == "" {
		t.Skip("set KITHLANDS_INVESTIGATIONS to solo, guided, mixed or untrained")
	}
	if mode != "solo" && mode != "guided" && mode != "mixed" && mode != "untrained" {
		t.Fatal("expected solo, guided, mixed or untrained")
	}
	for _, story := range fresh(t).memories {
		if story.After != "" {
			continue
		}
		t.Run(story.ID, func(t *testing.T) {
			f, path := pilgrimWorld(t, 2048, story.Companion)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}, path: path, bonds: 1}
			if story.ID == memoryID(story.Companion, 1) {
				p.bonds = 2
			}
			p.recruit(story.Companion)
			if mode != "solo" {
				for _, id := range f.world.Approaches[story.NPC].Practice {
					if f.approachAdvice(f.place(story.NPC)) == "" {
						break
					}
					p.patrolQuests(id)
				}
				if f.questAdvice(story) != "" {
					for _, h := range f.heroes[:3] {
						if f.roleIndex(f.roleOrder(h.Role)) < 0 {
							p.visit("camp")
							p.recruit(h.ID)
						}
					}
					p.visit("camp")
					p.orders()
				}
			}
			p.visit(story.NPC)
			p.acceptQuest(story.ID)
			start, level := f.Elapsed, f.level()
			p.harvestInvestigation(story, mode)
			p.approachQuest("use:" + story.To)
			p.visit(story.To)
			if f.hostStatus(story) != "ready" {
				p.fail("did not investigate " + story.ID)
			}
			p.claim(story.ID)
			t.Logf("%s accepted=%d authored=%d party=%d elapsed=%.1f low=%d downs=%d pickups=%d", story.ID, level, story.Level, f.Progress.Size, f.Elapsed-start, p.low, p.downs, p.pilesTaken)
		})
	}
}

func (p *pilgrimage) harvestInvestigation(q questDef, mode string) {
	f := p.f
	trade := f.economy.Nodes[q.To].Profession
	if mode != "untrained" && trade != "" && !f.hasProfession(trade) {
		for _, name := range slices.Sorted(maps.Keys(f.school.Primary)) {
			if name == trade || slices.Contains(f.school.Primary[name], trade) {
				p.turn("trade:learn:" + name)
				break
			}
		}
	}
	for range 420 {
		bed := f.Beds[q.To]
		switch {
		case f.deliveryCount(q) >= q.Goal:
			return
		case p.v.Combat:
			p.fight()
		case (mode == "mixed" || mode == "untrained") && len(q.Salvage) > 0 && p.followSupplyLead(q):
			continue
		case mode == "untrained" && trade != "" && !f.hasProfession(trade):
			p.fail("no local supply route for " + q.ID)
		case f.Refill[q.To] > f.Elapsed || bed.Watered && bed.Due > f.Elapsed:
			p.turn("")
		default:
			p.visit(q.To)
		}
	}
	p.fail("did not gather " + q.Item)
}

func (p *pilgrimage) followSupplyLead(q questDef) bool {
	index := slices.IndexFunc(p.v.Quests, func(row journalEntry) bool { return row.ID == q.ID })
	if index < 0 {
		p.fail("missing investigation " + q.ID)
	}
	row := p.v.Quests[index]
	if row.TrophySite != nil {
		p.collectSupply(q, row.TrophySite)
		return true
	}
	if row.Action != "use:"+q.SearchArea {
		return false
	}
	area := p.f.place(q.SearchArea)
	switch {
	case p.f.engaging != "":
		p.turn("")
	case !p.f.near(area):
		p.approachQuest(row.Action)
	default:
		for _, id := range q.Salvage {
			if e := p.f.foe(id); e != nil && e.dist(area.point) <= salvageRadius {
				p.turn("engage:" + id)
				return true
			}
		}
		p.turn("")
	}
	return true
}

func (p *pilgrimage) collectSupply(q questDef, site *fieldSite) {
	if p.f.anchor().dist(site.point) > lootSight {
		p.input(fieldCommand{Go: true, point: site.point})
		return
	}
	for _, pile := range p.v.Loot {
		if pile.ID != site.ID {
			continue
		}
		if pile.QuestItems[q.Item] != q.Name {
			p.fail("unmarked supply for " + q.ID)
		}
		if !pile.Near {
			p.turn("approach-loot:" + pile.ID)
			return
		}
		before := p.f.deliveryCount(q)
		p.turn("loot:" + pile.ID + ":" + q.Item)
		if p.f.deliveryCount(q) <= before {
			p.fail("missing pickup credit for " + q.ID)
		}
		p.pilesTaken++
		return
	}
	p.fail("missing tracked pile for " + q.ID)
}

func TestPilgrimagePacing(t *testing.T) {
	for _, tc := range []struct {
		setting, mode string
		relaxed       bool
	}{
		{"grand", "grand", false},
		{"grand-alt", "grand-alt", false},
		{"grand-relaxed", "grand", true},
		{"grand-alt-relaxed", "grand-alt", true},
		{"profiles-relaxed", "profiles-relaxed", true},
		{"profiles-open", "profiles-open", false},
	} {
		mode, relaxed := pilgrimagePacing(tc.setting)
		if mode != tc.mode || relaxed != tc.relaxed {
			t.Errorf("%s got mode %q relaxed %t, want %q relaxed %t", tc.setting, mode, relaxed, tc.mode, tc.relaxed)
		}
	}
}

func TestPilgrimageProfilePacing(t *testing.T) {
	for _, slow := range []bool{false, true} {
		f, i := veteranGuardian(t)
		f.markCast(&f.Foes[i], "danger", 2.5, 4, f.anchor())
		c := campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100, relaxedParty: slow, actions: 1}
		if !c.v.Combat || c.v.Skills[4].ID != "interrupt" || c.v.Skills[4].Reason != "" {
			t.Fatal("expected an interrupt window", c.v.Target, c.v.Skills[4])
		}
		c.fight()
		if slow {
			if c.ticks != 15 || c.slowTurns != 1 || c.skippedInterrupts != 1 {
				t.Fatal("expected slower combat and one missed interrupt", c.ticks, c.slowTurns, c.skippedInterrupts)
			}
		} else if c.ticks != 9 || c.slowTurns != 0 || c.skippedInterrupts != 0 {
			t.Fatal("baseline changed", c.ticks, c.slowTurns, c.skippedInterrupts)
		}
	}
	c := campaign{relaxedParty: true, v: fieldFrame{Party: make([]fieldMember, 3)}}
	if c.slowDecision() {
		t.Fatal("full company travel slowed")
	}
	c.v.Combat = true
	c.v.Party = c.v.Party[:2]
	if c.slowDecision() {
		t.Fatal("smaller party combat slowed")
	}
}

// Take the same party through the wardens before testing four responses.
// Change one input at a time after loading the fight from disk.
func (p *pilgrimage) archivistReplay() {
	p.visit("camp")
	p.startFrontier("frontier:accept:rescue", "frontier:go")
	p.rescueRoute(true)
	if p.f.Target != "cf_boss" || !p.v.Combat {
		p.fail("did not reach the Archivist")
	}
	p.checkpoint("Archivist")
	if mode := os.Getenv("KITHLANDS_WARNING_DELAYS"); mode == "1" || mode == "single" {
		p.warningDelays(mode == "single")
	}
	downs := map[string]int{}
	for _, style := range []string{"previous", "basic", "open", "regular"} {
		g := testGame(p.t)
		g.chooseFounder = true
		f, err := g.newField(fieldShared, p.path)
		if err != nil {
			p.t.Fatal(err)
		}
		if f.Progress.HP != p.f.Progress.HP || f.Members != p.f.Members || f.Elapsed != p.f.Elapsed || f.Mana != p.f.Mana || !maps.Equal(f.Cooldowns, p.f.Cooldowns) {
			p.t.Fatal("unmatched Archivist replay")
		}
		f.graveyards = true
		if style == "previous" {
			f.rules.Resonance.WoundPercent = 0
		}
		c := campaign{t: p.t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, companionsOnly: style == "previous" || style == "basic", skipCounters: style == "open"}
		for range 400 {
			if c.wipes > 0 || f.foe("cf_boss") == nil {
				break
			}
			c.fight()
		}
		if c.companionsOnly && c.tankBasics == 0 {
			c.fail("no tank basic attacks in Archivist replay")
		}
		downs[style] = c.downs
		won := c.wipes == 0 && f.Rescue.Secured["cf_boss"]
		p.t.Logf("ARCHIVIST seed=%d team=%s style=%s won=%t low=%d downs=%d wipes=%d hits=%d damage=%d seconds=%.1f", f.Seed, strings.Join(f.Lineup[:], "-"), style, won, c.low, c.downs, c.wipes, c.guardianHits, c.guardianDamage, f.Elapsed-p.f.Elapsed)
		if !won && (c.wipes == 0 || style == "regular") {
			c.fail("incomplete Archivist replay")
		}
		if p.companionsOnly && style == "basic" && c.wipes > 0 {
			p.retryArchivist(f)
		}
	}
	if p.companionsOnly && (p.f.Seed == 9107 || p.f.Seed == 2048) {
		if downs["basic"] <= downs["previous"] || downs["regular"] != 0 {
			p.t.Fatalf("lost counterplay on seed %d: %v", p.f.Seed, downs)
		}
	}
}

func (p *pilgrimage) retryArchivist(f *fieldSession) {
	p.t.Helper()
	if f.Rescue.Active || f.anchor() != f.rules.Spawn || f.Rescue.Index != p.f.Rescue.Index || f.Rescue.Secured["cf_boss"] {
		p.t.Fatal("lost rescue stage after defeat", f.Rescue)
	}
	path := filepath.Join(p.t.TempDir(), "rescue.json")
	if err := f.save(path); err != nil {
		p.t.Fatal(err)
	}
	run, err := f.newField(fieldShared, path)
	if err != nil {
		p.t.Fatal(err)
	}
	run.graveyards = true
	c := campaign{t: p.t, f: run, v: run.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}
	if c.v.Frontier.Action != "frontier:go" || run.Rescue.Index != f.Rescue.Index || !maps.Equal(run.Rescue.Secured, f.Rescue.Secured) {
		c.fail("lost rescue on reload")
	}
	for _, id := range p.f.frontierStage().Wardens {
		if !run.Rescue.Secured[id] {
			c.fail("lost warden " + id)
		}
	}
	checkpoint := run.frontierCheckpoint()
	c.input(fieldCommand{Action: c.v.Frontier.Action})
	if !run.Rescue.Active || run.anchor() != run.place(checkpoint).point {
		c.fail("wrong rescue checkpoint")
	}
	c.rescueRoute(false)
	c.input(fieldCommand{Action: "reply:frontier:claim"})
	if c.wipes != 0 || !c.v.Frontier.Done || run.count(run.rescue.Reward.ID) != 1 {
		c.fail("invalid rescue retry reward")
	}
	p.t.Logf("RESUMED seed=%d checkpoint=%s downs=%d compass=%d", run.Seed, checkpoint, c.downs, run.count(run.rescue.Reward.ID))
}

// All teams start from the same earned camp save after the first contracts.
// Travel with the normal rotation, then branch only once the wardens fall.
func (p *pilgrimage) archivistTrios() {
	eachDefaultTrio(p.t, func(t *testing.T, team [3]string) {
		g := testGame(t)
		g.chooseFounder = true
		f, err := g.newField(fieldShared, p.path)
		if err != nil {
			t.Fatal(err)
		}
		trial := pilgrimage{
			campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100},
			profiles: true, path: filepath.Join(t.TempDir(), "fight.json"),
		}
		for _, id := range team {
			trial.turn("swap:" + id)
		}
		if f.Lineup != team {
			trial.fail("wrong trio at camp")
		}
		trial.orders()
		trial.archivistReplay()
	})
}
