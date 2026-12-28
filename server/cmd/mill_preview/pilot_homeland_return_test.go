package main

func returnFromVale(p *pilgrimage, first, second, invitation string) {
	p.t.Helper()
	p.turn("story:leave")
	for _, id := range []string{first, second} {
		p.visit("camp")
		p.recruit(id)
	}
	p.orders()
	p.visit("camp")
	p.route("market", "buy:mint", "buy:flax", "millrace")
	p.vale()
	p.visit("camp")
	pilotToll(p.campaign, tollCrew)
	p.turn("story:visit:" + invitation)
}

func returnFromCourt(p *pilgrimage, event string) {
	p.t.Helper()
	p.turn("story:leave")
	p.refit()
	p.checkpoint(event)
	p.reachCourt()
	p.fightVesper()
	p.route("amber_return", "hermit", "quest:vesper", "quest:queen", "market", "buy:flax", "bench", "make:quest_cloth", "farmer", "quest:cloth")
	p.visit("camp")
	p.checkpoint("Return invitation")
}

func earnEliteInvitation(p *pilgrimage, event string) {
	p.t.Helper()
	p.turn("story:leave")
	p.checkpoint(event)
	if p.v.Level < 10 {
		p.patrolQuests("")
		p.visit("camp")
	}
	p.refit()
	if p.v.Level < 10 {
		p.fail("need more earned experience for the elite")
	}
}
