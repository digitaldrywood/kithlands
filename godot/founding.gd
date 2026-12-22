extends CanvasLayer
## First-run choices are staged locally. Only the final selection is sent.
signal ordered(id: String)


# Only the turntable runs in slow motion. A preview never submits a field
# command, changes the time scale, or needs an enemy to aim at.
class PreviewActor extends "res://field_actor.gd":
	signal sampled
	var practicing := false
	var healing := false

	var _effects: Node3D
	var _quiet := false

	func _ready() -> void:
		spell_release.connect(_release_lesson)
		mend_release.connect(_release_lesson)

	func _release_lesson(point: Vector3, color: Color) -> void:
		if not practicing or _quiet or not point.is_finite():
			return
		if not _effects:
			_effects = preload("res://feedback.gd").new()
			_effects.top_level = true
			add_child(_effects)
		var shot := ""
		var target := global_position + Vector3.UP * anchor_height * .5
		if not healing:
			var bow: bool = bones.volley.active
			shot = "arrow" if bow else "ember"
			target = point + global_basis.z.normalized() * 3.6
			if bow:
				target -= Vector3.UP * (4. * bones.volley.lift)
		var flight: Tween = _effects.spell(point, target, color, healing, false, Callable(), null, shot)
		if not healing:
			flight.set_speed_scale(.36 if shot == "arrow" else .51)

	func _clear_lesson() -> void:
		if _effects:
			for stream in _effects.get_children():
				stream.hide()
				stream.queue_free()

	func play_lesson(heal: bool, quiet: bool) -> void:
		if practicing:
			return
		_clear_lesson()
		_quiet = quiet
		healing = heal
		practicing = true
		gesture("mend" if heal else "attack")

	func progress() -> float:
		return bones.support.phase if healing else 1. - attack

	func cancel_lesson() -> void:
		_clear_lesson()
		if not practicing:
			return
		practicing = false
		attack = 0.
		bones.swing_clock = 0.
		if healing:
			bones.support = preload("res://field_support.gd").new()
		if weave:
			weave.clear()

	func _process(dt: float) -> void:
		if practicing:
			dt *= .84 if healing else .51
		super._process(dt)
		if practicing:
			practicing = bones.support.mending() or attack > 0.
			sampled.emit()


const HUD := preload("res://field_hud.gd")
const CLASS_PICKER := preload("res://class_picker.gd")
const STAGE := preload("res://hero_stage.gd")
const ARMOR_VIEW := 2.4
const FULL_VIEW := .91
const GOLD := Color("f8cf88")
const EDGE := Color("886e49")
const MILK := Color("fff5da")
const DIM := Color("afc7d0")
const INK := Color("080f19")
const ROLE := {"Tank": "86cdff", "Healer": "8fe5bd", "DPS": "ffab78"}
var studio := HUD.CAMEO.new()
var panel := Control.new()
var backdrop := ColorRect.new()
var hall := ShaderMaterial.new()
var display := FontVariation.new()
var turns: Array[Button] = []
var figures := SubViewport.new()
var starting_level: int
var palette: Array = []
var appearance := [0, 0, 0, 0, 0, 0]
var editing := false
var edit_button: Button
var zoom_button: Button
var armor_button: Button
var compare_button: Button
var comparisons: Array[Button] = []
var compare_tabs: Array[Button] = []
enum Comparison { OUTFITS, STATS, SKILLS, RACES }
var catalog := {}
var careers := {}
var matches: Array[Button] = []
var browsing := ""
var showing_career: bool:
	get:
		return comparing and comparison == Comparison.RACES and not browsing.is_empty()
var browse_button: Button
enum SkillStage { START, UPGRADE, PARTY }
var skill_tabs: Array[Button] = []
var skill_labels: Array[String] = []
var skill_stage := SkillStage.START
const PAGES := ["Outfits", "Stats", "Skills", "All classes"]
var comparison := Comparison.STATS
var outfits: bool:
	get:
		return comparison == Comparison.OUTFITS
var alternate := 1
var twin: PreviewActor
var inspect_pair: Button
var turn_pair: Button
var pair_zoom := 1.
var resume_pair_zoom := 0.
var next_outfit: Button
var take_outfit: Button
var comparing := false
var heritage_button: Button
var heritage := false
var keyboard_navigation := false
var homeland_button: Button
var back_to_classes: Button
var exploring := false
var workshops := {}
var artisans := {}
var adjustments: Array[Button] = []
var tools: Array[Button] = []
var drafts := {}
var history := {}
var height := 3.19
var portrait_span := .78
var zoom := 1.0
var zoom_in_button := MOUSE_BUTTON_WHEEL_DOWN
var studio_ambient := 0.0
var preview := TextureRect.new()
var arrival := Button.new()
var crop := Control.new()
var camera := Camera3D.new()
var actor: PreviewActor
var practice: Button
var manual_angle := false
var reduced_motion := false
var framing := 0.
var resume_zoom := 0.
var portrait := false
var tall_portrait := false
var ancestry_space := 0.
var roster: Array = []
var index := -1
var path := 0
var homes := {}
var heroes: Array[Button] = []
var race_names: Array[String] = []
var classes: Array[Button] = []
var headwear: Array = [{"id": "", "name": "None"}]
var accessory := 0
var style_buttons: Array[Button] = []
var begin: Button
var shade := GradientTexture2D.new()
var card := Rect2()
var panorama: Texture2D
var turn := 0.22
var drag := false
var preview_touches := {}
var pinch_span := 0.
var pinch_zoom := 1.
var bold := FontVariation.new()
var regular: Font
var tint := Color("80e2e8")
var nickname := LineEdit.new()
var _head: MeshInstance3D
var crest_clearance := 0.
var _format := RegEx.new()
var _valid := true
var _name_hint := ""

var _returned_at := -1000


func _ready() -> void:
	layer = 68
	shade.gradient = Gradient.new()
	shade.gradient.colors = PackedColorArray([Color(INK, 0.81), Color(INK, 0.64), Color(INK, 0.97)])
	shade.gradient.offsets = PackedFloat32Array([0, 0.56, 1.0])
	shade.fill_to = Vector2.DOWN
	regular = ThemeDB.fallback_font
	bold.base_font = regular
	bold.variation_embolden = 0.75
	add_child(backdrop)
	display.base_font = preload("res://type/Cinzel.ttf")
	display.variation_opentype = {
		TextServerManager.get_primary_interface().name_to_tag("wght"): 650
	}
	hall.shader = preload("res://ancestry_hall.gdshader")
	backdrop.material = hall
	backdrop.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(panel)
	studio.drafts_only = true
	studio.draft_changed.connect(panel.queue_redraw)
	add_child(studio)
	panel.draw.connect(_draw_screen)
	panel.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	for i in 9:
		heroes.append(_button(_choose.bind(i)))
	browse_button = _button(_browse_class.bind(""))
	browse_button.accessibility_name = "Find a race by class"
	compare_button = _button(_toggle_comparison)
	compare_button.accessibility_name = "Compare starting equipment and stats"
	next_outfit = _button(_cycle_outfit)
	take_outfit = _button(_take_outfit)
	next_outfit.hide()
	take_outfit.hide()
	for label in PAGES:
		var tab := _button(_browse_class.bind("") if compare_tabs.size() == Comparison.RACES else _compare_page.bind(compare_tabs.size()))
		tab.accessibility_name = "Compare " + label.to_lower()
		tab.hide()
		compare_tabs.append(tab)
	for stage in SkillStage.size():
		var tab := _button(_set_skill_stage.bind(stage))
		tab.hide()
		skill_tabs.append(tab)
	practice = _button(_practice)
	practice.draw.connect(_draw_play)
	STAGE.setup(self, figures, camera)
	studio_ambient = camera.environment.ambient_light_energy
	panel.add_child(crop)
	crop.clip_contents = true
	crop.add_child(preview)
	preview.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	preview.texture = figures.get_texture()
	preview.mouse_default_cursor_shape = Control.CURSOR_DRAG
	preview.gui_input.connect(_rotate)
	preview.tooltip_text = "Drag to turn. Pinch or scroll to zoom."
	preview.visibility_changed.connect(_reset_gesture)
	crop.add_child(arrival)
	arrival.set_anchors_preset(Control.PRESET_CENTER)
	arrival.size = Vector2(310, 70)
	arrival.position = (crop.size - arrival.size) / 2
	arrival.add_theme_font_size_override("font_size", 20)
	arrival.add_theme_color_override("font_disabled_color", MILK)
	arrival.add_theme_stylebox_override("disabled", _style(INK, EDGE, 8))
	arrival.add_theme_constant_override("icon_max_width", 54)
	arrival.pressed.connect(_request_hero)
	arrival.hide()
	inspect_pair = _button(func(): _frame_pair(1. if pair_zoom > 1. else 1.85))
	inspect_pair.hide()
	turn_pair = _button(_flip_pair)
	turn_pair.hide()
	edit_button = _button(_toggle_style)
	zoom_button = _button(_toggle_zoom)
	armor_button = _button(_toggle_armor)
	for button in [armor_button, zoom_button]:
		button.draw.connect(_draw_phone_inspect.bind(button))
	heritage_button = _button(_toggle_homeland.bind(true))
	homeland_button = _button(_toggle_homeland.bind(false))
	homeland_button.accessibility_name = "Explore homeland"
	back_to_classes = _button(_return_to_classes)
	back_to_classes.accessibility_name = "Back to classes"
	back_to_classes.hide()
	for direction in [-1, 1]:
		var control := _button(_spin.bind(direction))
		control.tooltip_text = "Turn left" if direction < 0 else "Turn right"
		control.draw.connect(_draw_turn.bind(control, direction > 0))
		turns.append(control)
	for i in 6:
		for step in [-1, 1]:
			var b := _button(_adjust.bind(i, step))
			b.hide()
			adjustments.append(b)
	for label in ["Shuffle", "Undo", "Reset"]:
		var button := _button(_retouch.bind(label))
		button.accessibility_name = label + " appearance"
		button.hide()
		tools.append(button)
	_build_name()
	style_buttons.append(_button(_cycle.bind(-1)))
	style_buttons.append(_button(_cycle.bind(1)))
	begin = _button(_enter)
	begin.accessibility_name = "Begin adventure"
	nickname.accessibility_name = "Hero name"
	for i in 2:
		turns[i].accessibility_name = turns[i].tooltip_text
		style_buttons[i].accessibility_name = "Previous headwear" if i == 0 else "Next headwear"
	get_viewport().size_changed.connect(_layout)
	_layout()
	hide()


func _button(action: Callable) -> Button:
	var b := Button.new()
	panel.add_child(b)
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.pressed.connect(action)
	b.mouse_entered.connect(panel.queue_redraw)
	b.mouse_exited.connect(panel.queue_redraw)
	b.focus_entered.connect(panel.queue_redraw)
	b.focus_exited.connect(panel.queue_redraw)
	for state in ["normal", "pressed", "hover", "focus", "disabled", "hover_pressed"]:
		b.add_theme_stylebox_override(state, StyleBoxEmpty.new())
	return b


func _code() -> String:
	var result := ""
	for n in appearance:
		result += str(n)
	return result


# Preview drafts last only for this creation session. Only Begin adventure
# sends a character to the server.
func _snapshot() -> Dictionary:
	return {"look": appearance.duplicate(), "hat": accessory}


func _remember() -> void:
	if not history.has(index):
		history[index] = []
	var previous: Array = history[index]
	previous.append(_snapshot())
	if previous.size() > 30:
		previous.pop_front()


