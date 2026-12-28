package main

import "fmt"

type coachRoute struct {
	LandingZ float64 `json:"landing_z,omitempty"`
	Region   string  `json:"region"`
	Name     string  `json:"name"`
	Fare     int     `json:"fare"`
	Discount int     `json:"discount,omitempty"`
	Pass     int     `json:"pass"`
	Paid     bool    `json:"paid,omitempty"`
}

func (f *fieldSession) coachDestination(id string) (point, bool) {
	if id == "sun" {
		return f.wild.Delta.Sunwash.Landing, true
	}
	for _, r := range f.wild.Regions {
		if r.ID == id {
			return r.Arrival, true
		}
	}
	return point{}, false
}

func (f *fieldSession) checkCoaches() error {
	seen := map[string]bool{}
	for _, r := range f.wild.Coaches {
		if _, ok := f.coachDestination(r.Region); !ok || seen[r.Region] || r.Name == "" || r.Fare <= 0 || r.Pass <= r.Fare || r.Paid || r.Discount != 0 {
			return fmt.Errorf("invalid coach route %q", r.Region)
		}
		seen[r.Region] = true
	}
	if len(seen) != len(f.wild.Regions)+1 {
		return fmt.Errorf("missing coach route")
	}
	return nil
}

// Only the Vale's two rest stops dispatch coaches. The existing ferries
// remain open to companies without money or a permanent pass.
func (f *fieldSession) coachFrame(v *fieldFrame) {
	if !v.CanSwap {
		return
	}
	for _, id := range []string{"camp", "inn"} {
		s := f.place(id)
		if f.anchor().dist(s.point) > 4 || !f.mesh.clear(f.anchor(), s.point) {
			continue
		}
		discount := 0
		for _, q := range f.questBook {
			if q.Evidence != nil && q.Evidence.CoachDiscount > discount && f.done(q.ID) && f.Marks["picked:"+q.ID+":"+evidenceSource] > 0 {
				discount = q.Evidence.CoachDiscount
			}
		}
		if f.paidRuling() == 1 {
			discount += f.secondToll.hearing.Discount
		}
		for _, r := range f.wild.Coaches {
			if !f.roadCleared(r.Region) && (r.Region != "sun" || f.Marks[deltaDone] <= 0) {
				continue
			}
			landing, _ := f.coachDestination(r.Region)
			r.LandingZ = landing.Z
			r.Paid = f.Marks["coach:"+r.Region] > 0
			if !r.Paid {
				r.Discount = min(discount, r.Fare-1)
				r.Fare -= r.Discount
			}
			v.Coaches = append(v.Coaches, r)
		}
		return
	}
}

func (r coachRoute) ticket(pass bool) (string, int) {
	if r.Paid {
		return r.Region + ":ride", 0
	}
	if pass {
		return fmt.Sprintf("%s:pass:%d", r.Region, r.Pass), r.Pass
	}
	return fmt.Sprintf("%s:fare:%d", r.Region, r.Fare), r.Fare
}

func (f *fieldSession) boardCoach(ticket string) {
	v := fieldFrame{CanSwap: f.canSwap()}
	f.coachFrame(&v)
	for _, r := range v.Coaches {
		for _, pass := range []bool{false, true} {
			key, cost := r.ticket(pass)
			if key != ticket {
				continue
			}
			if f.Gold < cost {
				f.Progress.Message = "Not enough gold for this journey."
				return
			}
			dest, ok := f.coachDestination(r.Region)
			if !ok {
				return
			}
			f.Gold -= cost
			if pass {
				f.questItem("coach:"+r.Region, 1)
			}
			f.warpInFormation(dest)
			f.Progress.Message = "Arrived in " + r.Name
			if cost > 0 {
				f.Progress.Message += fmt.Sprintf(" • −%d gold", cost)
			}
			return
		}
	}
	f.Progress.Message = "Reopen the atlas at camp or the inn for current routes."
}
