extends RefCounted
## The left part of the target plaque approaches a selected foe. Cycling is
## deliberately separate so the player can inspect threats without moving.


static func _keep_story_clue(hud, data: Dictionary) -> bool:
	if hud.toast_left <= 0 or not data.get("loot_receipt") or data.get("hide_objective") or data.get("combat"):
		return false
	var story: Dictionary = data.get("story", {})
	if not story.get("notes") or story.get("id") != hud.info.get("story", {}).get("id"):
		return false
	var clue: String = story.notes.back().text
	if clue.is_empty() or not hud.toast.contains(clue):
		return false
	hud.toast = clue
	return true


static func refresh_notice(hud, data: Dictionary, pickup := "") -> void:
	if not hud.info.get("party") and data.get("detour", {}).get("cargo"):
		return
	if data.get("message", "") != hud.info.get("message", ""):
		var text: String = data.get("message", "")
		if data.get("new_recruit") and not data.get("story", {}).get("id") and data.new_recruit == hud.info.get("story", {}).get("id") and data.get("recent"):
			var paid: Dictionary = data.recent[0]
			if paid.get("gear_hero_id") == data.new_recruit and paid.get("gold"):
				var training: String = paid.get("training", "")
				text = "%s+%d %s • +%d gold" % [training + " • " if training else "", paid.get("xp", 0), "company XP" if training else "XP", paid.gold]
				if data.get("camp_pouch"):
					text += "  •  " + data.camp_pouch
		if text == "Reinforcements approaching!" and data.get("reinforcements") and not data.get("target"):
			text = ""
		if pickup:
			text = "" if text == pickup else text.trim_prefix(pickup + " • ")
		if text.begins_with("Looted ") or text.begins_with("Picked up "):
			text = ""
		if text and data.get("loot_receipt"):
			var remaining := PackedStringArray()
			for entry in text.split("•", false):
				if entry.strip_edges() not in data.loot_receipt:
					remaining.append(entry.strip_edges())
			text = " • ".join(remaining)
		# The server often combines a destination and its first objective.
		# Only remove details already visible on the tracked journal card.
		if not hud.collapsed and not data.get("hide_objective", false):
			var tracked := preload("res://field_journal.gd").tracked(data)
			var objective: String = tracked.get("objective", data.get("objective", ""))
			if objective:
				text = text.trim_suffix("  •  " + objective)
			if text == objective or text == tracked.get("name", ""):
				text = ""
		# The court guide already labels the room. Repeating it here
		# leaves a toast over the boss after the player selects a target.
		if text and text == data.get("court", ""):
			text = ""
		if text and data.get("council") and not data.get("combat", false):
			var card: Dictionary = data.council
			if card.get("errand") and card.errand.status == "done":
				var clue: String = card.get("clue", "")
				var item: String = card.errand.get("item", "")
				if text == clue or text == clue + "  •  " + item:
					text = ""
		if text or not _keep_story_clue(hud, data):
			hud.notify(text)
	# A distance notice belongs to the specific ability and enemy that
	# produced it. Follow the server's live range without renewing its timer.
	if hud.toast_left <= 0 or not hud.toast:
		return
	for old in hud.skills:
		if old.get("approach", "") and old.reason == hud.toast:
			hud.toast = ""
			if hud.info.get("target") == data.get("target"):
				for current in data.skills:
					if current.id == old.id and current.get("approach", ""):
						hud.toast = current.reason
						break
			return


static func bound_warning(text: String, skill_id: String, skills: Array, keys: String) -> String:
	for i in mini(keys.length(), skills.size()):
		if skills[i].id == skill_id:
			var label: String = skills[i].name
			return text.replace(label, "%s [%s]" % [label, keys[i]])
	return text


static func first_heal(info: Dictionary, skills: Array, keys: String, touch: bool) -> PackedStringArray:
	if info.get("origin_step") != 1 or info.get("combat") or not info.get("story", {}).get("id"):
		return []
	if not info.get("party") or info.party.size() != 1:
		return []
	for i in skills.size():
		var skill: Dictionary = skills[i]
		if skill.id != "mend" or not skill.get("learned") or not skill.get("basic"):
			continue
		if touch:
			return ["Tap a foe twice to auto-attack.", "Tap %s to heal yourself." % skill.name]
		if i < keys.length():
			return ["Tab then Enter to auto-attack.", "%s  ·  %s heals you." % [keys[i], skill.name]]
	return []


static func attack_style(aim: Dictionary) -> String:
	var reach := float(aim.get("shot_reach", 0.))
	return "Ranged %s m" % str(reach).trim_suffix(".0") if reach > 0. else "Melee"


static func preview(aim: Dictionary, count: int) -> String:
	if aim.get("camp_cue"):
		return aim.camp_cue
	var style := attack_style(aim)
	if aim.has("detection"):
		if count == 0 and aim.has("reach"):
			var foe := "Melee foe" if not aim.get("shot_reach") else "Foe range %s m" % str(aim.shot_reach).trim_suffix(".0")
			return "%s · Aggro %s m · Your reach %s m" % [
				foe, str(aim.detection).trim_suffix(".0"), str(aim.reach).trim_suffix(".0")
			]
		var warning := "  ·  +%d may join" % count if count > 0 else ""
		if count > 0 and aim.get("approach_risk", false):
			warning = "  ·  +%d if closer" % count
		return "%s  ·  Aggro %s m%s" % [style, str(aim.detection).trim_suffix(".0"), warning]
	if count > 0:
		return "%s  ·  %d may join" % [style, count]
	return "%s  ·  Your reach %s m" % [style, str(aim.reach).trim_suffix(".0")]


