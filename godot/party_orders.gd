extends CanvasLayer

const Folio := preload("res://folio.gd")
const Diagrams := preload("res://formation_diagrams.gd")
const ARRANGEMENT := {"wedge": "Stay close", "column": "Single file", "spread": "Fan out"}
const QUICK_ORDERS := {KEY_T: "auto", KEY_N: "normal", KEY_B: "boss"}
const PRIORITIES := {
	"focus": "Leader’s target",
	"nearest": "Nearest threat",
	"wounded": "Lowest health %",
	"caster": "Casting first",
	"protect": "Protect party"
}
const Profiles := preload("res://companion_profiles.gd")
var profiles := Profiles.new()
var game: Node
var trigger := Button.new()
var curtain := ColorRect.new()
var page := Control.new()
var pending := ""
var hint := Button.new()
var meters: Array[Dictionary] = []
var signature := ""
var selected := ""
var tall := false
var across := false
var column_width := 0.
var origin := Vector2.ZERO


func _ready() -> void:
	game = get_parent()
	layer = 83
	for control in [page, trigger, hint]:
		control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	game.shelf._button(trigger, "Party orders   ·   T", self)
	trigger.pressed.connect(toggle)
	game.hud.party_help.connect(_open_lesson)
	game.hud.steps.review_orders.connect(_open_orders)
	curtain.color = Color("050a12ed")
	add_child(curtain)
	curtain.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	curtain.hide()
	curtain.add_child(page)
	Folio.decorate(page, 16.0)
	game.shelf._button(hint, "", self)
	hint.pressed.connect(cancel)
	hint.hide()
	get_viewport().size_changed.connect(layout)
	layout()


func layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	across = game.hud.touch and get_window().size.y < 640 and screen.x > screen.y * 1.72
	tall = screen.y > screen.x or across
	column_width = 570. if tall else 880.
	page.size = Vector2(570, 936) if tall else Vector2(880, 612)
	if across:
		page.size = Vector2(1160, 484)
	page.scale = Vector2.ONE * minf(screen.x / (page.size.x + 40), screen.y / (page.size.y + 40))
	signature = ""
	page.position = (screen - page.size * page.scale) / 2
	game.shelf.place_shortcut(trigger, true)
	hint.size = Vector2(400, 44)
	hint.position = Vector2(screen.x / 2 - 200, 52)


func _process(delta: float) -> void:
	var allowed: bool = game.booted and not game.founding and not game.spirits.departed() and game.shelf.trigger.visible
	if not allowed:
		cancel()
		curtain.hide()
	trigger.visible = allowed and not curtain.visible and pending.is_empty()
	if trigger.visible and tall and not across:
		game.shelf.place_shortcut(trigger, true)
	game.hud.coach_party(delta, trigger.visible, curtain.visible)
	if curtain.visible and allowed:
		var key: String = (
			selected + str(game.state.leader) + game.state.formation + str(game.state.combat)
		)
		key += str(not game.link.pending_profile.is_empty())
		if game.state.party.size() == 1:
			key += _solo_guidance(game.state)
		for member in game.state.party:
			key += (
				member.hero_id
				+ member.priority
				+ member.tactic.get("target_override", "")
				+ str(member.has("post"))
				+ str(member.tactic.get(member.tactic.get("active", ""), {}).get("evade", false))
				+ member.tactic.label
				+ member.tactic.get("switch", "")
				+ member.tactic.get("active", "")
				+ (
					member.tactic.get("reason", "")
					if profiles.hero == "" and member.hero_id == selected
					else ""
				)
				+ str(member.hp <= 0)
				+ (str(member.max_hp) if profiles.hero else "")
			)
			if member.hero_id == selected and not profiles.hero and member.tactic.has("normal"):
				# Save returns asynchronously and may leave the active mode unchanged.
				for slot in ["normal", "boss"]:
					key += profiles.summary(member.role, member.tactic[slot]) + str(member.tactic[slot].evade)
					key += str(member.tactic[slot].get("rebuff", false))
					key += str(member.tactic[slot].get("dispel", false))
		if key != signature:
			signature = key
			refresh()
		_refresh_meters()


