extends RefCounted


static func tag(s: Dictionary, info: Dictionary) -> String:
	if s.get("learned", not s.locked):
		return "!" if s.locked else ""
	if s.owner >= info.party.size():
		return s.role
	if info.level < s.unlock_level:
		return "Lv %d" % s.unlock_level
	return "%d heroes" % s.min_party


static func source(s: Dictionary, info: Dictionary) -> String:
	if s.has("potion"):
		var stock := int(s.potion.count)
		var target := int(s.potion.recipient)
		if target >= 0 and target < info.party.size():
			return "Heals %s    ·    %d in bags" % [info.party[target].name, stock]
		return "Party supply    ·    %d in bags" % stock
	if s.owner >= 0 and s.owner < info.party.size():
		var m: Dictionary = info.party[int(s.owner)]
		return "%s    ·    %s    ·    %s" % [m.name, m.get("class_name", m.role), m.role]
	if s.get("solo_locked"):
		return "%s    ·    Party power" % s.role
	return "%s needed    ·    Choose a class in Roster" % s.role


static func thresholds(level: int, count: int) -> String:
	return "Lv %d" % level + ("   ·   %d heroes" % count if count > 1 else "")


static func status(s: Dictionary) -> String:
	if s.get("learned", not s.locked):
		if str(s.get("id", "")).begins_with("art_"):
			return s.role + "   ·   " + ("Mastered" if s.get("upgraded") else "Class skill")
		return s.role + "   ·   " + ("Signature" if s.get("upgraded") else "Learned")
	return s.role + "   ·   " + thresholds(s.unlock_level, s.get("min_party", 1))


static func boons(benefits: Array, blessings: Array = []) -> Array:
	if not blessings.is_empty():
		var entries := blessings.duplicate()
		for effect in benefits:
			if not blessings.any(func(spell): return spell.seconds > 0 and spell.name == effect.name and spell.source == effect.source):
				entries.append(effect)
		return entries
	if not benefits.is_empty():
		return benefits
	return [
		{
			"id": "rested",
			"name": "No active boons",
			"icon": "food",
			"seconds": -1,
			"source": "Preparing the party",
			"description":
			"Try a kitchen or apothecary. Serve travel meals from Bags between fights.",
		}
	]


static func _duration(e: Dictionary) -> String:
	var n := int(e.seconds)
	if n < 0:
		return "Where to start"
	if n == 0:
		return "While carried"
	if n < 60:
		return "%d s left" % n
	return "%d min %02d s left" % [floori(n / 60.0), n % 60]


static func read_boon(row: Button, e: Dictionary) -> void:
	row.accessibility_name = e.name
	row.accessibility_description = "%s. %s. %s" % [e.source, _duration(e), e.description]
	row.focus_mode = Control.FOCUS_ALL


# Skill order in the book can differ from the action bar. Only advertise
# bindings for learned actions with an actual slot in the current layout.
static func binding(skill: Dictionary, slots: Array, keys: String) -> String:
	if not skill.get("learned", true):
		return ""
	for i in mini(slots.size(), keys.length()):
		if slots[i].id == skill.id:
			return "Key %s   ·   " % keys[i]
	return ""


static func costs(s: Dictionary) -> PackedStringArray:
	var stats := PackedStringArray()
	if s.cost > 0:
		stats.append("%d mana" % s.cost)
	if s.cooldown > 0:
		stats.append("%.1fs cooldown" % s.cooldown)
	if s.duration > 0:
		stats.append("%.1fs cast" % s.duration)
	if s.get("range", 0) > 0:
		stats.append("%s m" % String.num(s.range, 2))
	return stats


static func detail(s: Dictionary, info: Dictionary, lines: PackedStringArray) -> void:
	if s.has("seconds") and s.has("source"):
		if not s.get("command"):
			lines.append("[color=#f3ce87]" + s.source + "[/color]")
		lines.append(s.description)
		return
	lines.append("[color=#f3ce87]" + source(s, info) + "[/color]")
	var stats := costs(s)
	if s.get("aoe"):
		stats.append("Area")
	if stats:
		lines.append("[color=#93d8ff]" + "  ·  ".join(stats) + "[/color]")
	if s.get("reason"):
		lines.append("[color=#ffc1a3]" + s.reason + "[/color]")
	elif s.get("learned", false) and not s.locked:
		lines.append("[color=#9ce0b9]Ready[/color]")
	lines.append("\n" + s.description)
	if s.get("follow_through"):
		lines.append("\n[color=#eec894]" + s.follow_through + "[/color]")
	if s.get("link"):
		lines.append("\n[color=#83ebd5]" + s.link + "[/color]")
	if s.get("next_rank"):
		lines.append("[color=#8ce1ca]" + s.next_rank + "[/color]")
	if s.get("basic") and s.get("upgrade_name"):
		lines.append(
			(
				"[color=#f3ce87]Signature   ·   %s   ·   %s[/color]\n%s"
				% [
					s.upgrade_name,
					thresholds(s.upgrade_level, s.upgrade_party),
					s.upgrade_description
				]
			)
		)


