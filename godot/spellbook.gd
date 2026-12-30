extends Control

signal inspect_technique(index: int)
signal inspect_talents

const HUD := preload("res://field_hud.gd")
const GUIDE := preload("res://power_guide.gd")
const FRAME := preload("res://grimoire.gd")
const FOLIO := preload("res://folio.gd")
const GOLD := Color("ffdf9a")
const PAPER := Color("eed7a2")
const INK := Color("322016")
const BROWN := Color("6a4020")
const RED := Color("872b17")
const GREEN := Color("1a583f")
const FALLBACK := {"passive":"roots", "duet":"chain", "link":"song", "technique":"oath", "lesson":"pearl_return", "talent":"gem"}
const LABELS := {"basic":"Basic attack", "apprentice":"Class attack", "signature":"Signature", "ability":"Class skill", "rhythm":"Follow-through", "duet":"Party combo", "link":"Party combo", "talent":"Training", "lesson":"Council lesson", "technique":"Technique"}
var tabs := HBoxContainer.new()
var prompt := Label.new()
var scroll := ScrollContainer.new()
var path := Control.new()
var inspector := ScrollContainer.new()
var notes := VBoxContainer.new()
var entries: Array = []
var techniques: Array = []
var subject := ""
var track := 0
var expanded := -1
var bindings := {}
var training := 0
var compact := false
var pages: Array[Rect2] = []
var visible_indices: Array[int] = []
var ink := NoiseTexture2D.new()
var paper := GradientTexture2D.new()


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	var grain := FastNoiseLite.new()
	grain.frequency = .015
	grain.fractal_octaves = 6
	ink.noise = grain
	ink.width = 512
	ink.height = 384
	ink.changed.connect(queue_redraw)
	paper.gradient = Gradient.new()
	paper.gradient.colors = PackedColorArray([Color("b7884e"), Color("e9ca8e"), Color("fff1c6"), Color("f3ddad"), Color("bb905c")])
	paper.gradient.offsets = PackedFloat32Array([0., .04, .32, .91, 1.])
	add_child(tabs)
	for title in ["Spells", "Class tree", "Training", "Lessons"]:
		var tab := Button.new()
		FRAME.button(tab, title)
		tab.custom_minimum_size.y = 41
		tab.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		tab.pressed.connect(_open.bind(tabs.get_child_count()))
		tabs.add_child(tab)
	add_child(prompt)
	prompt.add_theme_color_override("font_color", INK)
	prompt.add_theme_font_size_override("font_size", 16)
	prompt.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	prompt.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	for pane in [scroll, inspector]:
		add_child(pane)
		pane.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
		pane.follow_focus = true
	scroll.add_child(path)
	path.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	path.draw.connect(_connections)
	path.resized.connect(_arrange)
	inspector.add_child(notes)
	notes.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	notes.add_theme_constant_override("separation", 7)
	resized.connect(_layout)
	_layout()


func _layout() -> void:
	compact = size.x < 695
	tabs.position = Vector2(0, 0)
	tabs.size = Vector2(size.x, 42)
	var page := Rect2(0, 51, size.x, maxf(180., size.y - 51.))
	if compact:
		var split := floorf(page.size.y * .55)
		pages = [Rect2(page.position, Vector2(size.x, split - 3)), Rect2(0, 54 + split, size.x, page.size.y - split - 3)]
	else:
		var mid := floorf(size.x * .54)
		pages = [Rect2(0, 51, mid - 2, page.size.y), Rect2(mid + 2, 51, size.x - mid - 2, page.size.y)]
	prompt.position = pages[0].position + Vector2(14, 10)
	prompt.size = Vector2(pages[0].size.x - 28, 29)
	scroll.position = pages[0].position + Vector2(19, 47)
	scroll.size = pages[0].size - Vector2(38, 64)
	inspector.position = pages[1].position + Vector2(29, 23)
	inspector.size = pages[1].size - Vector2(58, 46)
	_arrange()
	queue_redraw()


