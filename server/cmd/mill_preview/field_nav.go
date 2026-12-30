package main

import (
	"math"
	"slices"
	"sort"
	"sync"
)

// World rectangles describe legal agent centers (the art author has already
// allowed for party radius). X,Z are in Godot metres, not screen pixels.
type point struct {
	X float64 `json:"x"`
	Z float64 `json:"z"`
}

func (a point) dist(b point) float64 { return math.Hypot(a.X-b.X, a.Z-b.Z) }
func (a point) add(v point) point    { return point{a.X + v.X, a.Z + v.Z} }
func (a point) sub(v point) point    { return point{a.X - v.X, a.Z - v.Z} }
func (a point) mul(s float64) point  { return point{a.X * s, a.Z * s} }
func (a point) toward(b point, d float64) point {
	if l := a.dist(b); l > d {
		return a.add(b.sub(a).mul(d / l))
	}
	return b
}

func closestOnSegment(from, to, obstacle point) point {
	ray := to.sub(from)
	if length := along(ray, ray); length > 0 {
		t := max(0., min(1., along(ray, obstacle.sub(from))/length))
		return from.add(ray.mul(t))
	}
	return from
}

type fieldRect struct {
	point
	W float64 `json:"w"`
	D float64 `json:"d"`
}

func (r fieldRect) inside(p point) bool {
	return math.Abs(p.X-r.X) <= r.W/2 && math.Abs(p.Z-r.Z) <= r.D/2
}

func (f *fieldSession) beyondGateway(p point) bool {
	return p.X > 150 && !f.wild.Wilderness.inside(p)
}

type navCell struct {
	lo, hi point
	edges  []portal
}

type portal struct {
	to int
	point
}

type navMesh []navCell

// Build a rectangle decomposition. Within each vertical strip, free intervals
// are merged; neighboring strips connect only through non-zero shared edges.
// A touching corner is deliberately not a walkable portal.
func makeMesh(areas, blocks []fieldRect) navMesh {
	var xs, zs []float64
	for _, group := range [][]fieldRect{areas, blocks} {
		for _, r := range group {
			xs = append(xs, r.X-r.W/2, r.X+r.W/2)
			zs = append(zs, r.Z-r.D/2, r.Z+r.D/2)
		}
	}
	slices.Sort(xs)
	slices.Sort(zs)
	xs, zs = slices.Compact(xs), slices.Compact(zs)
	// Test only rectangles crossing the current column. Most columns
	// belong to just one distant island, even on a large world map.
	crossing := func(dst, group []fieldRect, x float64) []fieldRect {
		dst = dst[:0]
		for _, r := range group {
			if math.Abs(r.X-x) <= r.W/2 {
				dst = append(dst, r)
			}
		}
		return dst
	}
	var land, obstacles []fieldRect
	free := func(p point) bool {
		contains := func(r fieldRect) bool { return r.inside(p) }
		return slices.ContainsFunc(land, contains) && !slices.ContainsFunc(obstacles, contains)
	}
	var mesh navMesh
	prev := 0
	for xi := 1; xi < len(xs); xi++ {
		left, right := xs[xi-1], xs[xi]
		if right-left < 1e-7 {
			continue
		}
		x := (left + right) / 2
		land = crossing(land, areas, x)
		obstacles = crossing(obstacles, blocks, x)
		start := len(mesh)
		var open bool
		for zi := 1; zi < len(zs); zi++ {
			bot, top := zs[zi-1], zs[zi]
			if top-bot < 1e-7 {
				continue
			}
			if !free(point{(left + right) / 2, (bot + top) / 2}) {
				open = false
				continue
			}
			if open {
				mesh[len(mesh)-1].hi.Z = top
				continue
			}
			mesh = append(mesh, navCell{lo: point{left, bot}, hi: point{right, top}})
			open = true
		}
		for i := prev; i < start; i++ {
			for j := start; j < len(mesh); j++ {
				bot, top := max(mesh[i].lo.Z, mesh[j].lo.Z), min(mesh[i].hi.Z, mesh[j].hi.Z)
				if top-bot <= 1e-7 {
					continue
				}
				c := point{left, (bot + top) / 2}
				mesh[i].edges = append(mesh[i].edges, portal{j, c})
				mesh[j].edges = append(mesh[j].edges, portal{i, c})
			}
		}
		prev = start
	}
	return mesh
}

func (m navMesh) project(p point) (point, int) {
	first := sort.Search(len(m), func(i int) bool { return m[i].hi.X >= p.X })
	for i := first; i < len(m) && m[i].lo.X <= p.X; i++ {
		if m[i].lo.Z <= p.Z && p.Z <= m[i].hi.Z {
			return p, i
		}
	}
	best := math.Inf(1)
	var q point
	index := -1
	left, right := first-1, first
	for left >= 0 || right < len(m) {
		dl, dr := math.Inf(1), math.Inf(1)
		if left >= 0 {
			dl = p.X - m[left].hi.X
		}
		if right < len(m) {
			dr = max(0., m[right].lo.X-p.X)
		}
		if min(dl, dr) > best {
			break
		}
		i := right
		if right == len(m) || left >= 0 && dl <= dr {
			i = left
			left--
		} else {
			right++
		}
		c := &m[i]
		h := point{max(c.lo.X, min(p.X, c.hi.X)), max(c.lo.Z, min(p.Z, c.hi.Z))}
		if d := p.dist(h); d < best || d == best && i < index {
			best, q, index = d, h, i
		}
	}
	return q, index
}

