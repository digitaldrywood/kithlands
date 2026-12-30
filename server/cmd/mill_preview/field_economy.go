package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type fieldItem struct {
	ManualSupply bool           `json:"manual_supply,omitempty"`
	Share        *supplyTargets `json:"share,omitempty"`
	WatchWard    int            `json:"watch_ward,omitempty"`
	Dispel       string         `json:"dispel,omitempty"`
	RestoreMana  int            `json:"restore_mana,omitempty"`
	UseBlock     string         `json:"use_block,omitempty"`
	itemAttributes
	Use         string    `json:"use,omitempty"`
	Source      string    `json:"source,omitempty"`
	Delivery    string    `json:"delivery,omitempty"`
	Serve       string    `json:"serve,omitempty"`
	Heirloom    string    `json:"heirloom,omitempty"`
	Relic       string    `json:"relic,omitempty"`
	Design      string    `json:"design,omitempty"`
	Lot         *guildLot `json:"lot,omitempty"`
	QuestSale   *guildLot `json:"quest_sale,omitempty"`
	SaleCommand string    `json:"sale_command,omitempty"`
	PriceTip    string    `json:"price_tip,omitempty"`
	Form        string    `json:"form,omitempty"`
	Regalia     string    `json:"regalia,omitempty"`
	*GearDetails
	TemplateID  string `json:"template_id,omitempty"`
	Locked      bool   `json:"locked,omitempty"`
	PackID      string `json:"pack_id,omitempty"`
	OwnerID     string `json:"owner_id,omitempty"`
	SetName     string `json:"set_name,omitempty"`
	Upgrade     int    `json:"upgrade,omitempty"`
	Gem         string `json:"gem,omitempty"`
	Enchant     string `json:"enchant,omitempty"`
	Mana        int    `json:"mana,omitempty"`
	ArmorType   string `json:"armor_type,omitempty"`
	Requirement string `json:"requirement,omitempty"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Slot        string `json:"slot"`
	Rarity      string `json:"rarity"`
	Role        string `json:"role"`
	Reworks     int    `json:"reworks,omitempty"`
	Affix       string `json:"affix"`
	Description string `json:"description"`
	Power       int    `json:"power"`
	Armor       int    `json:"armor"`
	Value       int    `json:"value"`
	Quantity    int    `json:"quantity"`
	Equipped    bool   `json:"equipped"`
	Level       int    `json:"level"`
}
type fieldRecipe struct {
	glassMould   int
	bridle       int
	sittingPan   int
	benchLessons []string
	teacher      interface {
		forHero(string) questDef
		discoverySteps(*fieldSession) []string
	}
	rareInput     bool
	pairedRelic   bool
	SkillRequired int    `json:"skill_required,omitempty"`
	Difficulty    string `json:"difficulty,omitempty"`
	SkillHint     string `json:"skill_hint,omitempty"`
	pattern       *gearPattern
	Pattern       bool           `json:"pattern,omitempty"`
	Learned       bool           `json:"learned,omitempty"`
	Source        string         `json:"source,omitempty"`
	Technique     *techniqueView `json:"technique,omitempty"`
	Reserved      bool           `json:"reserved,omitempty"`
	BatchReview   *guildLot      `json:"batch_review,omitempty"`
	KeepReview    *guildLot      `json:"keep_review,omitempty"`
	CanKeep       bool           `json:"can_keep,omitempty"`
	Provision     bool           `json:"provision,omitempty"`
	Full          bool           `json:"full,omitempty"`
	Trophy        string         `json:"trophy,omitempty"`
	Hunting       bool           `json:"hunting,omitempty"`
	Quarry        string         `json:"quarry,omitempty"`
	Project       *projectCard   `json:"project,omitempty"`
	Lot           *guildLot      `json:"lot,omitempty"`
	QualityRange  string         `json:"quality_range,omitempty"`
	HigherRecipe  string         `json:"higher_recipe,omitempty"`
	fittedOutput  *fieldItem
	directUpgrade bool
	NoUpgrade     bool   `json:"no_upgrade,omitempty"`
	Replacement   string `json:"replacement,omitempty"`
	lesson        *hollowLesson
	LessonSource  string         `json:"lesson_source,omitempty"`
	Description   string         `json:"description,omitempty"`
	Quality       int            `json:"quality,omitempty"`
	StationName   string         `json:"station_name"`
	Icon          string         `json:"icon"`
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Station       string         `json:"station"`
	Ingredients   string         `json:"ingredients"`
	Stocked       bool           `json:"stocked,omitempty"`
	CanMake       bool           `json:"can_make"`
	Profession    string         `json:"profession"`
	Needs         map[string]int `json:"needs"`
	Level         int            `json:"level"`
	Output        string         `json:"output"`
}
type profession struct {
	First *workStep `json:"first,omitempty"`
	secondaryCard
	Suggested string `json:"suggested,omitempty"`
	enrollment
	Path   string `json:"path,omitempty"`
	Choice bool   `json:"choice,omitempty"`

	Specialty string `json:"specialty"`
	Icon      string `json:"icon"`
	Name      string `json:"name"`
	Level     int    `json:"level"`
	XP        int    `json:"xp"`
}

type fieldBank struct {
	Shelves     map[string]string `json:"shelves,omitempty"`
	PackFilters map[string]string `json:"pack_filters,omitempty"`
	BagOrder    string            `json:"bag_order,omitempty"`
	Vault       []fieldItem       `json:"gear_vault,omitempty"`
	RouteLoot   bool              `json:"route_loot,omitempty"`
	BagTiers    map[string]int    `json:"bag_tiers,omitempty"`
	Cuttings    map[string]string `json:"cuttings,omitempty"`
	PackedMeal  string            `json:"packed_meal,omitempty"`
	Hunting     map[string]int    `json:"hunting,omitempty"`
	Portable    kitLedger         `json:"portable,omitzero"`

	Prospecting  seamLedger          `json:"prospecting,omitzero"`
	FarmTurn     int                 `json:"farm_turn,omitempty"`
	Lines        map[string]lineRun  `json:"lines,omitempty"`
	LastCrop     map[string]string   `json:"last_crop,omitempty"`
	Prepared     map[string]bool     `json:"prepared,omitempty"`
	Samples      map[string][]string `json:"samples,omitempty"`
	Beds         map[string]farmBed
	Goods        map[string]int
	Equipment    []fieldItem
	Trades       map[string]int
	Refill       map[string]float64
	Buffs        map[string]float64
	MealPulses   int `json:"meal_pulses,omitempty"`
	Serial       int
	OpeningRolls int `json:"opening_rolls"`
}

type marketView struct {
	RecipePlan     *recipePlan          `json:"recipe_plan,omitempty"`
	CraftWearers   map[string]string    `json:"craft_wearers,omitempty"`
	Storage        *storageView         `json:"storage,omitempty"`
	Services       map[string]fieldSite `json:"services,omitempty"`
	MerchantPrices map[string]int       `json:"merchant_prices,omitempty"`
	Workshop       *workshopGuide       `json:"workshop,omitempty"`
	Benefits       []boonCard           `json:"benefits,omitempty"`
	Kits           []kitCard            `json:"kits"`
	Tools          []toolCard           `json:"tools,omitempty"`
	Works          []worksCard          `json:"works,omitempty"`
	Orders         []orderCard          `json:"orders,omitempty"`
	Market         string               `json:"market,omitempty"`
	Seals          int                  `json:"seals,omitempty"`

	Rework      []affixChoice `json:"rework,omitempty"`
	GearSlots   []gearSlot    `json:"gear_slots"`
	Surplus     []string      `json:"surplus"`
	Reclaim     string        `json:"reclaim,omitempty"`
	StationName string        `json:"station_name"`
	Inventory   []fieldItem   `json:"inventory"`
	Shop        []fieldItem   `json:"shop"`
	Professions []profession  `json:"professions"`
	Recipes     []fieldRecipe `json:"recipes"`
	Station     string        `json:"station"`
	Vendor      bool          `json:"vendor"`
}

func (f *fieldSession) count(id string) int {
	switch id {
	case "mint":
		return f.Progress.Herbs
	case "flax":
		return f.Progress.Crops
	case "potion":
		return f.Progress.Potions
	default:
		return f.Goods[id]
	}
}

func (f *fieldSession) setCount(id string, count int) {
	switch id {
	case "mint":
		f.Progress.Herbs = count
	case "flax":
		f.Progress.Crops = count
	case "potion":
		f.Progress.Potions = count
	default:
		if f.Goods == nil {
			f.Goods = make(map[string]int)
		}
		f.Goods[id] = count
	}
	if count == 0 {
		f.recordRouteSupply(id, "")
	}
	f.dirty = true
}
func (f *fieldSession) take(id string, count int) bool {
	if count <= 0 || f.count(id) < count {
		return false
	}
	f.setCount(id, f.count(id)-count)
	return true
}
func (f *fieldSession) give(id string, count int) {
	if count <= 0 {
		return
	}
	f.setCount(id, f.count(id)+count)
	f.questItem(id, count)
}

type starterRewards struct {
	OrdinaryThrough   int    `json:"ordinary_through"`
	MaxCoinMultiplier int    `json:"max_coin_multiplier"`
	MaxRarity         string `json:"max_rarity"`
	StatCapThrough    int    `json:"stat_cap_through"`
	StatCap           int    `json:"stat_cap"`
	Heirloom          string
}

type economyRules struct {
	firstWork            firstWorkGuide
	valeSources          map[string][]fieldSite
	treasureLevels       map[string]int
	Mounts               map[string]mountOffer
	StarterRewards       starterRewards `json:"starter_rewards"`
	Storage              storageRules   `json:"-"`
	WearTiers            []wearTier     `json:"wear_tiers"`
	Woodlot              woodlotRules
	Nursery              nurseryRules
	LegacyNames          map[string]string `json:"legacy_names"`
	Hunts                huntBook          `json:"-"`
	Workshops            []kitDesign
	Fittings             map[string]kitPart
	Projects             map[string]craftProject
	Husbandry            husbandryBook
	Drops                dropRules
	Exchange             exchangeRules
	Regalia              map[string]fieldRegalia
	Specialties          map[string]tradeSpecialty
	Artificer            string
	GearSlots            []gearSlot `json:"gear_slots"`
	Sets                 map[string][]setTier
	Artifice             artificeRules
	ArmorTypes           []string `json:"armor_types"`
	Seeds                []seedKind
	Plots                map[string]string
	PlotGuides           map[string]struct{ Landmark, Hint string }
	Icons                map[string]string
	Materials, Equipment []fieldItem
	Vendor               map[string]int
	CraftBands           []craftBand `json:"craft_bands"`
	MerchantCraftLimit   string      `json:"merchant_craft_limit"`
	WeaveLevels          []int       `json:"weave_levels"`
	FishingIncome        []struct{ Site, Landmark string }
	Nodes                map[string]struct {
		Item, Profession, Landmark string
		Seed                       string `json:"-"`
		Delay                      float64
	}
	ContractReplay        struct{ Gold, Companion, Quality int } `json:"contract_replay"`
	Professions, Rarities []string
	Stations              map[string]string
	Recipes               []fieldRecipe
	Rework                reworkRules
	Affixes               []itemAffix
	Provisions            map[string]fieldRecipe
	Effects               map[string]recipeEffect
}

func (f *fieldSession) initEconomy(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_economy.json"))
	if err != nil {
		return err
	}
	e := &f.economy
	if err = json.Unmarshal(b, e); err != nil {
		return err
	}
	e.valeSources = make(map[string][]fieldSite)
	for _, site := range f.world.Sites {
		if node, ok := e.Nodes[site.ID]; ok {
			e.valeSources[node.Item] = append(e.valeSources[node.Item], site)
		}
	}
	e.treasureLevels = make(map[string]int)
	for _, site := range f.world.Sites {
		if (site.BenchKind != "" || site.BenchAfter != "") && (site.BenchAfter == "" || site.Kind != "toll" || e.Stations[site.workshopKind()] == "") {
			return fmt.Errorf("invalid workshop site %q", site.ID)
		}
		if site.ChestFloor != 0 && (site.Kind != "chest" || site.ChestFloor < 0 || site.ChestFloor >= len(e.Rarities)) {
			return fmt.Errorf("invalid chest reward for %s", site.ID)
		}
		if site.Kind == "chest" || site.Kind == "secret" {
			level := f.treasureLevel(site)
			if level < 1 || level > len(f.rules.Levels) {
				return fmt.Errorf("invalid treasure level for %s", site.ID)
			}
			e.treasureLevels[site.ID] = level
		}
	}
	if err := f.initProfessions(dir); err != nil {
		return err
	}
	if len(e.Equipment) == 0 || len(e.Rarities) == 0 || len(e.Affixes) == 0 {
		return errors.New("no equipment")
	}
	if r := e.ContractReplay; r.Gold <= 0 || r.Companion <= 0 || r.Quality < 0 || r.Quality >= len(e.Rarities)-1 {
		return errors.New("invalid contract replay payout")
	}
	if len(e.WeaveLevels) != maxWeave || e.WeaveLevels[0] != 1 {
		return errors.New("invalid reinforcement levels")
	}
	for i, level := range e.WeaveLevels {
		if level > len(f.rules.Levels) || i > 0 && level <= e.WeaveLevels[i-1] {
			return errors.New("invalid reinforcement level order")
		}
	}
	if slices.Index(e.Rarities, e.MerchantCraftLimit) < 1 {
		return errors.New("invalid merchant craft limit")
	}
	r := e.StarterRewards
	if r.MaxCoinMultiplier < 1 || r.StatCapThrough < 1 || r.OrdinaryThrough < r.StatCapThrough || r.StatCap < 1 || slices.Index(e.Rarities, r.MaxRarity) < 0 || slices.Index(e.Rarities, r.Heirloom) < slices.Index(e.Rarities, r.MaxRarity) {
		return errors.New("invalid starter rewards")
	}
	for _, a := range e.Affixes {
		if max(a.Power, a.Armor) >= r.StatCap {
			return errors.New("starter stat cap leaves no room for base stats")
		}
	}
	if err := f.checkMounts(); err != nil {
		return err
	}
	if err := f.readStorage(dir); err != nil {
		return err
	}
	if err := f.readHunts(dir); err != nil {
		return err
	}
	if err := f.readNursery(dir); err != nil {
		return err
	}
	if err := f.checkTechniques(); err != nil {
		return err
	}
	if err := f.checkExchange(); err != nil {
		return err
	}
	if err := f.checkRework(); err != nil {
		return err
	}
	if err := f.checkArtifice(); err != nil {
		return err
	}
	if err := f.checkWearTiers(); err != nil {
		return err
	}
	if len(e.Drops.WatchSupplies) < 2 {
		return fmt.Errorf("missing watch supplies")
	}
	seenChests := map[string]bool{}
	for _, supply := range e.Drops.WatchSupplies {
		site := f.place(supply.Site)
		if site.Kind != "chest" || site.ChestFloor != 0 || seenChests[site.ID] || supply.Item == "" || f.material(supply.Item).ID == "" || supply.Amount < 1 || supply.Gold < 1 {
			return fmt.Errorf("invalid watch supplies for %q", supply.Site)
		}
		seenChests[site.ID] = true
	}
	if err := f.checkArmor(); err != nil {
		return err
	}
	for _, item := range e.Materials {
		if cost, ok := e.Vendor[item.ID]; ok && cost <= item.Value {
			return fmt.Errorf("invalid shop price for %s", item.ID)
		}
	}
	for id, node := range e.Nodes {
		if node.Landmark != "" {
			site, landmark := f.place(id), f.place(node.Landmark)
			if site.ID == "" || landmark.Name == "" || site.dist(landmark.point) > 15 {
				return fmt.Errorf("invalid gathering directions at %s", id)
			}
		}
		if !slices.Contains(e.Professions, node.Profession) || f.material(node.Item).ID == "" || node.Delay <= 0 {
			return fmt.Errorf("invalid gathering node %s", id)
		}
	}
	for _, tip := range e.FishingIncome {
		spot, landmark := f.place(tip.Site), f.place(tip.Landmark)
		if spot.Kind != "fish" || e.Nodes[tip.Site].Item == "" || landmark.Name == "" || spot.dist(landmark.point) > 15 {
			return fmt.Errorf("invalid fishing directions at %s", tip.Site)
		}
	}
	if err := f.registerBridle(); err != nil {
		return err
	}
	if err := f.registerStill(); err != nil {
		return err
	}
	if err := f.registerStitch(); err != nil {
		return err
	}
	if err := f.registerLinen(); err != nil {
		return err
	}
	if err := f.registerKettle(); err != nil {
		return err
	}
	if err := f.registerRoots(); err != nil {
		return err
	}
	if err := f.registerSlice(); err != nil {
		return err
	}
	if err := f.registerSitting(); err != nil {
		return err
	}
	if err := f.readPatterns(dir); err != nil {
		return err
	}
	for i, r := range e.Recipes {
		if !f.knownTrade(r.Profession) || e.Stations[r.Station] == "" || len(r.Needs) == 0 {
			return fmt.Errorf("invalid recipe %s", r.ID)
		}
		parts := []string{}
		for id, n := range r.Needs {
			m := f.material(id)
			if m.ID == "" || n <= 0 {
				return fmt.Errorf("invalid ingredient %s", id)
			}
			parts = append(parts, fmt.Sprintf("%d %s", n, m.Name))
		}
		slices.Sort(parts)
		e.Recipes[i].StationName = e.Stations[r.Station]
		e.Recipes[i].Icon = e.Icons[r.Profession]
		for _, g := range e.Equipment {
			if g.ID == r.Output {
				e.Recipes[i].Icon = g.Icon
				e.Recipes[i].fittedOutput = &g
			}
		}
		e.Recipes[i].Ingredients = strings.Join(parts, ", ")
	}
	if err = f.checkCraftBands(); err != nil {
		return err
	}
	if err = f.checkProjects(); err != nil {
		return err
	}
	if err = f.readHusbandry(dir); err != nil {
		return err
	}
	if err = f.checkGarden(); err != nil {
		return err
	}
	f.fieldBank = fieldBank{Beds: map[string]farmBed{}, Trades: map[string]int{}, Goods: map[string]int{}, Refill: map[string]float64{}, Buffs: map[string]float64{}}
	if err = f.readKits(dir); err != nil {
		return err
	}
	if err := f.checkSalve(); err != nil {
		return err
	}
	if err := f.checkMiningLesson(); err != nil {
		return err
	}
	if err := f.initLeatherLesson(dir); err != nil {
		return err
	}
	if err := f.checkWorkshopLessons(); err != nil {
		return err
	}
	if err := f.checkInkLesson(); err != nil {
		return err
	}
	if err := f.initFishingLesson(dir); err != nil {
		return err
	}
	if err := f.initSmithLesson(dir); err != nil {
		return err
	}
	if err := f.checkKilnOrder(); err != nil {
		return err
	}
	if err := f.indexFirstWork(); err != nil {
		return err
	}
	return f.recipeGuide()
}

func (f *fieldSession) material(id string) fieldItem {
	for i := range f.economy.Materials {
		if f.economy.Materials[i].ID == id {
			return f.economy.Materials[i]
		}
	}
	return fieldItem{}
}
func (f *fieldSession) nodeYield(trade, item string) int {
	return 1 + min(2, f.tradeLevel(trade)/3) + f.harvestBonus(trade) + f.toolYield(item)
}

func (f *fieldSession) tradeLevel(name string) int {
	if !f.hasProfession(name) {
		return 0
	}
	if _, ok := f.school.Secondary[name]; ok && f.Studies != nil {
		return 1 + f.secondarySkill(name)/25
	}
	return practiceRank(f.tradeXP(name))
}

func practiceRank(xp int) int {
	return 1 + xp/5
}
func (f *fieldSession) canMake(r fieldRecipe, station string) bool {
	return f.hasProfession(r.Profession) && f.knowsPattern(r) && (!r.Provision || f.PackedMeal == "" || len(f.craftOrders("craft:"+r.ID)) > 0) && (r.Quarry == "" || f.Hunting[r.Quarry] == 0 && !f.unclaimedTrophy(r.Quarry)) && station == r.Station && f.tradeLevel(r.Profession) >= r.Level && f.stocked(r)
}
func (f *fieldSession) stocked(r fieldRecipe) bool {
	for id, n := range r.Needs {
		if f.count(id) < n {
			return false
		}
	}
	return true
}

func (f *fieldSession) facilities() (fieldSite, string) {
	var station fieldSite
	vendor := ""
	closest := 2.3
	for _, s := range f.world.Sites {
		d := f.anchor().dist(s.point)
		if d > 2.3 || !f.mesh.clear(f.anchor(), s.point) {
			continue
		}
		if s.Kind == "merchant" {
			vendor = s.ID
		}
		s = f.workshopSite(s)
		if f.economy.Stations[s.Kind] != "" && d <= closest {
			station = s
			closest = d
		}
	}
	return station, vendor
}
func (f *fieldSession) economyFrame(v *fieldFrame) {
	f.economyWithStock(v, nil)
}

func (f *fieldSession) economyWithStock(v *fieldFrame, scan *siteScan) {
	v.GearSlots = f.economy.GearSlots
	v.Benefits = f.boonCards()
	v.Blessings = f.blessingActions()
	kits := map[string]*gearLoadout{}
	for i := range v.Party {
		m := &v.Party[i]
		kits[m.Role] = &gearLoadout{wearerArmor: &m.Armor}
	}
	station, vendor := f.facilities()
	v.Station, v.StationName = station.Kind, station.Name
	v.Vendor = vendor != ""
	v.Mount = f.mountCard(vendor, v.Combat)
	v.Rein = f.reinView()
	v.Rework = f.reworkChoices(v.Station, v.Combat)
	f.packedMealCard(v)
	f.antitoxinCard(v)
	market := f.economy.Exchange.Markets[vendor]
	f.exchangeFrame(v, vendor)
	v.Seals = f.Marks["seals"]
	v.Surplus = []string{}
	if v.Vendor && !v.Combat {
		v.Surplus = f.surplus()
		if n := f.scrapCount(v.Surplus); n > 0 {
			v.Reclaim = fmt.Sprintf("%d %s", n, f.material(f.economy.Artifice.Salvage).Name)
		}
	}
	for _, g := range f.Equipment {
		if g.Equipped {
			kit := kits[g.Role]
			if kit == nil {
				kit = &gearLoadout{}
				kits[g.Role] = kit
			}
			if kit.worn == nil {
				kit.worn = map[string]fieldItem{}
			}
			kit.add(g)
			kit.worn[g.Slot] = g
			v.GearRank += 1 + g.Upgrade + max(0, slices.Index(f.economy.Rarities, g.Rarity))
			if g.Slot == "main_hand" && g.Role == f.Company[tank].Role {
				v.Gear = f.fitted(g).Name
			}
		}
	}
	var claims ingredientClaims
	stock := func() ingredientClaims {
		if claims == nil {
			if scan == nil {
				claims = f.ingredientClaims()
			} else if scan.claims != nil {
				claims = scan.claims
			} else {
				claims = f.claimsForBook(scan.regional)
			}
		}
		return claims
	}
	var shipment *ferryShipment
	if v.Vendor {
		shipment = f.ferryDelivery(vendor)
		stock()
	}
	upperRoad := f.onUpperRoad()
	for i := range f.economy.Materials {
		count := f.count(f.economy.Materials[i].ID)
		if count <= 0 && !v.Vendor {
			continue
		}
		m := f.economy.Materials[i]
		if upperRoad {
			r := f.rules.RoadRecovery
			switch m.Use {
			case "Drink":
				m.Description += " " + fmt.Sprintf(r.Drink, r.Reserve)
			case "Eat":
				m.Description += " " + fmt.Sprintf(r.Meal, r.Health)
			}
		}
		if seconds := f.leatherLesson.Sling.timing(m.ID); seconds > 0 && f.wearingSling() {
			m.Description = strings.Replace(m.Description, fmt.Sprintf("%d seconds", f.rules.Supplies[m.ID].Seconds), fmt.Sprintf("%.0f seconds", seconds), 1)
		}
		if m.Rarity == "" {
			m.Rarity = "common"
		}
		m.Quantity = count
		if m.Quantity > 0 {
			m.Value = f.localBid(m, vendor)
			if m.ID == f.studiesB.aid.Honey && f.rueOpen() {
				m.Description += " " + f.studiesB.aid.Stores.Hint
			}
			if v.Vendor {
				m.PriceTip = f.priceTip(m, false)
				m.SaleCommand = f.cropSaleCommand(m, vendor)
				need := claims.needed(m.ID)
				if need > 0 {
					tip := fmt.Sprintf("Keep %d for quests · %d spare", need, max(0, m.Quantity-need))
					if m.Quantity <= need {
						tip += "\nSelling one will leave you short."
					}
					if m.PriceTip != "" {
						tip += "\n" + m.PriceTip
					}
					m.PriceTip = tip
				}
				if !v.Combat {
					m.Lot = f.goodsLot(m, vendor, "sell", need)
					m.QuestSale = f.questSale(m, vendor, claims)
				}
			}
			if m.ID == f.herbLesson.Salve.pattern.Output {
				m.UseBlock = f.salveBlock(m)
			} else if m.Dispel != "" {
				target, _, blocked := f.sealTarget(m)
				m.UseBlock = blocked
				if target >= 0 {
					m.Use += " · " + f.hero(f.Lineup[target]).Name
				}
			} else if m.RestoreMana > 0 {
				m.UseBlock = f.draughtBlock(m, f.tacticSkill("potion"))
			}
			if m.Use == "Bandage" {
				if hint := f.bandageHint(m.ID); hint != "" {
					m.UseBlock = hint
					m.Description = hint + ". " + m.Description
				}
			}
			entry := m
			if f.shareableSupply(m) {
				entry.ManualSupply = f.rules.Supplies[m.ID].Buff != ""
				if need := stock().needed(m.ID); need > 0 {
					entry.ManualSupply = entry.ManualSupply || count <= need
					entry.Description = fmt.Sprintf("Quests need %d · %d spare. %s", need, max(0, count-need), entry.Description)
				}
			}
			entry.Share = f.supplyTargets(m)
			if entry.Share != nil && entry.UseBlock == "" && m.Use != "Drink" {
				rule := f.rules.Supplies[m.ID]
				if rule.Buff == "" && (rule.ManaPercent == 0 || f.Mana[f.Leader] >= fieldMaxMana) && f.Progress.HP[f.Leader] >= f.member(f.Progress, f.Leader).MaxHP {
					entry.UseBlock = "Health full"
				}
			}
			v.Inventory = append(v.Inventory, entry)
		}
		if price, ok := f.ask(market, m.ID); ok && v.Vendor {
			m.Quantity = 1
			m.Value = price
			m.PriceTip = f.priceTip(m, true)
			if shipment != nil && shipment.Item == m.ID {
				m.Description = f.ferryOffer(shipment) + " " + m.Description
			}
			if !v.Combat {
				m.Lot = f.goodsLot(m, vendor, "buy", 0)
			}
			v.Shop = append(v.Shop, m)
		}
	}
	v.Loot = f.nearbyLoot(kits)
	bills := gearBills{}
	for _, g := range f.Equipment {
		kit := kits[g.Role]
		var counts map[string]int
		if kit != nil {
			counts = kit.counts
		}
		g.GearDetails = f.describeGear(g, v, counts, bills)
		f.compareGear(&g, kit)
		if g.Requirement != "" {
			g.Equipped = false
		}
		f.forecastGear(&g, kit, v.Station)
		if v.Vendor && !v.Combat {
			g.Lot = f.gearOffer(g, vendor)
		}
		v.Inventory = append(v.Inventory, f.fitted(g).ratedView())
	}
	camp := f.canSwap()
	f.storageFrame(v, camp)
	for _, group := range f.economy.Workshops {
		for _, finish := range group.Finishes {
			v.Kits = append(v.Kits, f.kitOffer(group, finish, station, camp, v.Combat))
		}
	}
	v.PrimaryLimit = f.school.Limit
	for _, name := range f.economy.Professions {
		card := f.tradeView(name, camp)
		card.enrollment = f.enrollment(name, v.Combat, v.RestArea != "")
		card.Choice = card.Choice && card.Learned
		v.Professions = append(v.Professions, card)
	}
	for _, name := range f.school.Common {
		if tip := f.school.Independent[name]; tip != "" {
			xp := f.tradeXP(name)
			v.Professions = append(v.Professions, profession{
				Name: name, Icon: f.economy.Icons[name], Specialty: tip,
				Level: 1 + xp/5, XP: xp % 5, enrollment: f.enrollment(name, v.Combat, v.RestArea != ""),
			})
		}
	}
	for i := range v.Professions {
		f.describeSecondary(&v.Professions[i], v)
	}
	next := map[string]*questDef{}
	for _, q := range f.craftOrders("") {
		id := strings.TrimPrefix(q.Event, "craft:")
		if next[id] == nil {
			next[id] = q
		}
	}
	fitNotes := map[string]string{}
	v.CraftWearers = map[string]string{}
	for _, r := range f.economy.Recipes {
		if (r.glassMould != 0 || r.bridle != 0) && !f.knowsPattern(r) {
			continue
		}
		if r.Station == v.Station {
			r.StationName = v.StationName
		}
		if r.Output == "weave" {
			if hint := f.weaveLock(); hint != "" {
				r.Name = f.data.ConsumableByID(f.Potion).Name
				r.Description = "Potion only. " + hint
			} else {
				r.Description = fmt.Sprintf("%s +%d for %s · +2 power, +1 armor.", f.Craft, f.Progress.Weave+1, f.Company[tank].Name)
			}
		}
		if piece := r.fittedOutput; piece != nil {
			fit := f.fitted(*piece)
			if fit.Form != "" && fit.Name != piece.Name {
				r.Description = "Fits your " + f.hero(f.wearer(*piece)).Title + " as " + fit.Name + "."
			}
		}
		smithEvent := f.smithFit(&r)
		if effect, ok := f.economy.Effects[r.Output]; ok {
			stats := gearStats{Power: effect.Power, Armor: effect.Armor, Mana: effect.Mana}
			r.Description = fmt.Sprintf("Party gains %s for %.0f seconds.", stats.label(), f.boonDuration(r.Profession, effect))
		}
		if r.Provision {
			r.Full = f.PackedMeal != ""
			r.Description = "Pack for later · Serve from Bags. " + r.Description
			if r.Full {
				r.Description += " Already carrying " + f.economy.Provisions[f.PackedMeal].Name + "."
			}
		}
		f.cargoTip(&r)
		if f.nineBake(r) && station.ID == f.story("alden").Chronicle.Nine.Oven {
			r.Description = f.story("alden").Chronicle.Nine.Bake + " " + r.Description
		} else if n := f.cargoYield(r); n > 1 {
			r.Description = fmt.Sprintf("Makes %d. %s", n, r.Description)
		}
		if r.Quarry != "" {
			r.Description = f.quarryHint(r.Quarry)
			r.Hunting = f.Hunting[r.Quarry] > 0
		}
		f.describeDifficulty(&r)
		r.Stocked = f.stocked(r)
		r.CanMake = !v.Combat && f.canMake(r, v.Station)
		if order := next[r.ID]; order != nil && f.hasProfession(r.Profession) {
			r.Reserved = true
			r.CanKeep = r.CanMake && !r.Full
			r.Full = false
			r.fittedOutput = nil
			r.Name, _, _ = strings.Cut(r.Name, " · ")
			r.Description = "Next batch for " + order.Name + "."
			if r.Output == "potion" {
				r.Description += fmt.Sprintf(" Fill order sends all %d potions.", potionsPerBatch)
			}
			if r.CanKeep {
				if smithEvent != "" {
					r.Description += " Craft for self fits " + f.fittedFor(*f.smithLesson.pattern.fittedOutput, f.hero(f.Lineup[f.Leader])).Name + "."
				} else {
					r.Description += " Craft for self leaves the order open."
				}
			}
		}
		f.projectView(&r, station)
		if r.CanMake {
			if claims == nil {
				claims = f.ingredientClaims()
			}
			lot, hint := f.planRecipeLot(r, station.ID, claims)
			if r.Lot == nil {
				r.Lot = lot
			}
			r.BatchReview = f.batchReview(r, station.ID, claims, false)
			if r.CanKeep {
				r.KeepReview = f.batchReview(r, station.ID, claims, true)
			}
			if hint != "" {
				r.Description = strings.TrimSpace(hint + "\n" + r.Description)
			}
		}
		if piece := r.fittedOutput; piece != nil {
			r.QualityRange = f.projectQuality(r)
			key := piece.craftFitKey()
			note, seen := fitNotes[key]
			if !seen {
				item := *piece
				item.Minimum = f.wearTier(f.craftedLevel(r)).Minimum
				note = f.craftFit(item)
				if note == "" {
					v.CraftWearers[key] = f.hero(f.wearer(item)).Name
				}
				fitNotes[key] = note
			}
			if note == "" && r.CanMake {
				f.previewReplacement(&r, kits[piece.Role])
			}
			if note != "" {
				r.Description = strings.TrimSpace(note + "\n" + r.Description)
				if r.Lot != nil {
					r.Lot.Detail = note + "\n" + r.Lot.Detail
				}
			}
		}
		if f.knowsLesson(r) {
			r.LessonSource = r.lesson.source
			r.Description = strings.TrimSpace(fmt.Sprintf("%s · +1 %s XP per craft. %s\n%s", r.lesson.source, r.Profession, r.lesson.Note, r.Description))
		}
		if r.ID == linenRecipe || r.teacher != nil || len(r.benchLessons) > 0 || r.glassMould != 0 || r.bridle != 0 {
			r.Pattern = true
		}
		if r.Pattern {
			r.Learned = f.knowsPattern(r)
			if r.bridle != 0 && r.Learned {
				r.LessonSource = f.secondToll.works.bridle.Quest.Name
			} else if r.ID == brothRecipe && r.Learned {
				r.LessonSource = f.secondToll.coal.Sounding.Kettle.Quest.Name
			} else if r.ID == rootRecipe && r.Learned {
				r.LessonSource = f.secondToll.coal.roots.Quest.Name
			} else if r.ID == sliceRecipe && r.Learned {
				r.LessonSource = f.secondToll.coal.slice.Quest.Name
			} else if r.ID == linenRecipe && r.Learned {
				r.LessonSource = f.secondToll.shoals.linen.Name
			} else if r.ID == stitchRecipe && r.Learned {
				r.LessonSource = f.secondToll.works.rescue.Quest.Name
			}
		}
		v.Recipes = append(v.Recipes, r)
		if r.ID == f.RecipePin {
			v.RecipePlan = f.planRecipe(r, v.Sky)
		}
	}
	f.suggestHigherRecipes(v.Recipes)
	f.suggestEquipment(v, kits)
	f.guideSplice(v, station)
	f.guideWorkshop(v, station, claims)
	if f.Studies != nil {
		for i := range v.Recipes {
			r := &v.Recipes[i]
			if !r.Hunting && !f.hasProfession(r.Profession) && (r.Quarry == "" || !f.unclaimedTrophy(r.Quarry)) {
				hint := ""
				if r.Stocked {
					hint = f.craftHandoff(*r)
				}
				if hint == "" {
					hint = "Learn " + r.Profession + " in Crafting › Trades."
				}
				r.Description = hint + " " + r.Description
			}
		}
	}
	v.Services = f.serviceRoutes()
	v.MerchantPrices = f.merchantPrices(v.Services)
	f.guideFirstWork(v)
	f.prioritizeHunts(v)
	if station.Kind == "craft" {
		if r, ok := f.leatherPatch(station); ok {
			v.Recipes = slices.Insert(v.Recipes, 0, r)
		}
		if rows := f.salveRecipes(station); len(rows) > 0 {
			v.Recipes = slices.Insert(v.Recipes, 0, rows...)
		}
		if r, ok := f.blotterRecipe(station); ok {
			v.Recipes = slices.Insert(v.Recipes, 0, r)
		}
		for _, q := range f.questBook {
			if r, ok := f.preparationRecipe(q, station); ok {
				v.Recipes = slices.Insert(v.Recipes, 0, r)
			}
		}
	}
	for key, due := range f.Buffs {
		if due > f.Elapsed {
			v.Boons = append(v.Boons, fmt.Sprintf("%s %.0fs", key, due-f.Elapsed))
		}
	}
	slices.Sort(v.Boons)
}
func (f *fieldSession) bonus(member int) (power, armor, mana int) {
	power, armor, mana, _, _ = f.memberBonuses(member)
	return
}
func (f *fieldSession) memberBonuses(member int) (power, armor, mana, haste, ward int) {
	id := f.Lineup[member]
	return f.heroBonuses(id, f.gearLoadout(id))
}

func (f *fieldSession) startingBonuses(trait string, passive fieldPassive) (power, armor, mana int) {
	return f.rules.Traits[trait].Power + passive.Power, passive.Armor, passive.Mana
}

func (f *fieldSession) heroBonuses(id string, kit gearLoadout) (power, armor, mana, haste, ward int) {
	h := f.hero(id)
	power, armor, mana = f.startingBonuses(h.Trait, h.Passive)
	if f.count(f.rescue.Reward.ID) > 0 {
		mana++
	}
	if f.Masteries[id].Path == "valor" {
		rank := f.masteryRank(id)
		power += 2 * rank
		armor += rank
	}
	stats := f.loadoutBonus(kit)
	power += stats.Power
	armor += stats.Armor
	mana += stats.Mana
	for key, due := range f.Buffs {
		if due > f.Elapsed {
			b := f.economy.Effects[key]
			power += b.Power
			armor += b.Armor
			mana += b.Mana
		}
	}
	bp, ba, bm := f.blessingBonus(id)
	return power + bp, armor + ba, mana + bm, kit.haste, kit.ward
}
func (f *fieldSession) gearValue(quality int) int { return gearPrice(quality, f.level()) }
func gearPrice(quality, level int) int            { return 6 + quality*7 + level }
func (f *fieldSession) treasureLevel(site fieldSite) int {
	for _, region := range f.wild.Regions {
		if f.inHuntDistrict(region, site.point) {
			return region.Level
		}
	}
	for _, d := range f.storyDefs {
		if site.ID == hollowChest(d.ID) {
			return d.Detour.Level
		}
	}
	level, nearest := 0, -1.0
	for _, guard := range f.world.Patrols {
		if distance := site.dist(guard.point); nearest < 0 || distance < nearest {
			level, nearest = guard.Level, distance
		}
	}
	return level
}
func (f *fieldSession) watchSupply(id string) (watchSupply, bool) {
	caches := f.economy.Drops.WatchSupplies
	for i, supply := range caches {
		if supply.Site == id {
			rng := rand.New(rand.NewPCG(uint64(f.Seed), 0x7761746368))
			return supply, i != rng.IntN(len(caches))
		}
	}
	return watchSupply{}, false
}

func (f *fieldSession) lessonGear(id string) bool {
	return f.siteChance("lesson:"+id, f.economy.Drops.LessonGearPercent)
}

func (f *fieldSession) chestReward(site fieldSite, lesson []string) (int, []string) {
	if len(lesson) > 0 && !f.lessonGear(site.ID) {
		return 18, lesson
	}
	if supply, ok := f.watchSupply(site.ID); ok {
		f.give(supply.Item, supply.Amount)
		return supply.Gold, []string{fmt.Sprintf("%s ×%d", f.material(supply.Item).Name, supply.Amount)}
	}
	return 18, append([]string{f.treasureGear(site, site.ChestFloor)}, lesson...)
}

func (f *fieldSession) cacheQuality(id string) int {
	return f.siteQuality(id, 1, f.economy.Drops.CacheRarePercent)
}

func (f *fieldSession) siteChance(id string, chance int) bool {
	key := fnv.New64a()
	key.Write([]byte(id))
	rng := rand.New(rand.NewPCG(uint64(f.Seed), key.Sum64()))
	return rng.IntN(100) < chance
}

func (f *fieldSession) siteQuality(id string, base, chance int) int {
	if f.siteChance(id, chance) {
		return base + 1
	}
	return base
}

func (f *fieldSession) treasureGear(site fieldSite, quality int) string {
	if site.Kind == "chest" {
		if site.ChestFloor == 0 {
			quality = f.cacheQuality(site.ID)
		} else {
			quality = f.siteQuality(site.ID, site.ChestFloor, f.economy.Drops.VaultEpicPercent)
		}
	}
	item := f.rollLimitedItem("", quality, quality, f.economy.treasureLevels[site.ID])
	f.storeGear(item)
	f.lootGear = item.ID
	return f.fitted(item).Name
}
func (f *fieldSession) rewardGear(base string, quality, level int) string {
	m := f.rewardItem(base, quality, level)
	f.storeGear(m)
	return f.fitted(m).Name
}
func (f *fieldSession) corpseGold(enemy *foeState, spec foeSpec) int {
	if spec.GoldEvery <= 1 || f.elite(enemy) {
		return spec.Gold
	}
	if strings.HasPrefix(enemy.ID, "origin_") {
		for _, story := range f.storyDefs {
			if enemy.ID == story.stepID(sentinel) && !f.completedOrigin(story.ID) {
				return spec.Gold
			}
		}
	}
	index := max(0, f.Progress.Wins-1)
	piles := max(1, spec.GoldPiles)
	interval := spec.GoldEvery / piles
	group, position := index/interval, index%interval
	rng := rand.New(rand.NewPCG(uint64(f.Seed)^0x636f696e73, uint64(group)))
	if rng.IntN(interval) != position {
		return 0
	}
	multiplier := spec.GoldMultiplier
	if enemy.Level >= 1 {
		starter := f.economy.StarterRewards
		multiplier = min(multiplier, starter.MaxCoinMultiplier+max(0, enemy.Level-starter.OrdinaryThrough))
	}
	budget := spec.Gold * multiplier
	share := group % piles
	return (share+1)*budget/piles - share*budget/piles
}

func (f *fieldSession) rollCorpse(enemy *foeState, p *lootPile) {
	odds := f.economy.Drops.Ordinary
	if f.elite(enemy) {
		odds = f.economy.Drops.Elite
	} else if enemy.Level >= 1 && enemy.Level <= f.economy.StarterRewards.OrdinaryThrough {
		odds = f.economy.Drops.Starter
	} else if percent := f.rules.Foes[enemy.Kind].OrdinaryGearPercent; percent > 0 {
		odds.Gear = odds.Gear * percent / 100
		odds.Uncommon = odds.Uncommon * percent / 100
		odds.Rare = odds.Rare * percent / 100
	}
	f.rollCorpseTable(enemy, p, odds, 0)
}

func (f *fieldSession) tunedBoss(e *foeState) bool {
	r := f.Replay
	return r != nil && r.Tuned && !r.Ready && e.ID == f.reprise.Boss
}

func (f *fieldSession) bossGear(e *foeState, spec foeSpec, bonus int) fieldItem {
	quality, ceiling := 3+bonus, len(f.economy.Rarities)-1
	if spec.ClearEpicPercent > 0 && !f.tempestActive() && !f.tunedBoss(e) {
		quality = f.siteQuality(e.ID, 2, spec.ClearEpicPercent)
		ceiling = quality
	}
	selectDrop := f.partyDrop
	if f.Marks["kill:"+e.Kind] == 0 {
		selectDrop = f.matchedPartyDrop
	}
	return f.drawGear("", quality, ceiling, e.Level, selectDrop)
}

func (f *fieldSession) fullBossReward(e *foeState) bool {
	event := "kill:" + e.Kind
	if f.Marks[event] == 0 {
		return true
	}
	if f.tunedBoss(e) {
		return true
	}
	for _, q := range f.questBook {
		if q.Event == event && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(q) < q.Goal {
			return true
		}
	}
	return false
}

func (f *fieldSession) rollCorpseTable(enemy *foeState, p *lootPile, odds corpseOdds, bonus int) {
	rng := rand.New(rand.NewPCG(uint64(f.Seed)^0x636f72707365, uint64(f.Progress.Wins)))
	if rng.IntN(10000) < odds.Potion {
		p.Items = append(p.Items, f.lootMaterial("potion", 1))
	}
	draw := rng.IntN(10000)
	if draw >= odds.Gear {
		return
	}
	quality := 0
	if draw < odds.Rare {
		quality = 2
	} else if draw < odds.Uncommon {
		quality = 1
	}
	p.Items = append(p.Items, f.creatureGear(enemy, min(quality+bonus, len(f.economy.Rarities)-1)))
}

func (f *fieldSession) creatureGear(enemy *foeState, quality int) fieldItem {
	r := f.economy.StarterRewards
	if enemy.Level < 1 || enemy.Level > r.OrdinaryThrough || f.elite(enemy) {
		return f.rollLimitedItem("", quality, quality, max(1, enemy.Level))
	}
	quality = min(quality, slices.Index(f.economy.Rarities, r.MaxRarity))
	item := f.rollLimitedItem("", quality, quality, enemy.Level)
	if enemy.Level <= r.StatCapThrough {
		item.Power = min(item.Power, r.StatCap)
		item.Armor = min(item.Armor, r.StatCap)
	}
	return item
}

func (f *fieldSession) rollItem(base string, quality int) fieldItem {
	return f.rewardItem(base, quality, f.activeLevel())
}
func (f *fieldSession) rewardItem(base string, quality, level int) fieldItem {
	return f.rollLimitedItem(base, quality, len(f.economy.Rarities)-1, level)
}

func (f *fieldSession) rollLimitedItem(base string, quality, ceiling, level int) fieldItem {
	return f.drawGear(base, quality, ceiling, level, f.partyDrop)
}

type dropSelector func(fieldItem, int) fieldItem

func (f *fieldSession) drawGear(base string, quality, ceiling, level int, selectDrop dropSelector) fieldItem {
	f.Serial++
	item := f.drawAtSerial(base, quality, ceiling, level, f.Serial, selectDrop)
	if base == "" && f.OpeningRolls < len(f.economy.Drops.Opening) {
		f.OpeningRolls++
	}
	return item
}

func (f *fieldSession) gearAtSerial(base string, quality, ceiling, level, serial int) fieldItem {
	return f.drawAtSerial(base, quality, ceiling, level, serial, f.partyDrop)
}

func (f *fieldSession) drawAtSerial(base string, quality, ceiling, level, serial int, selectDrop dropSelector) fieldItem {
	e := f.economy
	roll := rand.New(rand.NewPCG(uint64(serial), uint64(f.Seed)))
	m := e.Equipment[roll.IntN(len(e.Equipment))]
	if base != "" {
		for _, b := range e.Equipment {
			if b.ID == base {
				m = b
				break
			}
		}
	} else if f.OpeningRolls < len(e.Drops.Opening) && f.Progress.Size > 0 {
		m = f.openingPiece(e.Drops.Opening[f.OpeningRolls])
	} else {
		// A separate stream keeps the rarity and affix sequence stable.
		pick := rand.New(rand.NewPCG(uint64(f.Seed), uint64(serial)))
		m = selectDrop(m, pick.IntN(600))
	}
	for quality < ceiling && roll.IntN(3) == 0 {
		quality++
	}
	quality = min(quality, ceiling)
	var affix itemAffix
	if quality > 0 {
		affix = e.Affixes[roll.IntN(len(e.Affixes))]
	}
	return f.buildGear(m, fmt.Sprintf("gear-%d", serial), quality, level, affix, roll.IntN(2) == 0)
}

func (f *fieldSession) buildGear(m fieldItem, id string, quality, level int, affix itemAffix, haste bool) fieldItem {
	m.Rarity = f.economy.Rarities[quality]
	m.Level = level
	m.Quantity = 1
	m.TemplateID = m.ID
	m.ID = id
	m.Value = gearPrice(quality, level)
	offensive := m.Power > 0
	if offensive {
		m.Power += quality
	} else {
		m.Armor += quality
	}
	if quality > 0 {
		m.Affix = affix.Name
		m.Power += affix.Power
		m.Armor += affix.Armor
		m.Mana += affix.Mana
		m.Name += " of the " + affix.Name
	}
	f.assignAttributes(&m, offensive, haste)
	return m
}
func (f *fieldSession) storeGear(m fieldItem) {
	// Preserve every reward, even if all potential recipients are full.
	if f.RouteLoot || f.bagFull(companyBag) {
		m.PackID = f.sparePack(m)
	}
	f.Equipment = append(f.Equipment, m)
	f.dirty = true
}

func bagPreference(command string) bool {
	kind, id, ok := strings.Cut(command, ":")
	if !ok {
		return false
	}
	switch kind {
	case "bag-order", "bag-shelf", "lock":
		return true
	case "bag":
		return id == "sort" || strings.HasPrefix(id, "filter:") || strings.HasPrefix(id, "route:")
	}
	return false
}

func (f *fieldSession) commerce(command string) {
	kind, id, _ := strings.Cut(command, ":")
	// Changing the display order is safe even while commerce is locked.
	if kind == "bag-shelf" {
		f.setShelf(id)
		return
	}
	if kind == "bag-order" {
		switch id {
		case "auto", "newest", "name", "rarity", "value", "stacks":
			if f.BagOrder != id {
				f.BagOrder = id
				f.dirty = true
			}
		}
		return
	}
	s := &f.Progress
	for _, e := range f.Foes {
		if e.Chasing {
			s.Message = "Leave combat to use Bags."
			return
		}
	}
	facility, vendor := f.facilities()
	station := facility.Kind
	if (kind == "buy" || kind == "sell" || kind == "surplus" || kind == "reclaim" || kind == "order" || kind == "works") && vendor == "" {
		s.Message = "Visit a merchant first."
		return
	}
	s.Message = "That item is unavailable."
	switch kind {
	case "serve":
		f.serveMeal(id)
	case "rework":
		f.reworkGear(id, station)
	case "workkit":
		f.buildKit(id, facility)
	case "upgrade", "socket", "enchant", "salvage":
		f.improve(kind, id, station)
	case "lock":
		f.lockGear(id)
	case "surplus", "reclaim":
		f.disposeBatch(id, kind == "reclaim")
	case "prepare":
		f.prepareGathering(id)
	case "cultivate":
		f.farmAction(id)
	case "compost":
		f.feedBed(id)
	case "water", "harvest":
		plot, _, _ := strings.Cut(id, ":")
		if !f.nearBed(f.place(plot)) {
			s.Message = "Stand by the plot to tend it."
		} else if command != f.tendCommand(plot) {
			s.Message = "The crop has changed. Check Garden."
		} else if f.Casting.Remaining > 0 || f.gathering != "" {
			s.Message = "Finish your current action before gardening."
		} else {
			f.tend(plot)
		}
	case "pair":
		f.pairSeed(id)
	case "seed":
		f.sow(f.freeBed(), id)
	case "finish":
		f.finishProject(command, facility)
	case "make":
		if strings.HasPrefix(id, "quest_") {
			if r, ok := f.blotterRecipe(facility); ok && r.CanMake && r.ID == id {
				f.pressHerbs()
				return
			}
			if f.testSalve(id, facility) {
				return
			}
			if f.patchBoots(id, facility) {
				return
			}
			f.prepareDelivery(id, facility)
			return
		}
		id, _, _ = strings.Cut(id, ":review:")
		if strings.HasPrefix(id, "call_"+rarePrefix) {
			f.callHomelandHunt(id, facility, command)
			return
		}
		if strings.HasPrefix(id, "local_") {
			f.makeTechnique(id, facility, command)
			return
		}
		id, personal := strings.CutPrefix(id, "keep:")
		for _, r := range f.economy.Recipes {
			if r.ID == id {
				if !f.hasProfession(r.Profession) {
					s.Message = f.craftBlockReason(r, station)
					return
				}
				if !f.knowsPattern(r) {
					s.Message = r.Source
					return
				}
				if r.Quarry != "" && f.unclaimedTrophy(r.Quarry) {
					s.Message = f.quarryHint(r.Quarry)
					return
				}
				if !f.canMake(r, station) {
					s.Message = f.craftBlockReason(r, station)
					return
				}
				if personal && (r.Provision && f.PackedMeal != "" || len(f.craftOrders("craft:"+id)) == 0) {
					s.Message = "Review the current order and supplies."
					return
				}
				if !f.approveBatch(r, facility.ID, command, personal) {
					return
				}
				f.craftRecipe(r, personal)
				return
			}
		}
	case "adjust", "invest":
		if vendor != "" {
			f.toolCommand(vendor, command)
		}
	case "lot":
		f.tradeLot(id, facility, vendor)
	case "works":
		f.runWorks(id, vendor)
	case "trade":
		f.schoolAction(id)
	case "school":
		f.chooseTrade(id)
	case "order":
		f.deliver(id, vendor)
	case "buy":
		if price, ok := f.ask(f.economy.Exchange.Markets[vendor], id); ok {
			if f.Gold < price {
				s.Message = "Not enough gold."
				return
			}
			f.Gold -= price
			f.give(id, 1)
			s.Message = "Bought " + f.material(id).Name
			f.deliverFerry(vendor, id)
			f.questItem("buy", 1)
			f.tradeEvent("trade")
		}
	case "sell":
		item, _, quoted := strings.Cut(id, ":")
		m := f.material(item)
		if m.ID != "" {
			left, _ := f.cropDemand(item)
			if quoted && command != f.cropSaleCommand(m, vendor) || !quoted && left == 0 {
				s.Message = "Sale price or stock changed. Review the current offer."
				return
			}
			if f.localBid(m, vendor) <= 0 {
				s.Message = m.Name + " has no resale value."
				return
			}
			if f.questSale(m, vendor, f.ingredientClaims()) != nil {
				s.Message = "Needed for a quest. Review the sale first."
				return
			}
			if f.take(item, 1) {
				f.sold(m, vendor)
			}
			return
		}
		for i, g := range f.Equipment {
			if g.ID == item {
				offer := f.gearOffer(g, vendor)
				if offer == nil || quoted && offer.Command != command {
					f.Progress.Message = "Protected or changed gear. Review the offer again."
					return
				}
				f.Equipment = slices.Delete(f.Equipment, i, i+1)
				f.sold(g, vendor)
				return
			}
		}
	case "bag":
		if id == "route:on" || id == "route:off" {
			f.RouteLoot = id == "route:on"
			f.dirty = true
			f.Progress.Message = "New gear goes to the company bag first."
			if f.RouteLoot {
				f.Progress.Message = "New gear goes to matching party packs first."
			}
		} else if filter, ok := strings.CutPrefix(id, "filter:"); ok {
			f.setPackFilter(filter)
		} else if id == "sort" {
			f.smartPack()
		} else {
			f.extendBag(id, station, vendor != "")
		}
	case "vault":
		f.moveVault(id)
	case "outfit":
		f.dressHero(id)
	case "kit":
		f.changeKit(id)
	case "pack", "unpack":
		f.packGear(kind, id)
	case "equip":
		for i, m := range f.Equipment {
			if m.ID != id {
				continue
			}
			if m.OwnerID != "" || m.Equipped {
				if !f.roomFor(companyBag) {
					return
				}
				f.Equipment[i].Equipped = false
				f.Equipment[i].OwnerID = ""
				f.tradeEvent("equip")
				s.Message = "Removed " + f.fitted(m).Name
				f.dirty = true
				return
			}
			if reason := f.requirement(m); reason != "" {
				s.Message = reason
				return
			}
			owner := f.wearer(m)
			for j, g := range f.Equipment {
				if g.OwnerID == owner && g.Slot == m.Slot {
					f.Equipment[j].Equipped = false
					f.Equipment[j].OwnerID = ""
					f.Equipment[j].PackID = m.PackID
				}
			}
			f.Equipment[i].PackID = ""
			f.Equipment[i].OwnerID = owner
			f.Equipment[i].Equipped = true
			f.tradeEvent("equip")
			s.Message = "Equipped " + f.fitted(m).Name
			f.dirty = true
			return
		}
	}
}
func (f *fieldSession) sold(m fieldItem, vendor string) {
	m.Value = f.localBid(m, vendor)
	f.tradeEvent("trade")
	f.Gold += m.Value
	f.recordSale(m.ID, 1)
	f.Progress.Message = fmt.Sprintf("Sold %s • +%d gold", f.fitted(m).Name, m.Value)
	f.questItem("sell", 1)
	f.dirty = true
}
func (f *fieldSession) craftQuality(r fieldRecipe) int {
	quality := max(1, r.Quality)
	if rank := f.guildRank(r.Profession); rank >= 2 {
		quality = max(quality, rank)
	}
	return quality + f.expertise(r.Profession).Quality + f.kitBonus("quality")
}

// The renderer uses the confirmed trade, as several disciplines share a bench.
func (f *fieldSession) craftEvent(profession string) *fieldEvent {
	leader := strconv.Itoa(f.Leader)
	f.events = append(f.events, fieldEvent{Actor: leader, Target: leader, Kind: "craft", Label: profession})
	return &f.events[len(f.events)-1]
}

func (f *fieldSession) makeRecipe(r fieldRecipe) {
	f.craftRecipe(r, false)
}

func (f *fieldSession) craftRecipe(r fieldRecipe, personal bool) {
	before := len(f.Equipment)
	if f.makeBatch(r, personal) {
		if f.RecipePin == r.ID {
			f.RecipePin = ""
		}
		event := f.craftEvent(r.Profession)
		if len(f.Equipment) == before+1 {
			event.GearID = f.Equipment[before].ID
		}
	}
}

const potionsPerBatch = 3

func (f *fieldSession) keepBatch(r fieldRecipe) {
	s := &f.Progress
	s.Message = r.Name
	switch r.Output {
	case "hunt":
		f.callQuarry(r.Quarry)
	case "potion":
		f.give(r.Output, potionsPerBatch)
	case "restore":
		for i := range s.Size {
			s.HP[i] = f.member(*s, i).MaxHP
			f.Mana[i] = 100
		}
	default:
		if r.Provision {
			f.PackedMeal = r.ID
			s.Message = "Packed " + r.Name + " · Serve from Bags between fights."
		} else if effect, ok := f.economy.Effects[r.Output]; ok {
			if r.Profession == "Cooking" {
				f.clearFoodBuffs()
			}
			f.Buffs[r.Output] = f.Elapsed + f.boonDuration(r.Profession, effect)
		} else if m := f.material(r.Output); m.ID != "" {
			n := f.cargoYield(r)
			f.give(m.ID, n)
			s.Message = fmt.Sprintf("Made %s ×%d", m.Name, n)
		} else {
			floor, ceiling := f.craftRange(r)
			item := f.rollLimitedItem(r.Output, floor, ceiling, f.craftedLevel(r))
			f.storeGear(item)
			s.Message = "Crafted " + f.fitted(item).Name
			piece := &f.Equipment[len(f.Equipment)-1]
			f.craftPrice(r, piece)
			f.finishPattern(r, piece)
			if r.bridle != 0 {
				f.finishBridle(r, piece)
			}
			if r.glassMould != 0 {
				f.castGlass(r, piece)
			}
			if r.teacher != nil && r.fittedOutput != nil {
				if _, rivet := r.teacher.(*rivetCut); rivet {
					piece.Source = f.miningLesson.Trail.Quest.ID
				}
				piece.Name = r.Name + " of the " + piece.Affix
				piece.Description = r.Source
				if s, ok := r.teacher.(*millSling); ok {
					piece.Source = s.Quest.ID
					piece.Description = s.benefit
				}
				s.Message = "Crafted " + piece.Name
			}
			if d := f.economy.Hunts.byRecipe[r.ID]; d != nil {
				piece.Relic = r.ID
				piece.Description = d.perk()
				f.questItem("relics", 1)
				piece.Name = d.Recipe.Name + " of the " + piece.Affix
				piece.Locked = true
				s.Message = "Crafted " + piece.Name + " • Locked"
			}
		}
	}
}

func (f *fieldSession) weaveLock() string {
	if f.Initiate != "" {
		return "Join the company to use reinforcements."
	}
	rank := f.Progress.Weave
	if rank >= maxWeave {
		return "Reinforcements complete."
	}
	if level := f.economy.WeaveLevels[rank]; f.activeLevel() < level {
		return fmt.Sprintf("%s +%d unlocks at level %d.", f.Craft, rank+1, level)
	}
	return ""
}

func (f *fieldSession) makeBatch(r fieldRecipe, personal bool) bool {
	s := &f.Progress
	if r.Output == "weave" {
		previous := s.Weave
		hint := f.weaveLock()
		limit := maxWeave
		if hint != "" {
			limit = previous
		}
		if _, ok := f.applyWithWeaveLimit(s, "craft", limit); !ok {
			return false
		}
		if hint != "" {
			s.Message += " " + hint
		} else if s.Weave > previous {
			s.Message = fmt.Sprintf("%s • %s +%d reinforcement (+2 power, +1 armor) • %s", f.Company[tank].Name, f.Craft, s.Weave, f.data.ConsumableByID(f.Potion).Name)
		}
	} else {
		for key, n := range r.Needs {
			f.take(key, n)
		}
		if orders := f.craftOrders("craft:" + r.ID); !personal && len(orders) > 0 {
			s.Message = "Batch set aside for " + orders[0].Name
			if r.Output == "potion" {
				s.Message = fmt.Sprintf("%d potions set aside for %s", potionsPerBatch, orders[0].Name)
			}
		} else {
			kept := r
			smithEvent := f.smithFit(&kept)
			f.keepBatch(kept)
			if smithEvent != "" {
				f.questItem(smithEvent, 1)
			}
			f.sittingCraft(r)
			if r.ID == brothRecipe && f.kettleStage() == 2 {
				f.questItem(f.secondToll.coal.Sounding.Kettle.Quest.Event, 1)
			}
			f.sliceCraft(r)
			f.stitchCraft(r)
			f.supplyLessonCraft(r)
			f.leatherCraft(r)
			f.fishingCraft(r)
			f.inkCraft(r)
			f.workshopCraft(r)
			f.kilnCraft(r)
		}
	}
	if _, ok := f.school.Secondary[r.Profession]; ok && f.Studies != nil {
		f.practiceSecondary(r)
	} else {
		f.practice(r.Profession, 2)
		if f.knowsLesson(r) {
			f.gainTrade(r.Profession, 1)
			s.Message += " • +1 " + r.Profession + " XP from " + r.lesson.source
		}
	}
	if personal {
		f.Marks["craft:"+r.ID]++
	} else {
		f.questItem("craft:"+r.ID, 1)
	}
	f.projectGrant(r.Profession, r.ID)
	if p := f.economy.Projects[r.Profession]; r.ID == p.Recipe.ID && f.Marks["craft:"+r.ID] == 1 {
		f.Progress.Message += " • " + r.Profession + " perk unlocked"
	}
	f.dirty = true
	return true
}

func (f *fieldSession) chestReceipt(site fieldSite, rewards ...string) {
	f.lootReceipt = append(f.lootReceipt, rewards...)
	f.events = append(f.events, fieldEvent{
		Kind: "unseal", Actor: strconv.Itoa(f.Leader), Target: site.ID, X: site.X, Z: site.Z,
	})
}

func (f *fieldSession) useFacility(site fieldSite, action string) bool {
	s := &f.Progress
	switch {
	case site.Kind == "chest":
		if f.Refill[site.ID] != 0 {
			return false
		}
		finding := f.readChestSeal(site)
		f.Refill[site.ID] = 1
		message, supplies := f.hollowSupplies(site.ID)
		gold, rewards := f.chestReward(site, supplies)
		f.Gold += gold
		coins := fmt.Sprintf("+%d gold", gold)
		f.chestReceipt(site, append([]string{coins}, rewards...)...)
		s.Message = message + coins + " • " + rewards[0]
		if finding != "" {
			s.Message = finding
		}
		f.questItem("chest", 1)
		for _, q := range f.questBook {
			f.finishInspections(q)
		}
	case site.Kind == "merchant":
		s.Message = site.Name + " • Trade here or open the town mailbox."
	case f.economy.Stations[site.Kind] != "":
		s.Message = site.Name + " • Open Crafting for recipes."
	default:
		n, ok := f.economy.Nodes[site.ID]
		if !ok || action == "gather" {
			return false
		}
		if !f.hasProfession(n.Profession) {
			// Shared sites support logging alone without also granting the
			// herb, its seed, a sample or Herbalism XP.
			if f.canLog(n.Item) {
				s.Message = ""
				f.gatherTimber(n.Item)
				f.workshopFind(site.ID)
				f.Refill[site.ID] = f.Elapsed + n.Delay
				f.dirty = true
			}
			return true
		}
		count := f.nodeYield(n.Profession, n.Item)
		f.give(n.Item, count)
		xp := f.practice(n.Profession, 1)
		f.Refill[site.ID] = f.Elapsed + f.cuttingDelay(site.ID, n.Delay)
		s.Message = fmt.Sprintf("+%d %s • %s +%d", count, f.material(n.Item).Name, n.Profession, xp)
		f.harvestSource(site.ID)
		f.parcelCatch(site.ID)
		f.stillSample(site.ID)
		f.bridleMine(site.ID)
		f.recordHerbSample(site.ID)
		f.slingFind(site.ID)
		f.recordSurveyCut(site.ID)
		f.workshopFind(site.ID)
		f.recordRouteSupply(n.Item, site.ID)
		f.hook(site.ID)
		f.discover(n.Profession, n.Item)
		f.gatherTimber(n.Item)
		f.exposeSeam(site.ID)
		if n.Seed != "" && f.Marks["croft:"+site.ID] == 0 {
			stock := f.seed(n.Seed).Stock
			f.give(stock, 1)
			f.questItem("croft:"+site.ID, 1)
			s.Message += " • +1 " + f.material(stock).Name + " • Garden › Seeds"
		}
	}
	f.dirty = true
	return true
}
