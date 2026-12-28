extends "res://field_hint_button.gd"
## Entire frame is a handoff target. Holding on a touch screen inspects the
## current orders without sending a leader change when the finger lifts.
var _pressed_hero := ""
var _pressed_alive := false
var _pressed_aid := ""
var _serial := 0
var _inspected := false
var _request_heal := false
var _switch_to := -1
var intercept := Button.new()
var _defended := ""
var mend := Button.new()
var _patient := ""
var _mend_serial := 0
var _mend_started := 0
var _mend_blocked := false


func begin_intercept(hud, slot: int) -> void:
	var member: Dictionary = hud.info.party[slot]
	_defended = member.get("hero_id", member.id)


func select_attacker(hud, slot: int) -> void:
	if intercept.disabled or not intercept.is_visible_in_tree() or slot >= hud.info.party.size():
		return
	var member: Dictionary = hud.info.party[slot]
	if _defended == member.get("hero_id", member.id) and hud.attackers.get(member.id):
		hud.target_attacker.emit(member.id)


static func impact_fraction(member: Dictionary, age: float) -> float:
	var remaining := float(member.get("impact", 0.))
	var duration := float(member.get("impact_duration", 0.))
	return clampf((remaining - age) / maxf(maxf(duration, remaining), .01), 0., 1.)


func draw_intercept(hud, member: Dictionary) -> void:
	var box := intercept.get_rect()
	var center := box.get_center()
	var large := box.size.y >= 80.
	if intercept.disabled:
		hud._box(box, Color("bbab95"), Color("302b2b"), 5)
		hud._text(box, "Far", 23 if large else 15, Color("efcfab"))
		return
	var radius := 26. if large else minf(box.size.y * 0.5 - 5, 15)
	var fraction := impact_fraction(member, hud.age)
	var gold := Color("fff1b2") if intercept.is_hovered() else Color("ffb380")
	hud._box(box, gold, Color("3c131aff"), 5)
	hud.sheet.draw_circle(center, radius, Color("992829"), true, -1, true)
	if fraction > 0.:
		hud.sheet.draw_arc(center, radius + 1, 0, TAU, 40, Color("612325"), 4, true)
		hud.sheet.draw_arc(center, radius + 1, -PI / 2, TAU * fraction - PI / 2, 40, Color("ffdd70"), 4, true)
	else:
		hud.sheet.draw_arc(center, radius, 0, TAU, 32, gold, 1.5, true)
		for axis in [Vector2.UP, Vector2.DOWN, Vector2.LEFT, Vector2.RIGHT]:
			hud.sheet.draw_line(center + axis * (radius - 3), center + axis * (radius + 4), gold, 2, true)
	hud._text(box, str(hud.attackers.get(member.id, []).size()), 25 if large else (14 if radius < 12 else 17), Color.WHITE)


static func mend_blocked(member: Dictionary) -> bool:
	return not str(member.get("mend_preview", "")).is_empty() and not member.get("mend_gain", 0)


static func draw_mend(hud, rect: Rect2, member: Dictionary, compact: bool) -> void:
	var blocked := mend_blocked(member)
	var ink := Color("ffcea1") if blocked else Color("c3ffdb")
	hud._box(rect, ink, Color("412228") if blocked else Color("113d36"), 4)
	var large := rect.size.y >= 80.
	if blocked:
		hud._text(rect, "Info", 21 if large else 13, ink)
		return
	if not compact:
		var title_height := 38. if large else 15.
		hud._text(Rect2(rect.position, Vector2(rect.size.x, title_height)), "Mend", 20 if large else 11, ink)
		rect = rect.grow_side(SIDE_TOP, 2. - title_height)
	hud._text(rect, "+%d" % int(member.mend_gain), 26 if large else 15, Color.WHITE)


func begin_mend(hud, slot: int) -> void:
	var m: Dictionary = hud.info.party[slot]
	_patient = m.get("hero_id", m.id)
	_mend_blocked = mend_blocked(m)
	_mend_started = Time.get_ticks_msec()
	hud.inspected_slot = -1
	_mend_serial += 1
	var ticket := _mend_serial
	await get_tree().create_timer(.45).timeout
	if ticket != _mend_serial or not mend.is_pressed() or not mend.is_visible_in_tree():
		return
	var patient := _patient
	_patient = ""
	if slot < hud.info.party.size():
		var current: Dictionary = hud.info.party[slot]
		if patient == current.get("hero_id", current.id):
			_inspect(hud, slot)


