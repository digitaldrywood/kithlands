extends CanvasLayer

signal ordered(id: String)
signal select_member(index: int)
signal formation
signal cycle_light
signal cycle_zoom
signal bag
signal recruit
signal party_help
signal journal
signal manual
signal powers
signal cycle_target

const GUIDE := preload("res://power_guide.gd")
const RARITY := {
	"common": "ede2cf",
	"uncommon": "7edf9b",
	"rare": "77beff",
	"epic": "cb9cff",
	"legendary": "ffad55",
	"artifact": "ffdc67"
}
const COMPASS_ICON := preload("res://icons/compass.svg")
const ART := {
	"belfry": preload("res://items/belfry.svg"),
	"beacon": preload("res://items/beacon.svg"),
	"coffer": preload("res://items/coffer.svg"),
	"blade": preload("res://items/blade.svg"),
	"staff": preload("res://items/staff.svg"),
	"timber": preload("res://items/timber.svg"),
	"armor": preload("res://items/armor.svg"),
	"robe": preload("res://items/robe.svg"),
	"potion": preload("res://items/potion.svg"),
	"charm": preload("res://items/charm.svg"),
	"ore": preload("res://items/ore.svg"),
	"gem": preload("res://items/gem.svg"),
	"food": preload("res://items/food.svg"),
	"fish": preload("res://items/fish.svg"),
	"herb": preload("res://items/herb.svg"),
	"crop": preload("res://items/crop.svg"),
	"bag": preload("res://icons/bag.svg"),
}
const ICONS := {
	"rally": preload("res://icons/rally.svg"),
	"caldera": preload("res://icons/caldera.svg"),
	"moonwell": preload("res://icons/moonwell.svg"),
	"bedrock": preload("res://icons/bedrock.svg"),
	"gale": preload("res://icons/gale.svg"),
	"tide": preload("res://icons/tide.svg"),
	"rime": preload("res://icons/rime.svg"),
	"roots": preload("res://icons/roots.svg"),
	"quake": preload("res://icons/quake.svg"),
	"ward": preload("res://icons/ward.svg"),
	"chain": preload("res://icons/chain.svg"),
	"barrier": preload("res://icons/barrier.svg"),
	"frost": preload("res://icons/frost.svg"),
	"bloom": preload("res://icons/bloom.svg"),
	"leech": preload("res://icons/leech.svg"),
	"slash": preload("res://icons/slash.svg"),
	"guard": preload("res://icons/guard.svg"),
	"spark": preload("res://icons/spark.svg"),
	"mend": preload("res://icons/mend.svg"),
	"interrupt": preload("res://icons/interrupt.svg"),
	"rush": preload("res://icons/rush.svg"),
	"potion": preload("res://icons/potion.svg"),
	"retreat": preload("res://icons/retreat.svg"),
	"bag": ART.bag
}
const GOLD := Color("ffd486")
const LIGHT := Color("fff2cc")
const BRASS := Color("a77843")
const INK := Color("0c1018f2")
const DARK := Color("07090e")
const ACCENTS := [Color("78caff"), Color("ffaf73"), Color("89ebba")]
const CRESTS := [
	preload("res://icons/vanguard.svg"),
	preload("res://icons/ember.svg"),
	preload("res://icons/sage.svg")
]
const RELICS := preload("res://field_relics.gd")
const PARTY_FRAME := preload("res://party_frame.gd")
const FOCUS := preload("res://battle_focus.gd")
const CAMEO := preload("res://cameo.gd")
const PORTRAITS := {
	"alden": preload("res://portraits/alden.png"),
	"rook": preload("res://portraits/rook.png"),
	"mira": preload("res://portraits/mira.png"),
	"brin": preload("res://portraits/brin.png"),
	"kest": preload("res://portraits/kest.png"),
	"fenn": preload("res://portraits/fenn.png"),
	"vara": preload("res://portraits/vara.png"),
	"oren": preload("res://portraits/oren.png"),
	"sol": preload("res://portraits/sol.png"),
}
const SCROLL := preload("res://icons/scroll.svg")
var sheet := Control.new()
var hotkeys: Array[Button] = []
var bar_start := 0.0
var members: Array[PARTY_FRAME] = []
var nearby: Array[Button] = []
var target := Button.new()
var pursue := Button.new()
var zoom := Button.new()
var light := Button.new()
var power_button := Button.new()
var inspecting := false
var hold_serial := 0
var gains: Array[int] = []
var glow := 0.0
var march := Button.new()
var pack := Button.new()
var journal_button := Button.new()
var fold := Button.new()
var party_tip := Button.new()
var tip_leader := -1
var party_tip_left := 14.0
var collapsed := false
var tracked: Dictionary = {}
var route := preload("res://quest_route.gd").new()
var steps := preload("res://first_steps.gd").new()
var touch := DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")
var joystick := Control.new()
var stick := Vector2.ZERO
var finger := -1
var info: Dictionary = {}
var foe: Dictionary = {}
var skills: Array = []
var danger := 0
var high_contrast := false
var action_keys := "123456789"
var options: Array = []
var hovered := -1
var age := 0.0
var reward_art: Texture2D
var reward_title := ""
var reward_detail := ""
var reward_color := GOLD
var reward_left := 0.0
var sites: Dictionary = {}
var touch_tip_left := 0.0
var toast := ""
var toast_left := 0.0
var font: Font
var cameos := CAMEO.new()


static func portrait(id: String, fallback: Texture2D = null) -> Texture2D:
	return CAMEO.gallery.get(CAMEO.current.get(id, ""), PORTRAITS.get(id, fallback))


