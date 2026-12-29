package main

import "fmt"

type huntBait struct {
	Food, Water, Use, Buy, Ready, Snared, Washed string
	Price                                        int
	Delay                                        float64
}

const (
	baitPack = "bait_pack"
	baitBuy  = "bait_buy"
	inkWash  = "sound:ink_wash"
)

func (b huntBait) check(f *fieldSession, ink bool) error {
	if b.Price <= 0 || b.Delay <= 0 || b.Use == "" || b.Buy == "" || b.Ready == "" || b.Snared == "" || f.material(b.Food).Use != "Eat" || ink && (b.Washed == "" || f.material(b.Water).Use != "Drink") {
		return fmt.Errorf("invalid bait for %s", b.Food)
	}
	return nil
}

func (b huntBait) available(f *fieldSession) bool {
	claims := f.ingredientClaims()
	return f.count(b.Food) > claims.needed(b.Food) && (b.Water == "" || f.count(b.Water) > claims.needed(b.Water))
}

func (b huntBait) options(f *fieldSession, id string, add func(string, string)) {
	if f.Marks["bait:"+id] != 0 || f.inBattle() {
		return
	}
	if b.available(f) {
		add(baitPack, b.Use)
	}
	if f.Gold >= b.Price {
		add(baitBuy, fmt.Sprintf(b.Buy, b.Price))
	}
}

func (b huntBait) arm(f *fieldSession, id, verb string) bool {
	key := "bait:" + id
	if f.Marks[key] != 0 || f.inBattle() {
		return false
	}
	switch verb {
	case coveBait:
		if id != pressHound || !f.coveBaitReady() {
			return false
		}
		f.questItem(coveUsed, 1)
	case baitPack:
		if !b.available(f) {
			return false
		}
		f.take(b.Food, 1)
		if b.Water != "" {
			f.take(b.Water, 1)
		}
	case baitBuy:
		if f.Gold < b.Price {
			return false
		}
		f.Gold -= b.Price
	default:
		return false
	}
	f.Marks[key] = 1
	if b.Water != "" {
		f.Marks[inkWash] = 1
	}
	f.dirty = true
	f.Progress.Message = b.Ready
	return true
}

func (f *fieldSession) springBait(e *foeState) {
	key := "bait:" + e.ID
	if f.Marks[key] == 0 {
		return
	}
	b := f.secondToll.reeds.Bait
	if e.ID == pressHound {
		b = f.secondToll.sound.Press.Bait
	}
	delete(f.Marks, key)
	e.Stun = max(e.Stun, b.Delay)
	f.Progress.Message = b.Snared
	f.dirty = true
}