func _open_lesson() -> void:
	_open_orders(game.state.party[int(game.state.leader)].hero_id)


func _open_orders(id: String) -> void:
	if trigger.visible:
		selected = id
		toggle()


func toggle() -> void:
	cancel()
	profiles.hero = ""
	curtain.visible = not curtain.visible
	signature = ""


func cancel() -> void:
	pending = ""
	hint.hide()


func _button(title: String, rect: Rect2, action: Callable) -> Button:
	var b := preload("res://field_hint_button.gd").new()
	game.shelf._button(b, title, page)
	b.position = rect.position + origin
	b.size = rect.size
	b.pressed.connect(action)
	return b


func _label(title: String, rect: Rect2, pt: int) -> Label:
	var label := Label.new()
	page.add_child(label)
	label.clip_text = true
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	label.position = rect.position + origin
	label.size = rect.size
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", pt)
	label.add_theme_color_override("font_color", Color("f3d193"))
	if rect.size.y > 45 and pt <= 20:
		label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.text = title
	if pt >= 30:
		Folio.heading(label)
	return label


func _choice(b: Button, active: bool) -> void:
	if not active:
		return
	var panel: StyleBoxFlat = b.get_theme_stylebox("normal").duplicate()
	panel.bg_color = Color("164349")
	panel.border_color = Color("f6cc79")
	panel.set_border_width_all(2)
	for state in ["normal", "hover", "pressed"]:
		b.add_theme_stylebox_override(state, panel)
	b.add_theme_color_override("font_color", Color("ffe7a8"))


func _card(title: String, rect: Rect2, action: Callable, active: bool) -> Button:
	var b := _button(title, rect, action)
	b.clip_text = true
	b.add_theme_font_size_override("font_size", 19 if tall else 17)
	_choice(b, active)
	return b


func _select(hero: String) -> void:
	selected = hero


func _plan(hero: String, mode: int) -> void:
	game.link.queue_tactic({"order": {"hero": hero, "mode": "plan", "plan": mode}})


func _row(index: int, count: int, y: float, height: float) -> Rect2:
	var w: float = (column_width - 10 * (count - 1)) / count
	return Rect2(index * (w + 10), y, w, height)


func _meter(face: Button, y: float, height: float, color: Color) -> ColorRect:
	var track := ColorRect.new()
	track.mouse_filter = Control.MOUSE_FILTER_IGNORE
	track.position = Vector2(10, y)
	track.size = Vector2(face.size.x - 20, height)
	track.color = Color("050e19")
	face.add_child(track)
	var fill := ColorRect.new()
	fill.mouse_filter = Control.MOUSE_FILTER_IGNORE
	fill.color = color
	fill.size = track.size
	track.add_child(fill)
	return fill


func _refresh_meters() -> void:
	for i in meters.size():
		var member: Dictionary = game.state.party[i]
		var bars := meters[i]
		var health := clampf(float(member.hp) / maxf(1, member.max_hp), 0, 1)
		bars.health.scale.x = health
		bars.health.color = Color("dc634c") if health < .35 else Color("39bf90")
		bars.mana.scale.x = clampf(float(member.mana) / maxf(1, member.max_mana), 0, 1)
		bars.face.accessibility_name = "%s, %s, %d of %d health, %d of %d mana" % [
			member.name, bars.status, member.hp, member.max_hp, member.mana, member.max_mana
		]


static func order_status(member: Dictionary, leading: bool) -> String:
	if member.hp <= 0:
		return "Down"
	if leading:
		return "Leader"
	return preload("res://party_frame.gd").profile_label(member.tactic, true)


func _face_line(face: Button, title: String, top: int, tone: Color, pt: int) -> void:
	var label := Label.new()
	face.add_child(label)
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	label.position = Vector2(58 if tall else 70, top)
	label.size = Vector2(face.size.x - label.position.x - 6, 29)
	label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	label.clip_text = true
	label.text = title
	label.add_theme_color_override("font_color", tone)
	var font := label.get_theme_font("font")
	while pt > 14 and font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > label.size.x:
		pt -= 1
	label.add_theme_font_size_override("font_size", pt)


