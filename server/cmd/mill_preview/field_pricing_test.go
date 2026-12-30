package main

import (
	"fmt"
	"strings"
	"testing"
)

// Value each input by its best regional sale, or the best sale of its
// ingredients if partway through a chain. Ignore free byproducts, seals,
// earned XP and artifact rewards so none can hide a gold loss.
func TestCharterMargins(t *testing.T) {
	f := fresh(t)
	x := &f.economy.Exchange
	f.Marks = map[string]int{}
	for _, y := range x.Works.Yards {
		for _, action := range []string{"process", "export"} {
			f.Marks[y.key()+":"+action] = x.Works.MasterPairs
		}
	}
	price := map[string]int{}
	for _, m := range f.economy.Materials {
		for merchant := range x.Markets {
			price[m.ID] = max(price[m.ID], f.localBid(m, merchant))
		}
	}
	cost := func(needs map[string]int) int {
		total := 0
		for k, n := range needs {
			unit := price[k]
			if unit == 0 {
				unit = f.economy.Vendor[k]
			}
			if unit <= 0 {
				t.Fatalf("no sale or vendor price for %s", k)
			}
			total += unit * n
		}
		return total
	}
	for pass := 0; pass < len(price); pass++ {
		changed := false
		for _, r := range f.economy.Recipes {
			if _, cargo := x.exports[r.Output]; cargo || price[r.Output] == 0 || r.Output == "potion" {
				continue
			}
			if n := cost(r.Needs); n > price[r.Output] {
				price[r.Output] = n
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	covered := map[string]bool{}
	for _, r := range f.economy.Recipes {
		q, ok := x.exports[r.Output]
		if !ok {
			continue
		}
		if q.Profession != r.Profession || q.Needs[r.Output] != 2 {
			t.Fatalf("mismatched charter %s", r.ID)
		}
		covered[r.Profession] = true
		for _, level := range []int{x.SchoolLevel, x.MasterLevel} {
			f.Trades[r.Profession] = 5 * (level - 1)
			for path := 1; path <= 2; path++ {
				f.Marks["path:"+r.Profession] = path
				yield := f.cargoYield(r)
				batches := (q.Needs[r.Output] + yield - 1) / yield
				revenue, _ := f.delivery(q)
				outlay := batches * cost(r.Needs)
				t.Logf("%s L%d %s: direct %dg delivery %dg margin %+dg", r.Profession, level, f.tradePathLabel(r.Profession), outlay, revenue, revenue-outlay)
				if outlay*105 > revenue*100 {
					t.Errorf("export below 5%% premium: %s at %d path %d", q.ID, level, path)
				}
			}
		}
	}
	if len(covered) != len(f.economy.Professions) {
		t.Fatal("missing charter", covered)
	}
}

func TestCounterPremium(t *testing.T) {
	f := fresh(t)
	x := &f.economy.Exchange
	for i, q := range x.Orders {
		if q.Cost != 0 {
			continue
		}
		direct := 0
		for k, n := range q.Needs {
			direct += n * f.localBid(f.material(k), q.Merchant)
		}
		card := f.orderQuote(q)
		quote := q.Gold
		if card.Charter != nil {
			quote = card.Charter.Gold
		}
		if quote <= direct || !strings.Contains(card.Description, fmt.Sprintf("Sale %dg · Order %dg (+%dg)", direct, quote, quote-direct)) {
			t.Errorf("mispriced offer %s", q.ID)
		}
		x.Orders[i].Gold = direct
		if err := f.checkExchange(); err == nil || !strings.Contains(err.Error(), "no premium") {
			t.Fatal("missing guard", q.ID, err)
		}
		x.Orders[i].Gold = q.Gold
	}
}