static func heritage(hero: Dictionary, lines: PackedStringArray) -> void:
	if hero.get("passive"):
		lines.append(
			(
				"[color=#a5e3b4]Passive   ·   %s[/color]    %s"
				% [hero.passive.name, hero.passive.description]
			)
		)
	if hero.get("armor_type"):
		lines.append("[color=#f3ce87]Armor[/color]    Up to " + hero.armor_type)
	if hero.get("lineage_skill"):
		lines.append(
			(
				"[color=#f3ce87]%s[/color]    Unlocks at level %d"
				% [hero.lineage_skill, hero.lineage_level]
			)
		)


static func training_gains(old: Dictionary, data: Dictionary, touch: bool) -> Array[String]:
	var lines: Array[String] = []
	if data.has("world") or not old.get("roster") or not data.get("roster"):
		return lines
	var previous := {}
	for hero in old.roster:
		if hero.get("talents"):
			previous[hero.id] = hero.talents
	for hero in data.roster:
		if not hero.get("talents") or not previous.has(hero.id):
			continue
		var before: Dictionary = previous[hero.id]
		var now: Dictionary = hero.talents
		var key := "" if touch else " [N]"
		var arrived: bool = before.get("training_hint", "") != "" and now.get("at_camp", false) and not now.spent and now.available > 0
		if arrived:
			lines.append("%s · Train your first talent%s" % [hero.name, key])
		if now.xp <= before.xp:
			continue
		var points := int(now.available + now.spent - before.available - before.spent)
		if points > 0 and not arrived:
			lines.append("%s · +%d talent %s%s" % [hero.name, points, "point" if points == 1 else "points", key])
		if now.technique_rank > before.technique_rank:
			lines.append("%s · Technique rank %d%s" % [hero.name, now.technique_rank, key])
	return lines


static func owner_id(state: Dictionary, skill: Dictionary) -> String:
	var slot := int(skill.get("owner", -1))
	if slot < 0 or slot >= state.get("party", []).size():
		return ""
	return state.party[slot].get("hero_id", "")


static func gains(old: Dictionary, data: Dictionary) -> Array[int]:
	var gained: Array[int] = []
	if data.has("world") or old.get("story", {}).get("id", "") != data.get("story", {}).get("id", ""):
		return gained
	for i in mini(old.skills.size(), data.skills.size()):
		var before: Dictionary = old.skills[i]
		var s: Dictionary = data.skills[i]
		if owner_id(old, before) != owner_id(data, s):
			continue
		if (
			(s.get("learned") and not before.get("learned"))
			or (s.get("upgraded") and not before.get("upgraded"))
			or (s.get("follow_through") and not before.get("follow_through"))
			or (
				s.get("basic")
				and data.get("level", 1) > old.get("level", 1)
				and s.name != before.name
			)
		):
			gained.append(i)
	return gained


static func sheet(
	e: Dictionary, hero: Dictionary, equipment: Callable, lines: PackedStringArray
) -> void:
	if e.get("veteran_next"):
		lines.append("Personal XP   %d / %d" % [e.get("veteran_xp", 0), e.veteran_next])
	elif e.get("level", 0) >= 10:
		lines.append("Maximum veteran level")
		_mentoring(hero, lines, false)
	lines.append("Health   %d / %d     ·     Mana   %d / %d" % [e.hp, e.max_hp, e.mana, e.max_mana])
	lines.append("Power   %d     ·     Armor   %d" % [e.get("power", 0), e.get("armor", 0)])
	if e.get("reinforcement", ""):
		lines.append("[color=#8de0b2]Includes " + str(e.reinforcement) + "[/color]")
	var starter := {
		"main_hand": e.get("starter_weapon", e.get("starter_prop", "Starting kit")),
		"body": e.get("starter_armor", "Starting kit"),
		"charm": "Empty",
	}
	for slot in ["main_hand", "body", "charm"]:
		var item: Dictionary = equipment.call(e.role, slot)
		var gear: String = item.get("name", starter[slot])
		lines.append("[color=#f3ce87]%s[/color]   %s" % [slot.capitalize(), gear])
	heritage(hero, lines)


static func subtitle(e: Dictionary, level: int, category: int) -> String:
	if category == 4:
		if e.get("command"):
			return e.source + "  ·  " + (_duration(e) if e.seconds > 0 else ("Locked" if e.get("reason") else "Ready"))
		return _duration(e)
	if category == 3:
		return "Active" if e.active else e.caption
	if category == 1:
		return status(e)
	return "%s    ·    %s    ·    Lv %d" % [e.role, e.get("class_name", ""), e.get("level", level)]