func _roles(party: Array, leader: int) -> int:
	var pick := 0
	if not party.any(func(m): return m.hero_id == selected):
		selected = party[leader].hero_id
	for i in party.size():
		var m: Dictionary = party[i]
		var chosen: bool = m.hero_id == selected
		if chosen:
			pick = i
		var status := order_status(m, i == leader)
		var face := _card("", _row(i, party.size(), 56, 82), _select.bind(m.hero_id), chosen)
		var nameplate: String = m.name
		if not game.hud.touch and party.size() > 1:
			nameplate = "F%d  ·  %s" % [i + 1, nameplate]
		face.icon = game.shelf.HUD.portrait(m.hero_id)
		face.icon_alignment = HORIZONTAL_ALIGNMENT_LEFT
		face.add_theme_constant_override("icon_max_width", 38 if tall else 48)
		face.tooltip_text = m.name + "  ·  " + m.class_name + "\n" + status
		var tone := Color("96dfd3") if status.begins_with("Auto") else Color("cadcea")
		if m.hp <= 0:
			tone = Color("ffa283")
		elif m.tactic.get("active") == "boss" and i != leader:
			tone = Color("ffbc87")
		var dodge := "" if i == leader else Profiles.dodge_status(m, game.world.plans)
		var title_color := Color("ffe7a8") if chosen else Color("fff8e8")
		if dodge.is_empty():
			_face_line(face, nameplate, 5, title_color, 19)
			_face_line(face, status, 33, tone, 17)
		else:
			_face_line(face, nameplate, -2, title_color, 18)
			_face_line(face, status, 18, tone, 16)
			_face_line(face, dodge, 38, Color("96dfd3") if dodge == "Dodge on" else Color("ffbc87"), 15)
			face.tooltip_text += "\n" + dodge
			status += ", " + dodge
		meters.append({
			"face": face, "status": status,
			"health": _meter(face, 66, 6, Color("39bf90")),
			"mana": _meter(face, 73, 4, Color("4299eb"))
		})
	return pick


func _companion(m: Dictionary, index: int) -> void:
	var id: String = m.hero_id
	var held := m.has("post")
	var top := 173 if across else 177
	var command_height := 63 if across else 49
	_card("Take lead", _row(0, 3, top, command_height), _lead.bind(index), false)
	_card(
		"Follow" if held else "Hold here",
		_row(1, 3, top, command_height),
		_order.bind(id, "follow" if held else "hold"),
		held
	)
	_card("Set position", _row(2, 3, top, command_height), _post.bind(id, m.name), false)
	var width := column_width
	var cols := 2 if tall else 4
	var pinned: String = m.tactic.get("target_override", "")
	var source := "Pinned target" if pinned else "Profile target"
	_label(
		source + "   ·   " + ("Attack foes threatening the back line" if m.priority == "protect" else str(PRIORITIES.get(m.priority, "Leader’s target"))),
		Rect2(0, 232, width, 33),
		18
	)
	var targets := ["use_profile"] + PRIORITIES.keys()
	for j in targets.size():
		var mode: String = targets[j]
		var count := 3 if tall else targets.size()
		var second := tall and j >= 3
		var choice := _card(
			PRIORITIES.get(mode, "Use profile"),
			_row(j - 3 if second else j, count, 325 if second else 268, 49),
			_order.bind(id, mode),
			pinned == mode or (mode == "use_profile" and not pinned)
		)
		choice.add_theme_font_size_override("font_size", 16)
		if mode == "protect":
			choice.text += "\nHealer first"
			choice.add_theme_font_size_override("font_size", 15)
			choice.tooltip_text = "Fight enemies targeting your back line. Protect the healer first."
	if across:
		origin = Vector2(column_width + 20, -380)
	if m.tactic.has("normal") and m.tactic.switch != "preset":
		_quick(m, false)
		return
	var y := 388 if tall else 325
	var heading := 64 if tall else 32
	if m.tactic.has("normal"):
		_card("Enable Auto", Rect2(width - 146, y, 146, heading), _switch.bind(id, "auto"), false)
	_label("Companion skills", Rect2(0, y, width, heading), 20 if tall else 18)
	var plans: Array = game.world.plans[m.role]
	for j in plans.size():
		var height := 76 if tall else 49
		var rect := _row(j % cols, cols, y + heading + 4 + int(j / cols) * (height + 8), height)
		var b := _card("", rect, _plan.bind(id, j), j == int(m.tactic.mode))
		var enabled: bool = plans[j].evade
		var dodge := Profiles.dodge_label(enabled, held)
		var title := Rect2(rect.position + Vector2(0, 2), Vector2(rect.size.x, 36 if tall else 24))
		_label(plans[j].label, title, 21 if tall else 17)
		var lower := Rect2(rect.position + Vector2(0, 37 if tall else 25), Vector2(rect.size.x, 34 if tall else 20))
		var status := _label(dodge, lower, 19 if tall else 15)
		status.add_theme_color_override("font_color", Color("89e6c3") if enabled and not held else Color("e7ba89"))
		b.tooltip_text = plans[j].detail + "\n" + dodge
		b.accessibility_name = plans[j].label + " · " + b.tooltip_text
	var selected: Dictionary = plans[int(m.tactic.mode)]
	var detail: String = selected.detail
	if held and selected.evade:
		detail = "Choose Follow to let this companion dodge again."
	_label(detail, Rect2(0, 615 if tall else 411, width, 96 if tall else 41), 20 if tall else 17)


