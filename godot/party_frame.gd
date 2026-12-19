extends "res://field_hint_button.gd"
## Entire frame is a handoff target. Holding on a touch screen inspects the
## current orders without sending a leader change when the finger lifts.
var _pressed_hero := ""
var _serial := 0
var _inspected := false
var _request_heal := false
var intercept := Button.new()
var _defended := ""
var mend := Button.new()
var _patient := ""


func begin_intercept(hud, slot: int) -> void:
	var member: Dictionary = hud.info.party[slot]
	_defended = member.get("hero_id", member.id)


func select_attacker(hud, slot: int) -> void:
	if not intercept.is_visible_in_tree() or slot >= hud.info.party.size():
		return
	var member: Dictionary = hud.info.party[slot]
	if _defended == member.get("hero_id", member.id) and hud.attackers.get(member.id):
		hud.target_attacker.emit(member.id)


func draw_intercept(hud, member: Dictionary) -> void:
	var box := intercept.get_rect()
	var center := box.get_center()
	var radius := minf(box.size.y * 0.5 - 5, 15)
	var casting: bool = member.get("impact", 0.) > hud.age
	var gold := Color("fff1b2") if intercept.is_hovered() else Color("ffb380")
	hud._box(box, gold, Color("3c131aff"), 5)
	hud.sheet.draw_circle(center, radius, Color("992829"), true, -1, true)
	if casting:
		var fraction := clampf((float(member.impact) - hud.age) / maxf(.01, member.get("impact_duration", member.impact)), 0., 1.)
		hud.sheet.draw_arc(center, radius + 1, 0, TAU, 40, Color("612325"), 4, true)
		hud.sheet.draw_arc(center, radius + 1, -PI / 2, TAU * fraction - PI / 2, 40, Color("ffdd70"), 4, true)
	else:
		hud.sheet.draw_arc(center, radius, 0, TAU, 32, gold, 1.5, true)
		for axis in [Vector2.UP, Vector2.DOWN, Vector2.LEFT, Vector2.RIGHT]:
			hud.sheet.draw_line(center + axis * (radius - 3), center + axis * (radius + 4), gold, 2, true)
	hud._text(box, str(hud.attackers.get(member.id, []).size()), 14 if radius < 12 else 17, Color.WHITE)


func begin_mend(hud, slot: int) -> void:
	var m: Dictionary = hud.info.party[slot]
	_patient = m.get("hero_id", m.id)


func request_mend(hud, slot: int) -> void:
	if not mend.visible or slot >= hud.info.party.size():
		return
	var m: Dictionary = hud.info.party[slot]
	if _patient == m.get("hero_id", m.id) and m.hp > 0 and m.hp < m.max_hp:
		hud.ordered.emit("mend:" + _patient)


static func post_status(member: Dictionary) -> String:
	if not member.get("post") or member.hp <= 0:
		return ""
	var offset := Vector2(member.x - member.post.x, member.z - member.post.z)
	return "Holding" if offset.length_squared() <= .01 else "To post"


static func summary(member: Dictionary, leading: bool, party_size: int) -> String:
	if member.hp <= 0:
		return member.get("help_up", "Down   ·   Rest to recover")
	var incoming := int(member.get("incoming_heal", 0))
	var aid := "\nIncoming heal   ·   +%d HP" % incoming if incoming > 0 else ""
	var plan: Dictionary = member.get("tactic", {})
	var mode: String = plan.get("switch", "preset")
	var active: String = plan.get("active", "")
	if leading:
		var status := "You control this hero"
		if plan.has("threat"):
			status += "   ·   Threat %d%%" % int(plan.threat)
		var resume: String = plan.get("label", "")
		if mode == "auto":
			resume = "Auto · " + active.capitalize()
		elif mode in ["normal", "boss"]:
			resume = mode.capitalize() + " (pinned)"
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
	if plan.has("threat"):
		lines.append("Threat %d%%" % int(plan.threat))
	if plan.get("order_name", ""):
		lines.append("Target   ·   " + str(plan.order_name))
	var reason: String = plan.get("reason", "")
	if reason:
		lines.append(reason)
	return order + "   ·   ".join(lines) + aid