func _ready() -> void:
	add_child(cameos)
	add_child(preload("res://field_reticle.gd").new())
	add_child(sheet)
	sheet.mouse_filter = Control.MOUSE_FILTER_IGNORE
	font = sheet.get_theme_default_font()
	sheet.draw.connect(_paint)
	for i in 9:
		var b := Button.new()
		hotkeys.append(b)
		_button(b, _activate.bind(i))
		b.mouse_entered.connect(_hover_skill.bind(i))
		b.button_down.connect(_hold.bind(i))
		b.mouse_exited.connect(_leave_skill.bind(i))
	for i in 3:
		var b := PARTY_FRAME.new()
		members.append(b)
		_button(b, b.handoff.bind(self, i))
		b.button_down.connect(b.begin.bind(self, i))
	_button(target, cycle_target.emit)
	_button(pursue, _pursue)
	_button(light, cycle_light.emit)
	_button(zoom, cycle_zoom.emit)
	zoom.visible = touch
	_button(power_button, powers.emit)
	_button(march, formation.emit)
	_button(pack, bag.emit)
	_button(journal_button, journal.emit)
	_button(route, route.follow.bind(self))
	_button(fold, _fold)
	_button(party_tip, party_help.emit)
	party_tip.accessibility_name = "Open party orders to set automatic profiles"
	sheet.add_child(steps)
	steps.manual.connect(
		func():
			if steps.recruiting:
				ordered.emit("guide:companions")
				recruit.emit()
			elif steps.advanced:
				journal.emit()
			else:
				manual.emit()
	)
	steps.dismiss.connect(
		func(): ordered.emit("guide:companions" if steps.recruiting else "guide:seen")
	)
	sheet.add_child(joystick)
	joystick.visible = false
	joystick.gui_input.connect(_move_stick)
	joystick.visibility_changed.connect(_release_stick)
	get_window().focus_exited.connect(_release_stick)
	get_viewport().size_changed.connect(_layout)
	_layout()


func _button(b: Button, callback: Callable) -> void:
	sheet.add_child(b)
	b.visible = false
	b.focus_mode = Control.FOCUS_NONE
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	var empty := StyleBoxEmpty.new()
	for state in ["normal", "hover", "pressed", "disabled", "focus"]:
		b.add_theme_stylebox_override(state, empty)
	b.pressed.connect(callback)
	b.mouse_entered.connect(sheet.queue_redraw)
	b.mouse_exited.connect(sheet.queue_redraw)


func _fold() -> void:
	collapsed = not collapsed
	_layout()


func _release_stick() -> void:
	stick = Vector2.ZERO
	finger = -1
	sheet.queue_redraw()


func _move_stick(event: InputEvent) -> void:
	if event is InputEventScreenTouch:
		if event.pressed and finger == -1:
			finger = event.index
		if event.index != finger:
			return
		if not event.pressed or event.canceled:
			_release_stick()
			return
	elif event is InputEventScreenDrag:
		if event.index != finger:
			return
	elif finger == -1 and event is InputEventMouseButton:
		if not event.pressed:
			_release_stick()
			return
	elif finger == -1 and event is InputEventMouseMotion:
		if not event.button_mask & MOUSE_BUTTON_MASK_LEFT:
			return
	else:
		return
	var offset: Vector2 = event.position - joystick.size * 0.5
	stick = offset.limit_length(46.0) / 46.0 if offset.length() > 9 else Vector2.ZERO
	sheet.queue_redraw()


func _hover_skill(i: int) -> void:
	# A simulated mouse-enter precedes a tablet tap. Only a hold inspects.
	if not touch:
		_preview(i)


func _leave_skill(i: int) -> void:
	if not touch and hovered == i:
		hovered = -1
		sheet.queue_redraw()


func _preview(i: int) -> void:
	hovered = i
	touch_tip_left = 2.7 if touch else 0.0
	sheet.queue_redraw()


func _hold(i: int) -> void:
	inspecting = false
	if touch:
		hovered = -1
		touch_tip_left = 0.
		sheet.queue_redraw()
		hold_serial += 1
		var serial := hold_serial
		await get_tree().create_timer(0.45).timeout
		if serial == hold_serial and hotkeys[i].is_pressed():
			_preview(i)
			inspecting = true


func _activate(i: int) -> void:
	if inspecting:
		return
	if i < skills.size():
		var skill: Dictionary = skills[i]
		if skill.locked:
			notify(_requirement(skill))
		else:
			ordered.emit(skill.id)


func interact_first() -> void:
	if options:
		_interact_id(options[0].id)


func _interact_id(id: String) -> void:
	if id == "@roster":
		recruit.emit()
	else:
		ordered.emit("use:" + id.trim_prefix("@resume:"))


func _interact(i: int) -> void:
	# A moving party can change the nearest site during a press.
	var pressed_id: String = nearby[i].get_meta("pressed_id", "")
	for option in options:
		if option.id == pressed_id:
			_interact_id(pressed_id)
			break


func _requirement(s: Dictionary) -> String:
	if s.owner >= info.party.size() and s.get("role", ""):
		if (
			info.get("story")
			and info.story.id
			and not info.get("contract_id", "")
			and not info.get("visiting", "")
			and not _frontier_active()
		):
			return "%s role unavailable in this solo story." % s.role
		if s.get("reason", ""):
			return s.reason + ("   ·   Roster" if touch else "   ·   R   Roster")
	if s.get("reason", ""):
		return s.reason
	if s.locked:
		return "Unavailable"
	return "Ready"


func notify(message: String) -> void:
	toast = message
	toast_left = clampf(message.length() * .055, 3.4, 9.)
	sheet.queue_redraw()