func request_mend(hud, slot: int) -> void:
	_mend_serial += 1
	if not _patient or not mend.is_visible_in_tree() or slot >= hud.info.party.size():
		return
	var m: Dictionary = hud.info.party[slot]
	if _patient != m.get("hero_id", m.id) or m.hp <= 0 or m.hp >= m.max_hp:
		return
	if _mend_blocked or mend_blocked(m) or Time.get_ticks_msec() - _mend_started >= 450:
		_inspect(hud, slot)
	else:
		hud.ordered.emit("mend:" + _patient)


static func post_status(member: Dictionary) -> String:
	if not member.get("post") or member.hp <= 0:
		return ""
	var offset := Vector2(member.x - member.post.x, member.z - member.post.z)
	return "Holding" if offset.length_squared() <= .01 else "To post"


static func threat_lines(plan: Dictionary) -> String:
	var lines := PackedStringArray()
	for reading in plan.get("threats", []):
		lines.append("Threat %d%%   ·   %s" % [int(reading.percent), reading.name])
	if lines.is_empty() and plan.has("threat"):
		lines.append("Threat %d%%" % int(plan.threat))
	return "\n".join(lines)


static func profile_label(plan: Dictionary, compact := false) -> String:
	var mode: String = plan.get("switch", "preset")
	if mode == "auto" and plan.get("active", ""):
		return "Auto · " + str(plan.active).capitalize()
	if mode in ["normal", "boss"]:
		return "Pinned · " + mode.capitalize() if compact else mode.capitalize() + " (pinned)"
	if plan.get("mode") == 0:
		return "Basic attacks" if compact else "Basic attacks only"
	return plan.get("label", "")


static func resumed_orders(member: Dictionary) -> String:
	var post := post_status(member)
	var action := post + " · Dodge off" if post else profile_label(member.get("tactic", {}))
	if not action or member.hp <= 0:
		return ""
	return "%s  ·  %s" % [member.name, action]


static func summary(member: Dictionary, leading: bool, party_size: int) -> String:
	if member.hp <= 0:
		return member.get("help_up", "Down   ·   Rest to recover")
	var incoming := int(member.get("incoming_heal", 0))
	var aid := "\nIncoming heal   ·   +%d HP" % incoming if incoming > 0 else ""
	if member.has("auto_heal_in") and not incoming:
		aid = "\nFirst in line for an automatic heal"
	var plan: Dictionary = member.get("tactic", {})
	var threat := threat_lines(plan)
	var mode: String = plan.get("switch", "preset")
	var active: String = plan.get("active", "")
	if leading:
		var status := "You control this hero"
		if threat:
			status += "\n" + threat
		var resume := profile_label(plan)
		if party_size > 1 and resume:
			status += "\nOn handoff   ·   " + resume
		return status + aid
	var lines := PackedStringArray()
	var post := post_status(member)
	var order := ""
	if post:
		order = ("Holding position" if post == "Holding" else "Moving to post") + "   ·   Auto-dodge off\n"
	if mode == "auto":
		lines.append("Auto   ·   " + active.capitalize())
	elif mode in ["normal", "boss"]:
		lines.append(mode.capitalize() + " profile")
	if mode == "preset" and plan.get("label", ""):
		lines.append("Auto basics · Manual skills" if plan.get("mode") == 0 else plan.label)
	if threat:
		lines.append(threat)
	var status := order + "\n".join(lines) + aid
	if plan.get("order_name", ""):
		status += "\nTarget   ·   " + str(plan.order_name)
	var reason: String = plan.get("reason", "")
	if reason:
		status += "\n" + reason
	var channel: String = plan.get("channel", {}).get("cast", "")
	if channel and channel != reason:
		status += "\n" + channel
	return status


