extends Control
## Interactive paper doll. Selection and previews are local. Items, ownership,
## limits, prices and applied changes always come back in the next Go snapshot.
signal ordered(command: String)
signal browse(page: String)

const ACTOR = preload("res://field_actor.gd")
const HUD = preload("res://field_hud.gd")
const STAGE = preload("res://hero_stage.gd")
const ATLAS := preload("res://items/slots.svg")
const FRAME := preload("res://grimoire.gd")
const INK := FRAME.INK
const BONE := Color("f6eacf")
const OCHRE := FRAME.GOLD
const EDGE := FRAME.BRASS
const PALE := Color("ddc9a6")
const AQUA := Color("8ce1ca")
const SLOT_ART := [
	"head",
	"shoulders",
	"body",
	"cloak",
	"wrists",
	"hands",
	"waist",
	"legs",
	"feet",
	"main_hand",
	"off_hand",
	"neck",
	"ring_1",
	"ring_2",
	"charm"
]
const ARMOR_RAIL := ["head", "neck", "shoulders", "cloak", "body", "wrists"]
const ACCESSORY_RAIL := ["hands", "waist", "legs", "feet", "ring_1", "ring_2", "charm"]
const ACTIONS := ["upgrade", "socket", "enchant", "rework", "salvage"]
const LEFT := 680.0
const HEIGHT := 502.0
const RIGHT := 436.0
const STUDY := Color("54301b")
# Orthographic span and focal height in the neutral rig's local metres.
const STUDY_VIEW := {
	"head": Vector2(.91, 1.76),
	"shoulders": Vector2(1.52, 1.43),
	"neck": Vector2(.74, 1.36),
	"body": Vector2(1.25, 1.20),
	"cloak": Vector2(1.66, 1.05),
	"legs": Vector2(1.20, .63),
	"waist": Vector2(.89, 1.0),
	"charm": Vector2(.64, .95),
	"feet": Vector2(.84, .285),
	"hands": Vector2(.44, 1.02),
	"wrists": Vector2(.53, 1.15),
	"ring_1": Vector2(.24, .99),
	"ring_2": Vector2(.24, .99),
	"main_hand": Vector2(2.05, 1.12),
	"off_hand": Vector2(1.21, 1.13)
}

var figures := SubViewport.new()
var camera := Camera3D.new()
var studio_ambient := 0.
var view := TextureRect.new()
var actor: Node3D
var turn := .19
var dragging := false
var preview_touches := {}
var pinch_span := 0.
var fitting_until := 0
var closeup := false
var zoom_in_button := MOUSE_BUTTON_WHEEL_DOWN
var left := Panel.new()
var right := Panel.new()
var plates := {}
var slot_names := {}
var stylist := preload("res://stylist.gd").new()
var worn_style := ""
var stage_name := Label.new()
var trial_balance := Label.new()
var summary := Label.new()
var note := Label.new()
var zoom := Button.new()
var name_label := Label.new()
var position_label := Label.new()
var subtitle := Label.new()
var description := RichTextLabel.new()
var equip := Button.new()
var try_on := Button.new()
var improve := {}
var options := Button.new()
var item_strip: Array[Button] = []
var options_item := ""
var change_kit := preload("res://packed_kit.gd").new()
var pack := Button.new()
var protect := Button.new()
var item_prev := Button.new()
var item_next := Button.new()
var member_prev := Button.new()
var member_next := Button.new()
var art := TextureRect.new()
var backdrop := TextureRect.new()
var modal := Panel.new()
var back := Button.new()
var storage := Button.new()
var confirm_title := Label.new()
var confirm_detail := Label.new()
var terms_scroll := ScrollContainer.new()
var confirm := Button.new()
var cycle := Button.new()
var pattern := 0
var prompt := ""
var quote := ""
var reviewed_kit := PackedStringArray()
var state := {}
var who := ""
var inventory := []
var members := {}
var reserve := false
var personal := preload("res://personal_packs.gd").new()
var appearance_button := Button.new()
var busy := Label.new()
var slot := "body"
var picked := ""
var choices: Array = []
var worn := {}
var upgrades := {}
var compare := false
var current := {}
var inspected := {}
var _last_kit := []
var _tracking: MeshInstance3D


static func emblem(key: String) -> AtlasTexture:
	var texture := AtlasTexture.new()
	texture.atlas = ATLAS
	texture.region = Rect2(maxi(0, SLOT_ART.find(key)) * 64, 0, 64, 64)
	return texture


static func _border(bg: Color, edge: Color, rounding := 4) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	box.bg_color = bg
	box.border_color = edge
	box.set_corner_radius_all(rounding)
	box.set_border_width_all(1)
	return box


func _put(parent: Control, control: Control, x: float, y: float, w: float, h: float) -> void:
	parent.add_child(control)
	control.position = Vector2(x, y)
	control.size = Vector2(w, h)
	control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED


func _label(
	parent: Control, l: Label, bounds: Rect2, pt: int, color: Color, centered := false
) -> void:
	_put(parent, l, bounds.position.x, bounds.position.y, bounds.size.x, bounds.size.y)
	l.mouse_filter = Control.MOUSE_FILTER_IGNORE
	l.add_theme_font_size_override("font_size", pt)
	l.add_theme_color_override("font_color", color)
	l.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	if centered:
		l.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER


func _button(
	parent: Control, b: Button, bounds: Rect2, caption: String, callback: Callable, pt := 16
) -> void:
	_put(parent, b, bounds.position.x, bounds.position.y, bounds.size.x, bounds.size.y)
	b.focus_mode = Control.FOCUS_ALL
	var ring := _border(Color.TRANSPARENT, Color("ffda8b"))
	ring.set_border_width_all(3)
	b.add_theme_stylebox_override("focus", ring)
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_font_size_override("font_size", pt)
	b.add_theme_color_override("font_color", BONE)
	b.add_theme_color_override("font_disabled_color", PALE)
	b.add_theme_stylebox_override("normal", _border(Color("231b17"), EDGE))
	b.add_theme_stylebox_override("hover", _border(STUDY, OCHRE))
	b.add_theme_stylebox_override("pressed", _border(Color("481511"), OCHRE))
	b.add_theme_stylebox_override("disabled", _border(INK, Color("45342b")))
	b.text = caption
	b.pressed.connect(callback)