func _switch(id: String, mode: String) -> void:
	game.link.queue_tactic({"order": {"hero": id, "mode": "switch", "switch": mode}})


func _party_switch(mode: String) -> void:
	var id: String = game.hud.incoming_hero
	if id.is_empty():
		id = game.state.party[int(game.state.leader)].hero_id
	game.link.queue_tactic({"order": {"hero": id, "mode": "party_profiles", "switch": mode}})


func _party_profiles(party: Array) -> void:
	var y := 560 if tall else 354
	_label("Whole party   ·   Auto lets companions use skills.", Rect2(0, y, column_width, 35), 20 if tall else 18)
	var modes := ["auto", "normal", "boss"]
	for i in modes.size():
		var mode: String = modes[i]
		var chosen := party.all(func(hero): return hero.tactic.get("switch", "") == mode)
		var caption: String = ["Auto for all", "Pin Normal", "Pin Boss"][i]
		if not tall and not game.hud.touch:
			caption += "   ·   Shift+" + ["T", "N", "B"][i]
		_card(caption, _row(i, 3, y + 37, 68 if tall else 49), _party_switch.bind(mode), chosen)


func _quick(m: Dictionary, leading: bool) -> void:
	var w := column_width
	var y := 200 if leading else 328
	if tall:
		y = 185 if leading else 390
	var mode: String = m.tactic.switch
	var slots := ["preset", "auto", "normal", "boss"]
	for i in slots.size():
		var label: String = ["Presets", "Auto", "Normal", "Boss"][i]
		_card(label, _row(i, 4, y, 63 if tall else 45), _switch.bind(m.hero_id, slots[i]), mode == slots[i])
	for i in 2:
		var slot: String = ["normal", "boss"][i]
		var rect := _row(i, 2, y + 53, 45)
		if tall:
			rect = Rect2(0, y + 74 + i * 96, w, 86)
		var card := _card("", rect, profiles.edit.bind(self, m.hero_id, slot), false)
		card.disabled = not game.link.pending_profile.is_empty()
		card.tooltip_text = "Saving profile…" if card.disabled else "Edit " + slot.capitalize()
		var top := Rect2(rect.position, Vector2(rect.size.x, 23))
		var bottom := Rect2(rect.position + Vector2(0, 22), Vector2(rect.size.x, 21))
		var dodge := Profiles.dodge_label(m.tactic[slot].evade, m.has("post"))
		if tall:
			top.position.y += 4
			top.size.y = 38
			bottom.position.y = rect.position.y + 42
			bottom.size.y = 37
		var status := card.tooltip_text if card.disabled else card.tooltip_text + "   ·   " + dodge
		if not card.disabled:
			var assists := PackedStringArray()
			if m.tactic[slot].get("rebuff", false):
				assists.append("Rebuff")
			if m.get("dispels", "") and m.tactic[slot].get("dispel", false):
				assists.append("Dispel")
			if not assists.is_empty():
				status += "   ·   " + " + ".join(assists)
				status += " paused" if m.tactic[slot].cooldowns == "hold" else " on"
		card.accessibility_name = status
		_label(status, top, 23 if tall else 16)
		var detail := _label(slot.capitalize() if card.disabled else profiles.summary(m.role, m.tactic[slot]), bottom, 21 if tall else 15)
		detail.add_theme_color_override("font_color", Color("c1dcea"))
	var reason: String = m.tactic.get("reason", "")
	if tall:
		if leading:
			if across:
				origin = Vector2(column_width + 20, -445)
			var handoff := "Tap a portrait in the field to take control." if game.hud.touch else "Press F1–F%d to switch heroes." % game.state.party.size()
			_label(handoff, Rect2(0, y + 266, w, 38), 20)
			_label("Auto uses Boss for bosses and some elites.", Rect2(0, y + 304, w, 38), 20)
		else:
			if mode == "auto":
				reason = m.tactic.active.capitalize() + "   ·   " + reason
			_label(reason, Rect2(0, y + 263, w, 62), 20)
		return
	if leading:
		var swap := (
			"Tap a field portrait" if game.hud.touch else "Press F1–F%d" % game.state.party.size()
		)
		var controls := swap + " to switch mid-fight. Saved orders resume."
		if not game.hud.touch and game.state.combat:
			controls = swap + " to switch. Shift + F1–F%d to heal." % game.state.party.size()
		_label(controls, Rect2(0, y + 101, w, 25), 16)
		_label(
			"Auto uses Boss for bosses and some elites, Normal otherwise.",
			Rect2(0, y + 127, w, 25),
			16
		)
		return
	if mode == "auto":
		reason = m.tactic.active.capitalize() + "   ·   " + reason
	_label(reason, Rect2(0, y + 100, w, 23), 16)