static func attackers(data: Dictionary, distant: Dictionary = {}) -> Dictionary:
	var result := {}
	distant.clear()
	if data.party.size() < 2 or not data.get("enemies"):
		return result
	var spells := []
	for enemy in data.enemies:
		if enemy.hp <= 0:
			continue
		if enemy.get("impact_slots", 0) and enemy.get("remaining", 0.) > 0:
			spells.append(enemy)
			continue
		var victim: String = enemy.get("victim", "")
		if victim:
			var group := distant if enemy.get("outside_reach", false) else result
			group.get_or_add(victim, []).append(enemy.name)
	spells.sort_custom(func(a, b): return a.remaining > b.remaining)
	for spell in spells:
		for slot in data.party.size():
			if int(spell.impact_slots) & (1 << slot):
				result.get_or_add(str(slot), []).push_front(spell.name + " · " + spell.cast)
	return result


static func warning(names: Array, distant: Array = []) -> String:
	var lines := PackedStringArray()
	if names:
		var more := " +%d" % (names.size() - 2) if names.size() > 2 else ""
		lines.append("Targeted by " + ", ".join(names.slice(0, 2)) + more)
	if distant:
		var far := "Out of range   ·   " + str(distant[0])
		if distant.size() > 1:
			far += " +%d" % (distant.size() - 1)
		lines.append(far)
	return "\n".join(lines)


func configure_intercept(hero: String, threats: Array, distant: Array) -> String:
	intercept.disabled = threats.is_empty()
	intercept.mouse_default_cursor_shape = Control.CURSOR_ARROW if intercept.disabled else Control.CURSOR_POINTING_HAND
	var details := warning(threats, distant)
	return details if intercept.disabled else "Target enemies attacking %s\n%s" % [hero, details]


static func hint(
	member: Dictionary, leading: bool, slot: int, touch: bool, party_size: int, names: Array = [], distant: Array = []
) -> String:
	var title: String = member.name + "   ·   " + member.role
	if member.has("max_hp"):
		title += "   ·   %d/%d HP" % [member.hp, member.max_hp]
	var lines := PackedStringArray([title])
	if member.hp > 0 and (names or distant):
		lines.append(warning(names, distant))
	var next_loss := int(member.get("impact_damage", 0))
	var total_loss := int(member.get("impact_total", 0))
	if member.hp > 0 and total_loss > 0:
		if member.get("chain_lethal", false):
			lines.append("Fatal if all attacks land")
		if next_loss > 0:
			lines.append("If hit   ·   −%d HP next   ·   −%d HP total" % [next_loss, total_loss])
		else:
			lines.append("Next hit covered   ·   −%d HP total" % total_loss)
	elif member.hp > 0 and next_loss > 0:
		lines.append("If hit   ·   −%d HP" % next_loss)
	if not leading and member.hp > 0:
		lines.append(
			(
				"Tap to control   ·   Hold to inspect"
				if touch
				else "Click or press F%d to control" % (slot + 1)
			)
		)
	var aid: String = member.get("aid", {}).get("state", "")
	if aid == "switch":
		lines.append("Tap to switch to the healer" if touch else "Click or press F%d to switch to the healer" % (slot + 1))
	elif aid in ["rally", "walk", "help"]:
		var verb := "Rally" if aid == "rally" else "help up"
		lines.append("Tap to " + verb if touch else "Click or press F%d to %s" % [slot + 1, verb])
	if member.get("mend_preview", ""):
		lines.append(member.mend_preview)
		if touch:
			lines.append("Heal button   ·   Tap for details" if mend_blocked(member) else "Heal button   ·   Tap to request")
	for effect in member.get("effects", []):
		lines.append("%s   ·   %s" % [effect.name, effect_time(effect.seconds)])
	var details := summary(member, leading, party_size)
	if details:
		lines.append(details)
	if not leading and member.hp > 0:
		var plan: Dictionary = member.get("tactic", {})
		if not member.get("post") and plan.get("detail", ""):
			lines.append(plan.detail)
		var orders := "Party orders" if touch else "Party orders   [T]"
		lines.append(orders + ("   ·   Follow to release" if member.get("post") else ""))
	return "\n".join(lines)