static func mastery(e: Dictionary, rank: int, lines: PackedStringArray) -> void:
	var progress := "Rank %d    ·    %d" % [rank, e.get("mastery_xp", 0)]
	if e.get("mastery_next", 0) > 0:
		progress += " / %d" % e.mastery_next
	progress += " XP"
	lines.append("[color=#f3ce87]" + progress + "[/color]")
	if e.get("mastery", ""):
		lines.append("[color=#8de0b2]%s    %s[/color]" % [str(e.mastery).capitalize(), e.bonus])
	_mentoring(e, lines, true)
	var trade: String = e.get("profession", "")
	lines.append("Earn mastery in the active party through adventures and " + trade + ".")
	lines.append("[color=#f3ce87]Valor[/color]    Gain power and armor each rank.")
	lines.append(
		(
			"[color=#f3ce87]Guild[/color]    Earn extra "
			+ trade
			+ " XP and improve results from rank 2."
		)
	)


static func _mentoring(e: Dictionary, lines: PackedStringArray, progress: bool) -> void:
	var m: Dictionary = e.get("mentoring", {})
	if m.is_empty():
		return
	if progress:
		var xp := "Lv %d    ·    %d personal XP" % [m.level, m.xp]
		if m.get("next"):
			xp = "Lv %d    ·    %d / %d personal XP" % [m.level, m.xp, m.next]
		lines.append("[color=#93d8ff]" + xp + "[/color]")
	var hint := "A Lv %d hero in your party can mentor reserves up to Lv %d." % [m.cap, m.ceiling]
	if not e.get("active") and m.level >= m.ceiling:
		if m.level == m.cap:
			hint = "Join the party to mentor reserves."
		else:
			hint = "Join the party to train beyond the mentoring limit."
	elif m.sharing:
		hint = "Reserves earn %d%% of a mentor’s excess XP up to Lv %d." % [m.percent, m.ceiling]
	lines.append("[color=#a5e3b4]" + hint + "[/color]")


static func link_left(skill: Dictionary, age: float) -> float:
	return maxf(0., float(skill.get("link_by", skill.get("link_time", 0.))) - age)


# An active follow-through can borrow half an empty slot on either side.
# Bound it by the adjacent live labels and keep a gap between their borders.
static func badge_rect(hud, r: Rect2, width: float) -> Rect2:
	var left := maxf(4., r.position.x - r.size.x * .5)
	var right := minf(hud.sheet.size.x - 4., r.end.x + r.size.x * .5)
	for i in mini(hud.skills.size(), hud.hotkeys.size()):
		if not hud.hotkeys[i].visible or link_left(hud.skills[i], hud.age) <= 0.:
			continue
		var other: Rect2 = hud.hotkeys[i].get_rect()
		if other.end.x < r.position.x:
			left = maxf(left, (r.position.x + other.end.x) * .5 + 1.)
		elif other.position.x > r.end.x:
			right = minf(right, (r.end.x + other.position.x) * .5 - 1.)
	width = minf(maxf(width, r.size.x), right - left)
	var x := clampf(r.get_center().x - width * .5, left, right - width)
	return Rect2(roundf(x), r.position.y - 26, floorf(width), 23)


static func link_badge(hud, r: Rect2, skill: Dictionary, seconds: String) -> void:
	var active := skill.has("link_by")
	var light := Color("83ebd5") if active else Color("bcd5ff")
	if active:
		hud.canvas.draw_rect(r.grow(1), light, false, 2.0)
	var pt := 13
	var label: String = skill.link_name
	var width: float = hud.font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x
	var callout := badge_rect(hud, r, width + 49.)
	var clock := Rect2(callout.end.x - 37, callout.position.y, 36, callout.size.y)
	var title := Rect2(callout.position, Vector2(callout.size.x - 38, callout.size.y))
	while pt > 11 and width + 4. > title.size.x:
		pt -= 1
		width = hud.font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x
	hud._box(callout, light, Color("0a1a25fa"), 4)
	if width + 4. <= title.size.x:
		hud._text(title, label, pt, light)
		var start := clock.position + Vector2(0, 5)
		hud.canvas.draw_line(start, start + Vector2(0, 13), light.darkened(.45), 1.)
	else:
		clock = callout
	hud._text(clock, seconds, 13, Color.WHITE)


static func approach(hud, r: Rect2, label: String) -> void:
	var amber := Color("ffba87")
	var plate := Rect2(r.position.x, r.end.y - 21, r.size.x, 21)
	hud._box(plate, amber, Color("341b19"), 3)
	if label != "Blocked":
		# Our HUD face has no arrow glyph. Keep the cue legible on WebGL.
		var tip := Vector2(plate.position.x + 10., plate.get_center().y - 5.).round()
		hud.canvas.draw_line(tip, tip + Vector2.DOWN * 10., amber, 1.8, true)
		for side in [-1., 1.]:
			hud.canvas.draw_line(tip, tip + Vector2(4. * side, 4.), amber, 1.8, true)
		plate.position.x += 13.
		plate.size.x -= 13.
	hud._text(plate, label, 13, amber)