func _notice(art: Texture2D, title: String, detail: String, color := GOLD) -> void:
	reward_art = art
	reward_title = title
	reward_detail = detail
	reward_color = color
	reward_left = 2.8


func _gain(data: Dictionary) -> void:
	if info.is_empty():
		return
	if (
		data.get("story", {}) != info.get("story", {})
		and (info.get("story", {}).get("id", "") != data.get("story", {}).get("id", ""))
	):
		reward_left = 0
	var learned := GUIDE.gains(info, data)
	if learned:
		gains = learned
		glow = 3.0
		var power: Dictionary = data.skills[learned[0]]
		var title: String = (
			power.name + (" +%d" % (learned.size() - 1) if learned.size() > 1 else "")
		)
		_notice(ICONS.get(power.icon, SCROLL), "Lv %d   ·   New power" % data.level, title)
		return
	if data.leader != info.leader and data.party.size() == info.party.size():
		var m: Dictionary = data.party[int(data.leader)]
		var skill: String = data.skills[8].name if data.skills.size() > 8 else m.role
		_notice(
			portrait(m.get("hero_id", ""), CRESTS[int(data.leader)]),
			m.name + " leads",
			m.role + "   ·   " + skill
		)
	var old: Dictionary = {}
	var names := PackedStringArray()
	var feature: Dictionary = {}
	for item in info.get("inventory", []) if info.get("inventory") else []:
		old[item.id] = maxi(1, item.quantity)
	for item in data.get("inventory", []) if data.get("inventory") else []:
		var count: int = maxi(1, item.quantity) - old.get(item.id, 0)
		if count <= 0:
			continue
		if feature.is_empty() or item.slot:
			feature = item
		names.append("+%d %s" % [count, item.name])
	var rank := "Level %d" % data.level if data.level > info.level else ""
	if feature:
		var rarity: String = feature.rarity
		var caption: String = (
			rarity.capitalize() + "   ·   " + feature.role if feature.slot else "In your satchel"
		)
		_notice(
			RELICS.gear_icon(feature, ART.get(feature.icon, ART.bag)),
			"   ·   ".join(names),
			rank if rank else caption,
			Color(RARITY.get(rarity, "eee5d0"))
		)
	elif rank:
		_notice(SCROLL, rank, "Your party grows stronger")
	var pending: Dictionary = {}
	for q in info.get("quests", []) if info.get("quests") else []:
		if not q.done:
			pending[q.id] = true
	for q in data.get("quests", []) if data.get("quests") else []:
		if q.done and pending.has(q.id):
			_notice(
				RELICS.gear_icon(feature, ART.get(feature.get("icon", ""), ART.charm)),
				"Complete   ·   " + q.name,
				q.reward if names.is_empty() else "   ·   ".join(names)
			)
			break


func _frontier_active() -> bool:
	return info.get("frontier") != null and info.frontier.get("active", false)


func refresh(data: Dictionary) -> void:
	for member in data.party:
		cameos.remember(member)
	_gain(data)
	if data.get("world") and data.world.get("sites"):
		for site in data.world.sites:
			sites[site.id] = site
	FOCUS.refresh_notice(self, data)
	info = data
	tracked = preload("res://field_journal.gd").tracked(info)
	foe = {}
	for enemy in data.enemies if data.enemies else []:
		if enemy.id == data.target and enemy.hp > 0:
			foe = enemy
			break
	skills = data.skills
	options = []
	for option in data.nearby if data.nearby else []:
		if not sites.get(option.id, {}).get("resource", false):
			options.append(option)
	if data.get("can_swap", false):
		options.append(
			{"id": "@roster", "label": "+   Add hero" if data.party.size() < 3 else "Manage party"}
		)
	if data.get("interrupted") and options.size() < 3:
		var trip: Dictionary = data.interrupted
		options.append({"id": "@resume:" + trip.id, "label": trip.label})
	while nearby.size() < options.size():
		var b := Button.new()
		_button(b, _interact.bind(nearby.size()))
		b.button_down.connect(func(): b.set_meta("pressed_id", b.get_meta("site_id", "")))
		nearby.append(b)
	age = 0
	_layout()


func _place(b: Button, x: float, y: float, w: float, h: float, tip: String) -> void:
	b.position = Vector2(x, y).round()
	b.size = Vector2(w, h).round()
	b.accessibility_name = tip
	b.tooltip_text = "" if b == journal_button or b == route else tip
	b.visible = true


