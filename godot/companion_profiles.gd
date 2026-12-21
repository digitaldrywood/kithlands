extends RefCounted
## The server owns tactics and their validity. Changes stay local until Save.
const MODES := {"auto": "Auto", "normal": "Normal", "boss": "Boss"}
const SPENDING := {
	"ready": "When ready", "burst": "Save burst", "boss": "Boss only", "hold": "Hold"
}
const SPENDING_HINTS := {
	"ready": "Use special skills when their conditions are met",
	"burst": "Save burst for bosses. Still heal, guard and interrupt.",
	"boss": "Save all special skills for bosses, including heals",
	"hold": "Only use special skills on your command",
}
var panel
var hero := ""
var slot := ""
var draft := {}
var previous := {}
var mode := ""


static func rule_summary(role: String, plan: Dictionary, compact := false) -> String:
	var moves: Array = plan.get("moves") if plan.get("moves") != null else []
	if role in ["Healer", "Tank"]:
		if role == "Healer":
			if int(plan.heal) == 0:
				return "Heal off"
			var basic: bool = not moves.has("mend") or plan.cooldowns == "hold"
			return ("Basic %d%%" if basic else "Heal %d%%") % int(plan.heal)
		if not moves.has("guard") or plan.cooldowns == "hold":
			return "Guard off"
		if compact and plan.cooldowns == "boss":
			return "Boss only"
		return "Guard %d%%" % int(plan.heal)
	if not plan.damage:
		return "Damage off"
	return "Threat %d%%" % int(plan.threat) if plan.avoid else "No threat cap"


# Compare the two saved plans without opening either editor. Keep the
# preview independent of the unsaved draft and of direct target overrides.
func summary(role: String, plan: Dictionary) -> String:
	var rule := rule_summary(role, plan)
	var reserve := "Keep %d MP" % int(plan.mana)
	return " · ".join([rule, reserve, SPENDING[plan.cooldowns]])


func edit(owner: Node, id: String, which: String) -> void:
	if owner.game.link.pending_profile:
		return
	for member in owner.game.state.party:
		if member.hero_id != id or not member.tactic.has(which):
			continue
		panel = owner
		hero = id
		slot = which
		previous.clear()
		draft = _settings(member.tactic[slot])
		mode = member.tactic.switch
		if mode == "preset":
			mode = "auto"
		panel.refresh()
		return


func _settings(source: Dictionary) -> Dictionary:
	var settings := source.duplicate(true)
	# JSON numbers arrive as floats. Go rejects 1.0 for an integer field.
	for key in ["mana", "threat", "heal", "base"]:
		settings[key] = int(settings[key])
	if settings.get("moves") == null:
		settings.moves = []
	return settings


func _copy(source: Dictionary) -> void:
	if previous.is_empty():
		previous = draft
		draft = _settings(source)
	else:
		draft = previous
		previous = {}
	panel.refresh()


func close() -> void:
	previous.clear()
	hero = ""
	draft.clear()
	panel.refresh()


func _save() -> void:
	panel.game.link.pending_profile = {
		"hero": hero,
		"mode": "profile",
		"slot": slot,
		"switch": mode,
		"profile": draft.duplicate(true)
	}
	panel.game.link.delay = 0.
	close()


func _change(key: String, value: Variant) -> void:
	draft[key] = value
	panel.refresh()


func _switch(value: String) -> void:
	mode = value
	panel.refresh()


func _adjust(key: String, amount: int) -> void:
	_change(key, clampi(int(draft[key]) + amount, 0, 100))


func _number(key: String, label: String, bounds: Rect2) -> void:
	var x := bounds.position.x
	var y := bounds.position.y
	var width := bounds.size.x
	var step := 62 if panel.across else 45
	panel._label(
		label + "   " + str(int(draft[key])) + ("%" if key != "mana" else ""),
		Rect2(x + step, y, width - 2 * step, bounds.size.y),
		16
	)
	panel._card("−", Rect2(x, y, step, bounds.size.y), _adjust.bind(key, -5), false).disabled = draft[key] <= 0
	panel._card("+", Rect2(x + width - step, y, step, bounds.size.y), _adjust.bind(key, 5), false).disabled = (
		draft[key] >= 100
	)


