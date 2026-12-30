extends RefCounted
const Frames := preload("res://field_panels.gd")
## Draw only. The HUD owns input and the field snapshot supplies all readiness data.


static func countdown(seconds: float) -> String:
	var tenths := ceili(maxf(0., seconds) * 10.)
	return "%.1f" % (tenths / 10.) if tenths < 100 else str(ceili(seconds))


static func _cooldown(hud, r: Rect2, fraction: float, seconds: float) -> void:
	preload("res://field_cooldown.gd").draw(hud.canvas, r, fraction, hud.GOLD)
	var c := r.get_center()
	var radius := mini(17, int(r.size.y * .5) - 1)
	Frames.roundel(hud.canvas, c, radius, Color("080e1ef2"))
	hud.canvas.draw_arc(c, radius, -PI / 2, TAU * fraction - PI / 2, 48, hud.GOLD, 2.0, true)
	hud._text(r, countdown(seconds), 17, Color.WHITE)


static func _icon(hud, b: Button, id: String, locked: bool) -> void:
	var r: Rect2 = b.get_rect()
	var art: Texture2D = hud.ICONS.get(id, hud.ICONS.bag)
	hud._box(r, hud.GOLD if b.is_hovered() else hud.BRASS, hud.INK, 5)
	var tint := Color("85818d") if locked else Color.WHITE
	hud.canvas.draw_texture_rect(art, r.grow(-3), false, tint)
	if locked:
		var c := r.get_center()
		hud.canvas.draw_arc(c - Vector2(0, 3), 6, PI, TAU, 16, hud.LIGHT, 3, true)
		hud._box(Rect2(c.x - 10, c.y - 2, 20, 14), hud.LIGHT, hud.INK, 2)
		Frames.roundel(hud.canvas, c + Vector2(0, 4), 2, hud.GOLD)


static func _keycap(hud, r: Rect2, key: String) -> void:
	if hud.touch:
		return
	var badge := Rect2(r.position.x - 2, r.position.y - 4, 21, 21)
	hud._box(badge, hud.BRASS, hud.INK, 3)
	hud._text(badge, key, 15, hud.GOLD)


static func _combat_tip(hud, bounds: Rect2, room := 0.) -> Rect2:
	var area: Vector2 = hud.sheet.size
	if not hud.info.get("combat") and not hud.foe:
		return bounds
	if hud.touch and area.y > area.x * 1.25 and area.x >= 648:
		var top := maxf(300., hud.journal_button.position.y)
		var upper := Rect2(Vector2(12, maxf(top, hud.FOCUS.below_target(hud))), bounds.size)
		if hud.overlay_areas.any(func(r): return r.grow(6.).intersects(upper)):
			return bounds
		var lower_cost := 0.
		var upper_cost := 0.
		for subject in hud.skill_obstacles:
			lower_cost += bounds.intersection(subject).get_area()
			upper_cost += upper.intersection(subject).get_area()
		if upper_cost == lower_cost and hud.preferred_tip_x == upper.position.x:
			return upper
		return upper if upper_cost < lower_cost else bounds
	if area.x < 1042.:
		return bounds
	var right := area.x - bounds.size.x - 14.
	var best := bounds
	var cost := INF
	var inset: float = hud.joystick.get_rect().end.x + 10. if hud.joystick.visible else 14.
	for x: float in [right, inset, bounds.position.x]:
		var candidate := Rect2(Vector2(x, bounds.position.y), bounds.size)
		if x == right and candidate.position.y < 250.:
			continue
		if x == inset and candidate.position.y < hud.guide_bottom + 6.:
			var shift: float = hud.guide_bottom + 6. - candidate.position.y
			if shift > room or (hud.loot_button and hud.loot_button.visible):
				continue
			candidate.position.y += shift
		if hud.nearby.any(func(b): return b.visible and b.get_rect().grow(6.).intersects(candidate)):
			continue
		if hud.overlay_areas.any(func(r): return r.grow(6.).intersects(candidate)):
			continue
		var covered := 0.
		for i in hud.skill_obstacles.size():
			var intersection := candidate.intersection(hud.skill_obstacles[i])
			if intersection.has_area():
				covered += intersection.get_area()
				if i == 0:
					covered += bounds.get_area()
		if covered < cost or (covered == cost and hud.preferred_tip_x == x):
			cost = covered
			best = candidate
	return best