func _layout() -> void:
	var view := get_viewport().get_visible_rect().size
	var portrait := view.y > view.x * 1.25
	# Keep the right-aligned enemy plaque clear of the touch handoff targets.
	sheet.scale = Vector2.ONE * (minf(1.86, view.x / 672.) if portrait else 1.0)
	sheet.size = view / sheet.scale
	var w := sheet.size.x
	var h := sheet.size.y
	if info.is_empty():
		return
	for i in members.size():
		if i >= info.party.size():
			members[i].hide()
			continue
		var m: Dictionary = info.party[i]
		var hint := PARTY_FRAME.hint(m, i == info.leader, i, touch)
		_place(members[i], 16, 15 + i * 70, 248, 64, hint)
		if touch:
			members[i].tooltip_text = ""
	_place(power_button, 14, 58 + info.party.size() * 70, 251, 32, "Review abilities and unlocks")
	_place(march, 18, 16 + info.party.size() * 70, 152, 39, "Change formation  [F]")
	_place(light, 175, march.position.y, 118, 39, "Almanac, weather and field notes  [L]")
	if touch:
		_place(march, 18, march.position.y, 113, 44, "Change formation")
		_place(light, 136, march.position.y, 87, 44, "Almanac, weather and field notes")
		_place(zoom, 228, march.position.y, 65, 44, "Change camera distance")
	var dy := march.position.y + 79
	_place(journal_button, 17, dy, 233, 39, "Open the journal  [J]")
	_place(fold, 254, dy, 39, 39, "Show guidance" if collapsed else "Hide guidance")
	route.refresh(self, dy + 43)
	steps.refresh(self, Vector2(16, dy + 104))
	joystick.visible = touch
	joystick.size = Vector2.ONE * 144
	joystick.position = Vector2(34, h - (294 if portrait else 201))
	route.training(self, dy + 104)
	var tx := (w - 344) * 0.5
	if portrait:
		tx = w - 362
	FOCUS.layout(self, tx, 128 if portrait else 14)
	# Preserve bindings as new abilities appear. Unlearned powers stay in the guide.
	var length := 0
	for i in mini(hotkeys.size(), skills.size()):
		if skills[i].get("learned", true):
			length += 1
	var pitch := minf(72, (w - (40 if portrait else 580)) / float(length + 1))
	bar_start = (w - pitch * (length + 1)) * 0.5
	var x := bar_start
	for i in hotkeys.size():
		var b := hotkeys[i]
		if i >= skills.size() or not skills[i].get("learned", true):
			if hovered == i:
				hovered = -1
			b.hide()
			continue
		_place(b, x, h - 104, pitch - 6, pitch - 6, "")
		b.accessibility_name = (
			skills[i].name + "  [" + action_keys[i] + "] " + _requirement(skills[i])
		)
		x += pitch
	_place(pack, x + 4, h - 104, pitch - 6, pitch - 6, "Backpack  [B]")
	var base := h - 226 if portrait else h - 18
	for i in nearby.size():
		if i >= options.size():
			nearby[i].hide()
		else:
			nearby[i].set_meta("site_id", options[i].id)
			_place(nearby[i], w - 283, base - (i + 1) * 49, 265, 45, "")
	sheet.queue_redraw()


func _process(delta: float) -> void:
	glow = maxf(0, glow - delta)
	age += delta
	if touch_tip_left > 0:
		touch_tip_left -= delta
		if touch_tip_left <= 0:
			hovered = -1
			sheet.queue_redraw()
	if reward_left > 0:
		reward_left -= delta
		sheet.queue_redraw()
	if toast_left > 0:
		toast_left -= delta
	if not info.is_empty() and (info.cast or foe.get("cast", "")):
		sheet.queue_redraw()
	elif not skills.is_empty():
		for s in skills:
			if s.remaining > age - delta:
				sheet.queue_redraw()
				break


func _box(r: Rect2, edge: Color = BRASS, bg: Color = INK, cut := 6.0) -> void:
	var a := r.position
	var b := r.end
	var p := PackedVector2Array(
		[
			a + Vector2(cut, 0),
			Vector2(b.x - cut, a.y),
			Vector2(b.x, a.y + cut),
			b - Vector2(0, cut),
			b - Vector2(cut, 0),
			Vector2(a.x + cut, b.y),
			Vector2(a.x, b.y - cut),
			a + Vector2(0, cut),
			a + Vector2(cut, 0)
		]
	)
	sheet.draw_colored_polygon(p, Color(bg, 1.0) if high_contrast else bg)
	sheet.draw_polyline(p, DARK, 4.0, true)
	sheet.draw_polyline(p, GOLD if high_contrast and edge == BRASS else edge, 1.35, true)
	sheet.draw_line(p[0] + Vector2(0, 2), p[1] + Vector2(0, 2), Color("ffdf9738"), 1)