func begin(hud, slot: int) -> void:
	_serial += 1
	_inspected = false
	hud.inspected_slot = -1
	var m: Dictionary = hud.info.party[slot]
	_pressed_hero = m.get("hero_id", m.id)
	_pressed_alive = m.hp > 0
	_pressed_aid = m.get("aid", {}).get("state", "")
	_switch_to = int(m.get("aid", {}).get("healer", 0)) - 1
	_request_heal = not hud.touch and hud.shift_click
	_mend_blocked = mend_blocked(m)
	if not hud.touch:
		return
	var ticket := _serial
	await get_tree().create_timer(.45).timeout
	if ticket == _serial and is_pressed() and is_visible_in_tree() and _same(hud, slot):
		_inspected = true
		_inspect(hud, slot)


func _same(hud, slot: int) -> bool:
	if slot >= hud.info.party.size():
		return false
	var m: Dictionary = hud.info.party[slot]
	return _pressed_hero == m.get("hero_id", m.id)


static func notice(data: Dictionary, slot: int) -> String:
	var m: Dictionary = data.party[slot]
	var distant := {}
	var near := attackers(data, distant)
	return hint(m, slot == data.leader, slot, true, data.party.size(), near.get(m.id, []), distant.get(m.id, []))


static func draw_inspection(hud, slot: int) -> void:
	var lines := PackedStringArray()
	var colors := PackedColorArray()
	var text: String = hud.members[slot].accessibility_name
	var names: Array = hud.attackers.get(hud.info.party[slot].id, [])
	if names.size() > 1 and hud.font.get_string_size(warning(names), HORIZONTAL_ALIGNMENT_LEFT, -1, 16).x > 324.:
		var first: String = "Targeted by " + names[0]
		text = text.replace(first + ", ", first + "\nAlso targeted by ")
	for line in text.split("\n", false):
		var ink: Color = hud.LIGHT
		if lines.is_empty():
			ink = hud.GOLD
		elif line.begins_with("Fatal"):
			ink = Color("ff927d")
		elif line.begins_with("Targeted by") or line.begins_with("Also targeted by") or line.begins_with("If hit"):
			ink = Color("ffb190")
		elif line.begins_with("Incoming heal") or line.begins_with("First in line"):
			ink = Color("96efbf")
		elif line.begins_with("Threat "):
			ink = Color("ffc583")
		elif line.begins_with("Target   ·"):
			ink = Color("90d8fc")
		elif line.begins_with("Click") or line.begins_with("Tap") or line.begins_with("Party orders") or line.begins_with("Shift-click"):
			ink = Color("b4c3d4")
		var rest: String = line
		while rest:
			var parts: PackedStringArray = hud._lines(rest, 324., 16)
			lines.append(parts[0])
			colors.append(ink)
			rest = parts[1]
	var area: Vector2 = hud.sheet.size
	var extent := Vector2(352, lines.size() * 21 + 26)
	var portrait := area.y > area.x * 1.25
	var right := area.x - extent.x - 14.
	var top: float = hud.FOCUS.below_target(hud) if portrait else 0.
	var candidates := [Vector2(right, maxf(280., top) if portrait else 244.), Vector2(14, maxf(310., top))]
	if not portrait:
		var lower: float = area.y - extent.y - 120. - hud.bar_offset
		if lower > 310.:
			candidates.insert(1, Vector2(14, lower))
		candidates.append(Vector2(right, maxf(10., lower)))
	if hud.showing_reward():
		hud.overlay_areas.append(hud._reward_rect())
		candidates.insert(0, Vector2(right, maxf(top, hud._reward_rect().end.y + 10.)))
	if portrait and area.y - extent.y >= 800:
		candidates.push_front(Vector2(right, area.y - hud.bar_offset - extent.y - 247.))
	var best := Rect2()
	var cost := INF
	for origin: Vector2 in candidates:
		var box := Rect2(origin, extent)
		if box.position.y < maxf(10., top) or box.end.y > area.y - 110. - hud.bar_offset:
			continue
		var overlap := 0.
		for obstacle in hud.overlay_areas:
			overlap += box.intersection(obstacle.grow(6.)).get_area() * 100.
		for button in hud.nearby:
			if button.visible:
				overlap += box.intersection(button.get_rect()).get_area() * 10.
		for actor in hud.skill_obstacles:
			overlap += box.intersection(actor).get_area()
		if overlap < cost:
			best = box
			cost = overlap
	if not best.has_area():
		return
	hud.overlay_areas.append(best)
	hud._box(best, hud.BRASS, Color("0c1626fa"))
	var row := Rect2(best.position + Vector2(14, 9), Vector2(324, 21))
	for i in lines.size():
		if i == 1:
			var start := row.position + Vector2(0, 4)
			hud.canvas.draw_line(start, start + Vector2(row.size.x, 0), hud.BRASS, 1.)
			row.position.y += 8
		hud._text(row, lines[i], 17 if i == 0 else 16, colors[i], HORIZONTAL_ALIGNMENT_LEFT)
		row.position.y += 21


