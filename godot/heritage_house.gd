extends Node3D
## An optional walk-in restoration. The server owns the puzzle, physical
## approach and reward. The animation and dial readout use its snapshot.
const CUT := {
	"Entry": Vector3.BACK, "Gallery": Vector3.FORWARD, "West": Vector3.LEFT, "East": Vector3.RIGHT
}
const STATIONS := [Vector3(-5.14, 1.28, .9), Vector3(0, 1.28, -4.14), Vector3(5.14, 1.28, .9)]
var inside := false
var _id := ""
var _walls := {}
var _roof: MeshInstance3D
var _axle: MeshInstance3D
var _light: OmniLight3D
var _nodes: Array[MeshInstance3D] = []
var _labels: Array[Label3D] = []
var _hint := Label.new()
var _running := false
var _combat := false
var _rate := 0.
var _phase := 0.


func open(id: String, chapter: Dictionary, materials: Dictionary) -> Vector2:
	_id = id
	var center := Vector2.ZERO
	var sill := Vector2.ZERO
	for room in chapter.rooms:
		if room.key == "gallery":
			center = room.rect.get_center()
		if room.key == "steps":
			sill = room.rect.get_center()
	if center == Vector2.ZERO or sill == Vector2.ZERO:
		return center
	position = Vector3(center.x, 0, center.y)
	rotation.y = atan2(sill.x - center.x, sill.y - center.y)
	var path := "res://homelands/" + id + "_heritage.scn"
	var kit: Node = (
		load(path if FileAccess.file_exists(path) else "res://assets/heritage_houses.glb")
		. instantiate()
	)
	var finish := "Wood" if id in ["alden", "kest", "oren", "mira"] else "Rock"
	for section: String in [
		"Deck", "Entry", "Gallery", "East", "West", "Canopy", "Mechanism", "Relics"
	]:
		var node := kit.get_node(id + section) as MeshInstance3D
		node.owner = null
		node.reparent(self, false)
		node.material_override = materials[finish] if section in CUT or section == "Canopy" else materials["Indoor" + finish]
		if section in CUT:
			_walls[section] = node
		if section == "Canopy":
			_roof = node
		if section == "Mechanism":
			_axle = node
	_axle.position = Vector3(0, 2.64, -4.06)
	var tone: Color = preload("res://interior_activity.gd").TINT[id]
	_light = OmniLight3D.new()
	add_child(_light)
	_light.position = Vector3(0, 3.44, -1.47)
	_light.light_color = tone.lerp(Color("ffdcaf"), .47)
	_light.omni_range = 9.14
	for i in 3:
		var stone := MeshInstance3D.new()
		add_child(stone)
		stone.position = STATIONS[i]
		stone.mesh = kit.get_node(id + "Signal" + str(i)).mesh
		var mat := StandardMaterial3D.new()
		mat.vertex_color_use_as_albedo = true
		mat.cull_mode = BaseMaterial3D.CULL_DISABLED
		mat.metallic = .5
		mat.roughness = .26
		mat.emission_enabled = true
		mat.emission = tone
		stone.material_override = mat
		_nodes.append(stone)
		var label := Label3D.new()
		label.layers = preload("res://field_sign.gd").HUD_MASK
		add_child(label)
		label.position = stone.position + Vector3.UP * .74
		label.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		label.font_size = 31
		label.outline_size = 9
		label.pixel_size = .0067
		label.no_depth_test = true
		label.set_meta("title", chapter.consoles[i].name)
		label.hide()
		_labels.append(label)
	kit.free()
	var canvas := CanvasLayer.new()
	add_child(canvas)
	canvas.layer = 0
	canvas.add_child(_hint)
	_hint.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_hint.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_hint.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_hint.add_theme_font_size_override("font_size", 16)
	_hint.add_theme_color_override("font_color", Color("ffe6ac"))
	_hint.add_theme_constant_override("outline_size", 5)
	var plaque := StyleBoxFlat.new()
	plaque.bg_color = Color("100d19c4")
	plaque.set_corner_radius_all(8)
	plaque.set_content_margin_all(5)
	_hint.add_theme_stylebox_override("normal", plaque)
	_hint.hide()
	return center