func _retouch(label: String) -> void:
	if label == "Undo":
		if not history.get(index, []):
			return
		var saved: Dictionary = history[index].pop_back()
		appearance = saved.look
		accessory = saved.hat
	else:
		_remember()
		for i in appearance.size():
			appearance[i] = (
				randi_range(0, palette[i].choices.size() - 1) if label == "Shuffle" else 0
			)
		accessory = 0
	_redress(zoom)


func _adjust(i: int, step: int) -> void:
	_remember()
	appearance[i] = posmod(appearance[i] + step, palette[i].choices.size())
	_redress(1.0 if i == 0 else 5.)


func _redress(distance: float) -> void:
	if resume_zoom > 0.:
		distance = resume_zoom
	var previous := index
	var old_turn := turn
	var adjusted := manual_angle
	index = -1
	_choose(previous)
	turn = old_turn
	manual_angle = adjusted
	if actor:
		actor.rotation.y = turn
	_zoom(distance)


func _build_catalog() -> void:
	for i in roster.size():
		for option in roster[i].classes:
			if not catalog.has(option.id):
				catalog[option.id] = {"option": option, "heroes": []}
			catalog[option.id].heroes.append(i)
	var keys := catalog.keys()
	keys.sort_custom(func(a, b):
		var left: Dictionary = catalog[a].option
		var right: Dictionary = catalog[b].option
		if left.role == right.role:
			return left.title < right.title
		return ROLE.keys().find(left.role) < ROLE.keys().find(right.role)
	)
	for key in keys:
		var b := _button(_browse_class.bind(key))
		b.accessibility_name = "%s. %d races" % [CLASS_PICKER.describe(catalog[key].option, false), catalog[key].heroes.size()]
		b.hide()
		careers[key] = b
	for i in roster.size():
		var b := _button(_take_match.bind(i))
		b.hide()
		matches.append(b)


func _browse_class(key: String) -> void:
	browsing = key
	if not comparing:
		_toggle_comparison()
	_compare_page(Comparison.RACES)
	if keyboard_navigation:
		if key.is_empty():
			careers[roster[index].classes[path].id].grab_focus()
		else:
			matches[catalog[key].heroes[0]].grab_focus()


func _take_match(i: int) -> void:
	var choice: int = roster[i].classes.find_custom(func(c): return c.id == browsing)
	if choice < 0:
		return
	_toggle_comparison()
	_choose(i)
	_specialize(choice)
	if keyboard_navigation:
		classes[choice].grab_focus()


func _layout_catalog() -> void:
	var open := comparing and comparison == Comparison.RACES
	practice.visible = not exploring and not showing_career
	compare_button.visible = not exploring and not showing_career
	begin.position = Vector2(472, 864) if portrait else Vector2(896, 601)
	begin.size = Vector2(338, 66)
	if portrait and showing_career:
		begin.position = Vector2(251, 918 + ancestry_space)
	elif tall_portrait:
		begin.position = Vector2(482, 1156 + ancestry_space)
		begin.size.y = 96
	var grid := open and browsing.is_empty()
	var n := 0
	for b in careers.values():
		b.visible = grid
		if grid:
			b.position = card.position + Vector2(9 + 223 * (n % 2), 76 + 63 * floori(n / 2.))
			b.size = Vector2(217, 58)
		n += 1
	n = 0
	for i in matches.size():
		var b := matches[i]
		b.visible = open and not grid and i in catalog[browsing].heroes
		heroes[i].disabled = showing_career and not b.visible
		heroes[i].tooltip_text = "" if showing_career else roster[i].ancestry
		heroes[i].accessibility_description = _race_hint(i) if showing_career else ""
		heroes[i].mouse_default_cursor_shape = Control.CURSOR_ARROW if heroes[i].disabled else Control.CURSOR_POINTING_HAND
		if b.visible:
			var h: Dictionary = roster[i]
			b.position = card.position + Vector2(9, 142 + 78 * n)
			b.size = Vector2(440, 73)
			b.accessibility_name = "Preview %s as %s. %s. %s" % [h.ancestry, catalog[browsing].option.title, h.passive.name, h.passive.description]
			n += 1


func _race_hint(i: int) -> String:
	var title: String = catalog[browsing].option.title
	if heroes[i].disabled:
		return "%s cannot choose %s" % [roster[i].ancestry, title]
	return "Preview %s as %s" % [roster[i].ancestry, title]


func _draw_catalog() -> void:
	var x := card.position.x
	var y := card.position.y
	var summary := "%d classes   ·   %d races" % [careers.size(), roster.size()]
	if showing_career:
		summary = "%d eligible races" % catalog[browsing].heroes.size()
	_text(summary, x + 174, y + 30, 265, 18, DIM, true)
	if browsing.is_empty():
		_text("Choose a class to see its races", x, y + 66, 458, 17, MILK, true)
		for key in careers:
			var entry: Dictionary = catalog[key]
			var c: Dictionary = entry.option
			var box := _plate(careers[key], key == roster[index].classes[path].id)
			var p := box.position
			panel.draw_texture_rect(HUD.class_icon(key), Rect2(p + Vector2(9, 9), Vector2(40, 40)), false)
			_text(c.title, p.x + 57, p.y + 24, 152, _fit_size(bold, c.title, 152, 18), MILK, true, HORIZONTAL_ALIGNMENT_LEFT)
			_text("%s  ·  %d races" % [c.role, entry.heroes.size()], p.x + 57, p.y + 45, 152, 16, Color(ROLE[c.role]), false, HORIZONTAL_ALIGNMENT_LEFT)
		return
	var c: Dictionary = catalog[browsing].option
	_text("%s  ·  %s  ·  %s" % [c.title, c.role, c.starter_armor], x, y + 71, 458, 19, Color(ROLE[c.role]), true)
	_text("%s  ·  %s" % [c.difficulty, c.playstyle], x, y + 95, 458, 17, MILK)
	var hint := "Choose a race to preview this class"
	var hover := get_viewport().gui_get_hovered_control()
	for i in roster.size():
		if heroes[i] == hover and not keyboard_navigation:
			hint = _race_hint(i)
			break
	_text(hint, x, y + 126, 458, _fit_size(bold, hint, 450, 17), GOLD, true)
	for i in catalog[browsing].heroes:
		var h: Dictionary = roster[i]
		var box := _plate(matches[i], i == index and h.classes[path].id == browsing)
		var p := box.position
		panel.draw_texture_rect(studio.drafts.get(h.id, HUD.PORTRAITS[h.id]), Rect2(p + Vector2(9, 9), Vector2(55, 55)), false)
		_text(h.ancestry, p.x + 74, p.y + 26, 335, 18, MILK, true, HORIZONTAL_ALIGNMENT_LEFT)
		var trait_text := "%s  ·  %s" % [h.passive.name, h.passive.description]
		_text(trait_text, p.x + 74, p.y + 52, 335, _fit_size(regular, trait_text, 335, 17), GOLD, false, HORIZONTAL_ALIGNMENT_LEFT)
		_chevron(Rect2(p.x + 407, p.y + 15, 26, 42), true)


func _set_skill_stage(stage: SkillStage) -> void:
	skill_stage = stage
	_layout_classes()
	panel.queue_redraw()


func _update_skill_labels() -> void:
	for i in skill_tabs.size():
		skill_tabs[i].accessibility_name = ("Selected, " if i == skill_stage else "") + skill_labels[i]


func _compare_page(page: Comparison) -> void:
	_cancel_practice()
	comparison = page
	_sync_outfits()
	_layout_classes()
	panel.queue_redraw()


func _cycle_outfit() -> void:
	_cancel_practice()
	var count: int = roster[index].classes.size()
	alternate = (alternate + 1) % count
	if alternate == path:
		alternate = (alternate + 1) % count
	_sync_outfits()
	panel.queue_redraw()


func _take_outfit() -> void:
	var selected := alternate
	alternate = path
	_specialize(selected)


func _sync_outfits() -> void:
	if twin and (not outfits or not actor or twin.kind != actor.kind):
		twin.hide()
		twin.queue_free()
		twin = null
	crop.visible = not comparing or outfits
	figures.render_target_update_mode = SubViewport.UPDATE_ALWAYS if crop.visible else SubViewport.UPDATE_DISABLED
	preview.tooltip_text = "Drag to turn. Pinch or scroll to zoom."
	for disk in figures.get_children():
		if disk is MeshInstance3D:
			disk.scale.x = 1.76 if outfits else 1.
	inspect_pair.disabled = not actor
	turn_pair.disabled = not actor
	next_outfit.disabled = not actor
	take_outfit.disabled = not actor
	if not actor:
		return
	if not outfits:
		pair_zoom = 1.
		_label_practice()
		actor.position.x = 0.
		actor.goal.x = 0.
		_zoom(zoom)
		return
	var h: Dictionary = roster[index]
	if alternate == path or alternate >= h.classes.size():
		alternate = (path + 1) % h.classes.size()
	var option: Dictionary = h.classes[alternate]
	if not twin:
		twin = _mannequin(h)
		twin.sampled.connect(practice.queue_redraw)
	_label_practice()
	twin.attire.refresh([], option.role, option.title, option)
	twin.rotation.y = actor.rotation.y
	_frame_pair(pair_zoom)
	next_outfit.accessibility_name = "Next outfit after " + option.title
	take_outfit.accessibility_name = "Select " + option.title + ", " + option.starter_armor + ", " + _weapon(option)


func _flip_pair() -> void:
	manual_angle = true
	turn = PI if cos(turn) > 0. else 0.
	_pair_direction()


func _pair_direction() -> void:
	turn_pair.accessibility_name = "View both outfits from behind" if cos(turn) > 0. else "View both outfits from the front"
	panel.queue_redraw()


func _frame_pair(value: float) -> void:
	if not twin or not actor:
		return
	if value > 1. and (actor.practicing or twin.practicing):
		_cancel_practice()
	resume_pair_zoom = 0.
	pair_zoom = clampf(value, 1., 1.85)
	inspect_pair.accessibility_name = "Show both full outfits" if pair_zoom > 1. else "Inspect both sets of armor"
	var span := maxf(4.12, height * 1.36) * (1.09 if actor.kind in ["sol", "brin"] else 1.)
	var weight := (pair_zoom - 1.) / .85
	for model in [actor, twin]:
		model.attire.relics.inspect_hands = pair_zoom > 1.
	var chest := STAGE.inspection_center(_head, actor.kind).y - height * .13
	var focus := Vector3.UP * lerpf(span * .182, chest, weight)
	span /= pair_zoom
	camera.size = span
	camera.h_offset = 0.
	camera.v_offset = 0.
	framing = 0.
	camera.position = focus + Vector3(0., 1., 7.)
	camera.look_at(focus)
	camera.environment.ambient_light_energy = studio_ambient * (1. + .18 * weight)
	actor.position.x = -span * lerpf(.224, .245, weight)
	actor.goal.x = actor.position.x
	twin.position.x = -actor.position.x
	twin.goal.x = twin.position.x
	panel.queue_redraw()


func _mannequin(h: Dictionary) -> PreviewActor:
	var model := PreviewActor.new()
	figures.add_child(model)
	model.spawn({"id": h.id, "hero_id": h.id, "appearance": _code(), "x": 0, "z": 0}, false)
	model.set_headwear(headwear[accessory].id)
	model.ring.hide()
	model.badge.hide()
	return model