func _inspect(hud, slot: int) -> void:
	hud.inspected_slot = slot
	hud.inspection_left = 3.5
	hud.overlay.queue_redraw()


func handoff(hud, slot: int) -> void:
	_serial += 1
	if _inspected or not _same(hud, slot):
		return
	var member: Dictionary = hud.info.party[slot]
	if _pressed_alive != (member.hp > 0) or _pressed_aid != member.get("aid", {}).get("state", ""):
		return
	if _switch_to >= 0:
		if _switch_to == int(member.get("aid", {}).get("healer", 0)) - 1:
			hud.select_member.emit(_switch_to)
		return
	if member.get("help_up"):
		hud.ordered.emit("help-up:" + _pressed_hero)
		return
	if _request_heal:
		if _mend_blocked or mend_blocked(member):
			_inspect(hud, slot)
			return
		hud.ordered.emit("mend:" + _pressed_hero)
		return
	# A second tap can reverse a switch before the first response arrives.
	var selected: bool = (
		_pressed_hero == hud.incoming_hero if hud.incoming_hero else slot == hud.info.leader
	)
	if hud.info.party[slot].hp <= 0 or selected:
		_inspect(hud, slot)
		return
	hud.select_member.emit(slot)


# The server reports healing that would land now. Keep current HP solid
# and hatch only the pending segment so it cannot be mistaken for health.
static func aid_segment(bar: Rect2, member: Dictionary) -> Rect2:
	var gain := int(member.get("incoming_heal", 0))
	if gain <= 0 or member.hp <= 0 or member.hp >= member.max_hp:
		return Rect2()
	var unit := bar.size.x / float(member.max_hp)
	var left := bar.position.x + unit * float(member.hp)
	var right := minf(bar.end.x, left + unit * gain)
	return Rect2(left, bar.position.y, right - left, bar.size.y)


static func impact_segment(bar: Rect2, member: Dictionary, age: float, total := false) -> Rect2:
	var loss := int(member.get("impact_total" if total else "impact_damage", 0))
	if loss <= 0 or member.hp <= 0 or member.get("impact", 0.) <= age:
		return Rect2()
	var unit := bar.size.x / float(member.max_hp)
	var width := unit * mini(loss, member.hp)
	return Rect2(bar.position.x + unit * member.hp - width, bar.position.y, width, bar.size.y)


static func mana_cost(skill: Dictionary, slot: int, member: Dictionary) -> int:
	if slot != int(skill.get("owner", -1)) or member.hp <= 0 or skill.has("potion"):
		return 0
	if not skill.get("learned", true) or skill.get("remaining", 0.) > 0.:
		return 0
	var cost := int(skill.get("cost", 0))
	if skill.get("locked", false) and cost <= int(member.mana):
		return 0
	return cost


static func mana_label(amount: int, cost: int) -> String:
	if amount < cost:
		return "Need %d more" % (cost - amount)
	return "%d → %d" % [amount, amount - cost]


static func _fit_label(font: Font, label: String, width: float, size: int) -> int:
	while size > 12 and font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x + 8. > width:
		size -= 1
	return size