func _draw() -> void:
	for i in pages.size():
		var page := pages[i]
		draw_style_box(FRAME.plate(Color("492714"), Color("e1b974"), 6), page)
		var area := page.grow(-4.)
		draw_texture_rect(paper, area, false)
		draw_texture_rect(ink, area, false, Color(1., .77, .42, .22))
		draw_rect(area.grow(-5.), Color("865521aa"), false, 1.)
		for x in [area.position.x + 5, area.end.x - 5]:
			for y in [area.position.y + 5, area.end.y - 5]:
				var a := Vector2(x, y)
				var u := Vector2.RIGHT * signf(area.get_center().x - x)
				var v := Vector2.DOWN * signf(area.get_center().y - y)
				draw_polyline(PackedVector2Array([a + u * 24, a + u * 9 + v * 4, a + v * 9 + u * 4, a + v * 24]), BROWN, 1.4, true)
				draw_circle(a + (u + v) * 3., 2., BROWN, true, -1, true)
		if i == 0:
			draw_line(page.position + Vector2(20, 41), Vector2(page.end.x - 20, page.position.y + 41), Color("956137aa"), 1.)
	if not compact and pages:
		var x := pages[0].end.x + 2.
		for i in 14:
			var y := 66. + (pages[0].size.y - 30.) * i / 13.
			draw_line(Vector2(x - 7, y), Vector2(x + 7, y + 2), Color("492d18"), 4., true)
			draw_line(Vector2(x - 7, y - 1), Vector2(x + 7, y + 1), Color("e0b26e"), 1., true)


func _open(index: int) -> void:
	track = index
	expanded = -1
	scroll.scroll_vertical = 0
	_render()


func refresh(hero: Dictionary, skills: Array, keys: String) -> void:
	var talents: Dictionary = hero.get("talents", {})
	var updated: Array = talents.get("roadmap", [])
	var choices: Array = talents.get("techniques", [])
	var id: String = hero.get("id", "") + "/" + hero.get("trait", "")
	var hotkeys := {}
	for i in mini(skills.size(), keys.length()):
		if skills[i].get("learned", false):
			hotkeys[skills[i].name] = keys[i]
	var xp := int(talents.get("xp", 0))
	if id == subject and entries == updated and techniques == choices and bindings == hotkeys and training == xp:
		return
	var changed := id != subject
	subject = id
	entries = updated
	techniques = choices
	bindings = hotkeys
	training = xp
	if changed:
		_open(0)
	else:
		_render()


func _gate(e: Dictionary) -> String:
	var parts := PackedStringArray()
	if e.get("level", 0) > 0:
		parts.append("Lv %d" % e.level)
	if e.get("xp", 0) > 0:
		parts.append("%d XP" % e.xp)
	if e.get("party", 0) > 1:
		parts.append("%d heroes" % e.party)
	return "  ·  ".join(parts)


func _art(e: Dictionary) -> Texture2D:
	var key: String = e.get("icon", FALLBACK.get(e.kind, "gem"))
	return HUD.ICONS.get(key, HUD.ART.get(key, HUD.ART.gem))


static func _maneuver(e: Dictionary) -> bool:
	return str(e.get("id", "")).begins_with("art_")


static func skill_label(e: Dictionary) -> String:
	if _maneuver(e):
		return "Class mastery" if e.get("replaces") else "Class skill"
	if e.get("id") == "mend":
		if e.kind == "basic":
			return "Basic heal"
		if e.kind == "apprentice":
			return "Class heal"
	return LABELS.get(e.kind, e.kind.capitalize())


func _status(e: Dictionary) -> String:
	if not e.learned:
		return "Available" if e.kind == "lesson" and not e.get("requirement") else "Locked"
	if e.kind == "lesson":
		return "Chosen"
	if e.kind in ["talent", "technique"]:
		return "Earned"
	if (e.kind in ["basic", "apprentice"] or _maneuver(e)) and entries.any(func(a): return a.get("replaces") == e.name and a.learned):
		return "Upgraded"
	var key: String = bindings.get(e.name, "")
	return "Key " + key if key else "Learned"