func _ready() -> void:
	_put(self, left, 0, 0, LEFT, HEIGHT)
	_put(self, right, LEFT + 16, 0, RIGHT, HEIGHT)
	left.add_theme_stylebox_override("panel", _border(INK, EDGE))
	right.add_theme_stylebox_override("panel", _border(INK, EDGE))
	_build_stage()
	_build_details()
	personal.setup(self)
	personal.choose.connect(_choose_hero)
	personal.inspect.connect(_inspect_owned)
	_build_confirm()
	_label(right, busy, Rect2(1, 1, 434, 500), 20, OCHRE, true)
	busy.add_theme_stylebox_override("normal", _border(INK, EDGE))
	busy.text = "Fetching reserve gear…"
	busy.mouse_filter = Control.MOUSE_FILTER_STOP
	busy.hide()
	stylist.setup(self)
	for panel in [modal, personal, stylist]:
		panel.visibility_changed.connect(_panel_focus.bind(panel))
	visibility_changed.connect(_visibility)
	_visibility()


func fit(tall: bool) -> void:
	right.position = Vector2(0, HEIGHT + 14) if tall else Vector2(LEFT + 16, 0)
	right.scale = Vector2.ONE
	if tall:
		right.position.x = (LEFT - RIGHT) / 2
		right.pivot_offset = Vector2(RIGHT / 2, 0)
		right.scale = Vector2(1.22, 1.22)


func _build_stage() -> void:
	STAGE.setup(self, figures, camera)
	studio_ambient = camera.environment.ambient_light_energy
	backdrop.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	backdrop.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	backdrop.modulate = Color(.82, .77, .72, .66)
	_put(left, backdrop, 3, 3, LEFT - 6, HEIGHT - 6)
	var shadow := TextureRect.new()
	var fade := GradientTexture2D.new()
	fade.gradient = Gradient.new()
	fade.gradient.offsets = PackedFloat32Array([0., .18, .4, .6, .82, 1.])
	fade.gradient.colors = PackedColorArray([
		INK, Color("100e0eda"), Color("100e0e33"), Color("100e0e33"), Color("100e0eda"), INK
	])
	fade.fill_to = Vector2.RIGHT
	shadow.texture = fade
	_put(left, shadow, 3, 3, LEFT - 6, HEIGHT - 6)
	view.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	view.texture = figures.get_texture()
	view.mouse_default_cursor_shape = Control.CURSOR_DRAG
	view.gui_input.connect(_rotate)
	zoom.tooltip_text = "Drag the hero to turn. Pinch or scroll to zoom."
	view.visibility_changed.connect(_reset_gesture)
	_put(left, view, 119, 2, 442, 442)
	_label(left, stage_name, Rect2(162, 7, 356, 42), 20, OCHRE, true)
	FRAME.FOLIO.heading(stage_name)
	stage_name.add_theme_stylebox_override("normal", _border(Color("140f0ee8"), EDGE))
	_label(left, trial_balance, Rect2(232, 343, 355, 49), 16, AQUA, true)
	trial_balance.add_theme_stylebox_override("normal", _border(Color("140f0ef2"), EDGE))
	trial_balance.hide()
	_label(left, summary, Rect2(154, 396, 372, 33), 16, BONE, true)
	summary.add_theme_stylebox_override("normal", _border(Color("140f0ee8"), EDGE))
	_button(left, member_prev, Rect2(111, 7, 44, 42), "‹", _member.bind(-1), 26)
	_button(left, member_next, Rect2(525, 7, 44, 42), "›", _member.bind(1), 26)
	_button(left, appearance_button, Rect2(101, 439, 146, 46), "Appearance", stylist.open)
	_label(left, note, Rect2(419, 346, 176, 40), 14, PALE, true)
	_button(left, change_kit, Rect2(83, 346, 144, 46), "Swap kit", _review.bind("kit"))
	_button(left, zoom, Rect2(433, 439, 146, 46), "Zoom in", _zoom)
	_button(left, storage, Rect2(15, 429, 60, 60), "", _packs)
	storage.icon = HUD.ART.bag
	storage.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
	storage.expand_icon = true
	storage.accessibility_name = "Bags and vault"
	storage.tooltip_text = "Bags and vault"


func _build_details() -> void:
	_button(right, item_prev, Rect2(16, 14, 44, 40), "‹", _step.bind(-1), 25)
	_button(right, item_next, Rect2(376, 14, 44, 40), "›", _step.bind(1), 25)
	_label(right, position_label, Rect2(61, 14, 314, 40), 20, OCHRE, true)
	for index in 5:
		var button := Button.new()
		_button(right, button, Rect2(0, 62, 54, 54), "", _choose_item.bind(button))
		button.expand_icon = true
		button.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
		button.hide()
		item_strip.append(button)
	art.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	art.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	_put(right, art, 18, 69, 68, 68)
	_label(right, name_label, Rect2(97, 58, 323, 61), 20, OCHRE)
	name_label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	name_label.max_lines_visible = 2
	_label(right, subtitle, Rect2(98, 117, 320, 27), 16, PALE)
	_put(right, description, 21, 155, 397, 138)
	description.bbcode_enabled = true
	description.add_theme_color_override("default_color", BONE)
	description.add_theme_font_size_override("normal_font_size", 17)
	description.add_theme_constant_override("line_separation", 3)
	_button(right, try_on, Rect2(17, 307, 197, 44), "Try on", _preview)
	_button(right, equip, Rect2(222, 307, 197, 44), "Equip", _equip)
	equip.add_theme_stylebox_override("normal", _border(Color("76231b"), OCHRE))
	for i in ACTIONS.size():
		var b := Button.new()
		var action: String = ACTIONS[i]
		_button(
			right, b, Rect2(17 + 81 * i, 367, 78, 42), action.capitalize(), _review.bind(action), 14
		)
		improve[action] = b
	_button(right, pack, Rect2(17, 429, 260, 44), "", _pack, 16)
	_button(right, protect, Rect2(286, 429, 133, 44), "Lock", _protect)
	protect.tooltip_text = "Prevent sale and salvage. Equipping and improving still work."
	_button(right, options, Rect2(17, 429, 402, 44), "Item options", _toggle_options)
	options.tooltip_text = "Manage storage, upgrades and salvage."


func _toggle_options() -> void:
	options_item = "" if options_item else picked
	_detail()


func _choose_item(button: Button) -> void:
	_cancel()
	picked = button.get_meta("gear_id")
	compare = false
	refresh(state)


