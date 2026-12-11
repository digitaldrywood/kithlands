extends CanvasLayer

signal ordered(id: String)
signal select_member(index: int)
signal formation
signal cycle_light
signal bag
signal journal
signal cycle_target

const RARITY := {
	"common": "ede2cf",
	"uncommon": "7edf9b",
	"rare": "77beff",
	"epic": "cb9cff",
	"legendary": "ffad55",
	"artifact": "ffdc67"
}
const ART := {
	"blade": preload("res://items/blade.svg"),
	"staff": preload("res://items/staff.svg"),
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
const PORTRAITS := {
	"alden": CRESTS[0],
	"rook": CRESTS[1],
	"mira": CRESTS[2],
	"brin": preload("res://icons/brin.svg"),
	"kest": preload("res://icons/kest.svg"),
	"fenn": preload("res://icons/fenn.svg"),
	"vara": preload("res://icons/vara.svg"),
	"oren": preload("res://icons/oren.svg"),
	"sol": preload("res://icons/sol.svg"),
}
const SCROLL := preload("res://icons/scroll.svg")
var sheet := Control.new()
var hotkeys: Array[Button] = []
var members: Array[Button] = []
var nearby: Array[Button] = []
var target := Button.new()
var light := Button.new()
var march := Button.new()
var pack := Button.new()
var journal_button := Button.new()
var fold := Button.new()
var collapsed := false
var tracked: Dictionary = {}
var touch := DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")
var joystick := Control.new()
var stick := Vector2.ZERO
var finger := -1
var info: Dictionary = {}
var foe: Dictionary = {}
var skills: Array = []
var options: Array = []
var hovered := -1
var age := 0.0
var reward_art: Texture2D
var reward_title := ""
var reward_detail := ""
var reward_color := GOLD
var reward_left := 0.0
var toast := ""
var toast_left := 0.0
var font: Font


func _ready() -> void:
	add_child(sheet)
	sheet.mouse_filter = Control.MOUSE_FILTER_IGNORE
	font = sheet.get_theme_default_font()
	sheet.draw.connect(_paint)
	for i in 9:
		var b := Button.new()
		hotkeys.append(b)
		_button(b, _activate.bind(i))
		b.mouse_entered.connect(func(): hovered = i)
		b.mouse_exited.connect(func(): hovered = -1)
	for i in 3:
		var b := Button.new()
		members.append(b)
		_button(b, select_member.emit.bind(i))
	_button(target, cycle_target.emit)
	_button(light, cycle_light.emit)
	_button(march, formation.emit)
	_button(pack, bag.emit)
	_button(journal_button, journal.emit)
	_button(fold, _fold)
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


func _activate(i: int) -> void:
	if i < skills.size():
		var skill: Dictionary = skills[i]
		if skill.locked:
			notify(_requirement(skill))
		else:
			ordered.emit(skill.id)


func _interact(i: int) -> void:
	if i < options.size():
		ordered.emit("use:" + str(options[i].id))


func _requirement(s: Dictionary) -> String:
	if int(s.unlock_level) > int(info.level):
		return "Unlocks at level %d" % s.unlock_level
	if int(s.owner) >= info.party.size():
		return "Recruit another companion"
	return "Unavailable"


func notify(message: String) -> void:
	toast = message
	toast_left = 3.4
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
	if data.leader != info.leader and data.party.size() == info.party.size():
		var m: Dictionary = data.party[int(data.leader)]
		var skill: String = data.skills[8].name if data.skills.size() > 8 else m.role
		_notice(
			PORTRAITS.get(m.get("hero_id", ""), CRESTS[int(data.leader)]),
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
			ART.get(feature.icon, ART.bag),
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
				ART.get(feature.get("icon", ""), ART.charm),
				"Complete   ·   " + q.name,
				q.reward if names.is_empty() else "   ·   ".join(names)
			)
			break


func refresh(data: Dictionary) -> void:
	_gain(data)
	if data.get("message", "") != info.get("message", ""):
		notify(data.message)
	info = data
	tracked = {}
	if info.get("story") and info.story.get("id", ""):
		tracked = info.story
	elif info.get("quests"):
		for quest in info.quests:
			if quest.done:
				continue
			if (
				tracked.is_empty()
				or (quest.ready and not tracked.ready)
				or quest.action.begins_with("quest:")
			):
				tracked = quest
			if quest.action.begins_with("quest:"):
				break
	foe = {}
	for enemy in data.enemies if data.enemies else []:
		if enemy.id == data.target and enemy.hp > 0:
			foe = enemy
			break
	skills = data.skills
	options = data.nearby if data.nearby else []
	while nearby.size() < options.size():
		var b := Button.new()
		_button(b, _interact.bind(nearby.size()))
		nearby.append(b)
	age = 0
	_layout()


func _place(b: Button, x: float, y: float, w: float, h: float, tip: String) -> void:
	b.position = Vector2(x, y).round()
	b.size = Vector2(w, h).round()
	b.tooltip_text = tip
	b.visible = true


func _layout() -> void:
	var view := get_viewport().get_visible_rect().size
	var portrait := view.y > view.x * 1.25
	sheet.scale = Vector2.ONE * (1.86 if portrait else 1.0)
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
		_place(members[i], 16, 15 + i * 70, 248, 64, "%s  ·  %s\nLead the party" % [m.name, m.role])
	_place(march, 18, 16 + info.party.size() * 70, 152, 39, "Change formation  [F]")
	_place(light, 175, march.position.y, 86, 39, "Change lighting  [L]")
	var dy := march.position.y + 76
	_place(journal_button, 17, dy, 233, 39 if collapsed else 90, "Open the journal  [J]")
	_place(fold, 254, dy, 39, 39, "Show guidance" if collapsed else "Hide guidance")
	joystick.visible = touch
	joystick.size = Vector2.ONE * 144
	joystick.position = Vector2(34, h - (294 if portrait else 201))
	var tx := (w - 344) * 0.5
	if portrait:
		tx = w - 362
	_place(
		target, tx, 128 if portrait else 14, 344, 73 if foe else 39, "Cycle nearby enemies  [Tab]"
	)
	var length := mini(hotkeys.size(), skills.size())
	var pitch := minf(66, (w - 40) / float(length + 1))
	var x := (w - pitch * (length + 1)) * 0.5
	for i in hotkeys.size():
		var b := hotkeys[i]
		if i >= skills.size():
			b.hide()
			continue
		_place(b, x + i * pitch, h - 96, pitch - 6, pitch - 6, "")
	_place(pack, x + pitch * length + 4, h - 96, pitch - 6, pitch - 6, "Backpack  [B]")
	var base := h - 226 if portrait else h - 18
	for i in nearby.size():
		if i >= options.size():
			nearby[i].hide()
		else:
			var label: String = options[i].label
			_place(nearby[i], w - 283, base - (i + 1) * 49, 265, 45, label)
	sheet.queue_redraw()


func _process(delta: float) -> void:
	age += delta
	if reward_left > 0:
		reward_left -= delta
		sheet.queue_redraw()
	if toast_left > 0:
		toast_left -= delta
	# Animate cooldowns smoothly between authoritative snapshots.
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
	sheet.draw_colored_polygon(p, bg)
	sheet.draw_polyline(p, DARK, 4.0, true)
	sheet.draw_polyline(p, edge, 1.35, true)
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
	_box(r, GOLD if b.is_hovered() or info.leader == i else BRASS)
	var crest := Rect2(x + 6, y + 6, 52, 52)
	sheet.draw_texture_rect(PORTRAITS.get(m.get("hero_id", ""), CRESTS[i]), crest, false)
	var tip := crest.get_center()
	sheet.draw_arc(tip, 26, 0, TAU, 32, GOLD if info.leader == i else BRASS, 2, true)
	if not touch:
		var badge := Rect2(x - 3, y + 45, 26, 20)
		_box(badge, GOLD if info.leader == i else BRASS, INK, 3)
		_text(badge, "F%d" % (i + 1), 13, GOLD if info.leader == i else LIGHT)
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
	_text(
		Rect2(x + 150, y + 1, 90, 23),
		m.status if m.status else m.role,
		14,
		accent,
		HORIZONTAL_ALIGNMENT_RIGHT
	)
	for resource in 2:
		var life := resource == 0
		var bar := Rect2(x + 65, y + 26 + resource * 17, 173, 15)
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


func _target() -> void:
	var r := target.get_rect()
	if foe.is_empty():
		_box(r, GOLD if target.is_hovered() else BRASS)
		_text(r, "Tap to select enemy" if touch else "Tab    ·    Select enemy", 16, GOLD)
		return
	_box(r, GOLD if target.is_hovered() else Color("da8055"))
	if sheet.size.x > 860:
		_scrolls(r, 42)
	var x := r.position.x
	var y := r.position.y
	_text(
		Rect2(x + 9, y + 4, 265, 28),
		"%s   ·   Lv %d" % [foe.name, foe.level],
		19,
		Color("ffd2ad"),
		HORIZONTAL_ALIGNMENT_LEFT
	)
	_text(Rect2(x + 272, y + 5, 64, 25), "Next  ›" if touch else "TAB  ›", 14, GOLD)
	var bar := Rect2(x + 10, y + 34, 324, 17)
	_bar(bar, foe.hp, foe.max_hp, Color("ba3732"))
	_text(bar, "%d / %d" % [foe.hp, foe.max_hp], 14, Color.WHITE)
	var status: String = foe.status
	if foe.get("phase", 1) > 1:
		status = ("Phase %d" % foe.phase) + ("    ·    " + status if status else "")
	_text(Rect2(x + 8, y + 52, 328, 19), status, 13, GOLD)
	_cast(Rect2(x + 24, y + 78, 296, 27), foe, Color("d76224"))


func _cooldown(r: Rect2, fraction: float, seconds: float) -> void:
	var c := r.get_center()
	var p := PackedVector2Array([c])
	var steps := maxi(1, ceili(48 * fraction))
	for i in steps + 1:
		var turn := Vector2.UP.rotated(TAU * fraction * i / steps)
		var d := r.size.x * 0.5 / maxf(absf(turn.x), absf(turn.y))
		p.append(c + turn * d)
	sheet.draw_colored_polygon(p, Color("050711cf"))
	sheet.draw_line(c, p[-1], GOLD, 1.5, true)
	_text(r, "%.1f" % seconds if seconds < 2 else str(ceili(seconds)), 23, Color.WHITE)


func _icon(b: Button, id: String, key: String, locked: bool) -> void:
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
	if touch:
		return
	var badge := Rect2(r.position.x - 2, r.position.y - 3, 20, 20)
	_box(badge, BRASS, INK, 3)
	_text(badge, key, 14)


func _tooltip() -> void:
	if hovered < 0 or hovered >= skills.size() or info.cast:
		return
	var s: Dictionary = skills[hovered]
	var r := hotkeys[hovered].get_rect()
	var x := clampf(r.get_center().x - 205, 10, sheet.size.x - 420)
	var y := r.position.y - 140
	var who: String = info.party[int(s.owner)].name if s.owner < info.party.size() else ""
	var cost: String = "%d mana  ·  %.1fs cooldown" % [s.cost, s.cooldown]
	if s.duration > 0:
		cost += "  ·  %.1fs cast" % s.duration
	_box(Rect2(x, y, 410, 131), GOLD)
	_text(Rect2(x + 10, y + 6, 390, 24), "%s     [%d]" % [s.name, hovered + 1], 18, GOLD)
	var first: String = s.description
	var second := ""
	while (
		first.contains(" ")
		and font.get_string_size(first, HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x > 390
	):
		var split := first.rfind(" ")
		second = first.substr(split) + second
		first = first.left(split)
	_text(Rect2(x + 10, y + (42 if second.is_empty() else 31), 390, 22), first, 14, LIGHT)
	_text(Rect2(x + 10, y + 52, 390, 22), second.strip_edges(), 14, LIGHT)
	_text(Rect2(x + 10, y + 78, 390, 21), cost, 14, Color("87d3ff"))
	var detail := _requirement(s) if s.locked else who
	if not s.locked and s.get("range", 0) > 0:
		detail += "   ·   %.1f m" % s.range
	_text(Rect2(x + 10, y + 100, 390, 23), detail, 14, Color("ff9a79") if s.locked else GOLD)


func _hotbar() -> void:
	var rail := hotkeys[0].get_rect().merge(pack.get_rect()).grow(6)
	_box(rail, BRASS, Color("100d14"))
	if sheet.size.x >= 1340:
		_scrolls(rail, 42)

	for i in mini(skills.size(), hotkeys.size()):
		var b := hotkeys[i]
		var s: Dictionary = skills[i]
		_icon(b, s.icon, str(i + 1), s.locked)
		var r := b.get_rect()
		var remaining := maxf(0, s.remaining - age)
		if remaining > 0 and s.cooldown > 0:
			_cooldown(r.grow(-3), clampf(remaining / s.cooldown, 0, 1), remaining)
		var caption := Rect2(r.position.x - 3, r.end.y + 5, r.size.x + 6, 23)
		_text(caption, s.name, 13, Color("c5b9ab") if s.locked else LIGHT)
	_icon(pack, "bag", "B", false)
	_text(
		Rect2(pack.position.x - 4, pack.position.y + pack.size.y + 5, pack.size.x + 8, 23),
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


func _guide() -> void:
	var area := journal_button.get_rect()
	var header := Rect2(area.position, Vector2(area.size.x, 39))
	_box(header, GOLD if journal_button.is_hovered() else BRASS)
	_box(fold.get_rect(), GOLD if fold.is_hovered() else BRASS)
	_text(fold.get_rect(), "+" if collapsed else "−", 20, GOLD)
	var caption := "Journal" if tracked.is_empty() or collapsed else str(tracked.name)
	_text(header.grow(-4), ("J  ·  " if not touch else "") + caption, 15, GOLD)
	if collapsed:
		return
	var objective: String = info.objective
	if not tracked.is_empty():
		objective = tracked.label if tracked.get("ready", false) else tracked.objective
		objective = str(tracked.progress).replace(" ", "") + "    " + objective
	area = Rect2(area.position + Vector2(0, 44), Vector2(276, 22))
	var next := ""
	while (
		objective.contains(" ")
		and font.get_string_size(objective, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x > area.size.x
	):
		var split := objective.rfind(" ")
		next = objective.substr(split) + next
		objective = objective.left(split)
	_text(area, objective, 15, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	area.position.y += 21
	_text(area, next.strip_edges(), 15, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	area.position.y += 35
	var hint := PackedStringArray()
	if info.get("story") and info.story.get("id", "") and not foe:
		hint.append("Open the journal to find the next")
		hint.append("goal or leave this mission.")
	elif touch:
		hint.append("Drag the stick or tap to travel.")
		hint.append("Tap enemies to focus attacks." if foe else "Tap a name to visit or gather.")
		hint.append("Tap the map or bag to explore.")
	elif foe:
		hint.append("Click foe or Tab to switch targets")
		hint.append("1–9   Skills    ·    F1–F3   Lead")
		hint.append("Auto-attack in range    ·    Esc   Clear")
	else:
		hint.append("Click or WASD to travel")
		hint.append("Click names to visit    ·    E   Interact")
		hint.append("M   Map    ·    B   Bag    ·    R   Roster")
	for line in hint:
		if touch and area.end.y > joystick.position.y - 4:
			break
		_text(area, line, 14, Color("ecdfc7"), HORIZONTAL_ALIGNMENT_LEFT)
		area.position.y += 22


func _reward() -> void:
	var size := sheet.size
	var rise := clampf((reward_left - 2.54) / 0.26, 0, 1) * 12
	var r := Rect2(size.x * 0.5 - 223, size.y - 238 + rise, 446, 60)
	if size.x < 940:
		r.position.y -= 128 + options.size() * 49
	_box(r, reward_color)
	sheet.draw_texture_rect(reward_art, Rect2(r.position + Vector2(7, 6), Vector2(48, 48)), false)
	_text(
		Rect2(r.position + Vector2(65, 4), Vector2(370, 26)),
		reward_title,
		17,
		reward_color,
		HORIZONTAL_ALIGNMENT_LEFT
	)
	_text(
		Rect2(r.position + Vector2(65, 29), Vector2(370, 25)),
		reward_detail,
		14,
		LIGHT,
		HORIZONTAL_ALIGNMENT_LEFT
	)
	sheet.draw_line(
		r.position + Vector2(6, 58),
		r.position + Vector2(6 + 434 * reward_left / 2.8, 58),
		reward_color,
		2
	)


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
	_text(light.get_rect(), "Sky" if touch else "L  ·  Sky", 15)
	_target()
	var area := Rect2(14, march.position.y + 48, 285, 25)
	_text(area, "Lv %d   ·   %d XP" % [info.level, info.xp], 15, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
	_guide()
	if touch:
		_draw_stick()
	for i in options.size():
		var b := nearby[i]
		_box(b.get_rect(), GOLD if b.is_hovered() else BRASS)
		_text(
			b.get_rect().grow(-4),
			("E   ·   " if i == 0 and not touch else "") + options[i].label,
			15
		)
	_hotbar()
	_cast(Rect2(w * 0.5 - 153, h - 135, 306, 25), info, Color("346ab3"))
	if (
		not collapsed
		and tracked
		and tracked.objective != info.objective
		and not foe
		and not info.cast
		and hovered < 0
		and toast_left <= 0
	):
		_text(Rect2(w * 0.5 - 280, h - 137, 560, 26), info.objective, 16, GOLD)
	if toast_left > 0 and toast and hovered < 0:
		var r := Rect2(w * 0.5 - 282, h - 172, 564, 30)
		if w < 940:
			r.position.y -= 128 + options.size() * 49
		_text(r, toast, 17, GOLD)

	if reward_left > 0 and hovered < 0:
		_reward()
	_tooltip()