func _toggle_comparison() -> void:
	_cancel_practice()
	if editing:
		_toggle_style()
	comparing = not comparing
	comparison = Comparison.STATS
	skill_stage = SkillStage.START
	_reset_gesture()
	compare_button.accessibility_name = "Show hero" if comparing else "Compare starting equipment and stats"
	for b in turns + [armor_button, zoom_button, crop]:
		b.visible = not comparing
	_sync_outfits()
	_layout_classes()
	panel.queue_redraw()


func _return_to_classes() -> void:
	var source := heritage_button if heritage else homeland_button
	_toggle_homeland(heritage)
	source.grab_focus()


func _toggle_homeland(ability: bool) -> void:
	if comparing:
		_toggle_comparison()
	_cancel_practice()
	exploring = not exploring or ability != heritage
	heritage = exploring and ability
	browse_button.visible = not editing and not exploring
	compare_button.visible = not exploring
	practice.visible = not exploring
	homeland_button.accessibility_name = "Show classes" if exploring and not heritage else "Explore homeland"
	back_to_classes.visible = exploring
	begin.visible = not exploring
	if not exploring:
		# Back and Begin share screen space. Ignore a second tap on Back.
		_returned_at = Time.get_ticks_msec()
	for i in classes.size():
		classes[i].visible = not exploring and i < roster[index].classes.size()
	panel.queue_redraw()


func _toggle_style() -> void:
	if comparing:
		_toggle_comparison()
	if exploring:
		_return_to_classes()
	_cancel_practice()
	editing = not editing
	homeland_button.visible = not editing
	heritage_button.visible = not editing and roster[index].has("lineage_preview")
	for b in heroes:
		b.visible = not editing
	for b in adjustments + tools:
		b.visible = editing
	_layout_gallery()
	_zoom(5. if editing else 1.0)
	_refresh_face()


func _refresh_face() -> void:
	# Wait until the grid is visible and the model is local. A shuffle
	# or repeated dye changes in the editor need only one final portrait.
	if not editing and actor:
		studio.preview(roster[index].id, _code(), headwear[accessory].id)


func _spin(direction: int) -> void:
	manual_angle = true
	turn += direction * PI / 4.0


func _toggle_zoom() -> void:
	_zoom(1. if zoom > 3. else 5.)


func _toggle_armor() -> void:
	_zoom(1. if _inspecting_armor() else ARMOR_VIEW)


func _inspecting_armor() -> bool:
	return zoom >= 1.9 and zoom <= 3.


func _camera_offset() -> Vector3:
	# Move down to eye level for customization, preserving the wide view of the plinth.
	return Vector3(0., lerpf(1.22, .23, smoothstep(1.8, 4., zoom)), 7.)


func _zoom(value: float) -> void:
	resume_zoom = 0.
	zoom = clampf(value, 1., 5.)
	if actor and not twin:
		if zoom > 1. and actor.practicing:
			actor.cancel_lesson()
			practice.queue_redraw()
		actor.attire.relics.inspect_hands = _inspecting_armor()
	armor_button.accessibility_name = "Show full outfit" if _inspecting_armor() else "Inspect armor"
	zoom_button.accessibility_name = "Show full outfit" if zoom > 3. else "Inspect face"
	if ancestry_space:
		armor_button.queue_redraw()
		zoom_button.queue_redraw()
	camera.size = maxf(
		portrait_span, height / zoom * lerpf(FULL_VIEW, 1., smoothstep(1., 1.8, zoom))
	)
	var armor_weight := smoothstep(1., ARMOR_VIEW, zoom) * (1. - smoothstep(ARMOR_VIEW, 4., zoom))
	camera.size += crest_clearance * armor_weight
	var target := _focus()
	camera.position = target + _camera_offset()
	camera.look_at(target)
	var close := smoothstep(1.8, 4., zoom)
	camera.environment.ambient_light_energy = studio_ambient * (1. + .36 * close)
	panel.queue_redraw()


# Fenn floats, and changing builds can move the face after the first
# animation tick. Follow the live cowl only while zoomed in.
func _focus() -> Vector3:
	# Leave the front lip of the plinth just above the 40 px level strip.
	# A fixed fraction of the hero height crops the base on shorter races.
	var offset := _camera_offset().normalized()
	var bottom := FULL_VIEW * height * (.5 - 48. / 458.)
	var lip := .183 + 1.155 * offset.y / offset.z
	var center := Vector3.UP * (bottom / offset.z - lip)
	if zoom <= 1. or not actor or not is_instance_valid(_head):
		return center
	var target := STAGE.inspection_center(_head, actor.kind)
	var chest := target - Vector3.UP * (height * .135 - crest_clearance * .5)
	if zoom <= ARMOR_VIEW:
		return center.lerp(chest, smoothstep(1., ARMOR_VIEW, zoom))
	return chest.lerp(target, smoothstep(ARMOR_VIEW, 4., zoom))


func _reset_gesture() -> void:
	drag = false
	preview_touches.clear()
	pinch_span = 0.


func _notification(what: int) -> void:
	if what == NOTIFICATION_APPLICATION_FOCUS_OUT:
		_reset_gesture()


func _touch_span() -> float:
	var points := preview_touches.values()
	return points[0].distance_to(points[1])


func _preview_zoom(value: float) -> void:
	if outfits:
		_frame_pair(value)
	else:
		_zoom(value)


func _rotate(event: InputEvent) -> void:
	if event is InputEventMouse and event.device == InputEvent.DEVICE_ID_EMULATION:
		return
	if event is InputEventScreenTouch and event.pressed and preview_touches.size() < 2:
		preview_touches[event.index] = event.position
		if preview_touches.size() == 2:
			pinch_span = maxf(1., _touch_span())
			pinch_zoom = pair_zoom if outfits else zoom
	var current := pair_zoom if outfits else zoom
	if event is InputEventMagnifyGesture and preview_touches.is_empty() and event.factor > 0. and is_finite(event.factor):
		_preview_zoom(current * event.factor)
	if event is InputEventMouseButton and event.pressed:
		if event.button_index in [MOUSE_BUTTON_WHEEL_UP, MOUSE_BUTTON_WHEEL_DOWN]:
			var steps: float = event.factor if event.factor > 0. else 1.
			_preview_zoom(current + steps * (.22 if event.button_index == zoom_in_button else -.22))
	if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		drag = event.pressed
	if event is InputEventMouseMotion and drag:
		manual_angle = true
		turn += event.relative.x * 0.014
		if outfits:
			_pair_direction()
	if event is InputEventScreenDrag and preview_touches.has(event.index):
		preview_touches[event.index] = event.position
		if preview_touches.size() == 2:
			_preview_zoom(pinch_zoom * _touch_span() / pinch_span)
		elif pinch_span == 0.:
			manual_angle = true
			turn += event.relative.x * 0.014
			if outfits:
				_pair_direction()


# The Web display server queues keystrokes until the next frame, but
# sends pointer clicks immediately. Deliver pending letters while the
# name field still owns focus, before a click can select another draft.
func _input(event: InputEvent) -> void:
	if visible:
		if event is InputEventKey and event.pressed and not keyboard_navigation:
			keyboard_navigation = true
			panel.queue_redraw()
		elif keyboard_navigation and (event is InputEventMouse or event is InputEventScreenTouch):
			keyboard_navigation = false
			panel.queue_redraw()
	if visible and event.is_action_pressed("ui_cancel") and not nickname.has_focus():
		var hovered := get_viewport().gui_get_hovered_control()
		if hovered and is_ancestor_of(hovered) and hovered.tooltip_text:
			_back()
			return
	if event is InputEventScreenTouch and not event.pressed:
		preview_touches.erase(event.index)
		if preview_touches.is_empty():
			pinch_span = 0.
	if not OS.has_feature("web") or not nickname.has_focus():
		return
	if (event is InputEventMouseButton or event is InputEventScreenTouch) and event.pressed:
		DisplayServer.process_events()


func _unhandled_input(event: InputEvent) -> void:
	if visible and event.is_action_pressed("ui_cancel"):
		_back()


func _back() -> void:
	if begin.disabled:
		return
	if showing_career:
		var key := browsing
		_browse_class("")
		careers[key].grab_focus()
	elif comparing:
		var finder := comparison == Comparison.RACES
		_toggle_comparison()
		if finder:
			browse_button.grab_focus()
		else:
			compare_button.grab_focus()
	elif exploring:
		_return_to_classes()
	elif editing:
		_toggle_style()
		edit_button.grab_focus()
	elif zoom > 1.:
		_cancel_practice()
		_zoom(1.)
	else:
		return
	get_viewport().set_input_as_handled()


func _process(dt: float) -> void:
	if actor and visible:
		if not actor.practicing and resume_zoom > 0.:
			_zoom(resume_zoom)
		if twin:
			if resume_pair_zoom > 0. and not actor.practicing and not twin.practicing:
				_frame_pair(resume_pair_zoom)
			actor.rotation.y = lerp_angle(actor.rotation.y, turn, 1 - exp(-16 * dt))
			twin.rotation.y = actor.rotation.y
			actor.bones.portrait_weight = 0.
			return
		var heading := turn
		# Make room for the extended arms. Keep the pedestal planted while
		# the upper edge opens up for the longbow and raised staves.
		var frame := 0.
		if actor.practicing and not actor.healing and not reduced_motion and zoom == 1.:
			var phase := actor.progress()
			frame = smoothstep(0., .19, phase) * (1. - smoothstep(.73, 1., phase))
			if not manual_angle:
				var side := 1.02 if actor.attire.relics.volley.active else .68
				heading = lerpf(turn, side, frame)
		if frame > 0. or framing > 0.:
			framing = frame
			var full := maxf(portrait_span, height * FULL_VIEW)
			# Short heroes still carry a full-length weapon.
			var extra := maxf(height * 1.17, 3.62) - full
			camera.v_offset = .39 * extra * frame
			var offset := .088 if actor.bones.has_melee_pose() else 0.
			if actor.bones.volley.active:
				offset = .17
			camera.h_offset = 0. if manual_angle else offset * height * frame
			if zoom == 1.:
				camera.size = full + extra * frame
		actor.rotation.y = lerp_angle(actor.rotation.y, heading, 1 - exp(-16 * dt))
		# The orthographic camera faces along -Z. Let a close portrait
		# meet the viewer's eyes, then release the gaze for a profile.
		var yaw := wrapf(-actor.rotation.y, -PI, PI)
		actor.bones.portrait_yaw = clampf(yaw / .42, -1., 1.)
		actor.bones.portrait_weight = (
			smoothstep(1.4, 2.5, zoom) * (1. - smoothstep(.44, .91, absf(yaw)))
		)
		if zoom > 1.:
			var goal := _focus() + _camera_offset()
			camera.position = camera.position.lerp(goal, 1. - exp(-dt * 18.))


func _set_entering(active: bool) -> void:
	begin.disabled = active
	panel.mouse_behavior_recursive = Control.MOUSE_BEHAVIOR_DISABLED if active else Control.MOUSE_BEHAVIOR_INHERITED
	panel.focus_behavior_recursive = Control.FOCUS_BEHAVIOR_DISABLED if active else Control.FOCUS_BEHAVIOR_INHERITED
	nickname.editable = not active
	_reset_gesture()
	panel.queue_redraw()