func _show_choices() -> void:
	var count := mini(choices.size(), item_strip.size())
	var start := clampi(choices.find(inspected) - count / 2, 0, choices.size() - count)
	for index in item_strip.size():
		var button := item_strip[index]
		button.visible = count > 1 and index < count
		if not button.visible:
			continue
		var candidate: Dictionary = choices[start + index]
		button.position.x = (RIGHT - count * 62.) / 2 + 4 + index * 62
		button.set_meta("gear_id", candidate.id)
		button.icon = HUD.RELICS.gear_icon(candidate, emblem(slot))
		button.tooltip_text = candidate.name + ("   ·   Worn" if candidate.equipped else "")
		button.accessibility_name = button.tooltip_text
		var selected: bool = candidate.id == picked
		var border := OCHRE if selected else Color(HUD.RARITY.get(candidate.rarity, "6d5336"))
		var style := _border(STUDY if selected else INK, border)
		style.set_border_width_all(3 if selected else 1)
		button.add_theme_stylebox_override("normal", style)


func _build_confirm() -> void:
	_put(right, modal, 1, 1, 434, 500)
	modal.add_theme_stylebox_override("panel", _border(Color("211912"), OCHRE))
	_label(modal, confirm_title, Rect2(25, 26, 384, 85), 23, OCHRE, true)
	confirm_title.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_put(modal, terms_scroll, 22, 114, 390, 195)
	terms_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	_label(terms_scroll, confirm_detail, Rect2(0, 0, 390, 195), 17, BONE, true)
	confirm_detail.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	confirm_detail.size_flags_vertical = Control.SIZE_EXPAND_FILL
	confirm_detail.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_button(modal, cycle, Rect2(22, 316, 388, 48), "", _next_affix)
	_button(modal, back, Rect2(22, 385, 186, 54), "Back", _cancel)
	_button(modal, confirm, Rect2(224, 385, 186, 54), "Confirm", _commit)
	confirm.add_theme_stylebox_override("normal", _border(Color("76231b"), OCHRE))
	modal.hide()


func _panel_focus(panel: Control) -> void:
	if not panel.is_visible_in_tree():
		return
	var owner := get_viewport().gui_get_focus_owner()
	if owner and is_ancestor_of(owner):
		if panel == modal:
			back.grab_focus()
		else:
			owner.release_focus()


func panel_open() -> bool:
	return modal.visible or personal.visible or stylist.visible


func dismiss_panel() -> bool:
	if modal.visible:
		_cancel()
	elif stylist.visible:
		stylist.cancel()
	elif personal.visible:
		personal.hide()
	elif options_item:
		_toggle_options()
	else:
		return false
	return true


func navigation() -> Array:
	if modal.visible:
		return [back, cycle, confirm]
	for panel in [stylist, personal]:
		if panel.visible:
			return panel.find_children("*", "Button", true, false)
	if busy.visible:
		return [member_prev, member_next]
	return (
		[try_on, equip, protect, options, pack] + improve.values() + item_strip
		+ [item_prev, item_next, member_prev, member_next, zoom, appearance_button, change_kit, storage]
		+ plates.values()
	)


func _visibility() -> void:
	var active := is_visible_in_tree()
	figures.render_target_update_mode = (
		SubViewport.UPDATE_ALWAYS if active else SubViewport.UPDATE_DISABLED
	)
	figures.process_mode = Node.PROCESS_MODE_INHERIT if active else Node.PROCESS_MODE_DISABLED
	set_process(active)
	set_process_input(active)
	if not active:
		if options_item:
			options_item = ""
			_last_kit = []
		personal.hide()
		stylist.cancel()
		_cancel()
		compare = false


func _reset_gesture() -> void:
	dragging = false
	preview_touches.clear()
	pinch_span = 0.


func _notification(what: int) -> void:
	if what == NOTIFICATION_APPLICATION_FOCUS_OUT:
		_reset_gesture()


func _input(event: InputEvent) -> void:
	if event is InputEventScreenTouch and not event.pressed:
		preview_touches.erase(event.index)
		if preview_touches.is_empty():
			pinch_span = 0.
	if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT and not event.pressed and event.device != InputEvent.DEVICE_ID_EMULATION:
		dragging = false


func _touch_span() -> float:
	var points := preview_touches.values()
	return maxf(1., points[0].distance_to(points[1]))


func _rotate(event: InputEvent) -> void:
	if event is InputEventMouse and event.device == InputEvent.DEVICE_ID_EMULATION:
		return
	if event is InputEventScreenTouch and event.pressed and preview_touches.size() < 2:
		dragging = false
		preview_touches[event.index] = event.position
		if preview_touches.size() == 2:
			pinch_span = _touch_span()
	if event is InputEventScreenDrag and preview_touches.has(event.index):
		preview_touches[event.index] = event.position
		if preview_touches.size() == 2:
			var span := _touch_span()
			if absf(span - pinch_span) >= maxf(6., pinch_span * .12):
				if closeup != (span > pinch_span):
					_zoom()
				pinch_span = span
		elif pinch_span == 0.:
			turn += event.relative.x * .013
	if not preview_touches.is_empty():
		return
	if event is InputEventMagnifyGesture and event.factor != 1. and closeup != (event.factor > 1.):
		_zoom()
	if event is InputEventMouseButton:
		if event.button_index == MOUSE_BUTTON_LEFT:
			dragging = event.pressed
		elif (
			event.pressed and event.button_index in [MOUSE_BUTTON_WHEEL_UP, MOUSE_BUTTON_WHEEL_DOWN]
		):
			closeup = event.button_index == zoom_in_button
			_frame()
	if event is InputEventMouseMotion and dragging:
		turn += event.relative.x * .013


func _process(dt: float) -> void:
	if actor:
		var heading := turn
		if not stylist.visible and slot == "off_hand" and actor.attire.relics.harness.back_accessory():
			heading += PI - .23 - (.55 if who == "fenn" else .19)
		elif closeup and not stylist.visible and slot == "shoulders" and is_instance_valid(_tracking):
			heading -= .55 if who == "fenn" else .19
			heading += 1.04
		elif closeup and not stylist.visible and slot in ["hands", "wrists"]:
			heading -= .55 if who == "fenn" else .19
			heading += 1.24
		elif closeup and not stylist.visible and slot in ["ring_1", "ring_2"]:
			# Show the bezel on the outside of the hand. Keep drag offsets.
			heading -= .55 if who == "fenn" else .19
			heading += 1.50 if slot == "ring_1" else -1.58
			if who == "fenn" and is_instance_valid(_tracking) and _tracking.name == &"WristR":
				heading += .30
		actor.rotation.y = lerp_angle(actor.rotation.y, heading, 1 - exp(-17 * dt))
		if is_instance_valid(_tracking) and _tracking.mesh and _tracking.visible:
			# Keep a small moving accessory in frame as the player turns.
			var center := _study_center()
			var goal := center + _camera_offset()
			camera.position = camera.position.lerp(goal, 1. - exp(-dt * 18.))


