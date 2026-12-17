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
var _supplies: Array[MeshInstance3D] = []
var _models := {}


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
	_show_supplies([] if _paused or indoors else _guide.get("sources", []))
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
	if entry.erase("turn_angle"):
		entry.erase("pivot")
		entry.erase("start_yaw")
		for leg in entry.legs:
			leg.thigh.rotation = Vector3.ZERO
			leg.reset_bone_poses()
			leg.correction = Transform3D.IDENTITY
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
	if str(meta).begins_with("guide:track:"):
		for source in bag.state.get("fellow", {}).get("sources", []):
			if meta == "guide:track:" + source.id:
				bag.ordered.emit(meta)
				return
		return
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


func _show_supplies(sources: Array) -> void:
	var used := 0
	for source in sources:
		var id: String = source.id
		var kind: String = source.kind
		if not _spot.has(id):
			continue
		if not _models.has(kind):
			var model := Supply.new(kind).build(kind)
			if not model:
				continue
			_models[kind] = model
		if used == _supplies.size():
			var instance := MeshInstance3D.new()
			instance.visibility_range_end = 40.
			add_child(instance)
			_supplies.append(instance)
		var supply := _supplies[used]
		supply.mesh = _models[kind]
		supply.position = _spot[id] - Vector3.UP * .118
		supply.rotation.y = float(id.hash() % 360) * PI / 180.
		supply.show()
		used += 1
	for i in range(used, _supplies.size()):
		_supplies[i].hide()


class Supply extends "res://wild_carving.gd":
	func build(kind: String) -> ArrayMesh:
		match kind:
			"fiber":
				sheaf()
			"ore":
				vein()
			"wood":
				branches()
			"herb":
				bloom()
			"shell":
				scallops()
			_:
				return null
		var material := StandardMaterial3D.new()
		material.vertex_color_use_as_albedo = true
		material.cull_mode = BaseMaterial3D.CULL_DISABLED
		material.roughness = .47 if kind in ["shell", "ore"] else .85
		var mesh := finish()
		mesh.surface_set_material(0, material)
		return mesh

	func sheaf() -> void:
		var tie := Vector3(.045, .32, 0)
		for i in 32:
			var ray := X.rotated(Y, i * 2.4) * rng.randf_range(.36, 1.)
			var waist := tie + ray * .105
			var end := waist + Y * rng.randf_range(.23, .45) + ray * .135
			beam(ray * .29 - Y * .024, waist, .041, "b37937", .018, 4)
			beam(waist, end, .018, "edc779" if i % 3 else "ce9340", .033, 4)
			beam(end, end + .086 * Y + .04 * ray, .033, "ffe0a7", .002, 4)
		for i in 3:
			var p := tie + Y * (i - 1) * .031
			beam(p - .018 * Y, p + .018 * Y, .143, "694331" if i == 1 else "985531", .143, 12)

	func vein() -> void:
		crag(-Y * .04, Vector3(.36,.39,.32), ["364454", "495c69", "758285", "97adae"])
		for i in 11:
			var ray := X.rotated(Y, i * 2.4)
			var r := rng.randf_range(.078, .153)
			var p := ray * (.09 if i < 3 else .32) - Y * .025
			var height := rng.randf_range(.43,.59) if i < 3 else rng.randf_range(.12,.32)
			crag(p, Vector3(r,height,r), ["753e27", "c37239", "e19a53", "ffda91"], 5, .38)

	func branches() -> void:
		for i in 4:
			var dir := X.rotated(Y, rng.randf_range(-.42,.42))
			var p := (i - 1) * Z * .154 + Y * (.075 if i < 3 else .235)
			if i == 3:
				p -= Z * .32
			var fork := p + dir * .11
			var cut := p - dir * rng.randf_range(.39,.54)
			beam(cut, fork, .091, "774328", .066)
			beam(cut - dir * .004, cut - dir * .008, .081, "eabd78", .081)
			beam(fork, fork + dir * .4 + Y * .085, .067, "a36639", .024)
			var twig := fork + dir * .22 + Z * .12 + Y * .21
			beam(fork, twig, .038, "744128", .013)
			beam(twig, twig + Y * .08 - Z * .11, .014, "cc9858", .005)

	func bloom() -> void:
		for i in 7:
			var ray := X.rotated(Y, i * 2.4)
			var root := .16 * ray - Y * .016
			var bud := root + Y * rng.randf_range(.38,.67) + ray * .14
			beam(root, bud, .017, "4a762d", .009, 4)
			for j in 5:
				var axis := ray.rotated(Y, j * 2.4)
				var base := root.lerp(bud, .08 + j * .117)
				var ridge := base + .1 * axis + .11 * Y
				var tip := ridge + .1 * axis + .046 * Y
				for side: float in [-1., 1.]:
					var edge := ridge + .055 * axis.cross(Y) * side - Y * .035
					quad(base, edge, tip, ridge, "a3bf42" if side > 0 else "54852e")
				var petal := bud + axis * .069 + Y * .044
				beam(bud, petal, .013, "b960ae", .039, 5)
				beam(petal, petal + axis * .03 + Y * .03, .039, "ffbfec", .004, 5)
			beam(bud, bud + Y * .092, .035, "ffcd53", .011, 5)

	func scallops() -> void:
		for i in 5:
			var ray := X.rotated(Y, 2.2 * i)
			var hinge := Vector3(.18, 0, -.14).rotated(Y, i * 2.47) - Y * .01
			var fan := ray.rotated(ray.cross(Y), .22 + i * .123)
			var normal := ray.cross(Y).cross(fan)
			var last := PackedVector3Array()
			for j in 21:
				var axis := fan.rotated(normal, (j - 10) * .096)
				var rib := .017 if j % 2 else 0.
				var row := PackedVector3Array([hinge, hinge + axis * .19 + normal * (.087 + rib), hinge + axis * (.34 + rib) + normal * .032])
				if j:
					quad(hinge, row[1], last[1], hinge, "db7764" if j % 2 else "efad87")
					quad(last[1], row[1], row[2], last[2], "ffebcb" if j % 2 else "edae91")
				last = row