func _render() -> void:
	for row in path.get_children():
		path.remove_child(row)
		row.queue_free()
	visible_indices.clear()
	for i in tabs.get_child_count():
		var b := tabs.get_child(i)
		b.add_theme_stylebox_override("normal", FRAME.plate(Color("702016"), GOLD) if i == track else FRAME.plate(Color("211a14"), FRAME.BRASS))
		b.add_theme_color_override("font_color", GOLD if i == track else Color("dcc7a1"))
	prompt.text = "Loading abilities…" if entries.is_empty() else ["All abilities", "Class progression", "%d training XP" % training, "Choose one at your homeland council"][track]
	var upcoming := -1
	var current_move := -1
	for i in entries.size():
		var e: Dictionary = entries[i]
		var group := 3 if e.kind == "lesson" else 2 if e.kind in ["talent", "technique"] else 0
		if track == 1:
			if e.kind not in ["basic", "apprentice", "signature"] and not _maneuver(e):
				continue
		elif group != track:
			continue
		if track == 1 and _maneuver(e) and e.learned:
			current_move = i
		if e.get("next", false) or track == 2 and upcoming < 0 and not e.learned:
			upcoming = i
			if track == 0:
				prompt.text = "Next   ·   %s   ·   %s" % [e.name, _gate(e)]
		visible_indices.append(i)
		var button := Button.new()
		button.flat = true
		button.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
		button.accessibility_name = e.name + " " + _gate(e) + " " + _status(e)
		button.accessibility_description = e.detail
		button.add_theme_stylebox_override("hover", StyleBoxEmpty.new())
		button.add_theme_stylebox_override("pressed", StyleBoxEmpty.new())
		button.add_theme_stylebox_override("focus", FRAME.plate(Color.TRANSPARENT, BROWN))
		path.add_child(button)
		button.pressed.connect(_inspect.bind(i))
		button.focus_entered.connect(_focus_entry.bind(i))
		button.draw.connect(_draw_entry.bind(button, i))
		button.mouse_entered.connect(button.queue_redraw)
		button.mouse_exited.connect(button.queue_redraw)
	if track == 1:
		for i in techniques.size():
			var b := Button.new()
			FRAME.button(b, techniques[i].name)
			b.add_theme_font_size_override("font_size", 15)
			b.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			b.tooltip_text = techniques[i].detail
			b.pressed.connect(inspect_technique.emit.bind(i))
			path.add_child(b)
	if expanded not in visible_indices:
		expanded = visible_indices.front() if visible_indices else -1
		if current_move >= 0:
			expanded = current_move
		elif track < 2:
			for i in visible_indices:
				if entries[i].learned and _status(entries[i]) != "Upgraded":
					expanded = i
					if entries[i].kind in ["basic", "apprentice", "signature"]:
						break
		elif upcoming >= 0:
			expanded = upcoming
	_arrange()
	_inspect(expanded)
	if track in [1, 2] and expanded >= 0:
		_reveal_entry.call_deferred()


func _reveal_entry() -> void:
	if track in [1, 2] and expanded in visible_indices and is_visible_in_tree():
		scroll.ensure_control_visible(path.get_child(visible_indices.find(expanded)))


func _primary_count() -> int:
	var first := visible_indices.find_custom(func(i): return _maneuver(entries[i]))
	return visible_indices.size() if first < 0 else first