func _camera_offset() -> Vector3:
	return Vector3(0, .23 if closeup and stylist.visible else 1.22, 7)


func _study_center() -> Vector3:
	# With no ring or off-hand equipped, frame the open palm rather
	# than the belt behind it. A fitted item has its own mesh centre.
	if _tracking.name in [&"WristL", &"WristR"]:
		if slot == "wrists":
			return _tracking.to_global(Vector3(0., -.14, .04))
		var palm := Vector3(-.027 if _tracking.name == &"WristL" else .027, -.317, .129)
		return _tracking.to_global(palm)
	return STAGE.inspection_center(_tracking, actor.kind)


func _zoom() -> void:
	closeup = not closeup
	_frame()


func _frame() -> void:
	var h: float = {"sol": 3.72, "brin": 2.81, "oren": 3.57, "fenn": 2.93}.get(who, 3.19)
	camera.size = h * (.52 if closeup else .94)
	var y := h * (.43 if closeup else .28)
	if not closeup and who == "brin" and current.get("starter_prop") == "Stonecut":
		camera.size += .33
	_tracking = null
	if actor:
		if not actor.bones.study:
			actor.bones.study = preload("res://gear_study.gd").new()
		actor.bones.study.slot = "" if stylist.visible else slot
		actor.attire.relics.inspect_hands = (
			not stylist.visible and slot in ["wrists", "hands", "ring_1", "ring_2"]
		)
	var portrait := closeup and stylist.visible
	camera.environment.ambient_light_energy = studio_ambient * (1.36 if portrait else 1.)
	if portrait and actor:
		_tracking = actor.rig.find_child("Cowl", true, false)
		camera.size = STAGE.portrait_span(actor.kind) * actor.rig.scale.y
	elif closeup and actor and STUDY_VIEW.has(slot):
		var focus: Vector2 = STUDY_VIEW[slot]
		if who == "fenn":
			if slot in ["feet", "legs"]:
				focus = Vector2(1.38, .74)
			else:
				focus.y += .18
		camera.size = focus.x * actor.rig.scale.y
		y = focus.y * actor.rig.scale.y
		if slot == "head":
			_tracking = actor.rig.find_child("Cowl", true, false)
			camera.size = STAGE.portrait_span(actor.kind) * actor.rig.scale.y
			y = STAGE.inspection_center(_tracking, actor.kind).y
		elif slot == "main_hand":
			_tracking = actor.attire.relics.hand
			if _tracking.mesh:
				var span := _tracking.mesh.get_aabb().size.length()
				camera.size = maxf(.64, span * actor.rig.scale[actor.rig.scale.max_axis_index()] * 1.17)
		elif slot == "charm":
			_tracking = actor.attire.relics.charm
			if _tracking.mesh and HUD.RELICS.KEEPSAKES.has(_tracking.mesh.resource_name):
				camera.size = .48 * actor.rig.scale.y
		elif slot == "shoulders":
			for pin in actor.attire.relics.harness._anchors:
				if pin.slot == slot and pin.node.mesh and pin.node.visible:
					_tracking = pin.node
					actor.attire.relics.inspect_hands = true
					var size := _tracking.mesh.get_aabb().size * _tracking.global_basis.get_scale().abs()
					camera.size = size.length() * 1.1
					break
		elif slot in ["hands", "wrists", "ring_1", "ring_2", "off_hand"]:
			for pin in actor.attire.relics.harness._anchors:
				if pin.slot == slot and pin.node.mesh:
					_tracking = pin.node
					break
			if not _tracking:
				var arm := "WristR" if slot == "ring_2" else "WristL"
				_tracking = actor.rig.find_child(arm, true, false)
				camera.size = .61 * actor.rig.scale.y
	var center := Vector3.UP * y
	if _tracking and _tracking.mesh:
		center = _study_center()
	camera.position = center + _camera_offset()
	camera.look_at(center)
	zoom.text = "Full view" if closeup else "Face" if stylist.visible else "Zoom in"


func _spawn() -> void:
	worn_style = current.get("appearance", "") + "/" + current.get("headwear", "")
	if not actor or actor.actor_id != who:
		turn = PI - .23 if slot == "cloak" else .55 if who == "fenn" else .19
	if actor:
		actor.queue_free()
	_last_kit = []
	actor = ACTOR.new()
	figures.add_child(actor)
	actor.spawn(
		{
			"hero_id": who,
			"id": who,
			"x": 0,
			"z": 0,
			"headwear": stylist.hat_id() if stylist.visible else current.get("headwear", ""),
			"appearance": stylist.code() if stylist.visible else current.get("appearance", "")
		},
		false
	)
	actor.badge.hide()
	actor.ring.hide()
	actor.rotation.y = turn
	backdrop.texture = load("res://gallery/%s.webp" % who)
	_frame()


func _make_slots() -> void:
	for info in state.gear_slots:
		var key: String = info.id
		var anchor := Vector2(275 if key == "main_hand" else 345, 433)
		var on_right := ACCESSORY_RAIL.has(key)
		var rail := ACCESSORY_RAIL if on_right else ARMOR_RAIL
		if rail.has(key):
			anchor = Vector2(605 if on_right else 15, 12 + rail.find(key) * 69)
		var box := Button.new()
		_button(left, box, Rect2(anchor, Vector2(60, 60)), "", _select.bind(key))
		var icon := TextureRect.new()
		icon.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		icon.mouse_filter = Control.MOUSE_FILTER_IGNORE
		_put(box, icon, 5, 5, 50, 50)
		var tag := Control.new()
		_put(box, tag, 38, 0, 22, 22)
		tag.mouse_filter = Control.MOUSE_FILTER_IGNORE
		tag.draw.connect(_upgrade_marker.bind(tag))
		plates[key] = box
		slot_names[key] = info.name