func refresh(data: Dictionary, queued := false) -> void:
	visible = data.get("creating", false) and not data.get("roster", []).is_empty()
	if not visible:
		if outfits:
			_toggle_comparison()
		figures.render_target_update_mode = SubViewport.UPDATE_DISABLED
		return
	if begin.disabled and not queued:
		_set_entering(false)
	if not comparing:
		figures.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	if index < 0:
		starting_level = data.level
		palette = data.customization
		headwear.append_array(data.get("headwear", []))
		roster = data.roster
		race_names = _race_names(roster)
		_build_catalog()
		# Only the first frame carries the world. Keep two labels per town.
		for site in data.get("world", {}).get("sites", []):
			if not site.get("workshop", false):
				continue
			if site.kind == "rest":
				workshops[site.story] = site.name
			elif site.kind == "merchant":
				artisans[site.story] = site.name
		_choose(0)


func _race_names(choices: Array) -> Array[String]:
	var labels: Array[String] = []
	for hero in choices:
		labels.append(hero.ancestry.rsplit(" ", true, 1)[-1])
	var species := labels.duplicate()
	for i in species.size():
		if species.count(species[i]) > 1:
			labels[i] = choices[i].ancestry
	return labels


func _choose(i: int) -> void:
	if showing_career:
		_take_match(i)
		return
	if i >= roster.size() or i == index:
		return
	if index >= 0:
		_cancel_practice()
		drafts[index] = _snapshot()
		drafts[index].name = nickname.text
		var next: Dictionary = drafts.get(i, {"look": [0, 0, 0, 0, 0, 0], "hat": 0})
		appearance = next.look.duplicate()
		accessory = next.hat
		nickname.text = next.get("name", "")
		_check_name(nickname.text)
	index = i
	var h: Dictionary = roster[index]
	if actor:
		actor.queue_free()
		actor = null
		if outfits:
			_sync_outfits()
	manual_angle = false
	turn = 0.55 if h.id == "fenn" else 0.19
	_label_adjustments()
	nickname.placeholder_text = h.name
	heritage_button.visible = not editing and h.has("lineage_preview")
	if heritage_button.visible:
		heritage_button.accessibility_name = "Inspect %s, level %d, %d heroes" % [
			h.lineage_skill, h.lineage_level, h.lineage_preview.min_party
		]
	panorama = load("res://gallery/%s.webp" % h.id)
	hall.set_shader_parameter("homeland", panorama)
	for j in heroes.size():
		heroes[j].visible = not editing and j < roster.size()
		if heroes[j].visible:
			heroes[j].accessibility_name = "%s%s, %s, %d classes" % [
				"Selected, " if j == index else "", roster[j].name,
				roster[j].ancestry, roster[j].classes.size()
			]
	_layout_classes()
	_specialize(homes.get(h.id, 0))
	_request_hero()


func _request_hero() -> void:
	var h: Dictionary = roster[index]
	var packs = get_tree().get_first_node_in_group("hero_packs")
	if packs and not packs.ensure(h.id, _arrived):
		arrival.icon = HUD.PORTRAITS.get(h.id)
		arrival.text = "Loading " + h.name + "…"
		arrival.disabled = true
		arrival.show()
		preview.hide()
		panel.queue_redraw()
		return
	_arrived(h.id, true)


func _arrived(id: String, success: bool) -> void:
	# Later clicks and customization changes win even if a previous
	# request finishes last. Always use the active draft and class.
	if index < 0 or roster[index].id != id or actor:
		return
	if not success:
		if comparing:
			_toggle_comparison()
		arrival.disabled = false
		arrival.text = "Load failed · Try again"
		return
	arrival.hide()
	preview.show()
	var h: Dictionary = roster[index]
	actor = _mannequin(h)
	actor.sampled.connect(practice.queue_redraw)
	actor.rotation.y = -0.22
	height = {"sol": 3.72, "brin": 2.81, "oren": 3.57, "fenn": 2.93, "rook": 3.32}.get(h.id, 3.19)
	_head = actor.rig.find_child("Cowl", true, false) as MeshInstance3D
	var fit: Vector3 = preload("res://headwear.gd").FIT[actor.kind]
	var brow := _head.to_global(Vector3(0, fit.x, fit.z)).y
	# Leave enough room to turn without cutting off ears or tall crests.
	var box: AABB = _head.global_transform * _head.mesh.get_aabb()
	var crown := box.end.y - STAGE.inspection_center(_head, actor.kind).y
	crest_clearance = maxf(0., crown + .10 + height * (.135 - .5 / ARMOR_VIEW))
	portrait_span = maxf(box.size.y * 1.54, (box.end.y - brow) * 3.26)
	portrait_span = maxf(portrait_span, maxf(box.size.x * 1.26, 5.6 * fit.y))
	_zoom(zoom)
	_specialize(path)
	_refresh_face()


func _practice() -> void:
	if not actor or exploring or begin.disabled or actor.practicing or (twin and twin.practicing):
		return
	if twin:
		var inspection := pair_zoom
		_frame_pair(1.)
		if inspection > 1.:
			resume_pair_zoom = inspection
		twin.play_lesson(roster[index].classes[alternate].role == "Healer", reduced_motion)
	elif comparing:
		_toggle_comparison()
	if not twin and zoom > 1.:
		var previous := zoom
		_zoom(1.)
		resume_zoom = previous
	actor.play_lesson(roster[index].classes[path].role == "Healer", reduced_motion)
	panel.queue_redraw()


func _cancel_practice() -> void:
	if twin:
		twin.cancel_lesson()
	if actor:
		actor.cancel_lesson()
		if twin and resume_pair_zoom > 0.:
			_frame_pair(resume_pair_zoom)
		if resume_zoom > 0.:
			_zoom(resume_zoom)


func _specialize(i: int) -> void:
	var h: Dictionary = roster[index]
	if i >= h.classes.size():
		return
	_cancel_practice()
	path = i
	for j in h.classes.size():
		var option: Dictionary = h.classes[j]
		classes[j].accessibility_name = "%s. %s. %s. %s" % [
			CLASS_PICKER.describe(option, j == path), _weapon(option), _starting_stats(option), option.lesson.name
		]
		if option.lesson.has("rank_description"):
			classes[j].accessibility_name += ". %d mana, %.1f seconds cooldown. Level %d, %s. %s" % [
				option.lesson.cost, option.lesson.cooldown, option.lesson.rank_level,
				option.lesson.rank_name, option.lesson.rank_description
			]
		if option.lesson.has("signature_description"):
			classes[j].accessibility_name += ". %s, %d mana, %.1f seconds cooldown. %s" % [
				option.signature, option.lesson.signature_cost, option.lesson.signature_cooldown, option.lesson.signature_description
			]
		if option.lesson.has("skill_range"):
			classes[j].accessibility_name += ". %s. %s. %s. %s." % [
				option.lesson.name, _skill_timing(option.lesson, false),
				option.signature, _skill_timing(option.lesson, true)
			]
		comparisons[j].accessibility_name = classes[j].accessibility_name
		if j != path and option.lesson.has("reach"):
			comparisons[j].accessibility_name += ". Compared with %s, %s" % [h.classes[path].title, _class_delta(option, h.classes[path])]
	homes[h.id] = path
	var c: Dictionary = h.classes[i]
	if actor:
		actor.attire.refresh([], c.role, c.title, c)
		if outfits:
			_sync_outfits()
	practice.disabled = not actor
	_label_practice()
	tint = Color(ROLE[c.role])
	practice.queue_redraw()
	panel.queue_redraw()


func _label_practice() -> void:
	var options: Array = roster[index].classes
	var first: Dictionary = options[path].lesson
	practice.tooltip_text = "Preview " + first.name
	practice.accessibility_name = practice.tooltip_text + ". " + first.description
	if twin:
		var second: Dictionary = options[alternate].lesson
		practice.tooltip_text = "%s · %s\n%s · %s" % [options[path].title, first.name, options[alternate].title, second.name]
		practice.accessibility_name = "Preview both skills. " + practice.tooltip_text
	practice.queue_redraw()


func _cycle(step: int) -> void:
	if comparing:
		_toggle_comparison()
	_remember()
	accessory = posmod(accessory + step, headwear.size())
	if actor:
		actor.set_headwear(headwear[accessory].id)
		_refresh_face()
	panel.queue_redraw()


func _enter() -> void:
	if comparing and comparison == Comparison.RACES:
		_toggle_comparison()
		_returned_at = Time.get_ticks_msec()
		return
	if Time.get_ticks_msec() - _returned_at < 400:
		return
	_check_name(nickname.text)
	if exploring or index < 0 or not actor or begin.disabled:
		return
	if not _valid:
		nickname.grab_focus()
		nickname.select_all()
		return
	var h: Dictionary = roster[index]
	_set_entering(true)
	var word := nickname.text.strip_edges()
	ordered.emit(
		"create:%s:%s:%s:%s:%s" % [h.id, h.classes[path].id, word, headwear[accessory].id, _code()]
	)


func _build_name() -> void:
	_format.compile("^[A-Za-z]+(-[A-Za-z]+)*$")
	panel.add_child(nickname)
	nickname.alignment = HORIZONTAL_ALIGNMENT_CENTER
	nickname.add_theme_font_size_override("font_size", 26)
	nickname.add_theme_font_override("font", bold)
	nickname.add_theme_color_override("font_color", MILK)
	nickname.add_theme_color_override("font_placeholder_color", MILK)
	nickname.add_theme_color_override("caret_color", GOLD)
	nickname.add_theme_stylebox_override("normal", _style(Color("15202d"), EDGE, 5))
	nickname.add_theme_stylebox_override("focus", _style(Color("212c38"), GOLD, 5))
	nickname.text_changed.connect(_check_name)
	nickname.text_submitted.connect(func(_name): nickname.release_focus())
	nickname.tooltip_text = "Optional name. Use 2–14 letters, with hyphens between words."


func _check_name(value: String) -> void:
	var word := value.strip_edges()
	_valid = word.is_empty() or (word.length() >= 2 and word.length() <= 14 and _format.search(word) != null)
	_name_hint = "" if _valid else "Use 2–14 letters, with hyphens inside."
	if word.length() > 14:
		_name_hint = "Name too long. Use up to 14 characters."
	nickname.accessibility_description = _name_hint if not _valid else nickname.tooltip_text
	panel.queue_redraw()


func _layout() -> void:
	_fit_screen(get_viewport().get_visible_rect().size)