static func threat_warning(aim: Dictionary, party: Array) -> String:
	if aim.get("challenger") and aim.get("pursued"):
		for hero in party:
			if hero.id == aim.challenger:
				return "%s %d%% threat" % [hero.name, aim.threat_pct]
	return ""


static func after_guard(aim: Dictionary, party: Array, age: float) -> String:
	if not aim.get("pursued") or aim.get("guard_left", 0.) <= age:
		return ""
	for hero in party:
		if hero.id == aim.get("after_guard"):
			return hero.name
	return ""


static func _phone_scale(hud) -> float:
	var size: Vector2 = hud.sheet.size
	if not hud.touch or size.y < size.x * 1.65 or hud.touch_width > 540.:
		return 1.
	return clampf(.94 * size.x / maxf(1., hud.touch_width), 1., 1.78)


static func layout(hud, x: float, y: float) -> void:
	var zoom := _phone_scale(hud)
	if zoom > 1.:
		x = (hud.sheet.size.x - 344. * zoom) * .5
		y = maxf(y, hud.march.get_rect().end.y + 9.)
		if hud.power_button.visible:
			y = maxf(y, hud.power_button.get_rect().end.y + 4.)
	var active: bool = not hud.foe.is_empty()
	hud.pursue.visible = active
	hud.target.disabled = not active and hud.info.has("reinforcements")
	if active:
		var aim: Dictionary = hud.info.get("focus", {})
		var tip := ("Attack " if scouting_in_range(aim) else "Pursue ") + str(hud.foe.name) + ("" if hud.touch else "  [Enter]")
		if aim:
			tip += "\nEnemy attack  ·  %s\nYour basic attack reaches %s m" % [attack_style(aim), str(aim.reach).trim_suffix(".0")]
		if aim.get("auto_action"):
			tip += "\nYour basic action repeats automatically while in range."
			if aim.auto_action == "heal":
				tip += "\nHealing takes priority while an ally needs care."
		if aim.has("detection"):
			tip += "\nSpots you within %s m with a clear view." % str(aim.detection).trim_suffix(".0")
			if aim.has("assist_ids"):
				var names := PackedStringArray()
				for enemy in hud.info.enemies:
					if enemy.id in aim.assist_ids:
						names.append(enemy.name)
				var patrol := ", ".join(names) if names else "Nearby patrols"
				var when := " as you close in" if aim.get("approach_risk", false) else " from here"
				tip += "\nGold +  ·  %s may join%s." % [patrol, when]
		var rival := threat_warning(aim, hud.info.party)
		if rival:
			tip += "\n%s · Passing the current target draws aggro." % rival
		var successor := after_guard(aim, hud.info.party, hud.age)
		if successor:
			tip += "\n%s will draw aggro when Guard ends if threat stays the same." % successor
		if aim.get("trial_contact"):
			tip += "\nFor the trial, return to " + str(aim.trial_contact) + " before winning this fight."
		if aim.get("elite", false):
			tip += "\nCrowned enemy · Activates Boss orders in combat"
		hud._place(hud.pursue, x, y, 266 * zoom, 79 * zoom, tip)
		hud.pursue.refresh_hint()
		hud._place(hud.target, x + 270 * zoom, y, 74 * zoom, 79 * zoom, "Cycle nearby enemies  [Tab]")
	elif not hud.target.disabled and not hud.info.get("combat") and not hud.info.get("can_scout"):
		hud.target.hide()
	else:
		var tip := "Incoming reinforcements" if hud.target.disabled else "Cycle nearby enemies  [Tab]"
		if hud.target.disabled:
			hud._place(hud.target, x, y, 344 * zoom, 39 * zoom, tip)
		elif hud.scout:
			tip = "Select %s without attacking" % hud.scout.name
			if hud.scout.get("status") == "On watch":
				tip += "\nThis patrol waits until you move or give an order."
			hud._place(hud.target, x + 32 * zoom, y, 280 * zoom, 48 * zoom, tip)
		else:
			var height := 46. if hud.touch else 36.
			hud._place(hud.target, x + 76 * zoom, y, 192 * zoom, 48 * zoom if zoom > 1. else height, tip)


static func needs_approach(aim: Dictionary) -> bool:
	return not aim.is_empty() and not aim.closing and (not aim.clear or aim.distance >= aim.reach)


static func scouting_in_range(aim: Dictionary) -> bool:
	return aim.get("scouting", false) and not aim.closing and not needs_approach(aim)


static func proximity(aim: Dictionary) -> String:
	return "%.1f m away" % aim.distance if aim.clear else "Blocked"


static func auto_label(aim: Dictionary, age: float) -> String:
	var name: String = {"shot": "Auto shot", "strike": "Auto strike", "heal": "Auto heal"}.get(aim.get("auto_action", ""), "")
	if name.is_empty():
		return ""
	var left := maxf(0., float(aim.get("auto_in", 0.)) - age)
	return name + (" %.1fs" % (ceilf(left * 10.) / 10.) if left > 0. else " ready")