func _upgrade_marker(tag: Control) -> void:
	tag.draw_circle(Vector2(11, 11), 11., INK, true, -1., true)
	tag.draw_colored_polygon(PackedVector2Array([Vector2(4, 15), Vector2(11, 5), Vector2(18, 15)]), AQUA)


func _packs() -> void:
	if not busy.visible:
		stylist.cancel()
		_cancel()
		personal.open()


func _inspect_owned(item: Dictionary) -> void:
	_point_at(item.slot)
	picked = item.id
	compare = false
	_cancel()
	refresh(state)


func _member(step: int) -> void:
	if busy.visible or members.is_empty():
		return
	var ids := members.keys()
	_choose_hero(ids[posmod(ids.find(who) + step, ids.size())])


func _choose_hero(id: String) -> void:
	if who == id:
		return
	stylist.cancel()
	who = id
	_spawn_next()


func _spawn_next() -> void:
	_cancel()
	picked = ""
	compare = false
	if actor:
		actor.queue_free()
		actor = null
	refresh(state)


static func reward_recipient(item: Dictionary, recent: Array, heroes: Dictionary, quests: Array = []) -> String:
	var carrier: String = item.get("owner_id", item.get("pack_id", ""))
	if carrier:
		return carrier
	for records in [recent, quests]:
		for reward in records:
			if reward.get("gear_id") == item.id:
				var id: String = reward.get("gear_hero_id", "")
				if heroes.has(id) and heroes[id].role == item.role:
					return id
	return ""


func open_item(item: Dictionary) -> void:
	_point_at(item.slot)
	picked = item.id
	var carrier := reward_recipient(item, state.get("recent", []), members, state.get("quests", []))
	if members.has(carrier):
		who = carrier
	else:
		for hero in state.party:
			if hero.role == item.role:
				who = hero.hero_id
				break
	if actor and actor.actor_id != who:
		actor.queue_free()
		actor = null
	compare = false
	_cancel()
	refresh(state)


func _point_at(key: String) -> void:
	if slot != key and (slot == "cloak" or key == "cloak"):
		turn = PI - .23 if key == "cloak" else .19
	slot = key
	_frame()


func _select(key: String) -> void:
	personal.hide()
	stylist.cancel()
	_cancel()
	_point_at(key)
	picked = upgrades.get(key, {}).get("id", "")
	compare = false
	refresh(state)


func _step(direction: int) -> void:
	if choices.is_empty():
		return
	_cancel()
	picked = choices[posmod(choices.find(inspected) + direction, choices.size())].id
	compare = false
	refresh(state)


func _preview() -> void:
	compare = not compare
	refresh(state)


func _protect() -> void:
	if not inspected.is_empty():
		ordered.emit("lock:" + inspected.id + (":0" if inspected.get("locked") else ":1"))


func _pack() -> void:
	if inspected.is_empty():
		return
	compare = false
	var carrier: String = inspected.get("pack_id", "")
	var verb := "unpack:" + carrier if carrier else "pack:" + who
	if inspected.equipped:
		verb = "outfit:" + who + ":stow"
	elif reserve and not carrier:
		verb = "outfit:" + who + ":pack"
	ordered.emit(verb + ":" + inspected.id)


static func fitting_order(item: Dictionary, hero_id: String) -> String:
	var owner: String = item.get("owner_id", "")
	if item.equipped or owner:
		return "outfit:%s:remove:%s" % [owner if owner else hero_id, item.id]
	return "outfit:%s:wear:%s" % [hero_id, item.id] if hero_id else ""


func request_fitting(command: String) -> void:
	var now := Time.get_ticks_msec()
	if command.is_empty() or now < fitting_until:
		return
	fitting_until = now + 350
	ordered.emit(command)


func _equip() -> void:
	if inspected.is_empty():
		browse.emit("craft")
		return
	if _reserve(inspected):
		_review("release")
		return
	compare = false
	request_fitting(fitting_order(inspected, who))


func _reserve(item: Dictionary) -> bool:
	return not item.get("equipped", false) and not item.get("owner_id", "").is_empty()


func _next_affix() -> void:
	pattern += 1
	_review("rework")


func _affix_options() -> Array:
	return state.get("rework", []).filter(func(a): return a.name != inspected.get("affix"))


func _replacement() -> Dictionary:
	var options := _affix_options()
	return options[pattern % options.size()]


func _rework_terms() -> String:
	for old in state.get("rework", []):
		if old.name == inspected.get("affix"):
			var target := _replacement()
			return (
				"Lose  %s · %s\nGain  %s · %s\n\n%s   (%dg held)\n%s"
				% [
					old.name,
					old.stats,
					target.name,
					target.stats,
					target.price,
					state.gold,
					target.get(
						"blocked", "All other properties stay. Each change costs the full price."
					)
				]
			)
	return ""


func _review(action: String) -> void:
	personal.hide()
	if action != prompt:
		pattern = 0
	prompt = action
	cycle.visible = prompt == "rework"
	terms_scroll.size.y = 195 if cycle.visible else 256
	terms_scroll.scroll_vertical = 0
	quote = _terms()
	if cycle.visible:
		confirm_title.text = "Rework " + inspected.name + "?"
		confirm_detail.text = quote
		confirm.disabled = quote.is_empty() or _replacement().has("blocked")
		confirm.text = "Rework"
		var n := _affix_options().size()
		cycle.text = "Next affix   ·   %d / %d    ›" % [1 + pattern % n, n]
		modal.show()
		return
	if action == "kit":
		reviewed_kit = change_kit.review_ids.duplicate()
		confirm_title.text = "Switch %s’s kit?" % current.name
		confirm_detail.text = quote
		confirm.disabled = change_kit.blocked
		confirm.text = "Swap kit"
		modal.show()
		return
	confirm_title.text = action.capitalize() + " " + inspected.name + "?"
	confirm_detail.text = quote
	var blocked: String = inspected.get(action + "_blocked", "")
	confirm.disabled = not blocked.is_empty()
	confirm.text = "Use supplies" if inspected.has(action + "_review") else action.capitalize()
	if blocked and blocked != quote:
		confirm_detail.text += "\n\n" + blocked
	if action == "salvage" and not blocked:
		confirm_detail.text += "\n\nThe item will be destroyed."
	modal.show()


func _terms() -> String:
	if prompt == "rework":
		return _rework_terms()
	if prompt == "kit":
		return change_kit.detail
	if prompt == "release":
		return (
			"Remove this piece from "
			+ inspected.get("owner_name", "reserve")
			+ " and return it to the bags."
		)
	return inspected.get(prompt + "_hint", "")