func _fit_screen(screen: Vector2) -> void:
	portrait = screen.x / screen.y < 1.21
	tall_portrait = screen.y >= screen.x * 1.55
	ancestry_space = 336. if screen.y >= screen.x * 2.08 else 0.
	var canvas := Vector2(840, 1020) if portrait else Vector2(1280, 720)
	if tall_portrait:
		canvas.y = 1344 + ancestry_space
	panel.scale = Vector2.ONE * minf(screen.x / canvas.x, screen.y / canvas.y)
	panel.size = canvas
	panel.position = (screen - canvas * panel.scale) / 2
	card = Rect2(366 if portrait else 411, 81, 458, 458)
	for i in turns.size():
		turns[i].position = card.position + Vector2(9 + 394 * i, 303)
		turns[i].size = Vector2(46, 46)
	crop.position = card.position
	crop.size = card.size - Vector2(0, 60)
	preview.size = card.size
	_layout_gallery()
	compare_button.position = Vector2(690, 700) if portrait else Vector2(1122, 77)
	compare_button.size = Vector2(130 if portrait else 112, 44)
	if tall_portrait:
		compare_button.position = Vector2(628, 706 + ancestry_space)
		compare_button.size = Vector2(192, 64)
	armor_button.position = card.position + Vector2(9, 8)
	armor_button.size = Vector2(78, 43)
	zoom_button.position = card.position + Vector2(371, 8)
	zoom_button.size = armor_button.size
	if ancestry_space:
		armor_button.size = Vector2(96, 96)
		zoom_button.size = armor_button.size
		zoom_button.position.x = card.end.x - 9 - zoom_button.size.x
		for i in turns.size():
			turns[i].size = armor_button.size
			turns[i].position = Vector2(armor_button.position.x if i == 0 else zoom_button.position.x, card.end.y - 164)
	for i in adjustments.size():
		adjustments[i].size = Vector2(46, 52)
		adjustments[i].position = Vector2(
			edit_button.position.x + (i % 2) * 286, 165 + floori(i / 2.) * 81
		)
	for i in tools.size():
		tools[i].position = Vector2(edit_button.position.x + i * 114, 634)
		tools[i].size = Vector2(104, 44)
	if ancestry_space:
		for i in adjustments.size():
			var row := floori(i / 2.)
			var side := i % 2
			adjustments[i].size = Vector2(96, 108)
			if row < 4:
				adjustments[i].position = Vector2(20 + side * 236, 192 + row * 125)
			else:
				adjustments[i].position = Vector2(20 + (row - 4) * 410 + side * 294, 770)
		for i in tools.size():
			tools[i].position = Vector2(20 + i * 270, 893)
			tools[i].size = Vector2(260, 104)
	nickname.position = Vector2(card.get_center().x - 166, 571)
	nickname.size = Vector2(332, 50)
	for i in 2:
		style_buttons[i].position = Vector2(nickname.position.x + i * 284, 634)
		style_buttons[i].size = Vector2(48, 44)
	if ancestry_space:
		nickname.position.x = card.get_center().x - 125
		nickname.size.x = 250
		for i in 2:
			style_buttons[i].size = Vector2(96, 96)
			style_buttons[i].position = Vector2(card.position.x + i * (card.size.x - 96), 592)
	for i in heroes.size():
		var b := heroes[i]
		b.position = Vector2((20 if portrait else 47) + 112 * (i % 3), 121 + 111 * floori(i / 3.0))
		b.size = Vector2(108, 107)
		if ancestry_space:
			b.position.y = 150 + 144 * floori(i / 3.)
			b.size.y = 138
	if index >= 0:
		_layout_classes()
	practice.position = Vector2(20, 868) if portrait else Vector2(896, 436)
	practice.size = Vector2(411 if portrait else 338, 58)
	if tall_portrait:
		practice.position.y = 1156 + ancestry_space
		practice.size = Vector2(446, 96)
	heritage_button.position = Vector2(edit_button.position.x, 536)
	heritage_button.size = Vector2(332, 40)
	homeland_button.position = Vector2(edit_button.position.x, 634)
	homeland_button.size = Vector2(332, 44)
	if ancestry_space:
		heritage_button.position = Vector2(20, 891)
		heritage_button.size = Vector2(458, 110)
		homeland_button.position = Vector2(494, 891)
		homeland_button.size = Vector2(326, 110)
	back_to_classes.position = Vector2(581, 882 + ancestry_space) if portrait else Vector2(913, 611)
	back_to_classes.size = Vector2(220 if portrait else 304, 50)
	if tall_portrait:
		back_to_classes.position = Vector2(165, 1160 + ancestry_space)
		back_to_classes.size = Vector2(510, 104)
	panel.queue_redraw()


func _layout_gallery() -> void:
	edit_button.position = Vector2(20 if portrait else 47, 87 if editing else 580)
	edit_button.size = Vector2(332, 46)
	browse_button.visible = not editing and not exploring
	browse_button.position = Vector2(edit_button.position.x + 176, 77)
	browse_button.size = Vector2(156, 44)
	if ancestry_space:
		browse_button.position = Vector2(162, 83)
		browse_button.size = Vector2(190, 60)
		if editing:
			edit_button.size.y = 96
		else:
			edit_button.position.y = 586
			edit_button.size.y = 92
	edit_button.accessibility_name = "Back to races" if editing else "Customize appearance"


# Reuse controls across ancestry changes, keeping keyboard traversal between
# the ancestry gallery and the lesson preview. The rest of the panel stays put.
func _layout_classes() -> void:
	var count: int = roster[index].classes.size()
	while classes.size() < count:
		var button := _button(_specialize.bind(classes.size()))
		panel.move_child(button, practice.get_index())
		comparisons.append(_button(_specialize.bind(classes.size())))
		classes.append(button)
	crop.position = card.position + Vector2(0, 48 if outfits else 0)
	crop.size.y = 311 if outfits else 398
	preview.position.y = -48 if outfits else 0
	for b in [inspect_pair, turn_pair]:
		b.visible = outfits and count > 1
		b.size = Vector2(96, 42)
	inspect_pair.position = card.position + Vector2(129, 48)
	turn_pair.position = card.position + Vector2(233, 48)
	if outfits:
		_pair_direction()
	for b in [next_outfit, take_outfit]:
		b.visible = outfits and count > 1
		b.size = Vector2(213, 44)
	next_outfit.position = card.position + Vector2(12, 409)
	take_outfit.position = card.position + Vector2(233, 409)
	for i in compare_tabs.size():
		compare_tabs[i].visible = comparing and comparison != Comparison.RACES
		compare_tabs[i].position = card.position + Vector2(168 + 95 * i, 1)
		compare_tabs[i].size = Vector2(91, 44)
	compare_tabs[Comparison.RACES].visible = comparing and comparison == Comparison.RACES
	compare_tabs[Comparison.RACES].position = card.position + Vector2(9, 1)
	compare_tabs[Comparison.RACES].size = Vector2(154, 44)
	_layout_catalog()
	var skills := comparing and comparison == Comparison.SKILLS
	if skills:
		var first: Dictionary = roster[index].classes[0].lesson
		skill_labels = [
			"Lv %d  Start" % starting_level,
			"Lv %d  Upgrade" % first.rank_level,
			"Lv %d  ·  %d heroes" % [first.level, first.party]
		]
		_update_skill_labels()
	for i in skill_tabs.size():
		var tab := skill_tabs[i]
		tab.visible = skills
		tab.position = card.position + Vector2(9 + 129 * i, 50)
		tab.size = Vector2(182 if i == SkillStage.PARTY else 124, 44)
	var top := 99. if skills else 70.
	var extra := PackedFloat32Array()
	extra.resize(count)
	var available := 452. - top
	if skills:
		for i in count:
			var detail := _stage_description(roster[index].classes[i].lesson)
			if _skill_wraps(detail, count):
				extra[i] = 15.
				available -= extra[i]
	var stride := available / count
	for i in comparisons.size():
		var row := comparisons[i]
		row.visible = comparing and not outfits and comparison != Comparison.RACES and i < count
		if i < count:
			row.position = card.position + Vector2(9, top)
			row.size = Vector2(card.size.x - 18, stride + extra[i] - 5)
			top += stride + extra[i]
	var gap := 12. if count <= 3 else 6.
	var height := minf(83., (273. - gap * (count - 1)) / count)
	var width := (800. - 10. * (count - 1)) / count
	for i in classes.size():
		var b := classes[i]
		b.visible = not exploring and not showing_career and i < count
		if i >= count:
			continue
		if tall_portrait:
			var row_height := 110. if count > 4 else 165.
			var centered := i == count - 1 and count % 2 == 1
			b.position = Vector2(222.5 if centered else 20. + 405. * (i % 2), 780. + ancestry_space + row_height * floori(i / 2.))
			b.size = Vector2(395., row_height - 10.)
		elif portrait:
			b.position = Vector2(20. + (width + 10.) * i, 747.)
			b.size = Vector2(width, 83.)
		else:
			b.position = Vector2(896., 151. + (height + gap) * i)
			b.size = Vector2(338., height)


func _style(fill: Color, edge: Color, r: int) -> StyleBoxFlat:
	var s := StyleBoxFlat.new()
	s.bg_color = fill
	s.border_color = edge
	s.set_border_width_all(1)
	s.set_corner_radius_all(r)
	return s


func _text(
	caption: String,
	x: float,
	y: float,
	w: float,
	pt: int,
	col: Color,
	heavy := false,
	align := HORIZONTAL_ALIGNMENT_CENTER
) -> void:
	var face: Font = bold if heavy else regular
	panel.draw_string(face, Vector2(x, y), caption, align, w, pt, col)


func _rule(x: float, y: float, w: float) -> void:
	panel.draw_line(Vector2(x, y), Vector2(x + w, y), EDGE, 1)
	for u in [x, x + w]:
		_diamond(Vector2(u, y), 3, GOLD)


func _diamond(center: Vector2, s: float, c: Color) -> void:
	panel.draw_colored_polygon(
		PackedVector2Array(
			[
				center + Vector2(-s, 0),
				center + Vector2(0, -s),
				center + Vector2(s, 0),
				center + Vector2(0, s)
			]
		),
		c
	)


# The preview is a child of the panel. Draw over the actor so a broad
# shoulder or a raised prop cannot conceal a working rotation button.
func _draw_phone_inspect(button: Button) -> void:
	if not ancestry_space:
		return
	var active := _inspecting_armor() if button == armor_button else zoom > 3.
	var fill := Color("302a26") if active else Color("223444") if _inspecting(button) else Color("101b28")
	var label := "Armor" if button == armor_button else "Face"
	button.draw_style_box(_style(fill, GOLD if active else EDGE, 7), Rect2(Vector2.ZERO, button.size))
	button.draw_string(bold, Vector2(0, 56), "Full" if active else label, HORIZONTAL_ALIGNMENT_CENTER, button.size.x, 24, GOLD)


func _draw_turn(button: Button, forward: bool) -> void:
	var active := button.is_hovered() or button.has_focus()
	var fill := Color("223444") if active else Color("101b28")
	var border := GOLD if active else Color("526477")
	var rect := Rect2(Vector2.ZERO, button.size)
	button.draw_style_box(_style(fill, border, 7), rect)
	_chevron(Rect2(0, 0, button.size.x, 56 if ancestry_space else 30), forward, button)
	button.draw_string(
		regular, Vector2(0, 76 if ancestry_space else 37), "Turn", HORIZONTAL_ALIGNMENT_CENTER, button.size.x, 24 if ancestry_space else 13, MILK
	)


func _chevron(box: Rect2, forward: bool, surface: Control = panel) -> void:
	var mid := box.get_center()
	var radius := 14. if ancestry_space and box.size.x >= 96 else 8.
	var dx := radius * (.5 if forward else -.5)
	var points := PackedVector2Array(
		[mid + Vector2(-dx, -radius), mid + Vector2(dx, 0), mid + Vector2(-dx, radius)]
	)
	surface.draw_polyline(points, GOLD, 5. if radius > 8. else 3., true)


func _inspecting(button: Button) -> bool:
	return button.has_focus() if keyboard_navigation else button.is_hovered()


func _plate(b: Button, chosen: bool) -> Rect2:
	var active := _inspecting(b)
	var border := GOLD if chosen else Color("b69461") if active else Color("384654")
	var fill := Color("302a26") if chosen else Color("223444") if active else Color("101b28")
	var rect := b.get_rect()
	panel.draw_style_box(_style(fill, border, 7), rect)
	if chosen:
		panel.draw_style_box(_style(Color.TRANSPARENT, EDGE, 5), rect.grow(-4))
	return rect