func _flag(key: String, title: String, bounds: Rect2) -> void:
	panel._card(
		title + ("   On" if draft[key] else "   Off"),
		bounds,
		_change.bind(key, not draft[key]),
		draft[key]
	)


func _move(id: String, up: bool) -> void:
	var order: Array = draft.moves
	var i := order.find(id)
	if i < 0:
		order.append(id)
	elif up and i > 0:
		order.remove_at(i)
		order.insert(i - 1, id)
	elif not up:
		order.remove_at(i)
	panel.refresh()


static func heal_limits(party: Array, percent: int, width: float) -> String:
	if percent == 0:
		return "Automatic healing off in combat"
	if percent == 100:
		return "Heal any injured ally"
	var names := PackedStringArray()
	for member in party:
		names.append(str(member.name).to_lower())
	var limits := PackedStringArray()
	var compact := PackedStringArray()
	for i in party.size():
		var member: Dictionary = party[i]
		var label: String = member.name
		var slot := "#%d" % (i + 1)
		var amount := floori(float(member.max_hp) * percent / 100.)
		if names.count(names[i]) > 1:
			label = slot
		limits.append("%s %d HP" % [label, amount])
		compact.append("%s %d HP" % [slot, amount])
	var prefix := "Heal at or below   ·   "
	var text := prefix + "   ·   ".join(limits)
	if ThemeDB.fallback_font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, 16).x > width:
		return prefix + "   ·   ".join(compact)
	return text


static func tank_response(plan: Dictionary, names: Dictionary) -> String:
	var guard: int = plan.moves.find("guard")
	var stop: int = plan.moves.find("interrupt")
	var shield: String = names.get("guard", "Guard")
	var interrupt: String = names.get("interrupt", "Interrupt")
	if plan.cooldowns == "hold" or (guard < 0 and stop < 0):
		return "You handle shields and interrupts."
	if guard < 0:
		return "Use %s to stop casts. Shields are manual." % interrupt
	if stop < 0:
		return "Use %s against incoming hits. Interrupts are manual." % shield
	if guard < stop:
		return "Try %s first. Save %s if the shield keeps everyone safe." % [shield, interrupt]
	return "Try %s first, then %s if the cast still threatens the party." % [interrupt, shield]


func _priorities(member: Dictionary, y: float, width: float, names: Dictionary) -> void:
	var list: Array = draft.moves.duplicate()
	for id in member.tactic.options:
		if not list.has(id):
			list.append(id)
	panel._label(
		(
			"Skill priority   ·   Tap a skill to toggle it"
			+ (" or Up to promote" if member.tactic.options.size() > 1 else "")
		),
		Rect2(0, y, width, 35),
		16
	)
	for i in list.size():
		var id: String = list[i]
		var index: int = draft.moves.find(id)
		var title := ("%d   " % (index + 1) if index >= 0 else "Off   ") + str(names.get(id, id))
		var rect: Rect2 = panel._row(i, list.size(), y + 36, 66 if panel.across else 46)
		if index > 0:
			rect.size.x -= 61
			panel._card(
				"Up", Rect2(rect.end.x + 4, rect.position.y, 57, rect.size.y), _move.bind(id, true), false
			)
		panel._card(title, rect, _move.bind(id, false), index >= 0)


func _target() -> void:
	var modes: Array = panel.PRIORITIES.keys()
	var index := modes.find(draft.get("target", "focus"))
	_change("target", modes[(index + 1) % modes.size()])


