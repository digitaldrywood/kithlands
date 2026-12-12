package main

import (
	"encoding/json"
	"testing"
)

func TestRealmBatch(t *testing.T) {
	base := []byte(`{"areas":[],"sites":[{"id":"inn","sign":"a ],[ b"}],"blocks":[ ],"patrols":[],"weather":"fog"}`)
	a := realmLayer{"a", []byte(`{"a":{"span":1},"sites":[ ],"areas":[],"blocks":[{"x":2}],"patrols":[]}`)}
	b := realmLayer{"b", []byte(`{"b":{"span":2},"sites":[{"id":"gate","sign":"ship"}],"areas":[],"blocks":[{"x":3}],"patrols":[{"id":"a"}]}`)}
	f := fieldSession{raw: base}
	if err := f.mergeRealms(a, b); err != nil {
		t.Fatal(err)
	}
	var view struct {
		Weather string
		Sites   []struct{ ID, Sign string }
		A, B    struct{ Span int }
	}
	if err := json.Unmarshal(f.raw, &view); err != nil {
		t.Fatal(err)
	}
	if view.Weather != "fog" || view.A.Span != 1 || view.B.Span != 2 || len(view.Sites) != 2 || view.Sites[0].Sign != "a ],[ b" || view.Sites[1].Sign != "ship" {
		t.Fatal("lost map details", view)
	}
	if len(f.world.Blocks) != 2 || len(f.world.Patrols) != 1 || len(f.world.Sites) != 2 || f.world.Sites[1].ID != "gate" {
		t.Fatal("wrong merge order")
	}
	for _, bad := range []string{`{}`, `{"x":1,"areas":[],"sites":{},"blocks":[],"patrols":[]}`, `{"x":1,"areas":[],"sites":null}`, `{"x":1,"areas":[}`} {
		invalid := fieldSession{raw: base}
		if err := invalid.mergeRealms(a, realmLayer{"x", []byte(bad)}); err == nil {
			t.Fatal("accepted invalid map", bad)
		}
	}
}
