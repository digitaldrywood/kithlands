package main

import (
	"fmt"
	"math"
	"strconv"
)

type seedKind struct {
	Source      string        `json:"source,omitempty"`
	Pair        *pairingOffer `json:"pair,omitempty"`
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Icon        string        `json:"icon"`
	Description string        `json:"description"`
	Stock       string        `json:"stock"`
	Duration    float64       `json:"duration"`
	Yield       int           `json:"yield"`
	Level       int           `json:"level"`
	Quantity    int           `json:"quantity"`
	CanPlant    bool          `json:"can_plant"`
}

type farmBed struct {
	Order     string `json:"order,omitempty"`
	Companion string `json:"companion,omitempty"`
	Flow      channels
	ID        string
	Due       float64
	Watered   bool
	Fed       bool
}
type cropView struct {
	Landmark  string  `json:"landmark,omitempty"`
	Hint      string  `json:"hint,omitempty"`
	Tend      string  `json:"tend,omitempty"`
	Forecast  string  `json:"forecast"`
	Fed       bool    `json:"fed,omitempty"`
	Treatment string  `json:"treatment,omitempty"`
	CanFeed   bool    `json:"can_feed,omitempty"`
	ID        string  `json:"id"`
	Plot      string  `json:"plot"`
	Name      string  `json:"name"`
	Icon      string  `json:"icon"`
	Duration  float64 `json:"duration"`
	Remaining float64 `json:"remaining"`
	Ripe      bool    `json:"ripe"`
	Watered   bool    `json:"watered"`
}
type gardenView struct {
	BedHint     string            `json:"bed_hint,omitempty"`
	BedLandmark string            `json:"bed_landmark,omitempty"`
	Seams       []seamView        `json:"seams"`
	Angling     []farmPlay        `json:"angling"`
	Channels    []farmPlay        `json:"channels"`
	Fieldwork   []preparationCard `json:"fieldwork"`
	Plot        string            `json:"plot"`
	Crops       []cropView        `json:"crops"`
	Seeds       []seedKind        `json:"seeds"`
}

func (f *fieldSession) seed(id string) seedKind {
	for _, s := range f.economy.Seeds {
		if s.ID == id {
			return s
		}
	}
	return seedKind{}
}
func (f *fieldSession) checkGarden() error {
	for _, s := range f.economy.Seeds {
		if s.ID == "" || s.Duration <= 0 || s.Yield <= 0 || s.Level < 1 || f.material(s.ID).ID == "" || s.Stock != "" && f.material(s.Stock).ID == "" {
			return fmt.Errorf("invalid seed %q", s.ID)
		}
	}
	for _, site := range f.world.Sites {
		if site.Kind == "plant" {
			guide := f.economy.PlotGuides[site.ID]
			landmark := f.place(guide.Landmark)
			if guide.Hint == "" || (landmark.Kind != "npc" && landmark.Kind != "rest") || site.dist(landmark.point) > 20 {
				return fmt.Errorf("invalid garden landmark for %q", site.ID)
			}
			s := f.seed(f.economy.Plots[site.ID])
			if s.ID == "" || s.Level != 1 || s.Stock != "" {
				return fmt.Errorf("invalid default seed for %q", site.ID)
			}
		}
	}
	return nil
}

// Mirror the camp bed into the Old Mill progress fields. Its introductory
// crop can also mature after two chores or one victory, including old saves.
func (f *fieldSession) grow() {
	if f.Beds == nil {
		f.Beds = map[string]farmBed{}
	}
	if f.Progress.Growth == 0 {
		return
	}
	b, ok := f.Beds["plot"]
	if !ok {
		id := f.economy.Plots["plot"]
		b = farmBed{ID: id, Due: f.Elapsed + f.seed(id).Duration}
	}
	if f.Progress.Growth == ripe {
		b.Due = min(b.Due, f.Elapsed)
	}
	if b.Due <= f.Elapsed {
		f.Progress.Growth = ripe
	}
	f.Beds["plot"] = b
}

const bedReach = 2.3

func (f *fieldSession) freeBed() string {
	best := bedReach
	id := ""
	for _, s := range f.world.Sites {
		if s.Kind != "plant" {
			continue
		}
		if _, ok := f.Beds[s.ID]; ok {
			continue
		}
		if d := f.anchor().dist(s.point); d <= best && f.mesh.clear(f.anchor(), s.point) {
			best = d
			id = s.ID
		}
	}
	return id
}