func _commit() -> void:
	if prompt == "kit":
		if quote != _terms() or change_kit.blocked or reviewed_kit != change_kit.review_ids:
			_cancel()
			return
		_cancel()
		compare = false
		picked = ""
		var command := "outfit:" + who + ":kit:" if reserve else "kit:" + who + ":"
		ordered.emit(command + ",".join(change_kit.ids))
		return
	if prompt.is_empty() or inspected.is_empty() or quote != _terms():
		return
	var verb: String = "equip" if prompt == "release" else prompt
	_cancel()
	compare = false
	# Godot JSON numbers may be floats. The server compares an integer rank token.
	var expected := ":%d" % inspected.get("upgrade", 0) if verb == "upgrade" else ""
	if verb in ["socket", "enchant"]:
		expected = ":" + state.get("station", "")
	if verb == "rework":
		expected = (
			":%s:%d:%s" % [inspected.affix, inspected.get("reworks", 0), _replacement().token]
		)
	if verb == "salvage":
		expected = (
			":%d:%s:%s"
			% [inspected.get("upgrade", 0), inspected.get("gem", ""), inspected.get("enchant", "")]
		)
		if inspected.get("reworks", 0):
			expected += ":%d" % inspected.reworks
	expected += str(inspected.get(verb + "_review", ""))
	ordered.emit(verb + ":" + inspected.id + expected)


func _cancel() -> void:
	var owner := get_viewport().gui_get_focus_owner()
	if modal.visible and owner and modal.is_ancestor_of(owner):
		var source: Button = improve.get(prompt, equip if prompt == "release" else change_kit)
		if source.is_visible_in_tree() and not source.disabled:
			source.grab_focus()
	prompt = ""
	modal.hide()


func refresh(snapshot: Dictionary) -> void:
	state = snapshot
	if not state.get("party") or not state.get("gear_slots"):
		return
	if plates.is_empty():
		_make_slots()
	members = {}
	for hero in state.party:
		members[hero.hero_id] = hero
	if state.get("can_swap", false):
		for h in state.get("roster", []):
			if h.available and not h.active:
				members[h.id] = h
	if not members.has(who):
		who = state.party[int(state.leader)].hero_id
		if actor and actor.actor_id != who:
			actor.queue_free()
			actor = null
		picked = ""
		_cancel()
	var row: Dictionary = members[who]
	reserve = not row.has("hero_id")
	appearance_button.disabled = reserve or state.get("combat", false)
	appearance_button.tooltip_text = (
		"Join the party to change appearance." if reserve
		else "Finish the fight to change appearance." if appearance_button.disabled
		else ""
	)
	stylist.commit.disabled = appearance_button.disabled
	busy.visible = reserve and not row.has("locker")
	if busy.visible:
		return
	current = row.locker.hero if reserve else row
	inventory = row.locker.items if reserve else state.inventory
	var identity: String = current.get("appearance", "") + "/" + current.get("headwear", "")
	if not actor or who != current.hero_id or worn_style != identity:
		if stylist.visible:
			stylist.hide()
			closeup = stylist.was_close
			if actor:
				turn = stylist.previous_turn
		who = current.hero_id
		_spawn()
		_cancel()
		compare = false
	var previous := picked
	choices = []
	worn = {}
	upgrades = {}
	inspected = {}
	for item in inventory:
		if not item.slot:
			continue
		if item.role == current.role:
			_consider_upgrade(item)
		if item.role == current.role and item.equipped:
			worn[item.slot] = item
		if item.slot == slot and (item.role == current.role or item.id == picked):
			choices.append(item)
			if item.id == picked:
				inspected = item
	choices.sort_custom(_choice_before)
	if inspected.is_empty() and choices:
		inspected = worn.get(slot, choices[0])
	picked = inspected.get("id", "")
	if picked != options_item or _last_kit.is_empty():
		options_item = ""
	if picked != previous:
		compare = false
		_cancel()
	change_kit.refresh(inventory, who, slot_names, worn)
	if prompt == "kit" and reviewed_kit != change_kit.review_ids:
		_cancel()
	if stylist.visible:
		change_kit.hide()
	personal.refresh()
	_show_balance()
	if prompt and (quote != _terms() or (prompt == "release" and not _reserve(inspected))):
		_cancel()
	if prompt and prompt != "kit":
		_review(prompt)
	# Rebuild the display only after a meaningful equipment or selection change.
	var kit := [
		who,
		current.class_name,
		current.level,
		current.power,
		current.armor,
		members.size(),
		personal.full("company"),
		personal.full(who),
		reserve,
		slot,
		picked,
		compare,
		choices,
		upgrades,
		worn
	]
	if _last_kit != kit:
		_last_kit = kit
		_draw_slots()
		_show_gear()
		_detail()


func _show_balance() -> void:
	var trial: Dictionary = state.get("trial_xp", {})
	trial_balance.visible = not trial.is_empty() and not compare and not closeup
	note.visible = compare or (not closeup and not trial_balance.visible)
	if trial_balance.visible:
		var balance: Dictionary = trial.heroes.get(who, {})
		trial_balance.text = "Company XP  ·  %d earned  ·  %d held" % [trial.company.earned, trial.company.held]
		if balance:
			trial_balance.text += "\nTraining %d active  ·  %d held" % [balance.active, balance.held]
		trial_balance.tooltip_text = "Held XP is preserved outside this trial. Legacy level credit is separate."


func _show_gear() -> void:
	var clothing: Array = inventory
	if compare and not _can_preview():
		compare = false
	if compare:
		clothing = []
		for item in inventory:
			if item.equipped and item.role == current.role and item.slot != slot:
				clothing.append(item)
		var sample := inspected.duplicate()
		sample.equipped = true
		clothing.append(sample)
	actor.attire.refresh(clothing, current.role, current.class_name, current)
	_frame()
	stage_name.text = "%s  ·  %s" % [current.name, current.class_name]
	stage_name.tooltip_text = stage_name.text
	_show_balance()
	summary.text = (
		"Lv %d  ·  Power %d  ·  Armor %d  ·  Up to %s"
		% [current.level, current.power, current.armor, current.armor_type]
	)
	note.text = "Preview only" if compare else "Drag to rotate"
	note.add_theme_stylebox_override("normal", _border(Color("140f0ee8"), EDGE))
	note.add_theme_color_override("font_color", AQUA if compare else PALE)
	if reserve:
		stage_name.text = "%s  ·  %s  ·  Lv %d" % [current.name, current.class_name, current.level]
		summary.text = (
			"Reserve gear   ·   Pwr +%d   Arm +%d   Mana +%d"
			% [current.power, current.armor, members[who].locker.mana]
		)
	member_prev.visible = members.size() > 1
	member_next.visible = member_prev.visible
	member_prev.disabled = not member_prev.visible
	member_next.disabled = not member_next.visible


