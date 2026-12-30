package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func pilotPacketOrder(p *pilgrimage, finish string) {
	c, f := p.campaign, p.f
	d := &f.secondToll.mint.Order
	id := slices.Index(d.Finishes, finish)
	if id < 0 {
		p.fail("select a Mint finish")
	}
	tag := fmt.Sprintf("packet-%d-", f.Progress.Size)
	p.visit(shoalFerry)
	p.saveMintGuide(tag + "offer")
	gold, ore := f.Gold, f.count(d.Item)
	replyPier(c, shoalFerry, ":"+packetOrder)
	card := p.v.Council
	if card == nil || len(card.Replies) < 3 || card.Replies[id].Preview == "" {
		p.fail("missing packet preview")
	}
	p.saveMintGuide(tag + "weapon")
	p.t.Logf("Packet order %s · %s · %s", card.Question, card.Clue, card.Replies[id].Preview)
	replyPier(c, shoalFerry, ":"+f.mintTicket(d.affixes[id]))
	if f.Gold != gold-d.Price || f.count(d.Item) != ore-1 || !f.hasMintWeapon() {
		p.fail("packet purchase")
	}
	p.turn("equip:" + mintWeaponID)
	if f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[d.Slot].ID != mintWeaponID {
		p.fail("packet equip")
	}
	p.saveMintGuide(tag + "worn")
	if choice := os.Getenv("KITHLANDS_PACKET_GRIP"); choice != "" && f.Progress.Size > 1 {
		q := f.gripOffer()
		want := f.gripChoice(q, q.ticket+choice)
		if want == 0 {
			p.fail("unavailable grip " + q.reason)
		}
		pierChoice(c, shoalFerry, ":"+packetGrip)
		replyPier(c, shoalFerry, ":"+q.ticket+choice)
		p.saveMintGuide(tag + "review")
		replyPier(c, shoalFerry, ":"+q.ticket+choice+":pay")
		if f.Marks[mintGrip] != want || f.Gold != gold-d.Price-q.price || f.count(d.Item) != ore-2 {
			p.fail("packet grip")
		}
	}
}

func TestPacketCounter(t *testing.T) {
	dir := trialBandDir(t)
	for _, size := range []int{1, 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			p := mintPilot(t, size == 3)
			f := p.f
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.questItem("done:"+diveFinal, 1)
			f.questItem("done:salt_wages", 1)
			trialCheckpoint(p, dir)
			f = p.f
			f.warpInFormation(f.place(shoalFerry).point)
			if f.packetService() != "" {
				t.Fatal("no writ")
			}
			f.questItem("accepted:"+shoalPass, 1)
			d := f.secondToll.mint.Order
			f.Gold = d.Price + d.Grip.Commission
			f.setCount(d.Item, 2)
			f.detourHost = shoalFerry
			answer := func(verb string) string { return "reply:toll:" + shoalFerry + ":" + verb }
			order := answer(packetOrder)
			card := f.tollCard()
			if card == nil || !strings.HasSuffix(card.Replies[0].ID, ":cross") || "reply:"+card.Replies[1].ID != order || card.Replies[1].Preview == "" {
				t.Fatal("travel or comparison lost", card)
			}
			f.reply(order)
			ticket := answer(f.mintTicket(d.affixes[0]))
			gold := f.Gold
			f.reply(answer(packetBack))
			f.reply(ticket)
			if f.Gold != gold || f.count(d.Item) != 2 || !f.mintOrderOpen() {
				t.Fatal("charged for a cancelled order")
			}
			f.reply(order)
			f.setCount(d.Item, 0)
			f.reply(ticket)
			if f.Gold != gold || f.hasMintWeapon() {
				t.Fatal("used missing ore")
			}
			f.setCount(d.Item, 2)
			if size == 3 {
				f.handoff(striker)
				f.reply(ticket)
				if f.hasMintWeapon() {
					t.Fatal("stale leader")
				}
				ticket = answer(f.mintTicket(d.affixes[1]))
			}
			id := f.Lineup[f.Leader]
			f.reply(ticket)
			if !f.hasMintWeapon() || f.Gold != gold-d.Price || f.count(d.Item) != 1 || f.packetService() != packetGrip {
				t.Fatal("order not filled", id, f.Gold)
			}
			f.commerce("equip:" + mintWeaponID)
			f.detourHost = shoalFerry
			f.reply(answer(packetGrip))
			q := f.gripOffer()
			if q.ticket == "" {
				t.Fatal(q.reason)
			}
			slip := answer(q.ticket + "slip")
			pay := slip + ":pay"
			f.reply(pay)
			if f.Marks[mintGrip] != 0 {
				t.Fatal("unconfirmed grip")
			}
			f.reply(slip)
			f.reply(pay)
			if f.Marks[mintGrip] != gripSlip || f.Gold != gold-d.Price-q.price || f.count(d.Item) != 0 {
				t.Fatal("incorrect grip charge")
			}
			trialCheckpoint(p, dir)
			f = p.f
			if f.packetService() != "" || f.mintOrderOpen() || f.Marks[mintGrip] != gripSlip || f.rewardLoadout(f.hero(id)).worn[d.Slot].ID != mintWeaponID {
				t.Fatal("lost receipt")
			}
			f.Gold = gold
			f.setCount(d.Item, 2)
			f.detourHost = shoalFerry
			f.reply(order)
			f.reply(ticket)
			f.reply(pay)
			if f.Gold != gold || f.count(d.Item) != 2 {
				t.Fatal("duplicate order")
			}
			f.reply(answer("cross"))
			if !f.near(f.place(shoalReturn)) {
				t.Fatal("packet transfer lost")
			}
		})
	}
}
