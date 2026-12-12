package main

import (
	"slices"
	"strings"
)

type heroStyle struct {
	Look string `json:"look"`
	Hat  string `json:"hat"`
}

func (f *fieldSession) styleFor(id string) heroStyle {
	if id != "" && id == f.Founder {
		return heroStyle{Look: f.FounderLook, Hat: f.FounderHeadwear}
	}
	return f.Styles[id]
}

// Preserve the founder fields so a pre-stylist company retains its likeness.
// A companion's appearance follows their identity through class and role swaps.
func (f *fieldSession) restyle(args string) {
	id, look, ok := strings.Cut(args, ":")
	code, hat, complete := strings.Cut(look, ":")
	if !ok || !complete || !slices.Contains(f.Lineup[:f.Progress.Size], id) || !f.validLook(code) || !f.validHeadwear(hat) {
		f.Progress.Message = "Choose an active hero and valid features."
		return
	}
	for _, foe := range f.Foes {
		if foe.Chasing {
			f.Progress.Message = "Finish the fight before changing your appearance."
			return
		}
	}
	if code == "000000" {
		code = ""
	}
	if id == f.Founder {
		f.FounderLook = code
		f.FounderHeadwear = hat
	} else {
		if f.Styles == nil {
			f.Styles = map[string]heroStyle{}
		}
		if code == "" && hat == "" {
			delete(f.Styles, id)
		} else {
			f.Styles[id] = heroStyle{code, hat}
		}
	}
	f.Progress.Message = "Updated " + f.hero(id).Name + "’s appearance."
	f.dirty = true
}