func draw(member: Dictionary) -> void:
	var width: float = panel.column_width
	var tall: bool = panel.tall
	var target_width := 265 if tall else 310
	var target: String = panel.PRIORITIES.get(draft.get("target", "focus"), "Leader’s target")
	panel._label(
		member.name + "   ·   " + slot.capitalize(),
		Rect2(0, 0, width - target_width - 8, 49),
		24 if tall else 30
	)
	panel._card(
		("Target  " if tall else "Target   ·   ") + target + "  ›",
		Rect2(width - target_width, 1, target_width, 46),
		_target,
		false
	)
	var hint := "Auto switches between Normal and Boss during combat"
	if draft.get("target") == "protect":
		hint = "Fight enemies targeting the back line. Healer first."
	if member.tactic.get("target_override"):
		hint = "Target pinned. Choose Use profile in Party orders to unpin."
	panel._label(hint, Rect2(0, 49, width, 32), 17)
	for i in MODES.size():
		var key: String = MODES.keys()[i]
		panel._card(MODES[key], panel._row(i, 3, 86, 64 if panel.across else 46), _switch.bind(key), mode == key)
	var y := 174. if panel.across else 151.
	var row_step := 80. if panel.across else 57.
	var control_height := 66 if panel.across else 44
	var tank: bool = member.role == "Tank"
	var medic: bool = member.role == "Healer"
	_number("mana", "Keep mana", panel._row(0, 2, y, control_height))
	if tank or medic:
		_number("heal", "Heal at" if medic else "Guard at", panel._row(1, 2, y, control_height))
	else:
		_number("threat", "Threat cap", panel._row(1, 2, y, control_height))
	y += row_step
	_flag("damage", "Deal damage", panel._row(0, 2, y, control_height + 2))
	_flag("evade", "Dodge blasts", panel._row(1, 2, y, control_height + 2))
	y += row_step
	if not tank:
		_flag("avoid", "Avoid aggro", panel._row(0, 2, y, control_height + 2))
		if medic:
			_number("threat", "Threat cap", panel._row(1, 2, y, control_height))
		else:
			panel._label("Keep damage below the cap", panel._row(1, 2, y, control_height), 16)
	y += row_step if not tank else 0.
	if panel.across:
		panel.origin = Vector2(width + 20, -y)
	var names := {}
	for skill in panel.game.state.skills:
		names[skill.id] = skill.name
	var note := "Offense uses only spare mana. Healing and defense may use the reserve."
	if medic:
		note = heal_limits(panel.game.state.party, int(draft.heal), width)
		if draft.heal > 0:
			note += "\nBasic heals can use reserved mana even on Hold."
	elif tank:
		note = tank_response(draft, names)
	panel._label(note, Rect2(0, y, width, 50 if tall or tank or medic else 33), 16)
	y += 64. if tall or tank else (52. if medic else 36.)
	panel._label(SPENDING_HINTS[draft.cooldowns], Rect2(0, y, width, 29), 16)
	for i in SPENDING.size():
		var key: String = SPENDING.keys()[i]
		panel._card(
			"Ready" if tall and key == "ready" else SPENDING[key],
			panel._row(i, SPENDING.size(), y + 31, 66 if panel.across else 45),
			_change.bind("cooldowns", key),
			draft.cooldowns == key
		)
	_priorities(member, y + (142 if panel.across else (109 if tall else 85)), width, names)
	var button_height := 66 if panel.across else 50
	var bottom: float = panel.page.size.y - button_height - 2
	if panel.across:
		panel.origin = Vector2(width + 20, 0)
	var other := "boss" if slot == "normal" else "normal"
	panel._button("Cancel", panel._row(0, 3, bottom, button_height), close)
	panel._card(
		"Copy " + other.capitalize() if previous.is_empty() else "Undo copy",
		panel._row(1, 3, bottom, button_height),
		_copy.bind(member.tactic[other]),
		false
	)
	panel._card("Save " + slot.capitalize(), panel._row(2, 3, bottom, button_height), _save, true)