func _solo_guidance(state: Dictionary) -> String:
	if state.get("visiting"):
		return "You’re visiting a homeland.\nChoose Back to camp in the roster to recruit allies.\nYou can bring them back for local quests."
	if state.get("contract_id") or (state.get("frontier") and state.frontier.active):
		return "Finish this mission to return to camp.\nOpen the roster there to recruit a companion."
	if state.get("story") and state.story.get("id"):
		for hero in state.get("roster", []):
			if hero.id == state.story.id and hero.get("visit_open"):
				return "You’re replaying a story.\nChoose Leave story in the roster to return to camp.\nUse Homelands to visit with your party."
		return "Finish this hero’s story to open their homeland to your party.\nAt camp, choose another hero’s story to recruit them."
	if not state.get("can_swap"):
		return "Visit camp or an inn to recruit companions.\nChoose a hero in the roster and finish their story."
	for hero in state.get("roster", []):
		if hero.id != state.get("recruit_pick"):
			continue
		var role: String = hero.role
		var plan := ""
		for option in hero.get("classes", []):
			if option.id == state.get("recruit_class"):
				role = option.role
				plan = "Choose %s in Classes.\n" % option.title
				break
		var action := "Choose Join party." if hero.available else (
			"Resume the story to recruit this hero." if hero.get("checkpoint") else "Finish this hero’s story to recruit them."
		)
		return "%s   ·   %s\n%s%s" % [hero.name, role, plan, action]
	return "Choose a hero from the roster to fill an open role.\nComplete their story or bring someone out of reserve."