func _starter_model(key: String) -> String:
	if key == "main_hand":
		return HUD.RELICS.weapon_model(current.starter_prop, current.class_name, current.hero_id, true)
	return current.starter_armor if key == "body" else ""


func _draw_slots() -> void:
	for key in plates:
		var box: Button = plates[key]
		var previewing: bool = compare and key == slot
		var entry: Dictionary = inspected if previewing else worn.get(key, {})
		var base := _starter_model(key)
		var rank: String = entry.get("rarity", "")
		var tint := Color(HUD.RARITY.get(rank, "baa170" if base else "6d5336"))
		var edge := AQUA if previewing else OCHRE if key == slot else tint
		var frame := _border(STUDY if key == slot else INK, edge, 5)
		frame.set_border_width_all(3 if key == slot else 2 if entry else 1)
		box.add_theme_stylebox_override("normal", frame)
		var fallback := HUD.RELICS.starter_icon(base, emblem(key))
		box.get_child(0).texture = HUD.RELICS.gear_icon(entry, fallback)
		box.get_child(0).modulate = Color.WHITE if entry or base else Color("dfcaac90")
		box.get_child(1).visible = upgrades.has(key)
		var item_name: String = entry.get("name", base + " (Starter)" if base else "Empty")
		box.tooltip_text = slot_names[key] + "   ·   " + item_name
		if entry:
			box.tooltip_text += "\n" + rank.capitalize() + "   ·   " + "   ".join(base_stats(entry))
		if upgrades.has(key):
			box.tooltip_text += "\nInspect upgrade · " + upgrades[key].name
		box.accessibility_name = box.tooltip_text


func _can_preview() -> bool:
	return (
		not inspected.is_empty()
		and not inspected.equipped
		and inspected.role == current.role
		and not _reserve(inspected)
		and not inspected.get("requirement")
	)


func _detail() -> void:
	var options_open := not options_item.is_empty()
	var empty := inspected.is_empty()
	item_prev.disabled = choices.size() < 2
	item_next.disabled = item_prev.disabled
	item_prev.visible = not item_prev.disabled
	item_next.visible = item_prev.visible
	_show_choices()
	var offset := 62 if choices.size() > 1 else 12
	art.position.y = 69 + offset
	name_label.position.y = 58 + offset
	subtitle.position.y = 117 + offset
	description.position.y = 155 + offset
	options.visible = not empty
	options.text = "Back to item" if options_open else "Item options"
	options.position.y = 440 if options_open else 429
	options.size.x = 402 if options_open else 260
	var action_y := 309 if options_open else 374
	equip.position.y = action_y
	try_on.position.y = action_y
	description.size.y = action_y - description.position.y - 12
	pack.position.y = 386
	protect.position.y = 386 if options_open else 429

	position_label.text = slot_names.get(slot, slot.capitalize())
	if choices.size() > 1:
		position_label.text += "    ·    %d / %d" % [choices.find(inspected) + 1, choices.size()]
	var lines := PackedStringArray()
	art.texture = HUD.RELICS.gear_icon(inspected, emblem(slot))
	art.modulate = Color.WHITE
	pack.visible = (
		inspected.get("equipped", false)
		or inspected.has("pack_id")
		or (
			not empty
			and not inspected.get("owner_id")
			and not inspected.get("requirement")
			and inspected.role == current.role
		)
	)
	pack.visible = pack.visible and options_open
	protect.visible = not empty
	protect.text = "Unlock" if inspected.get("locked") else "Lock"
	if pack.visible:
		var packed := inspected.has("pack_id")
		pack.text = ("Return to company bags" if packed else "Store in %s’s pack" % current.name)
		pack.tooltip_text = (
			"Make this item available to other heroes and merchants."
			if packed
			else "Keep this piece safe from sale and salvage, even in reserve."
		)
		pack.disabled = personal.full("company" if packed else who)
		if pack.disabled:
			pack.text = "Company bag full" if packed else "Personal pack full"
			pack.tooltip_text = "Open Bags & vault to expand, mail at a merchant or store gear at a kingdom vault."
	try_on.visible = not empty and _can_preview() and not options_open
	equip.visible = not options_open
	equip.disabled = false
	equip.position.x = 222 if try_on.visible else 17
	equip.size.x = 197 if try_on.visible else 402
	name_label.add_theme_color_override("font_color", OCHRE)
	var shown: Array[Button] = []
	for verb in improve:
		var b: Button = improve[verb]
		var hint: String = inspected.get(verb + "_hint", "")
		if verb == "rework" and inspected.get("affix") and state.get("rework"):
			hint = "Replace this affix at a forge or workbench. Compare costs and bonuses."
		b.visible = options_open and not hint.is_empty()
		if b.visible:
			shown.append(b)
		b.tooltip_text = hint + "\n" + inspected.get(verb + "_blocked", "")
	for index in shown.size():
		var width := 406. / shown.size()
		shown[index].position = Vector2(17 + index * width, 331)
		shown[index].size.x = width - 4
	if empty:
		var starter := _starter_model(slot)
		art.texture = HUD.RELICS.starter_icon(starter, emblem(slot))
		name_label.text = starter + "  ·  Starter" if starter else "Empty slot"
		subtitle.text = current.class_name + "   ·   " + current.role
		if starter:
			lines.append("This is part of your starting outfit. Equip an item here to gain attributes.")
		else:
			lines.append("You have no matching gear for this slot.")
		equip.text = "Browse recipes"
	else:
		var item := inspected
		var tint := Color(HUD.RARITY.get(item.rarity, "eee5d0"))
		name_label.add_theme_color_override("font_color", tint)
		name_label.text = item.name
		if item.get("upgrade", 0):
			name_label.text += " +%d" % item.upgrade
		var status: String = "Worn" if item.equipped else "Reserved" if _reserve(item) else "In bag"
		if item.has("pack_id"):
			status = "Packed"
		elif status == "In bag" and is_upgrade(item):
			status = "Upgrade"
		elif status == "In bag" and is_tradeoff(item):
			status = "Trade-off"
		if item.get("locked"):
			status += " · Locked"
		subtitle.text = (
			"%s   ·   Level %d   ·   %s" % [item.rarity.capitalize(), item.level, status]
		)
		if item.get("relic"):
			lines.append("[color=#8ce1ca]%s[/color]" % item.description)
		var material: String = item.get("armor_type", "")
		var facts := PackedStringArray([item.role])
		if material:
			facts.append(material)
		facts.append_array(base_stats(item))
		lines.append("   ·   ".join(facts))
		if item.get("combat_effect"):
			lines.append("[color=#f7cf86]" + item.combat_effect + "[/color]")
		if item.get("attributes"):
			lines.append("[color=#8ce1ca]" + item.attributes + "[/color]")
		if item.get("change"):
			lines.append(change_summary(item))
			if worn.has(slot):
				var replaced: Dictionary = worn[slot]
				var suffix := " +%d" % replaced.upgrade if replaced.get("upgrade") else ""
				lines.append("[color=#ddc9a6]Replaces   " + replaced.name + suffix + "[/color]")
		if item.get("attribute_hint"):
			lines.append(item.attribute_hint)
		if item.has("pack_id"):
			lines.append("In %s’s pack · Protected from sale" % item.owner_name)
		elif item.get("owner_name"):
			lines.append("Owner    " + item.owner_name)
		if item.get("set_name"):
			lines.append(
				"[color=#8ce1ca]" + item.set_name + "[/color]    " + item.get("set_summary", "")
			)
		if item.get("modifiers"):
			lines.append("Stat bonuses\n" + item.modifiers)
		try_on.disabled = not _can_preview()
		try_on.text = "End preview" if compare else "Try on"
		equip.text = "Unequip" if item.equipped else "Release" if _reserve(item) else "Equip"
		if item.has("pack_id"):
			equip.text = "Swap" if worn.has(slot) else "Equip"
			if item.get("requirement"):
				lines.append(item.requirement)
		equip.disabled = (
			not item.equipped and not _reserve(item) and not item.get("requirement", "").is_empty()
		)
		if (item.equipped or _reserve(item)) and personal.full("company"):
			equip.disabled = true
			equip.text = "Bag full"
		if item.get("requirement") and not item.has("pack_id"):
			lines.insert(0, "[color=#ffb094]" + item.requirement + "[/color]")
	var text := "\n".join(lines)
	if description.text != text:
		description.text = text
		description.scroll_to_line(0)