static func _range_row(hud, row: Rect2, aim: Dictionary) -> void:
	var phase: int = hud.foe.phase
	var status: String = hud.foe.status
	var tone: Color = hud.GOLD
	var attack := scouting_in_range(aim)
	if attack or needs_approach(aim):
		var key := Rect2(row.position + Vector2(0, 1), Vector2(104, 23))
		hud._box(key, hud.GOLD, Color("654421") if hud.pursue.is_hovered() else Color("432a13"), 4)
		var command := "Tap to pursue" if hud.touch else "Enter  ›  Pursue"
		if attack:
			command = "Tap to attack" if hud.touch else "Enter  ›  Attack"
		hud._text(key, command, 13, hud.LIGHT)
		row = row.grow_side(SIDE_LEFT, -105.)
		status = proximity(aim) if phase <= 1 else "Phase %d" % phase
	elif aim.get("auto_action") and not aim.closing:
		var detail := "%.1f m" % aim.distance
		if phase > 1:
			detail += " · P%d" % phase
		var label := auto_label(aim, hud.age)
		var split: float = row.end.x - hud.font.get_string_size(detail, HORIZONTAL_ALIGNMENT_LEFT, -1, 13).x
		var width := split - row.position.x - 5.
		var color := Color("99efad") if aim.auto_action == "heal" else Color("9ce8ed")
		hud._text(Rect2(row.position, Vector2(width, row.size.y)), label, _name_size(hud, label, width, 14), color, HORIZONTAL_ALIGNMENT_LEFT)
		hud._text(row, detail, 13, hud.LIGHT, HORIZONTAL_ALIGNMENT_RIGHT)
		return
	elif aim:
		status = ("Closing" if aim.closing else "In range") + " · %.1f m" % aim.distance
		if not aim.closing:
			tone = Color("90e0bd")
		if phase > 1:
			status += " · Phase %d" % phase
		elif not aim.closing and hud.foe.status != "Stunned":
			status += " · " + str(hud.foe.status)
	hud._text(row, status, 14, tone)


static func _ally_cue(hud) -> String:
	if hud.foe.is_empty() or (not hud.info.get("ally_answered", false) and hud.foe.get("remaining", 0.) <= hud.age):
		return ""
	return hud.info.get("ally_cue", "")


static func _show_credit(hud) -> bool:
	return (
		not hud.foe.is_empty()
		and not hud.foe.cast
		and not hud.collapsed
		and not hud.tracked.has("wave")
		and hud.info.get("focus", {}).has("quest")
	)


static func spotting(hud) -> bool:
	if hud.toast_left <= 0. or not hud.target.visible or not hud.info.get("combat") or not hud.foe:
		return false
	if hud.toast != hud.foe.name + " spotted you!":
		return false
	for enemy in hud.info.get("enemies", []):
		if enemy.id != hud.foe.id and enemy.name == hud.foe.name and enemy.hp > 0:
			return false
	return true


static func _name_size(hud, title: String, width: float, pt: int) -> int:
	while pt > 12 and hud.font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width:
		pt -= 1
	return pt


static func draw(hud) -> void:
	if not hud.target.visible:
		return
	var zoom := _phone_scale(hud)
	if zoom == 1.:
		_draw_target(hud, hud.target.get_rect(), hud.pursue.get_rect())
		return
	var transform := Transform2D.IDENTITY.scaled(Vector2.ONE * zoom)
	var local := transform.affine_inverse()
	var start: int = hud.overlay_areas.size()
	hud.canvas.draw_set_transform_matrix(transform)
	_draw_target(hud, local * hud.target.get_rect(), local * hud.pursue.get_rect())
	hud.canvas.draw_set_transform(Vector2.ZERO)
	for i in range(start, hud.overlay_areas.size()):
		hud.overlay_areas[i] = transform * hud.overlay_areas[i]


static func wave_left(wave: Dictionary, age: float) -> float:
	return maxf(0., float(wave.remaining) - age)


