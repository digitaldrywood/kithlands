package main

import (
	"path/filepath"
	"testing"
)

func TestHomelandHollows(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			c := campaign{t: t, f: fresh(t), low: 100}
			c.tick("story:" + d.ID)
			key, box := hollowNode(d.ID), hollowChest(d.ID)
			chest := c.f.place(box)
			plant := c.f.place(key)
			for _, route := range [][2]point{{d.Start, plant.point}, {plant.point, chest.point}, {chest.point, d.Start}} {
				start, end := route[0], route[1]
				for _, step := range c.f.mesh.route(start, end) {
					if !c.f.mesh.clear(start, step) {
						t.Fatal("blocked", start, step)
					}
					start = step
				}
				if start.dist(end) > .01 {
					t.Fatal("cannot reach", end)
				}
			}
			c.visit(key)
			if c.f.Refill[key] <= c.f.Elapsed || c.f.Refill[d.Detour.Hollow.Source] != 0 {
				c.fail("harvest or cooldown")
			}
			c.visit(box)
			if c.f.Refill[box] != 1 || c.f.Chapters[d.ID] != 0 {
				c.fail("missing treasure or story changed")
			}
			save := filepath.Join(t.TempDir(), "hollow.json")
			if err := c.f.save(save); err != nil {
				t.Fatal(err)
			}
			f, err := testGame(t).newField(fieldShared, save)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := f.siteAction(chest); ok || f.anchor().dist(chest.point) > 2.3 || f.Refill[key] != c.f.Refill[key] {
				t.Fatal("hollow progress lost")
			}
			t.Logf("%s walked %.1fm", d.Detour.Hollow.Name, c.walked)
		})
	}
}