func refresh(view: Dictionary, combat: bool) -> void:
	_combat = combat
	if not _roof or view.is_empty() or view.read != "legacy_" + _id + "_3":
		return
	_running = view.complete
	var line := PackedStringArray()
	for i in 3:
		var value := int(view.values[i])
		var active := value != 0
		var title: String = _labels[i].get_meta("title")
		var status := str(value) if view.mode == "dials" else ("●" if active else "○")
		line.append(title + " " + status)
		_labels[i].text = title + " " + status
		_labels[i].modulate = Color("fff5ad") if active else Color("e7e6dc")
		_nodes[i].material_override.emission_energy_multiplier = .57 if active else .023
		_nodes[i].scale = Vector3.ONE * (1. + .17 * value)
	var caption: String = view.name + "   ·   " + ("Restored" if _running else "    ".join(line))
	_hint.text = caption + "\n" + view.hint


func follow(point: Vector3) -> void:
	if not _roof:
		return
	var p := to_local(point)
	var pad := .36 if inside else .0
	inside = (
		(absf(p.x) < 5.3 + pad and absf(p.z) < 4.35 + pad)
		or (absf(p.x) < 1.62 + pad and p.z > 4 and p.z < 6.8 + pad)
	)
	_hint.visible = inside and not _combat and not _hint.text.is_empty()
	if inside:
		var size := get_viewport().get_visible_rect().size
		_hint.position = Vector2(size.x * .232, size.y * .085)
		_hint.size = Vector2(size.x * .536, 48.)
		_hint.add_theme_font_size_override("font_size", clampi(int(size.x * .013), 13, 18))
	_light.visible = inside
	_light.light_energy = 6.8 if _running else 4.25
	for label in _labels:
		label.visible = (
			inside and not _combat and not _running and label.position.distance_to(p) < 5.9
		)
	var camera := get_viewport().get_camera_3d()
	var eye := to_local(camera.global_position) if camera else Vector3.BACK * 8.
	var through := not inside and preload("res://council_house.gd").camera_in_room(
		eye, p, Vector2(5.37, 4.37), _roof.visible
	)
	_roof.visible = not inside and not through
	for section in _walls:
		var limit := 5.37 if section in ["West", "East"] else 4.37
		var facing := eye.dot(CUT[section])
		if through:
			facing = maxf(facing, p.dot(CUT[section]))
		_walls[section].visible = _roof.visible or facing < limit


func _process(dt: float) -> void:
	if not _roof or not inside:
		return
	_rate = move_toward(_rate, 1. if _running else 0., dt * 1.47)
	_phase += dt * _rate
	for i in 3:
		_nodes[i].rotation.y += dt * (.62 + _rate)
		_nodes[i].position.y = STATIONS[i].y + sin(_phase * 3. + i) * _rate * .132
	match _id:
		"alden", "vara":
			_axle.rotation.z = _phase * (.72 if _id == "alden" else -.49)
		"rook", "fenn", "mira":
			_axle.rotation.y = _phase * .91
		"brin":
			_axle.position.y = 2.64 + .48 * sin(_phase * 1.32)
		"kest":
			_axle.rotation.z = .31 * sin(_phase * 2.2)
		"oren", "sol":
			_axle.rotation.z = .32 * sin(_phase * 2.6)


static func describe(state: Dictionary, lines: PackedStringArray) -> void:
	if not state.has("legacy"):
		return
	var legacy: Dictionary = state.legacy
	if legacy.complete:
		lines.append("[color=#badd99]" + legacy.name + " restored[/color]   " + legacy.hint)
	elif not preload("res://field_journal.gd").nearby(state, legacy.read):
		lines.append("[color=#f3ce87]Optional restoration[/color]   " + legacy.name)
	else:
		lines.append(
			(
				"[color=#f3ce87]Optional restoration[/color]   [url=legacy][color=#91dbef]Visit "
				+ legacy.name
				+ "[/color][/url]"
			)
		)


static func follow_link(meta: Variant, bag) -> void:
	if meta == "legacy" and bag.state.has("legacy"):
		if not preload("res://field_journal.gd").nearby(bag.state, bag.state.legacy.read):
			return
		bag.ordered.emit("use:" + bag.state.legacy.read)
		bag.handle_escape()
