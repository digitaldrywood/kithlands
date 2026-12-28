package main

import (
	"strings"
	"testing"
)

func TestPilotGallerySide(t *testing.T) {
	p := sideFounder(t, "vara", "frost", pilotTestimonyRoute)
	c := p.campaign
	pilotWhisper(c)
	sideVale(p, "vara", "hearing_tube_test")
	h := newHomelandPilot(c, "H07", "vara", "hearing_", "board", false)
	h.offer("hearing_tube_test", 4)
	h.say("tube", 0)
	h.say("cell", 1)
	h.say("chair", 0)
	note := h.row("hearing_tube_test").Description
	card := h.open("cell")
	for _, reply := range card.Replies {
		if strings.Contains(note, reply.Label) {
			c.turn("reply:" + reply.ID)
			break
		}
	}
	h.finish("hearing_tube_test")
	pilotMasks(c)
	sideReceipt(p, "vara", "side_whisper", "side_masks", "court_mask")
	c.turn("story:visit:vara")
	if c.v.Side["side_masks"].(maskView).Rule != 2 || !c.v.Side["side_whisper"].(whisperView).Hung {
		c.fail("missing privacy choices")
	}
	c.turn("story:leave")
}
func TestGallerySidePaths(t *testing.T) { sidePaths(t, "vara", "side_whisper_", "side_masks_") }
func TestGallerySideAlternatives(t *testing.T) {
	f := contractParty(t, "vara")
	f.questItem("done:testimony_frost", 1)
	f.questItem("done:hearing_tube_test", 1)
	c := &campaign{t: t, f: f, walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:vara:side_whisper")
	w := newHomelandPilot(c, "H07", "vara", "side_whisper_", "bailiff", false)
	w.offer("side_whisper", 3)
	for i := range 2 {
		w.say("near", i)
		w.say("far", i)
		w.say("bench", 0)
		if c.v.Side["side_whisper"].(whisperView) != (whisperView{}) {
			c.fail("accepted bad acoustics")
		}
	}
	w.say("far", 1)
	w.say("near", 0)
	w.say("bench", 0)
	w.finish("side_whisper")
	m := newHomelandPilot(c, "H07", "vara", "side_masks_", "repair", false)
	m.offer("side_masks", 5)
	watchReturnReply(c, "side_masks_table", 0)
	m.say("table", 3)
	m.say("singer", 0)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "copper") {
		c.fail("wrong repair accepted")
	}
	watchReturnReply(c, "side_masks_singer", 1)
	watchReturnReply(c, "side_masks_table", 0)
	m.say("table", 1)
	m.say("table", 2)
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:vara:side_masks")
	m.say("guard", 0)
	for _, site := range []string{"clerk", "singer"} {
		watchReturnReply(c, "side_masks_table", 0)
		m.say("table", 1)
		m.say(site, 0)
	}
	watchReturnReply(c, "side_masks_table", 0)
	m.finish("side_masks")
	if c.v.Side["side_masks"].(maskView).Rule != 1 || c.v.Side["side_whisper"].(whisperView).Route != 1 {
		c.fail("public outcomes lost")
	}
}

func pilotWhisper(c *campaign) {
	c.t.Helper()
	c.turn("story:visit:vara:side_whisper")
	w := newHomelandPilot(c, "H07", "vara", "side_whisper_", "bailiff", false)
	w.offer("side_whisper", 3)
	w.say("near", 1)
	w.say("far", 0)
	w.say("bench", 1)
	w.say("curtain", 0)
	w.say("bench", 0)
	before := c.f.count("crystal")
	w.finish("side_whisper")
	if c.f.count("crystal") != before+2 || !c.v.Side["side_whisper"].(whisperView).Hung {
		c.fail("privacy drape missing")
	}
}

func pilotMasks(c *campaign) {
	c.t.Helper()
	m := newHomelandPilot(c, "H07", "vara", "side_masks_", "repair", false)
	m.offer("side_masks", 5)
	for i, hook := range []string{"singer", "guard", "clerk"} {
		m.say("table", 2-i)
		m.say("table", 3-i)
		m.say(hook, 0)
	}
	m.say("table", 1)
	m.finish("side_masks")
}