func _solo_portrait(member: Dictionary) -> void:
	var guidance := _label(_solo_guidance(game.state), Rect2(12, 182, column_width - 24, 184), 20)
	guidance.add_theme_font_size_override("font_size", 23)
	guidance.add_theme_font_override("font", Folio.small_print())
	_card("Open roster", Rect2(20, 378, column_width - 40, 78), _roster, true)
	if member.tactic.has("normal") and member.hp > 0:
		var hint_text := "Auto rebuff works while you lead. Other orders apply after handoff."
		if member.get("dispels", ""):
			hint_text = "Auto rebuff and dispel work while you lead."
		var explanation := _label(hint_text, Rect2(12, 480, column_width - 24, 98), 20)
		explanation.add_theme_font_size_override("font_size", 23)
		var saving: bool = not game.link.pending_profile.is_empty()
		for i in 2:
			var profile := "normal" if i == 0 else "boss"
			var action := profiles.edit.bind(self, member.hero_id, profile)
			var title := "Saving…" if saving else "Edit " + profile + " profile"
			_card(title, _row(i, 2, 590, 78), action, false).disabled = saving
	if not game.state.combat:
		_button("Bow", _row(0, 2, 704, 78), _greet.bind(false))
		_button("Cheer", _row(1, 2, 704, 78), _greet.bind(true))
	_button("Return", Rect2(20, 842, column_width - 40, 78), toggle)
	for control in page.get_children():
		if control is Button and not control.text.is_empty():
			control.add_theme_font_size_override("font_size", 23)
			control.add_theme_font_override("font", Folio.small_print())


func refresh() -> void:
	meters.clear()
	for child in page.get_children():
		page.remove_child(child)
		child.queue_free()
	var width := column_width
	origin = Vector2.ZERO
	var party: Array = game.state.party
	if party.is_empty():
		return
	if profiles.hero != "":
		for member in party:
			if member.hero_id == profiles.hero and member.tactic.has("normal"):
				profiles.draw(member)
				return
		profiles.hero = ""
	_label("Party orders", Rect2(0, 0, width, 52), 32)
	var index := _roles(party, int(game.state.leader))
	var m: Dictionary = party[index]
	var line: String = m.class_name + "   ·   " + m.role
	if index == int(game.state.leader) and party.size() > 1 and m.hp > 0 and m.tactic.has("normal"):
		line += "   ·   Rebuff and dispel work while leading" if m.get("dispels", "") else "   ·   Auto rebuff works while leading"
	elif m.has("post"):
		line += "   ·   Holding position disables dodging"
	_label(line, Rect2(0, 139, width, 34), 18)
	if tall and not across and party.size() == 1:
		_solo_portrait(m)
		return
	var row := 720 if tall else 454
	if (
		m.tactic.has("normal")
		and m.hp > 0
		and (party.size() == 1 or (m.tactic.switch == "preset" and index != int(game.state.leader)))
	):
		var button_width := 151 if tall else 162
		var saving: bool = not game.link.pending_profile.is_empty()
		_card(
			"Saving…" if saving else "Edit normal" if tall else "Normal profile",
			Rect2(0, 3, button_width, 46),
			profiles.edit.bind(self, m.hero_id, "normal"),
			false
		).disabled = saving
		_card(
			"Saving…" if saving else "Edit boss" if tall else "Boss profile",
			Rect2(width - button_width, 3, button_width, 46),
			profiles.edit.bind(self, m.hero_id, "boss"),
			false
		).disabled = saving
	if index == int(game.state.leader) and not game.state.combat:
		var y := (364 if across else 460) if party.size() == 1 else 3
		var w := 118 if tall else 160
		_button("Bow", Rect2(0, y, w, 46), _greet.bind(false))
		_button("Cheer", Rect2(width - w, y, w, 46), _greet.bind(true))
	if party.size() == 1:
		_label(
			_solo_guidance(game.state),
			Rect2(15, 209, width - 30, 102),
			20
		)
		_button("Open roster", Rect2(width / 2 - 115, 325, 230, 56), _roster)
	elif m.hp <= 0:
		_label(
			"Rest to bring this hero back into the formation.", Rect2(5, 204, width - 10, 92), 20
		)
	elif index == int(game.state.leader) and m.tactic.has("normal"):
		_quick(m, true)
		_party_profiles(party)
	elif index == int(game.state.leader):
		_label(
			"You lead this hero.\nChoose a companion to give orders or switch leaders.",
			Rect2(10, 210, width - 20, 120),
			20
		)
	else:
		_companion(m, index)
	if across:
		origin = Vector2(column_width + 20, 0)
		row = 250 if m.hp > 0 and index == int(game.state.leader) else 344
	if party.size() > 1:
		var key := "" if game.hud.touch else "  [Shift+F]"
		_label("Formation" + key + "    ·    " + Diagrams.ADVICE[game.state.formation], Rect2(0, row, width, 32), 19 if tall else 17)
		for i in ARRANGEMENT.size():
			var shape: String = ARRANGEMENT.keys()[i]
			var card := _card(
				shape.capitalize() + "\n" + ARRANGEMENT[shape],
				_row(i, 3, row + 37, 78 if tall else 63),
				_shape.bind(shape),
				game.state.formation == shape
			)
			card.add_theme_constant_override("h_separation", 6)
			if tall:
				card.add_theme_font_size_override("font_size", 18)
				card.add_theme_constant_override("icon_max_width", 36)
			card.icon = Diagrams.icon(shape)
			card.tooltip_text = Diagrams.ADVICE[shape]
			card.accessibility_name = shape.capitalize() + ". " + card.tooltip_text
		if across and (index != int(game.state.leader) or m.hp <= 0):
			origin = Vector2.ZERO
		_button("Regroup everyone", _row(0, 2, page.size.y - (70 if tall else 52), 68 if tall else 50), _order.bind("", "rally"))
	_button(
		"Return",
		(
			_row(1, 2, page.size.y - (70 if tall else 52), 68 if tall else 50)
			if party.size() > 1
			else Rect2(width / 2 - 115, 300 if across else page.size.y - 52, 230, 50)
		),
		toggle
	)


