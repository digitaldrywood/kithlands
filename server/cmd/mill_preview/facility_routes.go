package main

// Build connected components once, so opening the journal never runs A* to
// every workshop. Only shared edges join regions. A nearby island is not a
// walking destination, even when a trader stands beside the far shore.
type serviceDirectory struct {
	cell  []int
	towns [][]fieldSite
	plots map[int][]fieldSite
}

func (site fieldSite) workshopKind() string {
	if site.BenchKind != "" {
		return site.BenchKind
	}
	return "craft"
}

func (f *fieldSession) workshopSite(site fieldSite) fieldSite {
	if site.BenchAfter != "" && f.done(site.BenchAfter) {
		if site.BenchAfter == floodFerry && !f.floodHouse(site.ID, 2) {
			return site
		}
		if site.BenchAfter == roofQuest && !f.shelteredBench(site.ID) {
			return site
		}
		site.Kind = site.workshopKind()
	}
	return site
}

func (f *fieldSession) indexServices() {
	m := f.mesh
	d := serviceDirectory{cell: make([]int, len(m)), towns: [][]fieldSite{nil}, plots: make(map[int][]fieldSite)}
	for start := range m {
		if d.cell[start] != 0 {
			continue
		}
		id := len(d.towns)
		d.towns = append(d.towns, nil)
		d.cell[start] = id
		queue := []int{start}
		for i := 0; i < len(queue); i++ {
			for _, edge := range m[queue[i]].edges {
				if d.cell[edge.to] == 0 {
					d.cell[edge.to] = id
					queue = append(queue, edge.to)
				}
			}
		}
	}
	for _, site := range f.world.Sites {
		if site.Kind != "plant" && site.Kind != "merchant" && f.economy.Stations[site.Kind] == "" && site.BenchAfter == "" {
			continue
		}
		near, i := m.project(site.point)
		if i >= 0 && near.dist(site.point) < 1 {
			id := d.cell[i]
			if site.Kind == "plant" {
				d.plots[id] = append(d.plots[id], site)
			} else {
				d.towns[id] = append(d.towns[id], site)
			}
		}
	}
	f.services = d
}
func (f *fieldSession) serviceRoutes() map[string]fieldSite {
	if f.homelandID() != "" || len(f.services.cell) != len(f.mesh) {
		return nil
	}
	at := f.anchor()
	_, cell := f.mesh.project(at)
	if cell < 0 {
		return nil
	}
	shops := f.services.towns[f.services.cell[cell]]
	if len(shops) == 0 {
		return nil
	}
	out := make(map[string]fieldSite)
	for _, s := range shops {
		if s.BenchAfter != "" {
			s = f.workshopSite(s)
			if s.Kind != s.workshopKind() {
				continue
			}
		}
		if old, ok := out[s.Kind]; !ok || at.dist(s.point) < at.dist(old.point) {
			out[s.Kind] = s
		}
	}
	return out
}

func (f *fieldSession) merchantPrices(services map[string]fieldSite) map[string]int {
	shop, ok := services["merchant"]
	if !ok {
		return nil
	}
	market := f.economy.Exchange.Markets[shop.ID]
	prices := make(map[string]int, len(f.economy.Vendor))
	for _, item := range f.economy.Materials {
		if price, sold := f.ask(market, item.ID); sold {
			prices[item.ID] = price
		}
	}
	return prices
}
