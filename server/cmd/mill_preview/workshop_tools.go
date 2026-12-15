package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// Tools are company investments. Installation, tuning progress and the
// shift's deadline all survive reload via Marks and Refill.
type guildTool struct {
	Name, Tip              string
	Price, Level, Quantity int
	Resources, Axes        []string
	Moves                  []calibration
}
type calibration struct {
	Label   string `json:"label"`
	First   int    `json:"first"`
	Second  int    `json:"second"`
	Command string `json:"command,omitempty"`
}
type toolCard struct {
	shortfall   int
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Icon        string        `json:"icon"`
	Progress    string        `json:"progress"`
	Ready       bool          `json:"ready"`
	Lot         *guildLot     `json:"lot,omitempty"`
	Axes        []string      `json:"axes,omitempty"`
	Target      []int         `json:"target,omitempty"`
	Current     []int         `json:"current,omitempty"`
	Moves       []calibration `json:"moves,omitempty"`
}

func (f *fieldSession) checkTools() error {
	book := &f.economy.Exchange.Works
	if book.PracticeSeconds <= 0 {
		return fmt.Errorf("invalid tool practice time")
	}
	allowed := map[string]bool{}
	for _, s := range f.economy.Seeds {
		allowed[s.ID] = true
	}
	for _, node := range f.economy.Nodes {
		allowed[node.Item] = true
	}
	for _, y := range book.Yards {
		t := y.Tool
		if t.Name == "" || t.Tip == "" || t.Price < 1 || t.Quantity < 1 || t.Level < 1 || len(t.Resources) < 1 || len(t.Axes) != 2 || len(t.Moves) != 2 || t.Axes[0] == "" || t.Axes[1] == "" {
			return fmt.Errorf("invalid tool at %s", y.Merchant)
		}
		for _, id := range t.Resources {
			if !allowed[id] {
				return fmt.Errorf("duplicate or unknown harvest %s", id)
			}
			delete(allowed, id)
		}
		for _, m := range t.Moves {
			if m.Label == "" || m.First < 0 || m.Second < 0 || m.First > 5 || m.Second > 5 {
				return fmt.Errorf("invalid tool move at %s", y.Merchant)
			}
		}
		a, b := t.Moves[0], t.Moves[1]
		if a.First*b.Second == a.Second*b.First {
			return fmt.Errorf("ambiguous tool settings at %s", y.Merchant)
		}
	}
	return nil
}
func (y guildYard) toolMark() string { return "tool:" + y.Merchant }
func (f *fieldSession) toolYield(item string) int {
	for _, y := range f.economy.Exchange.Works.Yards {
		if f.Marks[y.toolMark()] > 0 && slices.Contains(y.Tool.Resources, item) {
			return y.Tool.Quantity
		}
	}
	return 0
}
func (f *fieldSession) practiceTools(profession string) {
	w := &f.economy.Exchange.Works
	for _, y := range w.Yards {
		key := y.key()
		if f.Refill[key] > f.Elapsed && f.Marks[y.toolMark()] > 0 && (profession == y.Process.Profession || profession == y.Export.Profession) {
			f.Refill[key] = max(f.Elapsed, f.Refill[key]-float64(w.PracticeSeconds))
		}
	}
}
func (f *fieldSession) toolFrame(y guildYard, merchant string, combat bool) toolCard {
	mark := y.toolMark()
	t := y.Tool
	a, b := y.Process.Profession, y.Export.Profession
	names := make([]string, len(t.Resources))
	for i, id := range t.Resources {
		names[i] = f.material(id).Name
	}
	benefit := fmt.Sprintf("+%d whenever you harvest %s.", t.Quantity, strings.Join(names, ", "))
	card := toolCard{ID: mark, Name: t.Name, Icon: y.Icon}
	own := f.Marks[mark] > 0
	busy := f.Refill[y.key()] > f.Elapsed
	if !own || !busy {
		card.Description = fmt.Sprintf("%s\n%s\n\nCut %ds from a shift by practicing %s or %s. Or match the gauges here to finish early.", y.Name, benefit, f.economy.Exchange.Works.PracticeSeconds, a, b)
		if own {
			card.Progress = "Installed · Off shift"
			if f.Marks[y.key()] == 0 {
				card.Description += "\nOpen the cooperative under Works."
			} else {
				card.Description += "\nStart a shift under Works."
			}
			return card
		}
		card.Description += fmt.Sprintf("\n\nCompany investment · %d gold once", t.Price)
		switch {
		case combat:
			card.Progress = "Leave combat"
		case max(f.tradeLevel(a), f.tradeLevel(b)) < t.Level:
			card.Progress = fmt.Sprintf("%s or %s Lv %d", a, b, t.Level)
		case f.Gold < t.Price:
			card.shortfall = t.Price - f.Gold
			card.Progress = fmt.Sprintf("%d gold short", card.shortfall)
		default:
			card.Progress = fmt.Sprintf("Install · %d gold", t.Price)
			card.Ready = true
			card.Lot = &guildLot{Command: fmt.Sprintf("invest:%s:%s:%d", merchant, y.Merchant, f.Gold), Label: "Install", Detail: fmt.Sprintf("Invest %d gold in %s for the whole company.\n\n%s\nFinish active shifts by matching both gauges.\n\nGold    %d to %d", t.Price, t.Name, benefit, f.Gold, f.Gold-t.Price)}
		}
		return card
	}
	if combat {
		card.Progress = "Leave combat"
		card.Description = benefit
		return card
	}
	card.Progress = fmt.Sprintf("Tend now · %.0fs left", math.Ceil(f.Refill[y.key()]-f.Elapsed))
	card.Ready = true
	card.Description = t.Tip
	card.Axes = t.Axes
	epoch := f.Marks[y.key()]
	// Vary the exact recipe with each shift, but never change it on reload.
	rng := rand.New(rand.NewPCG(uint64(f.Seed), uint64(epoch)))
	card.Target = []int{0, 0}
	card.Current = []int{0, 0}
	for i, m := range t.Moves {
		steps := 1 + rng.IntN(2)
		n := f.Marks[fmt.Sprintf("%s:%d", mark, i)]
		card.Target[0] += m.First * steps
		card.Target[1] += m.Second * steps
		card.Current[0] += m.First * n
		card.Current[1] += m.Second * n
		m.Command = fmt.Sprintf("adjust:%s:%s:%d:%d:%d", merchant, y.Merchant, epoch, f.Marks[mark], i)
		card.Moves = append(card.Moves, m)
	}
	return card
}
func (f *fieldSession) clearDials(y guildYard) {
	delete(f.Marks, y.toolMark()+":0")
	delete(f.Marks, y.toolMark()+":1")
}
func (f *fieldSession) toolCommand(merchant, action string) {
	for _, y := range f.economy.Exchange.Works.Yards {
		card := f.toolFrame(y, merchant, false)
		mark := y.toolMark()
		if card.Lot != nil && card.Lot.Command == action {
			f.Gold -= y.Tool.Price
			f.questItem(mark, 1)
			f.tradeEvent("trade")
			f.Progress.Message = card.Name + " installed at " + y.Name + "."
			return
		}
		for i, m := range card.Moves {
			if m.Command != action {
				continue
			}
			f.Marks[mark]++ // Also the revision guard for repeated submissions.
			f.Marks[fmt.Sprintf("%s:%d", mark, i)]++
			f.dirty = true
			x := card.Current[0] + m.First
			z := card.Current[1] + m.Second
			switch {
			case x == card.Target[0] && z == card.Target[1]:
				f.Refill[y.key()] = f.Elapsed
				f.clearDials(y)
				f.tradeEvent("craft")
				f.Progress.Message = y.Name + " ready. Choose a new shift under Works."
			case x > card.Target[0] || z > card.Target[1]:
				f.clearDials(y)
				f.Progress.Message = "Gauge exceeded. Try again. Your shift keeps running."
			default:
				f.Progress.Message = fmt.Sprintf("%s · %s %d · %s %d", card.Name, card.Axes[0], x, card.Axes[1], z)
			}
			return
		}
	}
	f.Progress.Message = "Check the current workshop settings."
}