func _arrange() -> void:
	var w := path.size.x
	var twocol := w >= 425 and track != 1 and track != 3
	var step := 69. if twocol else 63.
	var n := visible_indices.size()
	var main := _primary_count() if track == 1 else n
	var h := 0.
	for i in main:
		var b := path.get_child(i) as Button
		if track == 1:
			h = i * 83.
			b.position = Vector2(w * .14, h)
			b.size = Vector2(w * .72, 63)
		else:
			h = floorf(i / 2.) * step if twocol else i * step
			var col := floorf(w * .5) if twocol else w
			b.position = Vector2((i % 2) * col if twocol else 0., h)
			b.size = Vector2(maxf(1., col - 3.), step - 3.)
	h = h + step if n else 0.
	if track == 1:
		h += 26.
		for i in techniques.size():
			var option := path.get_child(n + i) as Button
			option.position = Vector2(i * w * .5 + 3., h)
			option.size = Vector2(maxf(1., w * .5 - 6.), 51.)
		if techniques:
			h += 65.
		for i in range(main, n):
			var b := path.get_child(i) as Button
			b.position = Vector2(w * .14, h)
			b.size = Vector2(w * .72, 63)
			h += 83.
	path.custom_minimum_size.y = h
	path.queue_redraw()


func _connections() -> void:
	if track != 1 or visible_indices.is_empty():
		return
	var w := path.size.x
	var main := _primary_count()
	var bottom := (main - 1) * 83. + 63.
	for i in visible_indices.size() - 1:
		if i == main - 1:
			continue
		var p := Vector2(w * .5, path.get_child(i).position.y + 63.)
		path.draw_line(p, p + Vector2.DOWN * 20., BROWN, 3., true)
		path.draw_circle(p + Vector2.DOWN * 10., 4., BROWN, true, -1, true)
	if techniques.size() == 2:
		var mid := bottom + 13.
		path.draw_line(Vector2(w * .5, bottom), Vector2(w * .5, mid), BROWN, 2.)
		path.draw_line(Vector2(w * .25, mid), Vector2(w * .75, mid), BROWN, 2.)
		for f in [.25, .75]:
			path.draw_line(Vector2(w * f, mid), Vector2(w * f, bottom + 26.), BROWN, 2.)