func _draw_screen() -> void:
	if index < 0:
		return
	var h: Dictionary = roster[index]
	var c: Dictionary = h.classes[path]
	var w := panel.size.x
	var column := _style(Color("09131de5"), Color("8470508e"), 10)
	panel.draw_style_box(column, Rect2(edit_button.position.x - 11, 76, 354, 613))
	var side := Rect2(9, 699, 822, 292) if portrait else Rect2(885, 76, 360, 613)
	if ancestry_space:
		panel.draw_style_box(column, Rect2(9, 699, 822, 48))
		var stats := _starting_stats(c)
		_text(stats, 20, 733, 800, _fit_size(regular, stats, 800, 28), MILK)
		panel.draw_style_box(column, Rect2(9, 757, 822, ancestry_space - 68))
		if not editing:
			_draw_phone_ancestry(h)
		side.position.y += ancestry_space
	if tall_portrait and (exploring or not showing_career):
		side.size.y = panel.size.y - side.position.y - 29
	panel.draw_style_box(column, side)
	_rule(24, 29, w * 0.5 - 140)
	_rule(w * 0.5 + 116, 29, w * 0.5 - 140)
	_text("K I T H L A N D S", 0, 36, w, 18, GOLD, true)
	panel.draw_string(
		display, Vector2(0, 68), "Choose your hero", HORIZONTAL_ALIGNMENT_CENTER, w, 34, MILK
	)
	var tab := _plate(edit_button, editing)
	_text(
		edit_button.accessibility_name,
		tab.position.x,
		tab.get_center().y + (9 if tab.size.y > 46 else 7),
		332,
		24 if tab.size.y > 46 else 18,
		GOLD,
		true
	)
	if editing:
		_draw_style()
	else:
		_draw_gallery(h)
	_draw_world(h)
	if exploring:
		_draw_homeland(h)
	else:
		if showing_career:
			_draw_career(catalog[browsing].option)
		else:
			_draw_classes(h, c)
		_draw_begin()
	_rule(24, panel.size.y - 22, w - 48)


func _trait_choice(i: int) -> String:
	var names: Array = palette[i].get("lineage", {}).get(roster[index].id, palette[i].choices)
	return names[appearance[i]]


func _label_adjustments() -> void:
	for i in palette.size():
		var detail := "%s, currently %s" % [palette[i].label, _trait_choice(i)]
		adjustments[2 * i].accessibility_name = "Previous " + detail
		adjustments[2 * i + 1].accessibility_name = "Next " + detail


func _draw_style() -> void:
	for i in palette.size():
		var row := adjustments[2 * i].position
		if ancestry_space:
			var left := adjustments[2 * i].get_rect().end.x + 4
			var width := adjustments[2 * i + 1].position.x - left - 4
			var feature: String = palette[i].label
			var choice := _trait_choice(i)
			_text(feature, left, row.y + 28, width, _fit_size(regular, feature, width, 25), DIM)
			var size := _fit_size(bold, choice, width, 28)
			if size < 23 and " " in choice:
				var lines := choice.split(" ", false, 1)
				for line in lines.size():
					_text(lines[line], left, row.y + 62 + line * 30, width, _fit_size(bold, lines[line], width, 26), MILK, true)
			else:
				_text(choice, left, row.y + 76, width, size, MILK, true)
		else:
			_text(palette[i].label, row.x, row.y + 13, 332, 16, DIM)
			_text(_trait_choice(i), row.x, row.y + 42, 332, 19, MILK, true)
		for j in 2:
			var rect := _plate(adjustments[i * 2 + j], false)
			_chevron(rect, j == 1)
	for i in tools.size():
		var button := tools[i]
		button.disabled = i == 1 and not history.get(index, [])
		var box := _plate(button, false)
		var color := Color("8997a5") if button.disabled else GOLD
		_text(
			["Shuffle", "Undo", "Reset"][i],
			box.position.x,
			box.get_center().y + (10 if ancestry_space else 7),
			box.size.x,
			30 if ancestry_space else 17,
			color,
			true
		)


func _draw_gallery(h: Dictionary) -> void:
	var x := heroes[0].position.x
	panel.draw_string(
		display, Vector2(x, 121 if ancestry_space else 108), "Races", HORIZONTAL_ALIGNMENT_CENTER, 142 if ancestry_space else 171, 22, GOLD
	)
	if browse_button.visible:
		var search := _plate(browse_button, comparing and comparison == Comparison.RACES)
		_text("Find by class", search.position.x, search.get_center().y + (8 if ancestry_space else 6), search.size.x, 23 if ancestry_space else 17, GOLD, true)
	for i in roster.size():
		var b := heroes[i]
		var info: Dictionary = roster[i]
		var active := index == i and not b.disabled
		var box := _plate(b, active)
		var face: Vector2 = box.position + Vector2(54, 43 if ancestry_space else 34)
		var radius := 35. if ancestry_space else 27.
		panel.draw_circle(face, radius + 1.5, GOLD if active else EDGE)
		panel.draw_texture_rect(
			studio.drafts.get(info.id, HUD.PORTRAITS[info.id]),
			Rect2(face - Vector2.ONE * radius, Vector2.ONE * radius * 2.),
			false
		)
		_text(
			info.name, box.position.x, box.end.y - (33 if ancestry_space else 27), box.size.x,
			23 if ancestry_space else 17, GOLD if i == index else MILK, true
		)
		var size := _fit_size(regular, race_names[i], box.size.x - 10., 20 if ancestry_space else 15)
		_text(race_names[i], box.position.x, box.end.y - 9, box.size.x, size, DIM)
		if b.disabled:
			panel.draw_style_box(_style(Color("080f19b8"), INK, 7), box)
	if ancestry_space:
		return
	_rule(x + 4, 461, 324)
	panel.draw_string(
		display, Vector2(x, 483), h.ancestry, HORIZONTAL_ALIGNMENT_CENTER, 332, 21, MILK
	)
	_text("Passive   ·   " + h.passive.name, x, 505, 332, 17, GOLD, true)
	_text(h.passive.description, x, 527, 332, 17, DIM)
	if heritage_button.visible:
		var skill: Dictionary = h.lineage_preview
		var box := _plate(heritage_button, heritage)
		panel.draw_texture_rect(HUD.ICONS[skill.icon], Rect2(x + 7, 541, 30, 30), false)
		var requirement := "Needs level %d and %d heroes" % [h.lineage_level, skill.min_party]
		_text(h.lineage_skill, x + 38, 553, 264, 16, GOLD, true)
		_text(requirement, x + 38, 571, 264, 15, DIM)
		_chevron(Rect2(x + 300, box.position.y, 30, box.size.y), not heritage)
	else:
		_text("%s unlocks at level %d" % [h.lineage_skill, h.lineage_level], x, 560, 332, 16, DIM, true)
	var rect := _plate(homeland_button, exploring and not heritage)
	_text(homeland_button.accessibility_name, x, rect.position.y + 29, rect.size.x, 18, GOLD, true)


func _draw_phone_ancestry(h: Dictionary) -> void:
	panel.draw_string(display, Vector2(20, 794), h.ancestry, HORIZONTAL_ALIGNMENT_CENTER, 800, 36, MILK)
	_text("Passive   ·   " + h.passive.name, 20, 834, 800, 30, GOLD, true)
	_text(h.passive.description, 20, 872, 800, _fit_size(regular, h.passive.description, 800, 29), DIM)
	if heritage_button.visible:
		var skill: Dictionary = h.lineage_preview
		var box := _plate(heritage_button, heritage)
		panel.draw_texture_rect(HUD.ICONS[skill.icon], Rect2(34, 912, 68, 68), false)
		_text(h.lineage_skill, 110, 936, 326, _fit_size(bold, h.lineage_skill, 326, 28), GOLD, true)
		var required := "Level %d   ·   %d heroes" % [h.lineage_level, skill.min_party]
		_text(required, 110, 973, 326, 25, DIM)
		_chevron(Rect2(436, box.position.y, 36, box.size.y), not heritage)
	var home := _plate(homeland_button, exploring and not heritage)
	_text(homeland_button.accessibility_name, home.position.x, home.get_center().y + 9, home.size.x, 27, GOLD, true)


func _draw_heritage(h: Dictionary) -> void:
	var skill: Dictionary = h.lineage_preview
	var x := 265 if portrait else 903
	var w := 545 if portrait else 324
	var image := Rect2(64, 770, 148, 148) if portrait else Rect2(991, 132, 148, 148)
	panel.draw_style_box(_style(INK, EDGE, 5), image.grow(6))
	panel.draw_texture_rect(HUD.ICONS[skill.icon], image, false)
	_text("A N C E S T R A L   S K I L L", x, 731 if portrait else 104, w, 14, GOLD, true)
	panel.draw_string(display, Vector2(x, 765 if portrait else 327), h.lineage_skill, HORIZONTAL_ALIGNMENT_CENTER, w, 24, MILK)
	panel.draw_multiline_string(regular, Vector2(x, 800 if portrait else 367), skill.description, HORIZONTAL_ALIGNMENT_CENTER, w, 18, -1, MILK)
	_rule(x + 22, 854 if portrait else 467, w - 44)
	var details := 300 if portrait else w
	_text("Requires level %d and %d heroes" % [h.lineage_level, skill.min_party], x, 894 if portrait else 505, details, 17, GOLD, true)
	_text("%d mana   ·   %ds cooldown" % [skill.cost, skill.cooldown], x, 924 if portrait else 539, details, 17, MILK)


func _draw_tall_homeland(h: Dictionary) -> void:
	var skill: Dictionary = h.lineage_preview if heritage else {}
	var title: String = h.lineage_skill if heritage else h.homeland
	var text: String = skill.description if heritage else h.culture
	var picture: Texture2D = HUD.ICONS[skill.icon] if heritage else panorama
	var image := Rect2(43, 812, 196, 196)
	panel.draw_style_box(_style(INK, EDGE, 5), image.grow(6))
	panel.draw_texture_rect(picture, image, false)
	_text("ANCESTRAL SKILL" if heritage else "HOMELAND", 30, 744, 780, 24, GOLD, true)
	panel.draw_string(display, Vector2(30, 790), title, HORIZONTAL_ALIGNMENT_CENTER, 780, _fit_size(display, title, 780, 37), MILK)
	var pt := 29
	while pt > 23 and regular.get_multiline_string_size(text, HORIZONTAL_ALIGNMENT_CENTER, 524, pt).y > 210:
		pt -= 1
	var height := regular.get_multiline_string_size(text, HORIZONTAL_ALIGNMENT_CENTER, 524, pt).y
	panel.draw_multiline_string(regular, Vector2(271, 910 - height / 2 + regular.get_ascent(pt)), text, HORIZONTAL_ALIGNMENT_CENTER, 524, pt, -1, MILK)
	_rule(45, 1040, 750)
	if heritage:
		_text("Requires level %d and %d heroes" % [h.lineage_level, skill.min_party], 30, 1084, 780, 29, GOLD, true)
		_text("%d mana   ·   %ds cooldown" % [skill.cost, skill.cooldown], 30, 1128, 780, 28, MILK)
	elif workshops.has(h.id):
		_text("Village workshop   ·   " + workshops[h.id], 30, 1084, 780, 28, GOLD, true)
		_text(artisans.get(h.id, ""), 30, 1128, 780, 27, MILK)


