extends RefCounted
## The left part of the target plaque approaches a selected foe. Cycling is
## deliberately separate so the player can inspect threats without moving.


static func layout(hud, x: float, y: float) -> void:
	var active: bool = not hud.foe.is_empty()
	hud.pursue.visible = active
	if active:
		hud._place(hud.pursue, x, y, 266, 79, "Approach this enemy")
		hud._place(hud.target, x + 270, y, 74, 79, "Cycle nearby enemies  [Tab]")
	else:
		hud._place(hud.target, x, y, 344, 39, "Cycle nearby enemies  [Tab]")


static func draw(hud) -> void:
	var next: Rect2 = hud.target.get_rect()
	hud._box(next, hud.GOLD if hud.target.is_hovered() else hud.BRASS)
	var foe: Dictionary = hud.foe
	if foe.is_empty():
		var action := "Tap to select enemy" if hud.touch else "Tab    ·    Select enemy"
		hud._text(next, action, 16, hud.GOLD)
		return
	var r: Rect2 = hud.pursue.get_rect()
	var x := r.position.x
	var y := r.position.y
	hud._box(r, hud.GOLD if hud.pursue.is_hovered() else Color("da8055"))
	if hud.sheet.size.x > 860:
		hud._scrolls(r.merge(next), 42)
	hud._text(
		Rect2(x + 270, y + 4, 74, 37),
		"›" if hud.touch else "TAB",
		23 if hud.touch else 16,
		hud.GOLD
	)
	hud._text(Rect2(x + 270, y + 39, 74, 28), "Next", 15, hud.LIGHT)
	var title := "%s  ·  Lv %d" % [foe.name, foe.level]
	var pt := 18
	while pt > 12 and hud.font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > 248:
		pt -= 1
	hud._text(Rect2(x + 8, y + 2, 250, 27), title, pt, Color("ffd2ad"))
	var bar := Rect2(x + 10, y + 30, 246, 18)
	hud._bar(bar, foe.hp, foe.max_hp, Color("ba3732"))
	hud._text(bar, "%d / %d" % [foe.hp, foe.max_hp], 14, Color.WHITE)
	var status: String = foe.status
	var tone: Color = hud.GOLD
	var aim: Dictionary = hud.info.get("focus", {})
	if aim:
		var verb := "Pursue"
		if aim.closing:
			verb = "Closing"
		elif not aim.clear:
			verb = "Find path"
		elif aim.distance < aim.reach:
			verb = "In range"
			tone = Color("90e0bd")
		status = "%s   ·   %.1f m" % [verb, aim.distance]
		if foe.phase > 1:
			status += "   ·   Phase %d" % foe.phase
		elif aim.distance >= aim.reach:
			status += "   /   %.1f m" % aim.reach
		else:
			status += "   ·   " + str(foe.status)
	hud._text(Rect2(x + 7, y + 50, 252, 25), status, 14, tone)
	hud._cast(Rect2(x + 24, y + 84, 296, 27), foe, Color("d76224"))