static func attackers(data: Dictionary) -> Dictionary:
	var result := {}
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
			result.get_or_add(victim, []).append(enemy.name)
	spells.sort_custom(func(a, b): return a.remaining > b.remaining)
	for spell in spells:
		for slot in data.party.size():
			if int(spell.impact_slots) & (1 << slot):
				result.get_or_add(str(slot), []).push_front(spell.name + " · " + spell.cast)
	return result


static func warning(names: Array) -> String:
	if names.is_empty():
		return ""
	var more := " +%d" % (names.size() - 2) if names.size() > 2 else ""
	return "Targeted by " + ", ".join(names.slice(0, 2)) + more


static func hint(
	member: Dictionary, leading: bool, slot: int, touch: bool, party_size: int, names: Array = []
) -> String:
	var lines := PackedStringArray([member.name + "   ·   " + member.role])
	if member.hp > 0 and names:
		lines.append(warning(names))
	if not leading and member.hp > 0:
		lines.append(
			(
				"Tap to control   ·   Hold to inspect"
				if touch
				else "Click or press F%d to control" % (slot + 1)
			)
		)
	if member.get("help_up"):
		lines.append("Tap to help up" if touch else "Click or press F%d to help up" % (slot + 1))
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
	var m: Dictionary = hud.info.party[slot]
	_pressed_hero = m.get("hero_id", m.id)
	_request_heal = not hud.touch and Input.is_key_pressed(KEY_SHIFT)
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
	var details := summary(m, slot == data.leader, data.party.size())
	var incoming := warning(attackers(data).get(m.get("id", ""), []))
	if m.hp > 0 and incoming:
		details = incoming + ("   ·   " + details if details else "")
	return m.name + ("   ·   " + details.replace("\n", "   ·   ") if details else "")


func _inspect(hud, slot: int) -> void:
	hud.notify(notice(hud.info, slot))
	hud.inspected_slot = slot


func handoff(hud, slot: int) -> void:
	_serial += 1
	if _inspected or not _same(hud, slot):
		return
	if hud.info.party[slot].get("help_up"):
		hud.ordered.emit("help-up:" + _pressed_hero)
		return
	if _request_heal:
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


static func draw_aid(hud, bar: Rect2, member: Dictionary) -> bool:
	var segment := aid_segment(bar, member)
	if not segment.has_area():
		return false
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
	bar.size.x -= width
	hud._text(bar, "%d / %d" % [member.hp, member.max_hp], 12, Color.WHITE)
	hud.canvas.draw_rect(label.grow_individual(-1., -1., -1., -1.), Color("031e277a"))
	hud._text(label, amount, pt, Color("b5ffdc"))
	return true


# A cast may continue on Auto after a handoff. Keep the mana reserve
# visible next to its progress, including on the previous leader.
static func draw_channel(hud, bar: Rect2, member: Dictionary, spell: Dictionary) -> void:
	var reserve := Rect2(bar.end.x - 31., bar.position.y, 31., bar.size.y)
	bar.size.x -= reserve.size.x + 2.
	hud._bar(bar, spell.duration - spell.remaining + hud.age, spell.duration, Color("915e24"))
	hud._text(bar, spell.cast, 12, hud.LIGHT)
	hud._bar(reserve, member.mana, member.max_mana, Color("2467ae"))
	hud._text(reserve, str(int(member.mana)), 13, Color("dcf5ff"))


func badge(hud, member: Dictionary, leading: bool) -> void:
	var plan: Dictionary = member.get("tactic", {})
	var active: String = plan.get("active", "preset")
	var auto: bool = plan.get("switch", "") == "auto"
	var title: String
	var color := Color("9ecee2")
	var fill := Color("152b39")
	if member.get("help_up"):
		title = "Aid"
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
	var rect := Rect2(position + Vector2(185, 26), Vector2(53, 32))
	hud._box(rect, color, fill, 4)
	if post:
		hud._text(rect, post, 12, Color("94f0da"))
	elif not leading and member.hp > 0 and auto and active == "boss":
		hud._text(Rect2(rect.position, Vector2(53, 15)), "Auto", 11, hud.LIGHT)
		hud._text(Rect2(rect.position + Vector2(0, 14), Vector2(53, 17)), title, 13, color)
	else:
		hud._text(rect, title, 14 if leading else 12, color)
