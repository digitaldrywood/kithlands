package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type freightKit struct {
	Bench, Hint, Suggest          string
	Posts, Next, Names            []string
	Caps, Goal                    [3]int
	Order, Inspect, Pour, Collect utilityStop
	Rewards                       []seamStore
	measures                      map[[3]int]*freightMeasure
}

type freightMeasure struct {
	card  utilityStop
	pours [][3]int
	hint  int
}

func (d *freightKit) includes(site string) bool {
	return site == d.Bench || slices.Contains(d.Posts, site)
}

func (d *freightKit) prepare(f *fieldSession) error {
	if len(d.Posts) != 2 || d.Posts[0] == d.Posts[1] || slices.Contains(d.Posts, d.Bench) || len(d.Next) != 3 || len(d.Names) != 3 || len(d.Rewards) != 2 || len(d.Order.Choices) != 1 || len(d.Inspect.Choices) != 1 || len(d.Collect.Choices) != 3 || len(d.Pour.Choices) != 0 || d.Hint == "" || d.Suggest == "" {
		return fmt.Errorf("invalid freight order")
	}
	for _, site := range []string{d.Bench, d.Posts[0], d.Posts[1]} {
		if f.place(site).Kind != "utility" {
			return fmt.Errorf("missing freight station %q", site)
		}
	}
	for i, maxFill := range d.Caps {
		if maxFill < 1 || maxFill > 20 || d.Goal[i] < 0 || d.Goal[i] > maxFill {
			return fmt.Errorf("invalid vessel %q", d.Names[i])
		}
	}
	for _, r := range d.Rewards {
		if r.Quantity < 1 || r.Item == "" {
			return fmt.Errorf("empty freight reward")
		}
	}
	d.measures = map[[3]int]*freightMeasure{}
	d.build([3]int{d.Caps[0]})
	if d.measures[d.Goal] == nil {
		return fmt.Errorf("unreachable freight measure")
	}
	distance := map[[3]int]int{d.Goal: 0}
	for depth := 1; len(distance) < len(d.measures); depth++ {
		before := len(distance)
		for fill, step := range d.measures {
			if _, ok := distance[fill]; ok {
				continue
			}
			for i, target := range step.pours {
				if cost, ok := distance[target]; ok && cost == depth-1 {
					step.hint = i
					distance[fill] = depth
					break
				}
			}
		}
		if len(distance) == before {
			return fmt.Errorf("stranded freight measure")
		}
	}
	return nil
}

func (d *freightKit) build(fill [3]int) {
	if d.measures[fill] != nil {
		return
	}
	step := &freightMeasure{card: d.Pour}
	d.measures[fill] = step
	if fill == d.Goal {
		return
	}
	var labels []string
	for i, n := range fill {
		labels = append(labels, fmt.Sprintf("%s %d/%d", d.Names[i], n, d.Caps[i]))
		for j, limit := range d.Caps {
			qty := min(n, limit-fill[j])
			if i == j || qty <= 0 {
				continue
			}
			next := fill
			next[i] -= qty
			next[j] += qty
			step.pours = append(step.pours, next)
			step.card.Choices = append(step.card.Choices, fmt.Sprintf("%s → %s  ·  %d", d.Names[i], d.Names[j], qty))
			d.build(next)
		}
	}
	step.card.Choices = append(step.card.Choices, d.Hint)
	step.card.Question = strings.ReplaceAll(step.card.Question, "{gauges}", strings.Join(labels, " · "))
}

func (d *freightKit) fill(f *fieldSession, key string) [3]int {
	jug, cup := f.Marks[key+":jug"], f.Marks[key+":cup"]
	fill := [3]int{d.Caps[0] - jug - cup, jug, cup}
	if d.measures[fill] == nil {
		return [3]int{d.Caps[0]}
	}
	return fill
}

func (l *glasscaseLesson) freightStop(f *fieldSession, q questDef, site string) utilityStop {
	d := &l.Freight
	if f.Marks["taken:"+d.Bench] > 0 {
		return utilityStop{}
	}
	tested := f.Marks[q.Event+":checked"] & 3
	var s utilityStop
	if site == d.Bench {
		switch {
		case tested != 3:
			s = d.Order
			s.Value = 1
			if tested != 0 {
				s.Clue = d.Next[tested-1]
			}
		case d.fill(f, q.Event) == d.Goal:
			s = d.Collect
			s.Value = 5
			s.Choices = slices.Clone(s.Choices)
			for i, r := range d.Rewards {
				s.Choices[i] = strings.ReplaceAll(s.Choices[i], "{item}", r.label(f))
				if strings.Contains(s.Choices[i], "{skill}") {
					s.Choices[i] = strings.ReplaceAll(s.Choices[i], "{skill}", strconv.Itoa(f.bandageRequirement(r.Item)))
				}
			}
		default:
			step := d.measures[d.fill(f, q.Event)]
			s = step.card
			s.Value = 4
			if f.Marks[q.Event+":hint"] != 0 {
				s.Clue = strings.ReplaceAll(d.Suggest, "{move}", s.Choices[step.hint])
			}
		}
	} else {
		i := slices.Index(d.Posts, site)
		if tested&(1<<i) != 0 {
			return utilityStop{}
		}
		s = d.Inspect
		s.Value = 2
		if f.Marks[q.Event+":bird"] == i+1 {
			finding := 0
			if i != int(uint64(f.Seed)%2) {
				finding = 1 + int(uint64(f.Seed)/2%2)
			}
			s = l.Handle
			s.Value = 6 + finding
			s.Question = l.Readings[finding]
		} else if f.Marks[q.Event+":mistake"] == i+1 {
			s.Question = l.Miss
		}
	}
	s.Site = site
	s.Revision = f.Marks[q.Event+":turn"]
	return s
}

func (l *glasscaseLesson) freightReply(f *fieldSession, q questDef, s utilityStop, choice int) {
	d := &l.Freight
	k := q.Event
	switch s.Value {
	case 1:
		f.Progress.Message = s.Clue
	case 2:
		f.Marks[k+":bird"] = slices.Index(d.Posts, s.Site) + 1
		delete(f.Marks, k+":mistake")
		f.Progress.Message = l.freightStop(f, q, s.Site).Question
		return
	case 6, 7, 8:
		i := slices.Index(d.Posts, s.Site)
		delete(f.Marks, k+":bird")
		if choice != s.Value-6 {
			f.Marks[k+":mistake"] = i + 1
			f.Progress.Message = l.Miss
			return
		}
		f.Marks[k+":checked"] |= 1 << i
		f.Progress.Message = d.Next[(f.Marks[k+":checked"]&3)-1]
	case 4:
		step := d.measures[d.fill(f, k)]
		if choice == len(step.pours) {
			f.Marks[k+":hint"] = 1
		} else {
			next := step.pours[choice]
			f.Marks[k+":jug"], f.Marks[k+":cup"] = next[1], next[2]
			delete(f.Marks, k+":hint")
		}
		f.Progress.Message = l.freightStop(f, q, d.Bench).Question
		return
	case 5:
		if choice < len(d.Rewards) {
			r := d.Rewards[choice]
			if f.material(r.Item).Name == "" {
				return
			}
			f.give(r.Item, r.Quantity)
			f.questItem("taken:"+d.Bench, 1)
			f.Progress.Message = r.label(f)
			f.chestReceipt(f.place(d.Bench), f.Progress.Message)
		}
	}
	f.detourHost = ""
}
