extends Node3D
## The guide has a position in the Go simulation. These local effects
## provide readable movement and timing cues without deciding success.
const POSE := preload("res://pose.gd")
var elevation: Callable
var _label := Label.new()
var _ring := MeshInstance3D.new()
var _mat := StandardMaterial3D.new()
var _spot: Dictionary = {}
var _paused := false
var _guide: Dictionary = {}


func _ready() -> void:
	var hoop := TorusMesh.new()
	hoop.inner_radius = .75
	hoop.outer_radius = .83
	hoop.rings = 24
	hoop.ring_segments = 6
	_mat.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	_ring.mesh = hoop
	_ring.material_override = _mat
	_ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	_ring.hide()
	add_child(_ring)
	var layer := CanvasLayer.new()
	layer.layer = 0
	add_child(layer)
	layer.add_child(_label)
	_label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	var plate := StyleBoxFlat.new()
	plate.bg_color = Color("100e1cdd")
	plate.set_corner_radius_all(6)
	plate.set_content_margin_all(6)
	_label.add_theme_stylebox_override("normal", plate)
	_label.hide()


func record(site: Dictionary) -> void:
	var pos := Vector3(site.x, .118, site.z)
	if elevation.is_valid():
		pos.y += elevation.call(pos)
	_spot[site.id] = pos


func refresh(data: Dictionary, indoors: bool) -> void:
	_guide = data.get("fellow", {})
	_paused = not _guide.get("active", false)
	var show_cue: bool = (
		not _paused and not indoors and not data.combat and not data.get("hide_objective")
	)
	_label.visible = show_cue
	_ring.visible = show_cue
	if not show_cue:
		return
	_ring.position = _spot.get(data.story.action.trim_prefix("use:"), Vector3.ZERO)
	var size := get_viewport().get_visible_rect().size
	var active: bool = _guide.get("ready", false)
	var tone := Color("8bffc9") if active else Color("ffe5a0")
	_label.position = Vector2(size.x * .257, size.y * .091)
	_label.size = Vector2(size.x * .486, 34.)
	_label.add_theme_color_override("font_color", tone)
	_label.add_theme_font_size_override("font_size", clampi(int(size.x * .013), 13, 18))
	_label.text = _guide.name + "  ·  " + _guide.cue
	_mat.albedo_color = tone
	_ring.scale = Vector3.ONE * (1.26 if active else 1.)


func advance(entry: Dictionary, origin: Vector3, clock: float) -> bool:
	var rig: Node3D = entry.rig
	if _paused or _guide.visit != entry.guide:
		rig.position = entry.home
		entry.mileage = 0.
		return false
	var goal := Vector3(_guide.guide.x, .02, _guide.guide.z)
	var travel := goal - rig.position
	travel.y = 0.
	var distance := travel.length()
	var walking := distance > .04 and distance < 4.
	var blend := 1. - exp(-get_process_delta_time() * 18.)
	rig.position = rig.position.lerp(goal, blend) if walking else goal
	rig.visible = rig.position.distance_squared_to(origin) < 450.
	if rig.visible:
		var look := travel if walking else origin - rig.position
		rig.rotation.y = lerp_angle(rig.rotation.y, atan2(look.x, look.z), blend)
		entry.mileage = entry.get("mileage", 0.) + (distance * blend if walking else 0.)
		POSE.pose(rig, entry.mileage * .4 if walking else clock, walking, 0., false)
	return true


static func describe(state: Dictionary, lines: PackedStringArray) -> void:
	if not state.has("fellow"):
		return
	var guide: Dictionary = state.fellow
	var link := ""
	if guide.get("result", ""):
		lines.append("[color=#98dba5]" + guide.title + "[/color]   " + guide.result)
		return
	if guide.active:
		link = "Pause and return to the main story"
	elif guide.paused:
		link = "Resume with " + guide.name
	elif preload("res://field_journal.gd").nearby(state, guide.visit):
		link = "Meet " + guide.name
	else:
		lines.append("[color=#f3ce87]%s[/color]   Find %s" % [guide.title, guide.name])
		return
	lines.append(
		(
			"[color=#f3ce87]"
			+ guide.title
			+ "[/color]   [url=fellow][color=#91dbef]"
			+ link
			+ "[/color][/url]"
		)
	)


static func follow_link(meta: Variant, bag) -> void:
	if meta != "fellow" or not bag.state.has("fellow"):
		return
	var guide: Dictionary = bag.state.fellow
	var action: String = "use:" + guide.visit
	if guide.active:
		action = "story:pause"
	elif guide.paused:
		action = "story:resume"
	elif not preload("res://field_journal.gd").nearby(bag.state, guide.visit):
		return
	bag.ordered.emit(action)
	bag.handle_escape()