const Finds := preload("res://field_finds.gd")
const RATINGS := Finds.RATINGS


static func base_stats(item: Dictionary) -> PackedStringArray:
	var stats := PackedStringArray()
	for key in ["power", "armor", "mana"]:
		if item.get(key):
			stats.append("%+d %s" % [item[key], RATINGS[key]])
	return stats


func is_upgrade(item: Dictionary) -> bool:
	return Finds.compare_ratings(item) == Finds.Comparison.GAIN


func is_tradeoff(item: Dictionary) -> bool:
	return Finds.compare_ratings(item) == Finds.Comparison.TRADEOFF


func _consider_upgrade(item: Dictionary) -> void:
	if item.equipped or item.get("owner_id") or item.get("requirement") or not is_upgrade(item):
		return
	if not upgrades.has(item.slot) or _choice_before(item, upgrades[item.slot]):
		upgrades[item.slot] = item


func _choice_before(a: Dictionary, b: Dictionary) -> bool:
	if a.equipped != b.equipped:
		return a.equipped
	if is_upgrade(a) != is_upgrade(b):
		return is_upgrade(a)
	if a.has("change") != b.has("change"):
		return a.has("change")
	if a.level != b.level:
		return a.level > b.level
	return a.id < b.id


static func change_summary(item: Dictionary, rich := true) -> String:
	var d: Dictionary = item.change
	var lines := PackedStringArray()
	for direction in [1, -1]:
		var changes := PackedStringArray()
		for key in RATINGS:
			var amount := int(d.get(key, 0))
			if amount * direction > 0:
				var unit := "%" if key in ["haste", "ward"] else ""
				changes.append("%+d%s %s" % [amount, unit, RATINGS[key]])
		var gain: bool = direction > 0
		var bonus: String = d.get("gain" if gain else "loss", "")
		if bonus:
			changes.append(bonus)
		if not changes.is_empty():
			var line := ("Gain   " if gain else "Lose   ") + "   ·   ".join(changes)
			if rich:
				line = "[color=%s]%s[/color]" % ["#8de0b2" if gain else "#ffac99", line]
			lines.append(line)
	if d.get("protection"):
		lines.append(d.protection)
	return "\n".join(lines) if lines else "No change to rated stats"


func bag_summary(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if not e.equipped and e.get("change"):
		var equipped_piece: Dictionary = bag._equipment(e.role, e.slot)
		lines.append(change_summary(e))
		lines.append("Compared with " + equipped_piece.get("name", "empty slot"))
	var facts := PackedStringArray(["Level %d" % e.level])
	if e.get("armor_type"):
		facts.append(e.armor_type)
	facts.append_array(base_stats(e))
	lines.append("   ·   ".join(facts))
	if e.get("combat_effect"):
		lines.append("[color=#f7cf86]" + e.combat_effect + "[/color]")
	if e.get("attributes"):
		lines.append("[color=#8ce1ca]" + e.attributes + "[/color]")
	if not e.equipped and e.get("requirement"):
		lines.append("[color=#ffc1a3]" + e.requirement + "[/color]")
	if e.get("set_name"):
		lines.append("[color=#8ce1ca]" + e.set_name + "[/color]   " + e.get("set_summary", ""))
	if e.get("modifiers"):
		lines.append("Bonuses    " + e.modifiers)
	if e.get("attribute_hint"):
		lines.append(e.attribute_hint)
	if e.get("locked"):
		lines.append("Locked against sale and salvage. Unlock in Inspect gear.")


func bag_filter(record: Dictionary, category: int) -> bool:
	match category:
		1, 2:
			return (record.slot != "") == (category == 1)
		5:
			return record.get("locked", false)
		6:
			return is_upgrade(record)
		3, 4:
			return record.equipped if category == 3 else record.has("pack_id")
	return true