static func portrait_slot(skill: Dictionary) -> int:
	return int(skill.potion.recipient if skill.has("potion") else skill.get("owner", -1))


static func company_free(data: Dictionary) -> int:
	var bag: Dictionary = data.get("storage", {}).get("packs", {}).get("company", {})
	return maxi(0, int(bag.capacity) - int(bag.used)) if bag else -1


static func bag_rows(data: Dictionary) -> Array:
	var storage: Dictionary = data.get("storage", {})
	var packs: Dictionary = storage.get("packs", {})
	var rows := []
	for member in [{"hero_id": "company", "name": "Company bag"}] + data.get("party", []):
		var id: String = member.get("hero_id", "")
		var bag: Dictionary = packs.get(id, {})
		if not bag:
			continue
		var rule := "Shared"
		if id != "company":
			rule = str(bag.get("filter", "any")).capitalize()
			for filter in storage.get("filters", []):
				if filter.id == bag.get("filter"):
					rule = filter.name
					break
		rows.append([member.name, rule, int(bag.used), int(bag.capacity)])
	return rows


static func _bag_tip(hud, compact: bool) -> void:
	var rows := bag_rows(hud.info)
	if rows.is_empty():
		return
	var height := 83 + 31 * rows.size()
	var width := clampf(hud.sheet.size.x - 318., 330., 448.) if compact else 448.
	if not _start_tip(hud, hud.pack.get_rect(), height, compact, width):
		return
	hud._box(Rect2(0, 0, width, height), hud.BRASS, Color("0a101bfa"))
	hud._text(Rect2(14, 6, 196, 26), "Gear slots" if hud.touch else "Gear slots    [B]", 18, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)
	var route := "Packs first" if hud.info.storage.get("route_loot", false) else "Company bag first"
	hud._text(Rect2(148, 6, width - 162, 26), route, 16, hud.LIGHT, HORIZONTAL_ALIGNMENT_RIGHT)
	var y := 36
	for row in rows:
		var free := maxi(0, row[3] - row[2])
		var ink := Color("ffac89") if free == 0 else Color("8adace")
		hud._text(Rect2(14, y, width - 226, 25), row[0], 16, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
		hud._text(Rect2(width - 204, y, 90, 25), row[1], 15, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
		hud._text(Rect2(width - 114, y, 100, 25), "%d / %d used" % [row[2], row[3]], 16, ink, HORIZONTAL_ALIGNMENT_RIGHT)
		hud.canvas.draw_rect(Rect2(14, y + 25, width - 28, 3), Color("394b59"))
		hud.canvas.draw_rect(Rect2(14, y + 25, (width - 28) * clampf(float(row[2]) / maxf(1., row[3]), 0., 1.), 3), ink)
		y += 31
	var free := company_free(hud.info)
	var summary := "Company bag full" if free == 0 else "%d free in company bag" % free
	if not compact:
		summary += "   ·   Materials stack separately"
	hud._text(Rect2(14, y + 6, width - 28, 27), summary, 15, hud.GOLD)
	hud.canvas.draw_set_transform(Vector2.ZERO, 0., Vector2.ONE)


static func _start_tip(hud, r: Rect2, height: int, compact: bool, width := 448.) -> bool:
	var area: Vector2 = hud.sheet.size
	var zoom := 1.
	if hud.touch and not compact:
		var portrait_scale := 1.5 if area.y > area.x else 1.15
		zoom = clampf(portrait_scale / hud.sheet.scale.x, 1., minf(1.55, (area.x - 24.) / width))
	var extent := Vector2(width, height) * zoom
	var edge := 12. if area.x < 1042 or hud.touch else 296.
	var left := clampf(r.get_center().x - extent.x * .5, edge, area.x - edge - extent.x)
	var bottom := r.position.y - (64. if hud.info.cast else 32.)
	if compact:
		left = area.x - extent.x - 12.
		bottom = area.y - hud.bar_offset - 174.
	elif area.x < 940:
		bottom -= 174 + hud.prompt_height
	elif hud.touch and hud.joystick.visible:
		left = maxf(left, hud.joystick.get_rect().end.x + 10.)
	if hud.hovered == hud.hotkeys.size() and area.x >= 1042. and not hud.info.get("combat") and not hud.foe:
		left = area.x - extent.x - 14.
	if hud.loot_button and hud.loot_button.visible:
		bottom = minf(bottom, hud.loot_button.position.y / hud.sheet.scale.y - 8.)
	for button in hud.nearby:
		if button.visible and button.position.x < left + extent.x + 8. and button.get_rect().end.x > left - 8.:
			bottom = minf(bottom, button.position.y - 8.)
	var bounds := Rect2(Vector2(left, bottom - extent.y).round(), extent)
	for notice: Rect2 in hud.overlay_areas:
		if bounds.intersects(notice.grow(6.)):
			var above := notice.position.y - extent.y - 8.
			if above < 8.:
				return false
			bounds.position.y = above
	bounds.position.y = maxf(8., bounds.position.y)
	var room := 0. if hud.touch else clampf(r.position.y - bounds.end.y - 16., 0., 16.)
	bounds = _combat_tip(hud, bounds, room)
	hud.preferred_tip_x = bounds.position.x
	hud.overlay_areas.append(bounds)
	if hud.touch:
		var tip := Vector2(r.get_center().x, r.position.y - 8.)
		hud.canvas.draw_colored_polygon(PackedVector2Array([tip, tip + Vector2(-9, -10), tip + Vector2(9, -10)]), hud.GOLD)
	hud.canvas.draw_set_transform(bounds.position, 0., Vector2.ONE * zoom)
	return true


static func tooltip(hud) -> void:
	if hud.bag_open or hud.receipt_covered:
		return
	if hud.hovered == hud.hotkeys.size():
		_bag_tip(hud, hud.touch and hud.sheet.size.y > hud.sheet.size.x * 1.25 and hud.sheet.size.x >= 648)
		return
	if hud.hovered < 0 or hud.hovered >= hud.skills.size():
		return
	var s: Dictionary = hud.skills[hud.hovered]
	var r: Rect2 = hud.hotkeys[hud.hovered].get_rect()
	var link_left: float = hud.GUIDE.link_left(s, hud.age)
	var forecast: String = s.get("forecast", "")
	var height := 172 + (26 if link_left > 0. else 0) + (28 if forecast else 0)
	var area: Vector2 = hud.sheet.size
	var compact: bool = hud.touch and area.y > area.x * 1.25 and area.x >= 648
	var description: PackedStringArray = hud._lines(s.description, 420, 14)
	var source: String = hud.GUIDE.source(s, hud.info)
	var title_width := 0.
	var inline_header := false
	var single_line := description[1].is_empty()
	var saved := 0
	if compact:
		title_width = ceilf(hud.font.get_string_size(s.name, HORIZONTAL_ALIGNMENT_LEFT, -1, 18).x)
		if title_width + hud.font.get_string_size(source, HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x <= 382:
			inline_header = true
			saved = 29
		if single_line:
			saved += 20
		height -= saved
	if not _start_tip(hud, r, height, compact):
		return
	var x := 0.
	var y := 0.
	var pane := Rect2(x, y, 448, height)
	var owner := portrait_slot(s)
	var has_owner: bool = owner >= 0 and owner < hud.info.party.size()
	var accent: Color = hud.ACCENTS[owner] if has_owner else hud.GOLD
	hud._box(pane, Color("d88972") if s.locked else accent, Color("0a101bfa"))
	var art: Texture2D = hud.ICONS.get(s.icon, hud.ICONS.bag)
	if inline_header:
		hud.canvas.draw_texture_rect(art, Rect2(10, 6, 26, 26), false)
		hud._text(Rect2(44, 5, title_width + 2, 26), s.name, 18, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)
		hud._text(Rect2(54 + title_width, 5, 382 - title_width, 26), source, 14, accent, HORIZONTAL_ALIGNMENT_RIGHT)
	else:
		hud.canvas.draw_texture_rect(art, Rect2(x + 12, y + 10, 46, 46), false)
		var title: String = (
			s.name if hud.touch else "%s    [%s]" % [s.name, hud.action_keys[hud.hovered]]
		)
		var width := 320 if has_owner else 367
		hud._text(Rect2(x + 69, y + 6, width, 26), title, 18, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)
		hud._text(
			Rect2(x + 69, y + 32, width, 23),
			source,
			14,
			accent,
			HORIZONTAL_ALIGNMENT_LEFT
		)
		if has_owner:
			var member: Dictionary = hud.info.party[owner]
			var face := Rect2(x + 394, y + 11, 40, 40)
			hud.canvas.draw_texture_rect(hud.portrait(member.hero_id, hud.CRESTS[owner]), face, false)
			Frames.roundel(hud.canvas, face.get_center(), 20, accent, true)
	y -= saved
	var description_top := 73 if single_line and not compact else 63
	if compact and single_line:
		description_top += 20
	for i in (1 if single_line else 2):
		hud._text(
			Rect2(x + 13, y + description_top + i * 20, 422, 21),
			description[i],
			14,
			hud.LIGHT,
			HORIZONTAL_ALIGNMENT_LEFT
		)
	var details: PackedStringArray = hud.GUIDE.costs(s)
	hud._text(
		Rect2(x + 13, y + 108, 422, 23),
		"  ·  ".join(details),
		14,
		Color("a4d6ff"),
		HORIZONTAL_ALIGNMENT_LEFT
	)
	if forecast:
		hud._box(Rect2(x + 12, y + 134, 424, 26), Color("367767"), Color("123837"), 4)
		hud._text(Rect2(x + 20, y + 134, 408, 26), forecast, 16, Color("b1f7d4"), HORIZONTAL_ALIGNMENT_LEFT)
		y += 28
	hud.canvas.draw_line(Vector2(x + 13, y + 135), Vector2(x + 434, y + 135), hud.BRASS, 1)
	var hint: String = hud._requirement(s)
	var color := Color("ffb496") if s.get("reason", "") else Color("9ee7ab")
	var mana_wait := maxf(0., s.get("mana_in", 0.) - hud.age)
	if mana_wait > 0.:
		hint = "Mana in %ss" % countdown(mana_wait)
		color = Color("a4deff")
	if s.remaining > hud.age:
		hint += ("   ·   Cooldown %ss" if mana_wait > 0. else "   %ss") % countdown(s.remaining - hud.age)
	var line := Rect2(x + 13, y + 139, 422, 26)
	if (
		has_owner
		and s.cost > 0
		and hud.font.get_string_size(hint, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x <= 293
	):
		line.size.x = 293
		var mana := Rect2(x + 317, y + 144, 116, 16)
		var actor: Dictionary = hud.info.party[owner]
		hud._bar(mana, actor.mana, actor.max_mana, Color("2766a4"))
		var cost: int = hud.PARTY_FRAME.mana_cost(s, owner, actor)
		if cost > 0:
			hud.PARTY_FRAME.draw_mana(hud, mana, actor, cost, true)
		else:
			hud._text(mana, "%d / %d mana" % [actor.mana, actor.max_mana], 13, hud.LIGHT)
	hud._text(line, hint, 15, color, HORIZONTAL_ALIGNMENT_LEFT)
	if link_left > 0.:
		var active := s.has("link_by")
		var label := "Start within" if active else "Passive effect ends in"
		var text := "%s  ·  %s %ss" % [s.link_name, label, countdown(link_left)]
		var ink := Color("83ebd5") if active else Color("bcd5ff")
		hud._text(Rect2(x + 13, y + 165, 422, 25), text, 15, ink, HORIZONTAL_ALIGNMENT_LEFT)
	hud.canvas.draw_set_transform(Vector2.ZERO, 0., Vector2.ONE)


static func _caster(hud, r: Rect2, skill: Dictionary) -> void:
	# Group commands retain their key positions during a handoff.
	var i := portrait_slot(skill)
	if hud.info.party.size() < 2 or i < 0 or i >= hud.info.party.size():
		return
	if skill.id == "retreat" or (skill.id == "potion" and not skill.has("potion")):
		return
	var hero: Dictionary = hud.info.party[i]
	var radius := minf(12.0, r.size.x * 0.19)
	var tip := Vector2(r.end.x - radius + 2, r.position.y + radius - 4)
	var edge: Color = Color("89ebba") if skill.has("potion") else (hud.GOLD if i == hud.info.leader else hud.BRASS)
	var bounds := Rect2(tip - Vector2.ONE * radius, Vector2.ONE * radius * 2)
	Frames.roundel(hud.canvas, tip, radius + 2, hud.INK)
	hud.canvas.draw_texture_rect(hud.portrait(hero.get("hero_id", ""), hud.CRESTS[i]), bounds, false)
	Frames.roundel(hud.canvas, tip, radius, edge, true)
	if i == hud.info.leader and not skill.has("potion"):
		hud.canvas.draw_line(
			r.position + Vector2(2, r.size.y - 1), r.end - Vector2(2, 1), hud.GOLD, 2
		)


# The server chooses one available response. Keep the corners free for
# the shortcut and owner portrait. No flashing or additional input surface.
static func _counter(hud, r: Rect2) -> void:
	var color := Color("79fff2")
	hud.canvas.draw_rect(r.grow(1), Color("08292d"), false, 5)
	hud.canvas.draw_rect(r.grow(1), color, false, 2)
	var tip := Vector2(r.get_center().x, r.position.y + 6)
	var chevron := PackedVector2Array([tip + Vector2(-7, -6), tip, tip + Vector2(7, -6)])
	hud.canvas.draw_polyline(chevron, Color("08292d"), 6, true)
	hud.canvas.draw_polyline(chevron, color, 3, true)


static func rail(hud) -> void:
	var rail: Rect2 = hud.pack.get_rect().expand(Vector2(hud.bar_start, hud.sheet.size.y - 104. - hud.bar_offset)).grow(
		6
	)
	rail.end.y = hud.sheet.size.y + 6
	hud._box(rail, hud.BRASS, Color("0c111bf5"), 9)
	if hud.sheet.size.x >= 1340:
		hud._scrolls(rail, 42)


static func slot(hud, i: int) -> void:
	if i >= hud.skills.size() or not hud.hotkeys[i].visible:
		return
	var b: Button = hud.hotkeys[i]
	var s: Dictionary = hud.skills[i]
	var mana_wait := maxf(0., s.get("mana_in", 0.) - hud.age)
	var remaining := maxf(0, s.remaining - hud.age)
	_icon(hud, b, s.icon, s.locked and remaining <= 0. and mana_wait <= 0.)
	var r: Rect2 = b.get_rect()
	if mana_wait > remaining:
		hud.canvas.draw_rect(r.grow(-3), Color("04173698"))
		var badge := Rect2(r.get_center() - Vector2(23, 9), Vector2(46, 23))
		hud._box(badge, Color("65c6f7"), Color("062646"), 4)
		var tip := badge.position + Vector2(8, 5)
		hud.canvas.draw_colored_polygon(PackedVector2Array([tip, tip + Vector2(4, 8), tip + Vector2(-4, 8)]), Color("75daff"))
		Frames.roundel(hud.canvas, tip + Vector2(0, 8), 4, Color("75daff"))
		hud._text(badge.grow_side(SIDE_LEFT, -11.), countdown(mana_wait), 15, Color.WHITE)
	elif remaining > 0 and s.cooldown > 0:
		var period: float = s.recovery if s.get("recovering", false) else s.cooldown
		_cooldown(hud, r.grow(-3), clampf(remaining / period, 0, 1), remaining)
	var counter: bool = s.get("counter", false) and hud.foe.get("remaining", 0.) > hud.age
	if counter:
		_counter(hud, r)
	_keycap(hud, r, hud.action_keys[i])
	_caster(hud, r, s)
	if s.has("potion"):
		var count := int(s.potion.count)
		var label := str(count) if count < 100 else "99+"
		var width := 21 if count < 10 else (29 if count < 100 else 37)
		var badge := Rect2(r.end.x - width + 2, r.end.y - 17, width, 19)
		var ink: Color = hud.LIGHT if count > 1 else (hud.GOLD if count else Color("ff9187"))
		hud._box(badge, hud.BRASS if count else ink, hud.INK, 3)
		hud._text(badge, label, 15, ink)
	# Keep a gutter between full-length hud.skills even with ten slots visible.
	var caption := Rect2(r.position.x + 1, r.end.y + 2, r.size.x - 2, 23)
	if r.position.x > hud.bar_start + 1:
		var edge := Vector2(r.position.x - 3, r.end.y + 8)
		hud.canvas.draw_line(edge, edge + Vector2(0, 12), Color("b49b6c99"), 1.25)
	var window: float = hud.GUIDE.link_left(s, hud.age)
	if window > 0:
		hud.GUIDE.link_badge(hud, r, s, countdown(window) + "s")
	if s.get("approach"):
		hud.GUIDE.approach(hud, r, s.approach)
	if hud.glow > 0 and i in hud.gains:
		hud.canvas.draw_rect(r.grow(1), hud.GOLD, false, 2 + sin(hud.glow * 10))
	var name: String = s.short_name if s.get("short_name", "") else s.name
	var pt := 18 if hud.bar_offset > 0 else 15
	while (
		pt > 10
		and hud.font.get_string_size(name, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > caption.size.x
	):
		pt -= 1
	hud._text(
		caption, name, pt, Color("79fff2") if counter else (Color("c5b9ab") if s.locked else (hud.GOLD if i == 8 else hud.LIGHT))
	)


static func pack(hud) -> void:
	_icon(hud, hud.pack, "bag", false)
	_keycap(hud, hud.pack.get_rect(), "B")
	var free := company_free(hud.info)
	if free >= 0:
		var ink: Color = Color("ffac89") if free == 0 else hud.GOLD
		var badge := Rect2(hud.pack.get_rect().end.x - 27, hud.pack.position.y - 4, 29, 21)
		hud._box(badge, ink, Color("59251e") if free == 0 else hud.INK, 3)
		hud._text(badge, str(free), 15, ink)
	hud._text(
		Rect2(
			hud.pack.position.x - 4,
			hud.pack.position.y + hud.pack.size.y + 2,
			hud.pack.size.x + 8,
			23
		),
		hud.supply_label if hud.supply_label else "%d g" % hud.info.gold,
		14,
		Color("9ff3cb") if hud.supply_label else hud.GOLD
	)
	if hud.gold_left > 0:
		var label := "+%d g" % hud.gold_gain
		var span: float = hud.font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x
		var size := Vector2(maxf(hud.pack.size.x, span + 10), 22)
		var badge := Rect2(hud.pack.get_rect().end - size, size)
		hud._box(badge, hud.GOLD, Color("302211"), 4)
		hud._text(badge, label, 15, hud.GOLD)