func _draw_homeland(h: Dictionary) -> void:
	var close := _plate(back_to_classes, false)
	_text(back_to_classes.accessibility_name, close.position.x + 10, close.get_center().y + (10 if tall_portrait else 7), close.size.x - 10, 30 if tall_portrait else 18, GOLD, true)
	_chevron(Rect2(close.position, Vector2(50, close.size.y)), false)
	panel.draw_set_transform(Vector2(0, ancestry_space))
	if tall_portrait:
		_draw_tall_homeland(h)
	elif heritage:
		_draw_heritage(h)
	else:
		_draw_culture(h)
	panel.draw_set_transform(Vector2.ZERO)


func _draw_culture(h: Dictionary) -> void:
	var image := Rect2(34, 738, 208, 208) if portrait else Rect2(961, 164, 208, 208)
	var x := 265 if portrait else 903
	var width := 545 if portrait else 324
	var title_y := 743 if portrait else 135
	var copy_y := 777 if portrait else 408
	var shop_y := 883 if portrait else 523
	panel.draw_style_box(_style(INK, EDGE, 5), image.grow(6))
	panel.draw_texture_rect(panorama, image, false)
	panel.draw_rect(image, GOLD, false, 1.)
	for px in [image.position.x, image.end.x]:
		for py in [image.position.y, image.end.y]:
			_diamond(Vector2(px, py), 5, GOLD)
	if not portrait:
		_text("H O M E L A N D", x, 104, width, 14, GOLD, true)
	panel.draw_string(
		display, Vector2(x, title_y), h.homeland, HORIZONTAL_ALIGNMENT_CENTER, width, 21, MILK
	)
	panel.draw_multiline_string(
		regular, Vector2(x, copy_y), h.culture, HORIZONTAL_ALIGNMENT_CENTER, width, 17, -1, MILK
	)
	if workshops.has(h.id):
		_rule(x + 22, shop_y - 26, width - 44)
		var shop_width := 300 if portrait else width
		_text("V I L L A G E   W O R K S H O P", x, shop_y, shop_width, 13, GOLD, true)
		_text(workshops[h.id], x, shop_y + 28, shop_width, 19, MILK, true)
		_text(artisans.get(h.id, ""), x, shop_y + 51, shop_width, 16, DIM)


func _draw_world(h: Dictionary) -> void:
	if comparing:
		_draw_comparison(h)
	else:
		_draw_model(h)
	var top := card.position
	var caption := "H E R O   N A M E" if _valid else _name_hint
	_text(caption, top.x, 561, card.size.x, 15, GOLD if _valid else Color("ffad92"), true)
	for i in 2:
		var box := _plate(style_buttons[i], false)
		_chevron(box, i == 1)
	if ancestry_space:
		_text("Headwear", top.x, 646, card.size.x, 19, DIM, true)
		_text(headwear[accessory].name, top.x, 675, card.size.x, 24, MILK, true)
	else:
		_text("Headwear   ·   " + headwear[accessory].name, top.x, 662, card.size.x, 16, MILK, true)


func _draw_model(h: Dictionary) -> void:
	var top := card.position
	var center := card.get_center()
	panel.draw_style_box(_style(Color("1a2737"), EDGE, 6), card.grow(5))
	panel.draw_texture_rect(panorama, card, false)
	panel.draw_texture_rect(shade, card, false)
	if zoom > 1.8:
		panel.draw_rect(card, Color(INK, .62 * smoothstep(1.8, 4., zoom)))
	for i in [201, 205]:
		panel.draw_arc(center, i, 0, TAU, 112, Color(GOLD, 0.26), 1.1, true)
	for i in 32:
		var d := Vector2.from_angle(TAU * i / 32)
		_diamond(center + d * 203.0, 6 if i % 4 == 0 else 2.1, Color(GOLD, 0.74))
	panel.draw_rect(card, Color("d9b981"), false, 1.25)
	for x in [top.x, card.end.x]:
		for y in [top.y, card.end.y]:
			_diamond(Vector2(x, y), 7, GOLD)
			_diamond(Vector2(x, y), 3, INK)
	if not ancestry_space:
		for button in [armor_button, zoom_button]:
			var active := _inspecting_armor() if button == armor_button else zoom > 3.
			var rect := _plate(button, active)
			var label := "Armor" if button == armor_button else "Face"
			_text("Full" if active else label, rect.position.x, rect.position.y + 28, rect.size.x, 17, GOLD, true)
	var c: Dictionary = h.classes[path]
	panel.draw_rect(Rect2(top.x + 1, card.end.y - 60, card.size.x - 2, 59), Color("0a121ef5"))
	if ancestry_space:
		var weapon := _level_weapon(c)
		var armor := _armor_label(c)
		_text(weapon, top.x, card.end.y - 36, card.size.x, _fit_size(bold, weapon, card.size.x - 20, 24), GOLD, true)
		_text(armor, top.x, card.end.y - 8, card.size.x, _fit_size(regular, armor, card.size.x - 20, 24), MILK)
	else:
		var loadout := _loadout(c)
		_text(
			loadout, top.x, card.end.y - 35, card.size.x,
			_fit_size(bold, loadout, card.size.x - 20, 18), GOLD, true
		)
		_text(_starting_stats(c), top.x, card.end.y - 11, card.size.x, 16, MILK)
	if zoom < 1.4:
		_text(h.homeland, top.x, top.y + 22, card.size.x, 16, DIM, true)


func _draw_comparison(h: Dictionary) -> void:
	panel.draw_style_box(_style(INK, EDGE, 7), card.grow(4))
	var x := card.position.x
	var y := card.position.y
	if comparison != Comparison.RACES:
		var title := "Lv %d   ·   %s" % [starting_level, race_names[index]]
		if comparison == Comparison.SKILLS:
			title = race_names[index]
		_text(title, x + 8, y + 29, 150, _fit_size(bold, title, 150, 19), GOLD, true)
	for i in compare_tabs.size():
		if not compare_tabs[i].visible:
			continue
		var tab := _plate(compare_tabs[i], i == comparison)
		_text(PAGES[i], tab.position.x, tab.position.y + 28, tab.size.x, 17, GOLD, true)
	if comparison == Comparison.RACES:
		_draw_catalog()
		return
	if outfits:
		if actor:
			_draw_outfits(h)
		return
	if comparison == Comparison.SKILLS:
		_draw_skill_comparison(h)
		return
	var labels := ["Class", "HP", "Power", "Armor", "Reach"]
	for j in labels.size():
		_text(labels[j], x + (10 if j == 0 else 185 + 65 * (j - 1)), y + 63, 175 if j == 0 else 65, 16, DIM, true)
	for i in h.classes.size():
		var option: Dictionary = h.classes[i]
		var row := _plate(comparisons[i], i == path)
		var mid := row.get_center().y
		var first: Dictionary = option.lesson
		var color := GOLD if i == path else MILK
		var selected: Dictionary = h.classes[path]
		var caption: String = "Selected" if i == path else "vs " + selected.title
		_text(option.title, x + 15, mid - 15, 166, _fit_size(bold, option.title, 166, 18), color, true)
		_text(caption, x + 15, mid + 5, 166, _fit_size(regular, caption, 166, 15), GOLD if i == path else DIM)
		for j in 4:
			var key: String = ["max_hp", "power", "armor", "reach"][j]
			var value := str(first[key]).trim_suffix(".0") + (" m" if key == "reach" else "")
			var column := x + 185 + 65 * j
			_text(value, column, mid - 15, 65, 17, color, true)
			if i != path:
				var change := _stat_change(first[key], selected.lesson[key])
				var ink := Color("8adace") if change.begins_with("+") else Color("ffb698")
				_text(change if change else "–", column, mid + 5, 65, 15, ink if change else DIM, true)
		var armor: String = option.starter_armor
		if option.armor_type != armor:
			armor += " (up to " + option.armor_type + ")"
		var gear := "%s   ·   %s   ·   %s" % [option.role, _weapon(option), armor]
		_text(gear, x + 18, mid + 27, 422, _fit_size(regular, gear, 422, 16), Color(ROLE[option.role]))


func _draw_outfits(h: Dictionary) -> void:
	var flip := _plate(turn_pair, cos(turn) <= 0.)
	_text("Back view" if cos(turn) > 0. else "Front view", flip.position.x, flip.position.y + 27, flip.size.x, 16, GOLD, true)
	var inspect := _plate(inspect_pair, pair_zoom > 1.)
	_text("Full view" if pair_zoom > 1. else "Inspect", inspect.position.x, inspect.position.y + 27, inspect.size.x, 16, GOLD, true)
	for i in 2:
		var option: Dictionary = h.classes[path if i == 0 else alternate]
		var x := card.position.x + 9 + 220 * i
		var y := card.position.y + 380
		var tint := GOLD if i == 0 else MILK
		_text("Selected" if i == 0 else "Preview", card.position.x + 4 + 330 * i, card.position.y + 75, 120, 16, tint, true)
		_text(option.title, x, y, 220, _fit_size(bold, option.title, 220, 19), tint, true)
		var kit := "%s · %s" % [option.starter_armor, _weapon(option)]
		_text(kit, x, y + 20, 220, _fit_size(regular, kit, 220, 16), DIM)
	for b in [next_outfit, take_outfit]:
		var box := _plate(b, false)
		var label := "Next outfit" if b == next_outfit else "Select " + str(h.classes[alternate].title)
		_text(label, box.position.x, box.position.y + 28, box.size.x, _fit_size(bold, label, 200, 17), GOLD, true)


func _stage_description(lesson: Dictionary) -> String:
	match skill_stage:
		SkillStage.UPGRADE:
			return lesson.rank_description
		SkillStage.PARTY:
			return lesson.signature_description
	return lesson.description


func _skill_wraps(detail: String, count: int) -> bool:
	return regular.get_string_size(detail, HORIZONTAL_ALIGNMENT_LEFT, -1, 14 if count > 4 else 16).x > 416


func _skill_timing(lesson: Dictionary, signature: bool) -> String:
	var duration := float(lesson.get("signature_duration" if signature else "duration", 0.))
	var timing := "Instant" if duration == 0. else "%s s cast" % str(duration).trim_suffix(".0")
	var reach := float(lesson.get("skill_range", 0.))
	return "%s m   ·   %s" % [str(reach).trim_suffix(".0"), timing] if reach > 0. else timing


func _draw_skill_comparison(h: Dictionary) -> void:
	for i in skill_tabs.size():
		var tab := _plate(skill_tabs[i], skill_stage == i)
		_text(skill_labels[i], tab.position.x, tab.position.y + 28, tab.size.x, 16, GOLD, true)
	for i in h.classes.size():
		var option: Dictionary = h.classes[i]
		var first: Dictionary = option.lesson
		var row := _plate(comparisons[i], i == path)
		var title: String = first.name
		var detail := _stage_description(first)
		var cost := int(first.cost)
		var cooldown := float(first.cooldown)
		if skill_stage == SkillStage.UPGRADE:
			title = first.rank_name
		elif skill_stage == SkillStage.PARTY:
			title = option.signature
			cost = int(first.signature_cost)
			cooldown = float(first.signature_cooldown)
		var x := row.position.x + 12.
		var compact: bool = h.classes.size() > 4
		var size := 14 if compact else 16
		var wraps := _skill_wraps(detail, h.classes.size())
		var step := 15 if compact else 18
		var y := row.get_center().y + 4. - step - (regular.get_height(size) * .5 if wraps else 0.)
		var price := "%d MP · %s s cooldown" % [cost, str(cooldown).trim_suffix(".0")]
		_text(option.title, x, y, 204, size + 1, GOLD if i == path else MILK, true, HORIZONTAL_ALIGNMENT_LEFT)
		_text(title, x + 208, y, 208, size + 1, Color(ROLE[option.role]), true, HORIZONTAL_ALIGNMENT_RIGHT)
		_text(_skill_timing(first, skill_stage == SkillStage.PARTY), x, y + step, 202, size, DIM, false, HORIZONTAL_ALIGNMENT_LEFT)
		_text(price, x + 206, y + step, 210, size, DIM, false, HORIZONTAL_ALIGNMENT_RIGHT)
		panel.draw_multiline_string(regular, Vector2(x, y + step * 2), detail, HORIZONTAL_ALIGNMENT_LEFT, 416, size, 2, MILK)