func _text(
	r: Rect2, message: String, pt: int, ink := LIGHT, align := HORIZONTAL_ALIGNMENT_CENTER
) -> void:
	var pos := (
		Vector2(r.position.x, r.get_center().y + font.get_ascent(pt) - font.get_height(pt) * 0.5)
		. round()
	)
	var line := message
	if font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > r.size.x:
		while (
			line.length() > 1
			and font.get_string_size(line + "…", HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > r.size.x
		):
			line = line.left(-1)
		line += "…"
	sheet.draw_string_outline(
		font,
		pos,
		line,
		align,
		r.size.x,
		pt,
		4,
		DARK,
		3,
		TextServer.DIRECTION_AUTO,
		TextServer.ORIENTATION_HORIZONTAL,
		1.5
	)
	sheet.draw_string(
		font,
		pos,
		line,
		align,
		r.size.x,
		pt,
		ink,
		3,
		TextServer.DIRECTION_AUTO,
		TextServer.ORIENTATION_HORIZONTAL,
		1.5
	)


func _bar(r: Rect2, value: float, limit: float, fill: Color) -> void:
	sheet.draw_rect(r.grow(1), DARK)
	sheet.draw_rect(r, fill.darkened(0.79))
	r.size.x *= clampf(value / maxf(limit, 0.01), 0, 1)
	if r.size.x <= 0:
		return
	sheet.draw_rect(r, fill)
	r.size.y *= 0.36
	sheet.draw_rect(r, Color("ffffff35"))


func _scrolls(r: Rect2, edge: float) -> void:
	var half := edge / 2
	var y := r.get_center().y - half
	sheet.draw_texture_rect(SCROLL, Rect2(r.position.x - edge + 3, y, edge, edge), false)
	sheet.draw_texture_rect(SCROLL, Rect2(r.end.x - 3, y, -edge, edge), false)


func _member(i: int) -> void:
	var m: Dictionary = info.party[i]
	var b := members[i]
	var r := b.get_rect()
	var x := r.position.x
	var y := r.position.y
	var accent: Color = ACCENTS[i]
	var leading: bool = info.leader == i
	var full_party: bool = info.party.size() > 1
	var ground := Color("112f34f5") if leading and full_party else INK
	_box(r, GOLD if b.is_hovered() or leading else BRASS, ground)
	if full_party:
		b.badge(self, m, leading)
	var crest := Rect2(x + 6, y + 6, 52, 52)
	sheet.draw_texture_rect(portrait(m.get("hero_id", ""), CRESTS[i]), crest, false)
	var tip := crest.get_center()
	sheet.draw_arc(tip, 26, 0, TAU, 32, GOLD if info.leader == i else BRASS, 2, true)
	if full_party and (not touch or (not leading and m.hp > 0)):
		var badge := Rect2(x - 3, y + 45, 32 if touch else 26, 20)
		_box(badge, GOLD if leading else BRASS, INK, 3)
		_text(badge, "Tap" if touch else "F%d" % (i + 1), 13, GOLD if leading else LIGHT)
	if info.leader == i:
		var center := tip + Vector2(0, -26)
		var crown := PackedVector2Array(
			[
				Vector2(-11, -6),
				Vector2(-5, -1),
				Vector2(0, -8),
				Vector2(5, -1),
				Vector2(11, -6),
				Vector2(8, 4),
				Vector2(-8, 4)
			]
		)
		for j in crown.size():
			crown[j] += center
		sheet.draw_colored_polygon(crown, GOLD)
		sheet.draw_circle(center, 2.4, Color("993022"))
		sheet.draw_colored_polygon(
			PackedVector2Array(
				[
					tip + Vector2(-29, -7),
					tip + Vector2(-21, 0),
					tip + Vector2(-29, 7),
					tip + Vector2(-36, 0)
				]
			),
			GOLD
		)
		sheet.draw_circle(tip + Vector2(-28, 0), 3, accent)
	_text(Rect2(x + 65, y + 1, 88, 23), m.name, 17, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	FOCUS.condition(self, m, x, y, accent)
	var bar_width := 114 if full_party else 173
	var plan: Dictionary = m.get("tactic", {})
	for resource in 2:
		var life := resource == 0
		if not life and plan.has("channel"):
			var spell: Dictionary = plan.channel
			var track := Rect2(x + 65, y + 43, bar_width, 15)
			_bar(track, spell.duration - spell.remaining + age, spell.duration, Color("915e24"))
			_text(track, spell.cast, 12, LIGHT)
			continue
		var bar := Rect2(x + 65, y + 26 + resource * 17, bar_width, 15)
		var amount: int = m.hp if life else m.mana
		var limit: int = m.max_hp if life else m.max_mana
		_bar(bar, amount, limit, Color("218554") if life else Color("2467ae"))
		_text(bar, "%d / %d" % [amount, limit], 12, Color.WHITE)


func _cast(r: Rect2, from: Dictionary, fill: Color) -> void:
	if not from.cast or from.duration <= 0:
		return
	_box(r)
	var remaining := maxf(0, float(from.remaining) - age)
	_bar(r.grow(-3), from.duration - remaining, from.duration, fill)
	_text(r, "%s    %.1fs" % [from.cast, remaining], 15)


func _pursue() -> void:
	if foe:
		ordered.emit("engage:" + foe.id)


static func countdown(seconds: float) -> String:
	var tenths := ceili(maxf(0., seconds) * 10.)
	return "%.1f" % (tenths / 10.) if tenths < 100 else str(ceili(seconds))


func _cooldown(r: Rect2, fraction: float, seconds: float) -> void:
	preload("res://field_cooldown.gd").draw(sheet, r, fraction, GOLD)
	var c := r.get_center()
	sheet.draw_circle(c, 17, Color("080e1ef2"))
	sheet.draw_arc(c, 17, -PI / 2, TAU * fraction - PI / 2, 48, GOLD, 2.0, true)
	_text(r, countdown(seconds), 17, Color.WHITE)


func _icon(b: Button, id: String, locked: bool) -> void:
	var r := b.get_rect()
	var art: Texture2D = ICONS.get(id, ICONS.bag)
	_box(r, GOLD if b.is_hovered() else BRASS, INK, 5)
	var tint := Color("85818d") if locked else Color.WHITE
	sheet.draw_texture_rect(art, r.grow(-3), false, tint)
	if locked:
		var c := r.get_center()
		sheet.draw_arc(c - Vector2(0, 3), 6, PI, TAU, 16, LIGHT, 3, true)
		_box(Rect2(c.x - 10, c.y - 2, 20, 14), LIGHT, INK, 2)
		sheet.draw_circle(c + Vector2(0, 4), 2, GOLD)


func _keycap(r: Rect2, key: String) -> void:
	if touch:
		return
	var badge := Rect2(r.position.x - 2, r.position.y - 4, 21, 21)
	_box(badge, BRASS, INK, 3)
	_text(badge, key, 15, GOLD)


func _lines(text: String, width: float, pt: int) -> PackedStringArray:
	var rest := ""
	while (
		text.contains(" ")
		and font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width
	):
		var split := text.rfind(" ")
		rest = text.substr(split) + rest
		text = text.left(split)
	return PackedStringArray([text, rest.strip_edges()])


func _tooltip() -> void:
	if hovered < 0 or hovered >= skills.size() or info.cast:
		return
	var s: Dictionary = skills[hovered]
	var r := hotkeys[hovered].get_rect()
	var compact := sheet.size.x < 1042
	var edge := 12 if compact else 296
	var x := clampf(r.get_center().x - 224, edge, sheet.size.x - edge - 448)
	var y := r.position.y - 184
	if sheet.size.x < 940:
		y -= 174 + options.size() * 49
	var pane := Rect2(x, y, 448, 172)
	var owner := int(s.owner)
	var has_owner: bool = owner >= 0 and owner < info.party.size()
	var accent: Color = ACCENTS[owner] if has_owner else GOLD
	_box(pane, Color("d88972") if s.locked else accent, Color("0a101bfa"))
	var art: Texture2D = ICONS.get(s.icon, ICONS.bag)
	sheet.draw_texture_rect(art, Rect2(x + 12, y + 10, 46, 46), false)
	var title: String = s.name if touch else "%s    [%s]" % [s.name, action_keys[hovered]]
	var width := 320 if has_owner else 367
	_text(Rect2(x + 69, y + 6, width, 26), title, 18, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
	_text(Rect2(x + 69, y + 32, width, 23), GUIDE.source(s, info), 14, accent, HORIZONTAL_ALIGNMENT_LEFT)
	if has_owner:
		var member: Dictionary = info.party[owner]
		var face := Rect2(x + 394, y + 11, 40, 40)
		sheet.draw_texture_rect(portrait(member.hero_id, CRESTS[owner]), face, false)
		sheet.draw_arc(face.get_center(), 20, 0, TAU, 32, accent, 1.6, true)
	var description := _lines(s.description, 420, 14)
	for i in 2:
		_text(
			Rect2(x + 13, y + (73 if description[1].is_empty() else 63) + i * 20, 422, 21),
			description[i], 14, LIGHT, HORIZONTAL_ALIGNMENT_LEFT
		)
	var details := PackedStringArray()
	if s.cost > 0:
		details.append("%d mana" % s.cost)
	if s.cooldown > 0:
		details.append("%.1fs cooldown" % s.cooldown)
	if s.duration > 0:
		details.append("%.1fs cast" % s.duration)
	if s.get("range", 0) > 0:
		details.append("%.1f m" % s.range)
	_text(Rect2(x + 13, y + 108, 422, 23), "  ·  ".join(details), 14, Color("a4d6ff"), HORIZONTAL_ALIGNMENT_LEFT)
	sheet.draw_line(Vector2(x + 13, y + 135), Vector2(x + 434, y + 135), BRASS, 1)
	var hint := _requirement(s)
	var color := Color("ffb496") if s.get("reason", "") else Color("9ee7ab")
	if s.remaining > age:
		hint += "   %ss" % countdown(s.remaining - age)
	var line := Rect2(x + 13, y + 139, 422, 26)
	if has_owner and s.cost > 0 and font.get_string_size(hint, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x <= 293:
		line.size.x = 293
		var mana := Rect2(x + 317, y + 144, 116, 16)
		var actor: Dictionary = info.party[owner]
		_bar(mana, actor.mana, actor.max_mana, Color("2766a4"))
		_text(mana, "%d / %d mana" % [actor.mana, actor.max_mana], 13, LIGHT)
	_text(line, hint, 15, color, HORIZONTAL_ALIGNMENT_LEFT)


func _caster(r: Rect2, skill: Dictionary) -> void:
	# Group commands retain their key positions during a handoff.
	var i := int(skill.get("owner", -1))
	if info.party.size() < 2 or i < 0 or i >= info.party.size():
		return
	if skill.id in ["potion", "retreat"]:
		return
	var hero: Dictionary = info.party[i]
	var radius := minf(12.0, r.size.x * 0.19)
	var tip := Vector2(r.end.x - radius + 2, r.position.y + radius - 4)
	var edge := GOLD if i == info.leader else BRASS
	var bounds := Rect2(tip - Vector2.ONE * radius, Vector2.ONE * radius * 2)
	sheet.draw_circle(tip, radius + 2, INK)
	sheet.draw_texture_rect(portrait(hero.get("hero_id", ""), CRESTS[i]), bounds, false)
	sheet.draw_arc(tip, radius, 0, TAU, 24, edge, 1.5, true)
	if i == info.leader:
		sheet.draw_line(r.position + Vector2(2, r.size.y - 1), r.end - Vector2(2, 1), GOLD, 2)


func _hotbar() -> void:
	var rail := pack.get_rect().expand(Vector2(bar_start, pack.position.y)).grow(6)
	rail.end.y = sheet.size.y + 6
	_box(rail, BRASS, Color("0c111bf5"), 9)
	if sheet.size.x >= 1340:
		_scrolls(rail, 42)

	for i in mini(skills.size(), hotkeys.size()):
		var b := hotkeys[i]
		if not b.visible:
			continue
		var s: Dictionary = skills[i]
		_icon(b, s.icon, s.locked and s.remaining <= age)
		var r := b.get_rect()
		var remaining := maxf(0, s.remaining - age)
		if remaining > 0 and s.cooldown > 0:
			var period: float = s.recovery if s.get("recovering", false) else s.cooldown
			_cooldown(r.grow(-3), clampf(remaining / period, 0, 1), remaining)
		_keycap(r, action_keys[i])
		_caster(r, s)
		# Keep a gutter between full-length skills even with ten slots visible.
		var caption := Rect2(r.position.x + 1, r.end.y + 2, r.size.x - 2, 23)
		if r.position.x > bar_start + 1:
			var edge := Vector2(r.position.x - 3, r.end.y + 8)
			sheet.draw_line(edge, edge + Vector2(0, 12), Color("b49b6c99"), 1.25)
		var window := float(s.get("link_time", 0.0)) - age
		if window > 0:
			GUIDE.link_badge(self, r, s.link_name)
			_text(
				Rect2(r.position.x, r.end.y - 19, r.size.x, 18),
				"%.1fs" % window,
				15,
				Color("83ebd5")
			)
		elif s.get("approach"):
			GUIDE.approach(self, r, s.approach)
		if glow > 0 and i in gains:
			sheet.draw_rect(r.grow(1), GOLD, false, 2 + sin(glow * 10))
		var name: String = s.short_name if s.get("short_name", "") else s.name
		var pt := 15
		while (
			pt > 10
			and font.get_string_size(name, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > caption.size.x
		):
			pt -= 1
		_text(caption, name, pt, Color("c5b9ab") if s.locked else (GOLD if i == 8 else LIGHT))
	_icon(pack, "bag", false)
	_keycap(pack.get_rect(), "B")
	_text(
		Rect2(pack.position.x - 4, pack.position.y + pack.size.y + 2, pack.size.x + 8, 23),
		"%d g" % info.gold,
		14,
		GOLD
	)


func _draw_stick() -> void:
	var c := joystick.get_rect().get_center()
	sheet.draw_circle(c, 67, Color("0c101884"))
	sheet.draw_arc(c, 66, 0, TAU, 48, Color("eac27faa"), 2.0, true)
	var knob := c + stick * 42
	sheet.draw_circle(knob, 24, Color("12343aca"))
	sheet.draw_arc(knob, 24, 0, TAU, 32, GOLD, 2.0, true)


# Use the empty journal hint strip only while camp controls are available.
# The timer counts visible play, never a loading screen, menu or combat.
func coach_party(delta: float, field_open: bool, orders_open: bool) -> void:
	if party_tip_left <= 0 or info.is_empty():
		return
	var group: bool = info.party.size() > 1
	if group and (orders_open or (tip_leader >= 0 and tip_leader != info.leader)):
		party_tip_left = 0
	var at := journal_button.position + Vector2(0, 104)
	var limit := joystick.position.y if touch else sheet.size.y - 188
	var show_tip: bool = (
		group
		and field_open
		and party_tip_left > 0
		and info.get("can_swap", false)
		and not info.combat
		and not collapsed
		and not info.get("hide_objective", false)
		and not steps.visible
		and not (route.tutor and route.tutor.visible)
		and not _frontier_active()
		and at.y + 97 < limit
		and info.party.all(func(m): return m.tactic.get("switch", "preset") == "preset")
	)
	if show_tip:
		tip_leader = info.leader
		party_tip_left = maxf(0, party_tip_left - delta)
		party_tip.position = at
		party_tip.size = Vector2(276, 88)
	var active: bool = show_tip and party_tip_left > 0
	if party_tip.visible != active:
		party_tip.visible = active
		sheet.queue_redraw()


func _party_lesson() -> void:
	var rect := party_tip.get_rect()
	_box(rect, GOLD if party_tip.is_hovered() else BRASS, Color("0c1b25f5"))
	var row := Rect2(rect.position + Vector2(5, 6), Vector2(266, 24))
	var how := "Tap a portrait to switch mid-fight."
	if not touch:
		how = "F1–F%d   ·   Switch heroes mid-fight" % info.party.size()
	_text(row, how, 15, LIGHT)
	row.position.y += 24
	_text(row, "Auto picks Normal or Boss.", 15, Color("9edebe"))
	row.position.y += 26
	_text(row, "Open party orders   ›" if touch else "Party orders   ·   T   ›", 16, GOLD)


func _guide() -> void:
	var area := journal_button.get_rect()
	var header := Rect2(area.position, Vector2(area.size.x, 39))
	_box(header, GOLD if journal_button.is_hovered() else BRASS)
	_box(fold.get_rect(), GOLD if fold.is_hovered() else BRASS)
	_text(fold.get_rect(), "+" if collapsed else "−", 20, GOLD)
	var caption := "Journal" if tracked.is_empty() or collapsed else str(tracked.name)
	_text(header.grow(-4), ("J  ·  " if not touch else "") + caption, 15, GOLD)
	if collapsed or info.get("hide_objective", false) or (info.combat and sheet.scale.x > 1):
		return
	var objective: String = info.objective
	if not tracked.is_empty():
		objective = tracked.label if tracked.get("ready", false) else tracked.objective
		objective = str(tracked.progress).replace(" ", "") + "    " + objective
	area = Rect2(area.position + Vector2(0, 44), Vector2(276, 22))
	if route.visible:
		route.draw_goal(self, _lines(objective, 225, 15))
	else:
		var lines := _lines(objective, area.size.x - 16, 15)
		_box(Rect2(area.position, Vector2(276, 52 if lines[1] else 31)), BRASS)
		area = area.grow_individual(-8, -4, -8, 4)
		for line in lines:
			_text(area, line, 15, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
			area.position.y += 21
	area.position.y = header.position.y + 104
	if steps.visible:
		return
	if route.tutor and route.tutor.visible:
		route.draw_tutor(self)
		return
	if party_tip.visible:
		_party_lesson()
		return
	var hint := PackedStringArray()
	if _frontier_active() and info.frontier.get("crew"):
		var crew: Dictionary = info.frontier.crew
		hint.append("%s   ·   %.1f m" % [info.frontier.escort, crew.range])
		hint.append("Hauling " + crew.supply if crew.hauling else "Protection within 6 m")
		if not crew.committed:
			hint.append("Journal   ·   Choose escort duty" if touch else "J   Choose escort duty")
	elif _frontier_active() and not foe:
		var id: String = info.frontier.next_site
		if sites.has(id):
			hint.append(sites[id].name)
		var keys := "M   Map    ·    J   Expedition journal"
		hint.append("Open the map to track the route." if touch else keys)
	elif (touch or foe) and not info.get("first_steps", false):
		# Keep the objective and escort orders. The journal retains the controls.
		return
	elif info.get("story") and info.story.get("id", "") and not foe:
		hint.append("Journal   ·   Guide" if touch else "/   Field guide")
	elif touch:
		hint.append("Drag the stick or tap to travel.")
		hint.append("Tap enemies to focus attacks." if foe else "Tap plants or ore to gather.")
		if info.party.size() > 1:
			hint.append("Tap a hero to lead. Hold for tactics.")
		else:
			hint.append("Hold a skill to inspect it." if foe else "Tap the map or bag to explore.")
	elif foe:
		hint.append("Click foe or Tab to switch targets")
		if info.party.size() == 1:
			for i in skills.size():
				var s: Dictionary = skills[i]
				if s.get("basic") and s.get("learned"):
					hint.append("%s   %s    ·    %s" % [action_keys[i], s.name, s.role])
					break
		else:
			hint.append("1–9   Skills    ·    F1–F%d   Lead" % info.party.size())
		hint.append("Auto-attack in range    ·    Esc   Clear")
	else:
		hint.append("M   Map    ·    B   Bag    ·    /   Guide")
	for line in hint:
		if touch and area.end.y > joystick.position.y - 4:
			break
		_text(area, line, 14, Color("ecdfc7"), HORIZONTAL_ALIGNMENT_LEFT)
		area.position.y += 22


func _reward() -> void:
	# Never cover the action rail, interaction prompts, casts or the centre of the field.
	var size := sheet.size
	var rise := clampf((reward_left - 2.54) / 0.26, 0, 1) * 8
	var r := Rect2(16, size.y - 188 + rise, 314, 76)
	if touch or size.x < 940:
		r = Rect2(size.x - 300, 244 + rise, 282, 76)
	_box(r, reward_color)
	sheet.draw_texture_rect(reward_art, Rect2(r.position + Vector2(9, 14), Vector2(48, 48)), false)
	var body := Rect2(r.position + Vector2(66, 5), Vector2(r.size.x - 74, 21))
	var lines := _lines(reward_title, body.size.x, 15)
	if lines[1].is_empty():
		body.position.y += 10
	_text(body, lines[0], 15, reward_color, HORIZONTAL_ALIGNMENT_LEFT)
	if lines[1]:
		body.position.y += 19
		_text(body, lines[1], 15, reward_color, HORIZONTAL_ALIGNMENT_LEFT)
	body.position.y += 21
	_text(body, reward_detail, 13, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	sheet.draw_line(
		r.position + Vector2(6, 74),
		r.position + Vector2(6 + (r.size.x - 12) * reward_left / 2.8, 74),
		reward_color,
		2
	)


func _prompt(i: int) -> void:
	var b := nearby[i]
	var r := b.get_rect()
	_box(r, GOLD if b.is_hovered() else BRASS)
	if i == 0 and not touch:
		_box(Rect2(r.position + Vector2(8, 9), Vector2(27, 27)), BRASS)
		_text(Rect2(r.position + Vector2(8, 9), Vector2(27, 27)), "E", 15, GOLD)
		r.position.x += 35
		r.size.x -= 35
	var lines := _lines(
		preload("res://site_prompt.gd").describe(options[i], sites), r.size.x - 10, 15
	)
	var line := Rect2(r.position + Vector2(5, 2), Vector2(r.size.x - 10, 20))
	if lines[1].is_empty():
		line.position.y += 10
	_text(line, lines[0], 15, LIGHT)
	line.position.y += 20
	_text(line, lines[1], 15, LIGHT)


func _paint() -> void:
	if info.is_empty():
		if toast:
			_text(Rect2(20, 40, sheet.size.x - 40, 42), toast, 18, GOLD)
		return
	var w := sheet.size.x
	var h := sheet.size.y
	for i in info.party.size():
		_member(i)
	for b in [march, light]:
		_box(b.get_rect(), GOLD if b.is_hovered() else BRASS)
	_text(march.get_rect(), ("" if touch else "F   ·   ") + str(info.formation).capitalize(), 15)
	_text(light.get_rect(), "Almanac" if touch else "L  ·  Almanac", 15)
	if touch:
		_box(zoom.get_rect(), BRASS)
		_text(zoom.get_rect(), "Zoom", 15, GOLD)
	FOCUS.draw(self)
	var area := Rect2(14, march.position.y + 48, 170, 25)
	# A veteran catching up to the company trains on an individual XP track.
	var leader: Dictionary = info.party[int(info.leader)]
	var level := int(leader.get("level", info.level))
	var earned := int(info.xp)
	var needed := int(info.get("next_level_xp", 0))
	if level < info.level:
		earned = int(leader.get("veteran_xp", 0))
		needed = int(leader.get("veteran_next", 0))
	var xp := "%d/%d" % [earned, needed] if needed > 0 else str(earned)
	_text(area, "Lv %d  ·  %s XP" % [level, xp], 15, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
	_text(Rect2(184, march.position.y + 45, 83, 29), "Powers  ›", 15, LIGHT)
	_guide()
	if touch:
		_draw_stick()
	for i in options.size():
		_prompt(i)
	_hotbar()
	# In portrait mode the lower-left shortcut row shares this strip.
	var cast_x := w - 322 if w < 940 else w * 0.5 - 153
	_cast(Rect2(cast_x, h - 154, 306, 25), info, Color("346ab3"))
	if toast_left > 0 and toast and hovered < 0:
		FOCUS.draw_notice(self)

	preload("res://amber_court.gd").guide(self, w)
	if reward_left > 0 and hovered < 0:
		_reward()
	_tooltip()
