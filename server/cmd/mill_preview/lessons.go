package main

import "strconv"

// A solved council unlocks one local teaching per class. A hero can
// revisit the instructor to change their active technique at no cost.
func (f *fieldSession) lesson(id string) talentNode {
	h := f.hero(id)
	c := f.rules.Mastery.Trees.Classes[h.Trait]
	n := int(f.Masteries[id].Lessons[c.Slot])
	if n == 0 || n > len(f.rules.Mastery.Trees.Lessons[h.ClassID]) {
		return talentNode{}
	}
	return f.rules.Mastery.Trees.Lessons[h.ClassID][n-1]
}

func (f *fieldSession) instructor(card *councilCard) bool {
	if card == nil || !card.Solved || f.inBattle() {
		return false
	}
	d := f.story(card.HeroID)
	return f.Marks["council:"+d.ID] > 0 && f.near(f.place(d.stepID(-2))) && card.Name == d.Resident
}

func (f *fieldSession) lessonCard(card *councilCard) {
	if !f.instructor(card) {
		return
	}
	id := card.HeroID
	h := f.hero(id)
	current := f.lesson(id)
	card.Clue = card.Response
	card.Question = h.Title + " training"
	card.Response = "Choose one technique. You can switch here for free."
	if current.Name != "" {
		card.Response = "Choose another technique to replace " + current.Name + " for free."
	}
	for i, node := range f.rules.Mastery.Trees.Lessons[h.ClassID] {
		card.Replies = append(card.Replies, answer{ID: "lesson:" + id + ":" + h.ClassID + ":" + strconv.Itoa(i), Label: node.Name, Preview: node.Detail, Active: current == node})
	}
}

func (f *fieldSession) study(action string) {
	card := f.conversation()
	if !f.instructor(card) {
		return
	}
	f.lessonCard(card)
	for i, reply := range card.Replies {
		if reply.ID != action || reply.Active {
			continue
		}
		id := card.HeroID
		c := f.rules.Mastery.Trees.Classes[f.hero(id).Trait]
		track := f.Masteries[id]
		track.Lessons[c.Slot] = uint8(i + 1)
		f.Masteries[id] = track
		f.Progress.Message = f.hero(id).Name + " learned " + f.lesson(id).Name
		f.dirty = true
		return
	}
}