func _weapon(c: Dictionary) -> String:
	return c.lesson.get("weapon", c.starter_prop)


func _reach(first: Dictionary) -> String:
	return str(first.reach).trim_suffix(".0") + " m reach"


func _starting_stats(c: Dictionary) -> String:
	var first: Dictionary = c.lesson
	if not first.has("reach"):
		return ""
	return "%d HP   ·   %d power   ·   %d armor   ·   %s" % [
		first.max_hp, first.power, first.armor, _reach(first)
	]


func _stat_change(value: float, baseline: float) -> String:
	var difference := snappedf(value - baseline, .01)
	if is_zero_approx(difference):
		return ""
	return ("+" if difference > 0 else "") + str(difference).trim_suffix(".0")


func _class_delta(option: Dictionary, selected: Dictionary) -> String:
	var first: Dictionary = option.lesson
	var current: Dictionary = selected.lesson
	if not first.has("reach") or not current.has("reach"):
		return ""
	var changes := PackedStringArray()
	for key in ["max_hp", "power", "armor", "reach"]:
		var difference := _stat_change(first[key], current[key])
		if difference.is_empty():
			continue
		var stat: String = {"max_hp": "HP", "reach": "m reach"}.get(key, key)
		changes.append(difference + " " + stat)
	return "  ·  ".join(changes) if changes else "Same starting stats"


func _inspected_class(choices: Array) -> int:
	for buttons in [classes, comparisons]:
		for i in choices.size():
			if buttons[i].visible and _inspecting(buttons[i]):
				return i
	return path


func _draw_changes(option: Dictionary, selected: Dictionary, x: float, y: float, w: float) -> void:
	var first: Dictionary = option.lesson
	var lines := [
		option.title + " vs " + selected.title,
		_weapon(option) + "   ·   " + option.starter_armor + " armor",
		_class_delta(option, selected),
		"%s   ·   %d mana   ·   %.1f s cooldown" % [first.name, first.cost, first.cooldown],
	]
	for i in lines.size():
		var font := bold if i == 0 else regular
		var size := _fit_size(font, lines[i], w, 17)
		_text(lines[i], x, y + i * 23, w, size, [GOLD, MILK, Color("8adace"), DIM][i], i == 0)


func _level_weapon(c: Dictionary) -> String:
	return "Level %d   ·   %s" % [starting_level, _weapon(c)]


func _armor_label(c: Dictionary) -> String:
	var text := "%s armor" % c.starter_armor
	if c.get("armor_type") and c.armor_type != c.starter_armor:
		text += " (up to " + c.armor_type + ")"
	return text


func _loadout(c: Dictionary) -> String:
	return _level_weapon(c) + "   ·   " + _armor_label(c)


func _draw_play() -> void:
	var center := Vector2(23, practice.size.y * .5)
	var ink := DIM if practice.disabled else tint
	practice.draw_arc(center, 13, 0., TAU, 32, Color(ink, .45), 1.5, true)
	var playing := actor if actor and actor.practicing else twin
	if playing and playing.practicing:
		var end := TAU * playing.progress() - PI / 2.
		practice.draw_arc(center, 13, -PI / 2., end, 32, ink, 2.5, true)
		practice.draw_circle(center, 3., ink)
	else:
		var points := PackedVector2Array([
			center + Vector2(-4, -6), center + Vector2(7, 0), center + Vector2(-4, 6)
		])
		practice.draw_colored_polygon(points, ink)


func _fit_size(face: Font, text: String, width: float, preferred: int) -> int:
	var pt := preferred
	while pt > 14 and face.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width:
		pt -= 1
	return pt


func _draw_career(c: Dictionary) -> void:
	var x := 20 if portrait else 896
	var y := 730 + ancestry_space if portrait else 109.
	var w := 800 if portrait else 338
	var first: Dictionary = c.lesson
	var caption := "%s   ·   %s" % [_weapon(c), _reach(first)]
	panel.draw_texture_rect(HUD.class_icon(c.id), Rect2(x + 4, y - 25, 46, 46), false)
	_text(c.title, x + 60, y, w - 60, 22, Color(ROLE[c.role]), true, HORIZONTAL_ALIGNMENT_LEFT)
	_text(caption, x + 60, y + 23, w - 60, _fit_size(regular, caption, w - 60, 17), MILK, false, HORIZONTAL_ALIGNMENT_LEFT)
	var stages := [
		["Level %d" % starting_level, first.name, first.description],
		["Level %d" % first.rank_level, first.rank_name, first.rank_description],
		["Level %d  ·  %d heroes" % [first.level, first.party], c.signature, first.signature_description]
	]
	for i in stages.size():
		var left := x + (269 * i if portrait else 0)
		var top := y + 37 + (0 if portrait else 144 * i)
		var width := 262 if portrait else w
		var area := Rect2(left, top, width, 143 if portrait else 134)
		panel.draw_style_box(_style(INK, EDGE, 7), area)
		_text(stages[i][0], left, top + 24, width, 16, DIM)
		_text(stages[i][1], left, top + 50, width, 19, GOLD, true)
		panel.draw_multiline_string(regular, Vector2(left + 10, top + 76), stages[i][2], HORIZONTAL_ALIGNMENT_CENTER, width - 20, 16, 4, MILK)


func _draw_classes(h: Dictionary, c: Dictionary) -> void:
	var x := classes[0].position.x
	panel.draw_string(
		display,
		Vector2(x, 748 + ancestry_space if tall_portrait else 730 if portrait else 108),
		"Choose a class",
		HORIZONTAL_ALIGNMENT_CENTER,
		800 if portrait else 220,
		30 if tall_portrait else 22,
		GOLD
	)
	var tab := _plate(compare_button, comparing)
	_text("Show hero" if comparing else "Compare", tab.position.x, tab.get_center().y + (9 if tall_portrait else 6), tab.size.x, 25 if tall_portrait else 17, GOLD, true)
	for i in h.classes.size():
		var option: Dictionary = h.classes[i]
		var box := _plate(classes[i], i == path)
		var p := box.position
		var glyph := HUD.class_icon(option.id)
		var color := GOLD if i == path else MILK
		var role := "%s  ·  %s" % [option.role, option.starter_armor]
		var accent := Color(ROLE[option.role])
		if not portrait and option.lesson.has("reach"):
			role += "  ·  Basic %s m" % str(option.lesson.reach).trim_suffix(".0")
		if portrait and not tall_portrait and h.classes.size() > 3:
			var mid := box.get_center().x
			panel.draw_texture_rect(glyph, Rect2(mid - 14, p.y + 6, 28, 28), false)
			var width := box.size.x - 14.
			var pt := _fit_size(bold, option.title, width, 18)
			_text(option.title, p.x + 7, p.y + 52, width, pt, color, true)
			_text(role, p.x + 7, p.y + 72, width, _fit_size(regular, role, width, 16), accent)
			continue
		var compact := box.size.y < 70.
		var side := 66. if tall_portrait else 36. if compact else 51.
		var mid := box.get_center().y
		var left := p.x + side + 26.
		var width := box.end.x - left - (10. if portrait else 36.)
		panel.draw_texture_rect(glyph, Rect2(p.x + 14, mid - side / 2., side, side), false)
		_text(
			option.title, left, mid - (2 if compact else 6), width,
			_fit_size(bold, option.title, width, 30 if tall_portrait else 19 if portrait or compact else 21),
			color, true, HORIZONTAL_ALIGNMENT_LEFT
		)
		_text(
			role, left, mid + (30 if tall_portrait else 17 if compact else 20), width,
			_fit_size(regular, role, width, 26 if tall_portrait else 16 if compact else 17),
			accent, false, HORIZONTAL_ALIGNMENT_LEFT
		)
		if not portrait and i == path:
			_diamond(Vector2(box.end.x - 24, mid), 7, GOLD)
	var guide := "%s   ·   %s" % [c.difficulty, c.playstyle]
	var w := practice.size.x
	var detail_width := 800. if portrait else w
	_text(
		guide, x, 1135 + ancestry_space if tall_portrait else 854 if portrait else 135, detail_width,
		_fit_size(regular, guide, detail_width, 24 if tall_portrait else 16), DIM
	)
	var first: Dictionary = c.lesson
	var lesson := _plate(practice, false)
	var label := "Preview %s   ·   Lv 1" % first.name
	var detail: String = first.description
	if twin:
		label = "Preview both skills   ·   Lv 1"
		detail = "%s   /   %s" % [first.name, h.classes[alternate].lesson.name]
	var label_size := _fit_size(bold, label, w - 52, 24 if tall_portrait else 17)
	_text(label, x + 43, lesson.position.y + (39 if tall_portrait else 23), w - 52, label_size, tint, true)
	var size := _fit_size(regular, detail, w - 52, 21 if tall_portrait else 16)
	_text(detail, x + 43, lesson.position.y + (71 if tall_portrait else 45), w - 52, size, MILK)
	var rank := "Lv %d   ·   %s" % [first.rank_level, first.rank_name]
	var signature := "%s   ·   Needs Lv %d + %d heroes" % [c.signature, first.level, first.party]
	var y := lesson.end.y + 22
	var inspected := path if portrait else _inspected_class(h.classes)
	if inspected != path:
		_draw_changes(h.classes[inspected], c, x, y, w)
	else:
		if portrait:
			y += 5.
			var path_text := rank + "      ›      " + signature
			_text(path_text, x, y, detail_width, _fit_size(bold, path_text, detail_width, 22 if tall_portrait else 17), GOLD, true)
		else:
			_text(rank, x, y, w, 16, MILK, true)
			y += 23.
			_text(signature, x, y, w, _fit_size(bold, signature, w, 17), GOLD, true)
		panel.draw_multiline_string(
			regular, Vector2(x, y + (27 if tall_portrait else 21)), c.description, HORIZONTAL_ALIGNMENT_CENTER,
			detail_width - 1, 21 if tall_portrait else 16, 2, DIM
		)


func _draw_begin() -> void:
	var box := begin.get_rect()
	var hot := begin.is_hovered() or begin.has_focus()
	var ready := _valid and actor != null and not begin.disabled
	var fill := Color("f9d388") if hot else Color("e2ae60")
	panel.draw_style_box(_style(fill if ready else Color("665c50"), MILK if hot else GOLD, 8), box)
	panel.draw_style_box(_style(Color.TRANSPARENT, Color("775328"), 5), box.grow(-5))
	var action := "Begin adventure"
	if comparing and comparison == Comparison.RACES:
		action = "Return to hero"
	elif not actor:
		action = "Preview pending"
	elif not _valid:
		action = "Check hero name"
	elif begin.disabled:
		action = "Entering…"
	begin.accessibility_name = action
	_text(
		action,
		box.position.x,
		box.get_center().y + (10 if tall_portrait else 8),
		box.size.x,
		29 if tall_portrait else 22,
		INK if ready else MILK,
		true
	)