// Traverse the mesh along a segment. All movement shortcuts, aggro and
// ranged attacks use this same test; a thin wall cannot be stepped over.
func (m navMesh) clear(a, b point) bool {
	if b.X < a.X {
		a, b = b, a
	}
	span := b.sub(a)
	at := 0.0
	last := -1
	// makeMesh emits strips in ascending X. Start at the first
	// touching strip, preserving absolute indexes for portal checks.
	first := sort.Search(len(m), func(i int) bool { return m[i].hi.X >= a.X })
	for i := first; i < len(m); i++ {
		c := m[i]
		if c.lo.X > b.X {
			break
		}
		start, end := 0.0, 1.0
		if span.X > 0 {
			start = max(start, (c.lo.X-a.X)/span.X)
			end = min(end, (c.hi.X-a.X)/span.X)
		}
		switch {
		case span.Z > 0:
			start = max(start, (c.lo.Z-a.Z)/span.Z)
			end = min(end, (c.hi.Z-a.Z)/span.Z)
		case span.Z < 0:
			start = max(start, (c.hi.Z-a.Z)/span.Z)
			end = min(end, (c.lo.Z-a.Z)/span.Z)
		default:
			if a.Z < c.lo.Z || a.Z > c.hi.Z {
				continue
			}
		}
		if start <= at+1e-8 && end > at {
			// Do not squeeze through a corner shared by two isolated cells.
			if last >= 0 && !slices.ContainsFunc(m[last].edges, func(e portal) bool { return e.to == i }) {
				continue
			}
			last = i
			at = end
			if at >= 1-1e-8 {
				return true
			}
		}
	}
	return false
}

type routeNode struct {
	via             int
	pos             point
	cost            float64
	queued, visited bool
}

type routeSearch struct {
	nodes    []routeNode
	frontier []int
}

var routeSearches = sync.Pool{New: func() any { return new(routeSearch) }}

// Use A* over portals, then string-pull the route to remove unnecessary bends.
func (m navMesh) route(a, b point) []point {
	a, start := m.project(a)
	b, goal := m.project(b)
	if start < 0 {
		return nil
	}
	if start == goal || m.clear(a, b) {
		return []point{b}
	}
	search := routeSearches.Get().(*routeSearch)
	defer routeSearches.Put(search)
	search.nodes = slices.Grow(search.nodes[:0], len(m))[:len(m)]
	nodes := search.nodes
	clear(nodes)
	nodes[start] = routeNode{via: -1, pos: a, queued: true}
	search.frontier = append(search.frontier[:0], start)
	for {
		current, slot := -1, -1
		best := math.Inf(1)
		for index, i := range search.frontier {
			n := &nodes[i]
			if n.cost > best {
				continue
			}
			if rank := n.cost + n.pos.dist(b); rank < best || rank == best && i < current {
				best, current, slot = rank, i, index
			}
		}
		if current < 0 {
			return nil
		}
		if current == goal {
			break
		}
		last := len(search.frontier) - 1
		search.frontier[slot] = search.frontier[last]
		search.frontier = search.frontier[:last]
		nodes[current].visited = true
		n := nodes[current]
		for _, e := range m[current].edges {
			// Cross where the desired segment reaches the portal, clamped
			// to its opening. A midpoint can send a short walk to the far
			// end of a long lane even when a corner is within reach.
			lo := max(m[current].lo.Z, m[e.to].lo.Z)
			hi := min(m[current].hi.Z, m[e.to].hi.Z)
			pad := min(0.12, (hi-lo)/2)
			z := n.pos.Z
			if dx := b.X - n.pos.X; dx != 0 {
				z += (b.Z - n.pos.Z) * max(0, min(1, (e.X-n.pos.X)/dx))
			}
			e.Z = max(lo+pad, min(hi-pad, z))
			cost := n.cost + n.pos.dist(e.point)
			next := &nodes[e.to]
			if next.visited || next.queued && cost >= next.cost {
				continue
			}
			if !next.queued {
				search.frontier = append(search.frontier, e.to)
			}
			*next = routeNode{via: current, pos: e.point, cost: cost, queued: true}
		}
	}
	path := []point{b}
	for i := goal; i != start; i = nodes[i].via {
		path = append(path, nodes[i].pos)
	}
	var result []point
	for len(path) > 0 {
		i := 0
		for i < len(path)-1 && !m.clear(a, path[i]) {
			i++
		}
		a = path[i]
		result = append(result, a)
		path = path[:i]
	}
	return result
}

func (m navMesh) slide(a, v point) point {
	for _, d := range []point{v, {v.X, 0}, {0, v.Z}} {
		if d != (point{}) && m.clear(a, a.add(d)) {
			return a.add(d)
		}
	}
	return a
}