func _roster() -> void:
	toggle()
	if game.state.get("recruit_pick"):
		game.bag.show_recruits(game.state.recruit_pick)
	else:
		game.show_bag("roster")


func _shape(shape: String) -> void:
	game.link.queue_tactic({"formation": shape})


func _lead(index: int) -> void:
	game._select_member(index)
	if curtain.visible:
		toggle()


func _order(hero: String, mode: String) -> void:
	game.link.queue_tactic({"order": {"hero": hero, "mode": mode}})


func _post(hero: String, title: String) -> void:
	curtain.hide()
	pending = hero
	hint.text = title + "   ·   Tap ground within 10 m   ·   Cancel"
	hint.show()


func position_member(mouse: Vector2) -> void:
	var p = game.ground_at(mouse)
	if p != null:
		game.link.queue_tactic({"order": {"hero": pending, "mode": "guard", "x": p.x, "z": p.z}})
	cancel()


func _greet(celebrate: bool) -> void:
	if curtain.visible:
		toggle()
	if game.state.combat:
		return
	for i in game.state.party.size():
		var member: Dictionary = game.state.party[i]
		var actor = game.actors.get(member.id)
		if actor and actor.bones and member.hp > 0:
			actor.bones.greet(celebrate, .13 * i)


func handle_key(event: InputEventKey) -> bool:
	if (
		(trigger.visible or curtain.visible)
		and event.shift_pressed
		and not (event.ctrl_pressed or event.meta_pressed or event.alt_pressed)
		and QUICK_ORDERS.has(event.keycode)
		and game.state.party.size() > 1
	):
		if not curtain.visible or profiles.hero.is_empty():
			_party_switch(QUICK_ORDERS[event.keycode])
		return true
	if event.keycode in [KEY_F6, KEY_F7] and trigger.visible:
		_greet(event.keycode == KEY_F7)
		return true
	if event.keycode == KEY_T and (trigger.visible or curtain.visible):
		toggle()
		return true
	if curtain.visible:
		if (
			event.keycode == KEY_F and event.shift_pressed
			and not (event.ctrl_pressed or event.meta_pressed or event.alt_pressed)
			and profiles.hero == "" and game.state.party.size() > 1
		):
			game.formation()
		elif event.keycode in [KEY_F1, KEY_F2, KEY_F3]:
			if event.shift_pressed:
				return false
			var i := event.keycode - KEY_F1
			if i < game.state.party.size() and game.state.party[i].hp > 0:
				_lead(i)
		elif event.keycode == KEY_ESCAPE:
			if profiles.hero != "":
				profiles.close()
			else:
				toggle()
		return true
	if event.keycode == KEY_ESCAPE and pending:
		cancel()
		return true
	return false