func _draw_entry(b: Button, index: int) -> void:
	var e: Dictionary = entries[index]
	var chosen := expanded == index
	var rect := Rect2(Vector2.ZERO, b.size)
	var color := GREEN if e.learned else RED
	if track == 1 or chosen or b.is_hovered():
		b.draw_style_box(FRAME.plate(Color("813f1c34") if chosen else Color("fff4cc60"), RED if chosen else Color("9f7849"), 4), rect.grow(-1.))
	else:
		b.draw_line(Vector2(3, b.size.y - 1), b.size - Vector2(4, 1), Color("69431838"))
	var center := b.size.y * .5
	var icon := Rect2(9, center - 22., 44., 44.)
	b.draw_style_box(FRAME.plate(Color("231615"), GOLD if chosen else BROWN), icon.grow(3.))
	b.draw_texture_rect(_art(e), icon, false, Color.WHITE if e.learned else Color("a1a0a0"))
	var rank := ["basic", "apprentice", "signature"].find(e.kind) + 1
	if rank:
		for i in rank:
			var mark := Vector2(icon.get_center().x + (i - .5 * (rank - 1)) * 10., icon.end.y)
			var corners := PackedVector2Array([mark + Vector2.UP * 5, mark + Vector2.RIGHT * 5, mark + Vector2.DOWN * 5, mark + Vector2.LEFT * 5, mark + Vector2.UP * 5])
			b.draw_colored_polygon(corners.slice(0, 4), GOLD if e.learned else Color("ab9376"))
			b.draw_polyline(corners, INK, 1.5, true)
	if not e.learned:
		var p := icon.end - Vector2(4, 4)
		b.draw_arc(p + Vector2.UP * 3., 4., PI, TAU, 14, INK, 3., true)
		b.draw_rect(Rect2(p - Vector2(7, 3), Vector2(14, 11)), INK)
		b.draw_rect(Rect2(p - Vector2(6, 2), Vector2(12, 9)), GOLD)
		b.draw_circle(p + Vector2.DOWN * 2., 1.6, INK)
	var font := get_theme_default_font()
	var width := b.size.x - 70.
	var fs := 17
	while fs > 13 and font.get_string_size(e.name, HORIZONTAL_ALIGNMENT_LEFT, -1, fs).x > width:
		fs -= 1
	b.draw_string(font, Vector2(64, center - 2), e.name, HORIZONTAL_ALIGNMENT_LEFT, width, fs, INK)
	var hint := _gate(e)
	if e.kind == "lesson":
		hint = "Council"
	var status := _status(e)
	if hint and font.get_string_size(hint + "  ·  " + status, HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x <= width:
		hint += "  ·  " + status
	b.draw_string(font, Vector2(64, center + 19), hint if hint else status, HORIZONTAL_ALIGNMENT_LEFT, width, 14, color)


func _note(value: String, color: Color, px: int, heading := false) -> void:
	if not value:
		return
	var label := Label.new()
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.text = value
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.add_theme_color_override("font_color", color)
	label.add_theme_font_size_override("font_size", px)
	if heading:
		FOLIO.heading(label)
	notes.add_child(label)


func _focus_entry(index: int) -> void:
	if get_viewport().gui_get_focus_owner() and Input.is_key_pressed(KEY_TAB):
		_inspect(index)


func _inspect(index: int) -> void:
	expanded = index
	for button in path.get_children():
		button.queue_redraw()
	for child in notes.get_children():
		notes.remove_child(child)
		child.queue_free()
	inspector.scroll_vertical = 0
	if index < 0:
		return
	var e: Dictionary = entries[index]
	var crest := Control.new()
	crest.custom_minimum_size.y = 78. if compact else 111.
	crest.draw.connect(func():
		var center := crest.size * .5
		var r := center.y - 7.
		for k in [r, r - 4., r - 11.]:
			crest.draw_arc(center, k, 0., TAU, 72, Color("905e2f"), 1.5, true)
		for side in [-1., 1.]:
			var u: Vector2 = Vector2.RIGHT * side
			crest.draw_line(center + u * r, center + u * (center.x - 6.), BROWN, 1., true)
			for j in 3:
				var p := center + u * (r + 8 + j * 10)
				crest.draw_circle(p, 4. - j, BROWN, true, -1, true)
		var rect := Rect2(center - Vector2.ONE * r * .71, Vector2.ONE * r * 1.42)
		crest.draw_style_box(FRAME.plate(INK, BROWN, 6), rect.grow(4.))
		crest.draw_texture_rect(_art(e), rect, false)
	)
	notes.add_child(crest)
	_note(e.name, RED, 23 if compact else 27, true)
	_note("%s    ·    %s" % [skill_label(e), _status(e)], GREEN if e.learned else RED, 16)
	var stats := {"cost": 0, "cooldown": 0, "duration": 0}
	stats.merge(e, true)
	_note("    ·    ".join(GUIDE.costs(stats)), BROWN, 16)
	var rule := Control.new()
	rule.custom_minimum_size.y = 10
	rule.draw.connect(func():
		var center := rule.size * .5
		for side in [-1., 1.]:
			var u: Vector2 = Vector2.RIGHT * side
			rule.draw_line(center + u * 9., center + u * center.x * .82, Color("ac7135"), 1., true)
		rule.draw_circle(center, 4., RED, true, -1, true)
	)
	notes.add_child(rule)
	_note(e.detail, INK, 18)
	if e.get("replaces"):
		_note("Replaces " + e.replaces, BROWN, 16)
	if e.get("requirement"):
		_note(e.requirement, RED, 16)
	elif _gate(e):
		_note(_gate(e), BROWN if e.learned else RED, 16)
	if e.kind == "talent":
		var open := Button.new()
		FRAME.button(open, "View talent trees   N")
		open.custom_minimum_size.y = 44
		open.pressed.connect(inspect_talents.emit)
		notes.add_child(open)
