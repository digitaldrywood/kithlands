package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Optional browser fixture. Refuse to write into an existing directory.
func TestTechniqueFixture(t *testing.T) {
	dir := os.Getenv("KITHLANDS_TECHNIQUE_FIXTURE")
	if dir == "" {
		t.Skip("set KITHLANDS_TECHNIQUE_FIXTURE to a new folder")
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	d := fresh(t).storyDefs[1]
	f := contractParty(t, d.ID)
	pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
	use(t, f, "bench_"+d.ID)
	for k := range d.localBill() {
		f.give(k, 1)
	}
	for _, name := range []string{"locked", "learned", "mastered"} {
		if name == "learned" {
			f.questItem(d.heritageID(3), 1)
		}
		if name == "mastered" {
			f.questItem("done:town:"+d.ID+":bench", 1)
		}
		if err := f.save(filepath.Join(dir, name+".json")); err != nil {
			t.Fatal(err)
		}
	}
}