static func draw_mana(hud, bar: Rect2, member: Dictionary, cost: int, tooltip := false) -> void:
	var amount := int(member.mana)
	var size := 20 if not tooltip and bar.size.y >= 25. else 12
	if cost <= 0:
		var text := "%d / %d" % [amount, member.max_mana]
		if hud.font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x > bar.size.x:
			text = str(amount)
		hud._text(bar, text, size, Color.WHITE)
		return
	var unit := bar.size.x / maxf(member.max_mana, 1.)
	var spent := Rect2(bar.position, bar.size)
	spent.position.x += unit * maxi(amount - cost, 0)
	spent.size.x = unit * mini(amount, cost)
	var shortfall := cost > amount
	var edge := Color("ffac89") if shortfall else Color("9eeaff")
	hud.canvas.draw_rect(spent, Color("742d25") if shortfall else Color("164055"))
	hud.canvas.draw_rect(bar.grow(1), edge, false, 1.)
	var label := mana_label(amount, cost)
	if tooltip and not shortfall:
		label += " mana"
	hud._text(bar, label, _fit_label(hud.font, label, bar.size.x, 13 if tooltip else size), Color.WHITE)


static func draw_health(hud, bar: Rect2, member: Dictionary) -> void:
	var loss := impact_segment(bar, member, hud.age)
	var later := impact_segment(bar, member, hud.age, true)
	later.size.x = maxf(0., later.size.x - loss.size.x)
	if later.has_area():
		hud.canvas.draw_rect(later, Color("9a551b"))
	if loss.has_area():
		hud.canvas.draw_rect(loss, Color("812112"))
		var x := loss.position.x - loss.size.y
		while x < loss.end.x:
			var start := maxf(x, loss.position.x)
			var end := minf(x + loss.size.y, loss.end.x)
			hud.canvas.draw_line(
				Vector2(start, loss.position.y + start - x),
				Vector2(end, loss.position.y + end - x), Color("ce6339"), 2.
			)
			x += 6.
		hud.canvas.draw_rect(Rect2(loss.position, Vector2(1., loss.size.y)), Color("ffe2a5"))
	var support := draw_aid(hud, bar, member)
	bar.size.x -= support
	if loss.has_area() or later.has_area():
		var amount := "−%d" % int(member.impact_damage if loss.has_area() else member.impact_total)
		var pt := 15 if bar.size.y >= 25. and support == 0. else 13
		var width: float = hud.font.get_string_size(amount, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x + 8.
		var label := Rect2(bar.end.x - width, bar.position.y, width, bar.size.y)
		hud.canvas.draw_rect(label, Color("490d09d9") if loss.has_area() else Color("533009df"))
		hud.canvas.draw_rect(Rect2(label.position, Vector2(1., label.size.y)), Color("e8ae7b"))
		hud._text(label, amount, pt, Color("ffedbf"))
		bar.size.x -= width
	var size := 20 if bar.size.y >= 25. else 12
	var value := health_label(hud.font, bar.size.x - 8., member, size)
	hud._text(bar, value, _fit_label(hud.font, value, bar.size.x, size), Color.WHITE)


static func health_label(font: Font, width: float, member: Dictionary, size := 12) -> String:
	var health := "%d / %d" % [member.hp, member.max_hp]
	if font.get_string_size(health, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x <= width:
		return health
	return str(int(member.hp))


static func auto_heal_label(member: Dictionary, age: float) -> String:
	if not member.has("auto_heal_in") or member.get("incoming_heal", 0) or member.hp <= 0 or member.hp >= member.max_hp:
		return ""
	var left := float(member.auto_heal_in) - age
	return "%.1fs" % (ceilf(left * 10.) / 10.) if left > 0. else "Now"


static func draw_aid(hud, bar: Rect2, member: Dictionary) -> float:
	var segment := aid_segment(bar, member)
	if not segment.has_area():
		var timer := auto_heal_label(member, hud.age)
		if timer.is_empty():
			return 0.
		var badge := Rect2(bar.end.x - 46., bar.position.y, 46., bar.size.y)
		var mint := Color("c1ffda")
		hud.canvas.draw_rect(badge, Color("04271ebf"))
		hud.canvas.draw_rect(Rect2(badge.position, Vector2(1., badge.size.y)), mint)
		hud.canvas.draw_rect(Rect2(badge.position + Vector2(6, floorf(bar.size.y * .5) - 4), Vector2(3, 9)), mint)
		hud.canvas.draw_rect(Rect2(badge.position + Vector2(3, floorf(bar.size.y * .5) - 1), Vector2(9, 3)), mint)
		hud._text(badge.grow_side(SIDE_LEFT, -11.), timer, 12, mint)
		return badge.size.x
	hud.canvas.draw_rect(segment, Color("11625f"))
	var x := segment.position.x - segment.size.y
	while x < segment.end.x:
		var start := maxf(x, segment.position.x)
		var end := minf(x + segment.size.y, segment.end.x)
		hud.canvas.draw_line(
			Vector2(start, segment.end.y - (start - x)),
			Vector2(end, segment.end.y - (end - x)), Color("4baea2"), 2.
		)
		x += 6.
	hud.canvas.draw_rect(Rect2(segment.end.x - 1., segment.position.y, 1., segment.size.y), Color("aeffe5"))
	var amount := "+%d" % int(member.incoming_heal)
	var pt := 15 if hud.touch else 13
	var width: float = hud.font.get_string_size(amount, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x + 10.
	var label := Rect2(bar.end.x - width, bar.position.y, width, bar.size.y)
	hud.canvas.draw_rect(label, Color("04271ebf"))
	hud.canvas.draw_rect(Rect2(label.position, Vector2(1., label.size.y)), Color("b5ffdc"))
	hud._text(label, amount, pt, Color("b5ffdc"))
	return width


# A cast may continue on Auto after a handoff. Keep the mana reserve
# visible next to its progress, including on the previous leader.
static func draw_channel(hud, bar: Rect2, member: Dictionary, spell: Dictionary) -> void:
	var reserve := Rect2(bar.end.x - 33., bar.position.y, 33., bar.size.y)
	bar.size.x -= reserve.size.x + 2.
	hud._bar(bar, spell.duration - spell.remaining + hud.age, spell.duration, Color("915e24"))
	var label: String = spell.cast
	if hud.font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, 12).x + 8. > bar.size.x:
		label = "Cast %.1fs" % (ceilf(maxf(0., spell.remaining - hud.age) * 10.) / 10.)
	hud._text(bar, label, _fit_label(hud.font, label, bar.size.x, 16 if bar.size.y >= 25. else 12), hud.LIGHT)
	hud._bar(reserve, member.mana, member.max_mana, Color("2467ae"))
	hud._text(reserve, str(int(member.mana)), 13, Color("dcf5ff"))


static func draw_recovery(hud, rect: Rect2, aid: Dictionary) -> void:
	var kind: String = aid.state
	var caption: String = aid.detail
	var title := "Rally"
	var tint := Color("ffcf8e")
	var left := maxf(0., float(aid.get("remaining", 0.)) - hud.age)
	match kind:
		"switch":
			title = "Switch to"
			tint = Color("a6dbff")
		"help", "walk", "approach":
			title = "Help up"
			tint = Color("9ff3cb")
		"rally":
			title = "Rally ready"
			tint = Color("9ff3cb")
		"casting":
			title = caption
			caption = "Reviving  %.1fs" % left
			tint = Color("9ff3cb")
		"cooldown":
			caption = "Ready in %ds" % ceili(left)
		"range":
			title = "Move closer"
		"sight":
			title = "Blocked"
		"mana":
			title = "Need mana"
		"moving", "busy", "down":
			title = "Help up"
	if kind in ["casting", "cooldown"]:
		hud._bar(rect, aid.duration - left, aid.duration, Color("247658") if kind == "casting" else Color("69502d"))
	else:
		hud.canvas.draw_rect(rect, Color("081620"))
	hud._text(Rect2(rect.position, Vector2(rect.size.x, 15)), title, 13, tint)
	hud._text(Rect2(rect.position + Vector2(0, 16), Vector2(rect.size.x, 16)), caption, 13, hud.LIGHT)


func badge(hud, member: Dictionary, leading: bool, extra := 0) -> void:
	var plan: Dictionary = member.get("tactic", {})
	var active: String = plan.get("active", "preset")
	var auto: bool = plan.get("switch", "") == "auto"
	var title: String
	var color := Color("9ecee2")
	var fill := Color("152b39")
	var aid: String = member.get("aid", {}).get("state", "")
	if aid == "switch":
		title = "Switch"
		color = Color("a6dbff")
		fill = Color("173955")
	elif aid in ["casting", "approach"]:
		title = "Active"
		color = Color("a4f2c8")
		fill = Color("163e32")
	elif aid in ["rally", "walk", "help"]:
		title = "Rally" if aid == "rally" else "Aid"
		color = Color("a4f2c8")
		fill = Color("163e32")
	elif member.hp <= 0:
		title = "Down"
		color = Color("efaaaa")
		fill = Color("381f27")
	elif leading:
		title = "YOU"
		color = hud.GOLD
		fill = Color("493519")
	elif active == "boss":
		title = "Boss"
		color = Color("ffb088")
		fill = Color("43211f")
	elif auto:
		title = "Auto"
	elif active == "normal":
		title = "Normal"
	else:
		title = "Preset" if int(plan.get("mode", 0)) > 0 else "Basic"
	var post := "" if leading else post_status(member)
	if post:
		fill = Color("153836")
	var rect := Rect2(position + Vector2(185, 26 + (size.y - extra - 64.) * .5), Vector2(53, 32))
	if hud.preview_mend and member.get("mend_preview", ""):
		draw_mend(hud, rect, member, false)
		return
	hud._box(rect, color, fill, 4)
	if post:
		hud._text(rect, post, 12, Color("94f0da"))
	elif not leading and member.hp > 0 and auto and active == "boss":
		hud._text(Rect2(rect.position, Vector2(53, 15)), "Auto", 11, hud.LIGHT)
		hud._text(Rect2(rect.position + Vector2(0, 14), Vector2(53, 17)), title, 13, color)
	else:
		hud._text(rect, title, 14 if leading else 12, color)


static func effect_height(member: Dictionary) -> int:
	var count: int = member.get("effects", []).size()
	return 30 * ceili(count / 8.)


static func effect_time(seconds: int, compact := false) -> String:
	if seconds < 60:
		return "%ds" % seconds
	if compact:
		return "%dm" % ceili(seconds / 60.)
	return "%d:%02d" % [floori(seconds / 60.), seconds % 60]


static func draw_effects(hud, rect: Rect2, member: Dictionary, height: int) -> void:
	var effects: Array = member.effects
	var start := rect.end.y - height
	var width := minf(59., floorf((rect.size.x - 12.) / mini(8, effects.size())))
	var compact := width < 56.
	for index in effects.size():
		var effect: Dictionary = effects[index]
		var left := int(effect.seconds)
		var harmful: bool = effect.get("harmful", false)
		var urgent := harmful or left <= 10
		var tone := Color("ffaf75") if urgent else Color("b3eadc")
		var cell := Rect2(rect.position.x + 6 + (index % 8) * width, start + floorf(index / 8.) * 30., width - 2, 26)
		var icon := Rect2(cell.position + Vector2(1, 1), Vector2(24, 24))
		var clock := Rect2(cell.position + Vector2(25, 0), Vector2(cell.size.x - 25, 26))
		if compact:
			icon.position.x = floorf(cell.get_center().x - 12)
			clock = Rect2(cell.position + Vector2(0, 13), Vector2(cell.size.x, 14))
		if harmful:
			tone = Color("ffddda")
			hud._box(cell, Color("ff6055"), Color("531620"), 3)
		else:
			hud._box(cell, Color("bb7246") if urgent else Color("446863"), Color("081a22"), 3)
		var art: Texture2D = hud.ICONS.get(effect.icon, hud.ART.get(effect.icon, hud.ART.food))
		hud.canvas.draw_texture_rect(art, icon, false)
		if harmful:
			var corner := icon.position + Vector2(5, 5)
			hud.canvas.draw_circle(corner, 5, Color("bd2123"))
			hud.canvas.draw_line(corner - Vector2(3, 0), corner + Vector2(3, 0), Color.WHITE, 2)
		if compact:
			hud.canvas.draw_rect(clock, Color("08121dde"))
		hud._text(clock, effect_time(left, compact), 12, tone)