static func _draw_target(hud, next: Rect2, r: Rect2) -> void:
	hud._box(next, hud.GOLD if hud.target.is_hovered() else hud.BRASS)
	var foe: Dictionary = hud.foe
	if foe.is_empty():
		if hud.info.has("reinforcements"):
			var wave: Dictionary = hud.info.reinforcements
			var left := wave_left(wave, hud.age)
			var tint: Color = Color("ff9561") if left <= 1.0 else hud.GOLD
			var label := "%s   ·   Incoming" % wave.cast
			if left > 0.:
				label += " in %s s" % hud.BAR.countdown(left)
			hud._text(Rect2(next.position, Vector2(next.size.x, 30)), label, 16, tint)
			hud._bar(Rect2(next.position + Vector2(9, 29), Vector2(next.size.x - 18, 5)), left, wave.duration, tint)
			return
		if hud.scout:
			var candidate: Dictionary = hud.scout
			var leader: Dictionary = hud.info.party[int(hud.info.leader)]
			var distance := Vector2(candidate.x - leader.x, candidate.z - leader.z).length()
			var key := Rect2(next.position + Vector2(8, 8), Vector2(50, 32))
			hud._box(key, hud.BRASS, Color("253449"), 4)
			hud._text(key, "Tap" if hud.touch else "Tab", 15, hud.GOLD)
			var name_area := Rect2(next.position + Vector2(67, 1), Vector2(205, 24))
			var label_size := _name_size(hud, candidate.name, name_area.size.x, 16)
			hud._text(name_area, candidate.name, label_size, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
			var level := Rect2(next.position + Vector2(67, 23), Vector2(57, 22))
			var color := preload("res://quarry_portrait.gd").target_color(hud.info, candidate.level)
			hud._text(level, "Lv %d" % candidate.level, 14, color, HORIZONTAL_ALIGNMENT_LEFT)
			var cue := "On watch" if candidate.get("status") == "On watch" else "Select"
			hud._text(Rect2(next.position + Vector2(122, 23), Vector2(150, 22)), "%.1f m   ·   %s" % [distance, cue], 14, hud.GOLD, HORIZONTAL_ALIGNMENT_LEFT)
			return
		var action := "Tap to select enemy" if hud.touch else "Tab    ·    Select enemy"
		hud._text(next, action, 16, hud.GOLD)
		return
	var x := r.position.x
	var y := r.position.y
	hud._box(r, hud.GOLD if hud.pursue.is_hovered() else Color("da8055"))
	if hud.sheet.size.x > 860:
		hud._scrolls(r.merge(next), 42)
	hud._text(
		Rect2(next.position + Vector2(0, 4), Vector2(next.size.x, 37)),
		"›" if hud.touch else "TAB",
		23 if hud.touch else 16,
		hud.GOLD
	)
	hud._text(Rect2(next.position + Vector2(0, 39), Vector2(next.size.x, 28)), "Next", 15, hud.LIGHT)
	preload("res://quarry_portrait.gd").draw(hud, r.position, foe)
	var detected := spotting(hud)
	var title: String = foe.name
	var pt := _name_size(hud, title, 190., 18)
	hud._text(Rect2(x + 65, y + 2, 193, 27), title, pt, hud.GOLD if detected else Color("ffd2ad"))
	var bar := Rect2(x + 66, y + 30, 191, 18)
	hud._bar(bar, foe.hp, foe.max_hp, Color("ac303b"))
	var health := "%d / %d" % [foe.hp, foe.max_hp]
	var training := preload("res://quarry_portrait.gd").training_hint(hud.info, foe)
	if training:
		health += "  ·  " + training
	hud._text(bar, health, _name_size(hud, health, bar.size.x - 4., 14), Color.WHITE)
	var aim: Dictionary = hud.info.get("focus", {})
	_range_row(hud, Rect2(x + 64, y + 50, 195, 25), aim)
	var alert := Rect2(x + 24, y + 84, 296, 27)
	var cue := _ally_cue(hud)
	if cue:
		var badge := Rect2(x + 24, y + 114, 296, 27)
		var accent := Color("93edc6") if hud.info.get("ally_answered", false) else Color("ffdc87")
		hud.overlay_areas.append(badge)
		hud._box(badge, accent, Color("10262af5"), 4)
		hud._text(badge, cue, 15, accent)
	elif _show_credit(hud):
		var quest: Dictionary = aim.quest
		var credit := Rect2(x + 24, y + 114, 296, 27)
		hud._box(credit, hud.BRASS, Color("181711ef"), 4)
		hud._text(Rect2(credit.position, Vector2(25, 27)), "!", 18, hud.GOLD)
		if aim.get("trial_contact") and not hud.info.get("combat"):
			hud._text(Rect2(x + 50, y + 114, 264, 27), "Winning rules out the trial", 16, hud.GOLD)
		else:
			hud._text(Rect2(x + 50, y + 114, 210, 27), quest.name, 15, hud.LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
			hud._text(Rect2(x + 260, y + 114, 58, 27), "%d/%d" % [quest.count, quest.goal], 16, hud.GOLD)
	if foe.cast:
		hud._cast(alert, foe, Color("d76224"))
	elif foe.get("stun_left", 0.) > hud.age:
		var left: float = foe.stun_left - hud.age
		hud._box(alert, Color("bca6ff"), Color("291f48f5"), 4)
		var hint: String = foe.get("drill_hint", "")
		var timer: String = hud.BAR.countdown(left)
		var line := "%s  ·  Stun %ss" % [hint, timer] if hint else "Stunned  ·  %s s" % timer
		hud._text(alert, line, _name_size(hud, line, alert.size.x - 12., 16), Color("efe6ff"))
	elif foe.get("drill_hint"):
		var instruction: String = foe.drill_hint
		hud._box(alert, Color("93edc6"), Color("10262af5"), 4)
		hud._text(alert, instruction, _name_size(hud, instruction, alert.size.x - 12., 16), Color("93edc6"))
	elif aim and (not hud.info.get("combat", false) or (aim.get("camp_cue") and not aim.get("pursued"))):
		var count := int(foe.get("assist_count", 0))
		var accent: Color = Color("ffd494") if count > 0 else hud.LIGHT
		hud._box(alert, Color("d49c4d") if count > 0 else hud.BRASS, Color("291921ed"), 4)
		var warning := preview(aim, count)
		var font_size := 15
		while font_size > 11 and hud.font.get_string_size(warning, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size).x > 284:
			font_size -= 1
		hud._text(alert, warning, font_size, accent)
	elif aim.get("pursued", ""):
		for member in hud.info.party:
			if member.id == aim.pursued:
				var rival := threat_warning(aim, hud.info.party)
				var successor := after_guard(aim, hud.info.party, hud.age)
				var edge := Color("ffb84a") if rival or successor else Color("cf8055")
				hud._box(alert, edge, Color("291921ed"), 4)
				var line := "%s  ·  Targeting %s" % [attack_style(aim), member.name]
				if detected and hud.info.party.size() == 1:
					line = "%s  ·  Spotted you!" % attack_style(aim)
				if aim.get("camp_cue"):
					line = aim.camp_cue
				if rival:
					var kind := "Ranged" if aim.get("shot_reach", 0.) > 0. else "Melee"
					line = "%s on %s  ·  %s" % [kind, member.name, rival]
					if hud.font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, 12).x > 284:
						line = "Target: %s  ·  %s" % [str(member.name).left(8), rival]
					var width := (alert.size.x - 10) * float(aim.threat_pct) / 100.
					hud.canvas.draw_rect(Rect2(alert.position + Vector2(5, 24), Vector2(width, 2)), edge)
				if successor:
					line = "%s now  ·  %s after Guard (%ss)" % [member.name, successor, hud.BAR.countdown(aim.guard_left - hud.age)]
				var size := 15
				while size > 11 and hud.font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x > 284:
					size -= 1
				hud._text(alert, line, size, hud.GOLD if detected and not rival else Color("ffe7c5"))
				break


static func condition(hud, m: Dictionary, x: float, y: float, accent: Color) -> void:
	var rect := Rect2(x + 150, y + 1, 90, 23)
	if hud.danger == 2 or m.get("impact", 0.) <= hud.age:
		# Incoming strikes take precedence. Keep the health tint while the
		# dodge countdown temporarily occupies this corner.
		if m.get("wound", 0.0) > 0.0:
			var left := maxi(1, ceili(float(m.wound) - hud.age))
			hud._text(rect, "Heal -%d%%  %ds" % [m.heal_loss, left], 13, Color("ffad99"), HORIZONTAL_ALIGNMENT_RIGHT)
			return
		var status: String = m.status if m.status else m.role
		hud._text(rect, status, 14, accent, HORIZONTAL_ALIGNMENT_RIGHT)
		return
	var light := Color("fff2a9")
	var left := maxf(0, float(m.impact) - hud.age)
	# The server predicts coverage for this specific hero and strike.
	# Guard reduces damage, so leave the move prompt and timer in place.
	var lethal: bool = m.get("impact_lethal", false)
	var chain: bool = m.get("chain_lethal", false)
	var guarded: bool = m.get("impact_guarded", false) and not lethal and not chain
	var label := "Guard %ss" if guarded else "!  %s s"
	if lethal or chain:
		light = Color.WHITE
		label = "Combo %ss" if chain else "Lethal %ss"
	hud._box(rect, light, Color("155266") if guarded else Color("812112"), 3)
	hud._text(rect, label % hud.BAR.countdown(left), 14 if guarded or lethal or chain else 16, light)
	if hud.danger == 1:
		var card := Rect2(x, y, 248, 64)
		hud.sheet.draw_rect(card.grow(2), light, false, 3.0)
		var flag := Rect2(x + 5, y + 17, 54, 30)
		hud._box(flag, Color.WHITE, Color("812112"))
		hud._text(flag, "MOVE", 15, Color.WHITE)


# Leave the centre of a fight clear. In landscape a second reward panel
# occupies the lower left, while portrait stacks the action buttons below.
static func approach_hint(info: Dictionary, skills: Array, message: String, touch: bool) -> String:
	var aim: Dictionary = info.get("focus", {})
	if aim.is_empty() or not message:
		return ""
	for skill in skills:
		if not skill.get("approach") or skill.reason != message:
			continue
		var owner := int(skill.owner)
		if owner != int(info.leader):
			return "Tap their portrait to take control" if touch else "F%d  ·  Take control" % (owner + 1)
		if aim.closing:
			return "Approaching target"
		if not needs_approach(aim) or skill.range < aim.reach:
			return "Find a clear line of sight" if not aim.clear else "Move closer to use " + str(skill.name)
		return "Tap the target portrait to approach" if touch else "Enter  ·  Approach target"
	return ""


static func incoming_cast(hud) -> Dictionary:
	var other: Dictionary = hud.info.get("incoming", {})
	if other.get("remaining", 0.) > hud.age:
		return other
	var secondary: Dictionary = hud.info.get("secondary_cast", {})
	if secondary.get("exposed_slots", 0) and hud.foe.get("remaining", 0.) <= hud.age and secondary.get("remaining", 0.) > hud.age:
		return secondary
	return {}


static func selectable_cast(hud) -> Dictionary:
	var other := incoming_cast(hud)
	if other:
		return other
	var secondary: Dictionary = hud.info.get("secondary_cast", {})
	return secondary if secondary.get("remaining", 0.) > hud.age else {}


static func left_circle(previous: Dictionary, current: Dictionary, leader: int, cleared: bool) -> bool:
	if current.get("radius", 0.) <= 0. or current.get("remaining", 0.) <= 0.:
		return false
	if current.remaining > previous.get("remaining", 0.) or not current.get("cast", ""):
		return false
	for key in ["id", "cast", "aoe_x", "aoe_z", "radius", "follow_up"]:
		if previous.get(key) != current.get(key):
			return false
	var slot := 1 << leader
	if current.get("impact_slots", 0) or current.get("exposed_slots", 0):
		return false
	return cleared or (int(previous.get("impact_slots", 0)) & slot) != 0


static func covered_strike(foe: Dictionary, age: float) -> bool:
	return (
		foe.get("remaining", 0.) > age
		and foe.get("impact_slots", 0) != 0
		and foe.get("exposed_slots", 0) == 0
	)


static func clear_instruction(foe: Dictionary, warning: String, enemies: Array = [], age := 0.) -> String:
	if foe.get("opening_clear") and warning:
		return warning
	var circles := 0
	for enemy in enemies:
		if enemy.get("remaining", 0.) <= age or enemy.get("radius", 0.) <= 0. or not enemy.get("cast", ""):
			continue
		if enemy.get("impact_slots", 0) or enemy.get("exposed_slots", 0) or enemy.get("pulse_risk", false):
			return "Outside the circle"
		circles += 1
	if circles == 2:
		return "Outside both circles"
	return "Outside the circle"


static func leader_circles(info: Dictionary, age: float) -> int:
	var slot := 1 << int(info.leader)
	var count := 0
	for enemy in info.get("enemies", []):
		if (int(enemy.get("impact_slots", 0)) & slot) and enemy.get("remaining", 0.) > age:
			count += 1
	return count


static func _escape_prompt(info: Dictionary, danger: Dictionary) -> String:
	var ring := danger
	if not ring.has("radius") and danger.has("id"):
		for enemy in info.get("enemies", []):
			if enemy.id == danger.id and enemy.get("cast") == danger.get("cast"):
				ring = enemy
				break
	if ring.get("radius", 0.) <= 0. or not ring.has("aoe_x") or not ring.has("aoe_z"):
		return "Leave the circle"
	var hero: Dictionary = info.party[int(info.leader)]
	var offset := Vector2(hero.x - ring.aoe_x, hero.z - ring.aoe_z)
	var gap := float(ring.radius) - offset.length()
	if gap < .1:
		return "Step past the edge"
	return "Move out  ·  %.1f m to edge" % (ceilf(gap * 10.) / 10.)


static func _unique_name(party: Array, slot: int) -> String:
	var name: String = party[slot].name
	for i in party.size():
		if i != slot and name.nocasecmp_to(party[i].name) == 0:
			return ""
	return name


static func lethal_combo(hud, compact := false) -> String:
	var danger := incoming_cast(hud)
	if not danger:
		danger = hud.foe
	var slots := int(danger.get("exposed_slots", 0))
	if slots <= 0 or danger.get("remaining", 0.) <= hud.age:
		return ""
	var totals := PackedStringArray()
	var party: Array = hud.info.party
	for i in party.size():
		if not (slots & (1 << i)):
			continue
		var member: Dictionary = party[i]
		if not member.get("chain_lethal", false) or member.get("impact", 0.) <= hud.age:
			continue
		if (slots & (slots - 1)) == 0:
			return "Lethal combo  ·  %d damage" % int(member.impact_total)
		var label := "" if compact else _unique_name(party, i)
		if label.is_empty():
			label = ("#%d" if hud.touch else "F%d") % (i + 1)
		totals.append("%s −%d" % [label, member.impact_total])
	return "" if totals.is_empty() else "Lethal  ·  " + "   ".join(totals)


static func _counter_action(hud, slots: int) -> String:
	for i in hud.skills.size():
		var skill: Dictionary = hud.skills[i]
		if not skill.get("counter", false):
			continue
		if skill.id == "guard" and not skill.get("aoe", false) and (slots & (slots - 1)) != 0:
			break
		var key := "Tap" if hud.touch else "[%s]" % hud.action_keys[i]
		return "%s %s" % [key, skill.name]
	return ""


static func impact_prompt(hud) -> String:
	var other := incoming_cast(hud)
	var danger: Dictionary = other if other else hud.foe
	var exposed: String = danger.get("exposed", "")
	if exposed.is_empty() or danger.get("remaining", 0.) <= hud.age:
		return ""
	var slots := int(danger.get("exposed_slots", 0))
	if slots == 0:
		return ""
	var party: Array = hud.info.party
	if party.size() > 1 and slots == (1 << party.size()) - 1:
		exposed = "Everyone"
	var threatened := (slots & (1 << int(hud.info.leader))) != 0
	if threatened:
		var hero: Dictionary = party[int(hud.info.leader)]
		var guarded: bool = hero.get("impact_guarded", false) and not hero.get("impact_lethal") and not hero.get("chain_lethal")
		if hero.get("impact", 0.) > hud.age and not guarded and not hero.has("dodge_exit"):
			var targets := int(hud.foe.get("exposed_slots", 0))
			if hud.foe.get("remaining", 0.) > hud.age and (targets & (1 << int(hud.info.leader))):
				var action := _counter_action(hud, targets)
				if action:
					return "%s  •  %s" % [exposed, action]
			return "%s  •  No clear route" % exposed
		var circles := leader_circles(hud.info, hud.age)
		if circles > 1:
			var prompt := "Clear both circles" if circles == 2 else "Clear all circles"
			if hero.has("dodge_exit") and hero.get("impact", 0.) > hud.age:
				var exit: Dictionary = hero.dodge_exit
				var distance := Vector2(exit.x - hero.x, exit.z - hero.z).length()
				prompt += "  ·  %.1f m" % distance
			elif hud.foe.get("remaining", 0.) > hud.age and (int(hud.foe.get("exposed_slots", 0)) & (1 << int(hud.info.leader))):
				var counter := _counter_action(hud, int(hud.foe.exposed_slots))
				if counter:
					return "%s  •  Move clear" % counter
			return "%s  •  %s" % [exposed, prompt]
	var response := _escape_prompt(hud.info, danger) if threatened else "Leave the circle"
	if not threatened:
		var priority := -1
		var deadline := INF
		for i in party.size():
			if not (slots & (1 << i)):
				continue
			var member: Dictionary = party[i]
			var impact := float(member.get("impact", 0.))
			var fatal: bool = member.get("impact_lethal", false) or member.get("chain_lethal", false)
			if priority < 0:
				priority = i
			if fatal and impact > hud.age and impact < deadline:
				priority = i
				deadline = impact
		if priority >= 0:
			var switch_key := "Tap portrait %d" % (priority + 1) if hud.touch else "F%d" % (priority + 1)
			response = "%s to take control" % switch_key
			if slots & (slots - 1):
				var name := _unique_name(party, priority)
				if name:
					response = "Tap %s’s portrait" % name if hud.touch else "%s to control %s" % [switch_key, name]
	if other:
		return "%s  •  %s" % [exposed, response]
	var counter := _counter_action(hud, slots)
	if counter:
		if not threatened:
			return "Protect %s  •  %s" % [exposed, counter]
		response = "%s  or move clear" % counter
	return "%s  •  %s" % [exposed, response]


static func story_caption(info: Dictionary, text: String, pile_id: String) -> Dictionary:
	if info.get("combat") or info.get("hide_objective"):
		return {}
	var story: Dictionary = info.get("story", {})
	if not story.get("notes"):
		return {}
	var clue: String = story.notes.back().text
	if not clue or clue.contains("\n"):
		return {}
	if text == clue and story.get("name"):
		return {"title": story.name, "clue": clue}
	var award := text.trim_suffix(" • " + clue)
	if award != text and award.ends_with(" mastery") and award.contains(" • +"):
		var points := award.get_slice(" • +", 1).trim_suffix(" mastery")
		if points.is_valid_int():
			return {"title": award, "clue": clue}
	var ending := "  •  " + clue
	if not text.ends_with(ending):
		return {}
	var title := text.trim_suffix(ending)
	if not title.contains(" defeated • "):
		return {}
	if pile_id:
		for pile in info.get("loot", []):
			if pile.id == pile_id and title.begins_with(pile.name + " defeated • "):
				title = title.trim_suffix(" • Loot the body")
				break
	return {"title": title, "clue": clue}


static func clear_warning(rect: Rect2, width: float, obstacles: Array[Rect2], span: float) -> Rect2:
	var occupied := Rect2(rect.get_center().x - span * .5, rect.position.y, span, rect.size.y)
	if obstacles.all(func(area): return not occupied.intersects(area)):
		return rect
	for at: Vector2 in [Vector2(width - 266. - span, rect.position.y), Vector2(320., rect.position.y), Vector2(width - 16. - span, 254.)]:
		if at.x < 320. or (at.y < 250. and at.x + span > width - 266.):
			continue
		var candidate := Rect2(at, occupied.size)
		if obstacles.all(func(area): return not candidate.intersects(area)):
			rect.position += at - occupied.position
			break
	return rect


static func draw_notice(hud, warning: String = "") -> void:
	var size: Vector2 = hud.sheet.size
	size.y -= hud.bar_offset
	var bottom := size.y - 162.
	var width := minf(630., size.x - 52.)
	# Reserve the strip below the target card for instructions. A foe
	# approaching from the foreground otherwise disappears behind them.
	var above: bool = size.x >= 940 and size.y >= 535
	var inset := 0.
	var beside_stick: bool = (
		not above and size.y > size.x * 1.25 and hud.info.get("combat", false)
		and hud.options.is_empty() and not (hud.loot_button and hud.loot_button.visible)
	)
	var zoom := _phone_scale(hud) if hud.info.get("combat") else 1.
	var pt := roundi(16. * minf(zoom, 1.5))
	var row_height := pt + 5
	var under_target: bool = beside_stick and hud.pursue.visible and hud.target.visible and (
		zoom == 1. or not hud.journal_button.visible
	) and (
		warning or selectable_cast(hud) or hud.foe.get("remaining", 0.) > hud.age
	)
	if under_target:
		width = 316. * zoom
	elif beside_stick:
		if hud.joystick.visible:
			inset = hud.joystick.get_rect().end.x + 6.
			width = minf(width, size.x - inset - 52.)
		bottom = size.y - 172.
	elif above:
		width = minf(width, size.x - 634.)
	elif size.x < 940:
		bottom -= 128 + hud.prompt_height
	elif hud.showing_reward() and not hud.touch:
		width = minf(width, size.x - 710.)
	if not above and not hud.info.get("combat") and hud.steps.visible and hud.steps.recruit_id:
		var guide: Rect2 = hud.steps.get_rect()
		if bottom > guide.position.y and bottom - 75. < guide.end.y:
			inset = guide.end.x + 6.
			width = minf(width, size.x - inset - 52.)
	var font: Font = hud.font
	var prompt := impact_prompt(hud)
	var text: String = warning if prompt or warning else hud.toast
	var priority_warning: bool = not warning.is_empty() and hud.foe.get("priority_warning", false) and hud.foe.get("remaining", 0.) > hud.age
	var other := incoming_cast(hud)
	if other:
		text = "%s  ·  %ss" % [other.cast, hud.BAR.countdown(other.remaining - hud.age)]
	elif prompt and not priority_warning and hud.foe.get("rebound_target", ""):
		text = "If hit, Aftershock targets %s" % hud.foe.rebound_target
	var clear: bool = (
		(hud.cleared_circle or hud.foe.get("opening_clear", false))
		and not other and not prompt and hud.foe.get("remaining", 0.) > hud.age
	)
	if not other and hud.foe.get("drill_hint") and hud.foe.get("remaining", 0.) > hud.age:
		prompt = hud.foe.drill_hint
		text = ""
	elif not other and not prompt and covered_strike(hud.foe, hud.age):
		prompt = "Guarded  ·  Damage reduced"
		if not priority_warning:
			for skill in hud.skills:
				if skill.get("id") == "interrupt" and skill.get("learned", false):
					prompt = "Guarded  ·  Save %s" % skill.name
					break
			text = "Move clear to avoid damage"
	elif clear:
		prompt = clear_instruction(hud.foe, warning, hud.info.get("enemies", []), hud.age)
		text = "" if prompt == warning else warning
	var lines := PackedStringArray()
	var widest := 0.
	var caption := {}
	if not warning and not other and not prompt and not hud.approach_id and text:
		var pile: String = hud.loot_button.get_meta("pile", "") if hud.loot_button and hud.loot_button.visible else ""
		caption = story_caption(hud.info, text, pile)
		if caption and font.get_string_size(caption.title, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width:
			if caption.title.ends_with(" mastery"):
				caption.title = caption.title.get_slice(" • ", 1)
			else:
				caption = {}
		if caption:
			text = caption.clue
			lines.append(caption.title)
			widest = font.get_string_size(caption.title, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x
	while prompt and lines.size() < 3:
		var parts: PackedStringArray = hud._lines(prompt, width, pt)
		lines.append(parts[0])
		widest = maxf(widest, font.get_string_size(parts[0], HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x)
		prompt = parts[1]
	var action_rows := 0 if caption else lines.size()
	var limit := 5 if caption or priority_warning else 3
	while text and lines.size() < limit:
		var pair: PackedStringArray = hud._lines(text, width, pt)
		if action_rows > 0 and lines.size() == limit - 1 and pair[1]:
			lines.resize(action_rows)
			break
		var line := pair[0] if lines.size() < limit - 1 else text
		widest = maxf(widest, font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x)
		lines.append(line)
		text = pair[1]
	var combo := lethal_combo(hud) if action_rows else ""
	if combo:
		var span := font.get_string_size(combo, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x
		if span > width:
			combo = lethal_combo(hud, true)
			span = font.get_string_size(combo, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x
		if span <= width:
			lines.insert(action_rows, combo)
			widest = maxf(widest, span)
	var hint := "" if warning or action_rows else approach_hint(hud.info, hud.skills, hud.toast, hud.touch)
	if not warning and not action_rows and hud.approach_id:
		hint = hud.approach_hint()
	if hint and lines.size() < 3:
		widest = maxf(widest, font.get_string_size(hint, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x)
		lines.append(hint)
	if other:
		var select := "Select  ·  %s" % other.source
		widest = maxf(widest, font.get_string_size(select, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x)
		lines.append(select)
	var extent := Vector2(minf(width, ceilf(widest) + 2.) + 28, 12 + row_height * lines.size())
	if caption:
		extent.y += 8.
	var secondary := selectable_cast(hud) if not other else {}
	var button_width := minf(width + 28., 326. * zoom)
	var extra := 46. if secondary else 0.
	if secondary and zoom > 1.:
		extra = 50. * zoom
	var rect := notice_rect(hud, extent + Vector2(0., extra), above, bottom, inset)
	if under_target:
		var plaque: Rect2 = hud.pursue.get_rect().merge(hud.target.get_rect())
		var top := below_target(hud)
		rect.position = Vector2(plaque.get_center().x - rect.size.x * .5, top)
	if above and (other or secondary) and not hud.warning_obstacles.is_empty():
		var span := maxf(extent.x, button_width if secondary else 0.)
		var source: String = other.id if other else secondary.id
		var held: Rect2 = hud.caster_button.get_rect()
		var same: bool = hud.caster_button.visible and hud.warning_source == source and hud.warning_view == size
		if same and (hud.caster_button.is_hovered() or hud.caster_button.button_pressed or absf(held.get_center().x - size.x * .5) > 3.):
			var center := clampf(held.get_center().x, 320. + span * .5, size.x - 16. - span * .5)
			rect.position.x = center - extent.x * .5
			if held.position.y >= 254.:
				rect.position.y = 254.
		else:
			rect = clear_warning(rect, size.x, hud.warning_obstacles, span)
		hud.warning_source = source
		hud.warning_view = size
	else:
		hud.warning_source = ""
	rect.size.y -= extra
	if secondary:
		var span := button_width
		var button := Rect2(rect.get_center().x - span * .5, rect.end.y + 3., span, extra - 3.)
		var label := "Select  ·  %s  ·  %s s" % [secondary.cast, hud.BAR.countdown(secondary.remaining - hud.age)]
		hud.overlay_areas.append(button)
		hud._place(hud.caster_button, button.position.x, button.position.y, span, button.size.y, "")
		hud.caster_button.accessibility_name = "Select %s casting %s" % [secondary.source, secondary.cast]
		var over: bool = hud.caster_button.is_hovered()
		hud._box(button, hud.GOLD if over else Color("549997"), Color("18333af5") if over else Color("0b1e24f5"), 5)
		hud._text(button.grow(-5.), label, _name_size(hud, label, span - 10., pt), Color("8aebec"))
	hud.overlay_areas.append(rect)
	if other:
		hud._place(hud.caster_button, rect.position.x, rect.position.y, rect.size.x, rect.size.y, "")
		hud.caster_button.accessibility_name = "Select " + other.source
	var hover: bool = other and hud.caster_button.is_hovered()
	hud._box(rect, hud.GOLD if hover else Color("9c7848"), Color("18333af5") if hover else Color("0b111aea"), 5)
	var row := Rect2(rect.position + Vector2(14, 6), Vector2(extent.x - 28, row_height))
	for i in lines.size():
		var color: Color = hud.LIGHT if lines[i] == hint or (action_rows and i >= action_rows) else hud.GOLD
		if caption and i > 0:
			color = hud.LIGHT
			if i == 1:
				var divider := row.position + Vector2(0., 4.)
				hud.canvas.draw_line(divider, divider + Vector2(row.size.x, 0.), hud.BRASS)
				row.position.y += 8.
		if (clear and not hud.foe.get("pulse_risk") and i < action_rows) or (other and i == lines.size() - 1):
			color = Color("8aebec")
		if combo and lines[i] == combo:
			color = Color("ffad99")
		hud._text(row, lines[i], pt, color)
		row.position.y += row_height


static func below_target(hud) -> float:
	if not hud.target.visible:
		return 14.
	var bottom: float = hud.target.get_rect().end.y + 9.
	if not hud.foe.is_empty():
		var zoom := maxf(1., hud.target.size.y / 79.)
		bottom += 32. * zoom
		if _show_credit(hud) or _ally_cue(hud):
			bottom += 30. * zoom
	return bottom


static func notice_rect(hud, extent: Vector2, above: bool, bottom: float, inset: float) -> Rect2:
	if hud.loot_button and hud.loot_button.visible:
		bottom = minf(bottom, hud.loot_button.position.y / hud.sheet.scale.y - 10.)
	var rect := Rect2((hud.sheet.size.x + inset - extent.x) * .5, bottom - extent.y, extent.x, extent.y)
	if above:
		rect.position.y = below_target(hud)
		var guiding: bool = hud.info.get("fellow", {}).get("active", false) and not hud.info.combat and not hud.info.get("hide_objective")
		if guiding or (hud.objective_pointer.has_area() and rect.grow(4.).intersects(hud.objective_pointer)):
			rect.position.y = bottom - extent.y
	return rect