func (f *fieldSession) gardenFrame(v *fieldFrame) {
	v.gardenView = gardenView{Plot: f.freeBed(), Seeds: []seedKind{}, Crops: []cropView{}}
	if v.Plot == "" {
		v.BedHint, v.BedLandmark = f.bedGuide(v.Combat)
	}
	f.preparationFrame(v)
	f.husbandryFrame(v)
	for _, s := range f.economy.Seeds {
		s.Quantity = -1
		if s.Stock != "" {
			s.Quantity = f.count(s.Stock)
			s.Source = f.seedSource(s.ID)
		}
		s.CanPlant = !v.Combat && s.Quantity != 0 && v.Plot != "" && f.tradeLevel("Farming") >= s.Level
		s.Pair = f.companionOffer(s, v.Plot)
		s.Yield = f.cropYield(s, farmBed{})
		v.Seeds = append(v.Seeds, s)
	}
	for _, site := range f.world.Sites {
		b, ok := f.Beds[site.ID]
		if !ok {
			continue
		}
		s := f.seed(b.ID)
		c := cropView{ID: s.ID, Plot: site.ID, Name: s.Name, Icon: s.Icon, Duration: f.bloomSeason(site.ID, s), Remaining: max(0, b.Due-f.Elapsed), Ripe: b.Due <= f.Elapsed, Watered: b.Watered, Fed: b.Fed}
		if !f.nearBed(site) {
			c.Hint, c.Landmark = f.plotDirections(site)
		} else if !v.Combat {
			c.Tend = f.tendCommand(site.ID)
		}
		c.Forecast = f.harvestForecast(s, b)
		f.treatment(&c, site, v.Combat)
		if b.Flow.Turn > 0 {
			c.Treatment += "\nGarden / Water for irrigation rewards."
		}
		if b.Flow.Prize {
			c.Treatment += "\nRoot gold reserved."
		}
		v.Crops = append(v.Crops, c)
	}
}
func (f *fieldSession) tendCommand(plot string) string {
	b, planted := f.Beds[plot]
	if !planted {
		return ""
	}
	if b.Due <= f.Elapsed {
		return "harvest:" + plot + ":" + b.ID
	}
	if !b.Fed && !b.Watered {
		return "water:" + plot + ":" + b.ID
	}
	return ""
}

func (f *fieldSession) bedLabel(plot string) string {
	b, ok := f.Beds[plot]
	if !ok {
		return "Plant " + f.seed(f.economy.Plots[plot]).Name
	}
	s := f.seed(b.ID)
	if b.Due <= f.Elapsed {
		return "Harvest " + s.Name
	}
	if !b.Watered && !b.Fed {
		return "Water " + s.Name
	}
	return fmt.Sprintf("%s • %.0fs", s.Name, max(1, math.Ceil(b.Due-f.Elapsed-1e-6)))
}

func (f *fieldSession) sow(plot, id string) {
	s := f.seed(id)
	switch {
	case plot == "" || f.Beds[plot].ID != "":
		f.Progress.Message = "Stand by an empty plot first."
	case s.ID == "" || f.tradeLevel("Farming") < s.Level:
		f.Progress.Message = "Improve Farming to grow this crop."
	case s.Stock != "" && !f.take(s.Stock, 1):
		f.Progress.Message = f.seedSource(s.ID)
	default:
		f.startCrop(plot, s)
	}
}
func (f *fieldSession) startCrop(plot string, s seedKind) {
	id := s.ID
	f.Beds[plot] = farmBed{ID: id, Due: f.Elapsed + f.bloomSeason(plot, s), Flow: f.startChannels(plot, id)}
	if plot == "plot" {
		f.Progress.Growth = 1
	}
	f.Progress.Message = s.Name + " planted • Water for speed or add compost in Garden › Crops."
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: plot, Kind: "gather", Label: "sow"})
	f.questItem("seed:"+id, 1)
}

func (s seedKind) wateringTimeSaved() float64 {
	return s.Duration * .25
}

func (f *fieldSession) tend(plot string) {
	b, ok := f.Beds[plot]
	if !ok {
		f.sow(plot, f.economy.Plots[plot])
		return
	}
	s := f.seed(b.ID)
	label := "check"
	if b.Due > f.Elapsed {
		if !b.Watered && !b.Fed {
			label = "water"
			b.Watered = true
			b.Due = max(f.Elapsed, b.Due-s.wateringTimeSaved())
			f.Beds[plot] = b
			f.dirty = true
		}
		switch {
		case b.Due <= f.Elapsed:
			f.Progress.Message = s.Name + " is ready to harvest."
		case label == "water":
			f.Progress.Message = s.Name + " watered."
		default:
			f.Progress.Message = s.Name + " is growing."
		}
	} else {
		label = "harvest:" + s.ID
		n := f.cropYield(s, b)
		if f.LastCrop == nil {
			f.LastCrop = map[string]string{}
		}
		previous := f.LastCrop[plot]
		f.LastCrop[plot] = s.ID
		f.give(s.ID, n)
		f.rootHarvest(plot, s.ID)
		xp := f.practice("Farming", 2)
		f.questItem("harvest:"+s.ID, n)
		f.Progress.Message = fmt.Sprintf("+%d %s • Farming +%d", n, s.Name, xp)
		if b.Fed {
			f.harvestOrder(b)
			f.findSpecimen("Farming", s.ID)
			if s.Stock != "" {
				f.give(s.Stock, 1)
				f.Progress.Message += " • Seed saved"
			}
		}
		if b.Flow.Prize {
			sap := f.economy.Specialties["Farming"].Find
			f.give(sap, 1)
			f.Progress.Message += " • " + f.material(sap).Name + " for weir brocade"
		}
		if b.Companion != "" {
			item := f.economy.Nursery.bySeed[s.ID].Harvest
			f.give(item.ID, 1)
			f.Progress.Message += " • +1 " + item.Name
		}
		f.discover("Farming", s.ID)
		f.rotationHarvest(plot, previous, b)
		f.sowHarvest(s.ID)
		delete(f.Beds, plot)
		if plot == "plot" {
			f.Progress.Growth = 0
		}
	}
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: plot, Kind: "gather", Label: label})
}
