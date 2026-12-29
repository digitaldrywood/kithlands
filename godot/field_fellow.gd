extends Node3D
## The guide has a position in the Go simulation. These local effects
## provide readable movement and timing cues without deciding success.
var elevation: Callable
var _label := Label.new()
var _clock := ColorRect.new()
var _fill := ColorRect.new()
var _ring := MeshInstance3D.new()
var _mat := StandardMaterial3D.new()
var _spot: Dictionary = {}
var _ring_id := ""
var _paused := false
var _guide: Dictionary = {}
const NIGHT_WATCH := "side_lifeline_nettan"
var _watch: Dictionary = {}
var _patient: Dictionary = {}
var _supplies: Array[MeshInstance3D] = []
var _models := {}
var _bench := MeshInstance3D.new()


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
	_bench.visibility_range_end = 45.
	add_child(_bench)
	var layer := CanvasLayer.new()
	layer.layer = 0
	add_child(layer)
	layer.add_child(_label)
	_label.add_child(_clock)
	_clock.add_child(_fill)
	_clock.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_fill.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_clock.color = Color("534b47")
	_clock.set_anchors_and_offsets_preset(Control.PRESET_BOTTOM_WIDE)
	_clock.offset_left = 8.
	_clock.offset_right = -8.
	_clock.offset_top = -6.
	_clock.offset_bottom = -2.
	_fill.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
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
	_patient = data.get("patient", {})
	_watch = data.get("side", {}).get("side_lifeline", {})
	_paused = not _guide.get("active", false)
	_station(indoors)
	_show_supplies([] if _paused or indoors else _guide.get("sources", []))
	var show_cue: bool = (
		not _paused and not indoors and not data.combat and not data.get("hide_objective")
	)
	_label.visible = show_cue
	_ring.visible = show_cue
	if not show_cue:
		return
	_ring_id = data.story.action.trim_prefix("use:")
	_ring.visible = _spot.has(_ring_id)
	_ring.position = _spot.get(_ring_id, Vector3.ZERO)
	if _guide.get("mode") == "pulse" and _ring.visible and data.get("party"):
		var hero: Dictionary = data.party[int(data.leader)]
		if Vector2(hero.x - _ring.position.x, hero.z - _ring.position.z).length_squared() > 144.:
			_label.hide()
			return
	var size := get_viewport().get_visible_rect().size
	var active: bool = _guide.get("ready", false)
	var tone := Color("8bffc9") if active else Color("ffe5a0")
	var portrait := size.y > size.x * 1.25
	var zoom := minf(1.86, size.x / 672.) if portrait else 1.
	var width := 344. if portrait else minf(size.x * .486, maxf(240., size.x - 610.))
	var left := size.x / zoom - width - 18. if portrait else (size.x - width) * .5
	var top := 218. if portrait else maxf(103. if data.get("target") else 65., size.y * .091)
	_label.scale = Vector2.ONE * zoom
	_label.position = (Vector2(left, top) * zoom).round()
	var window := float(_guide.get("window", 0.))
	_clock.visible = window > 0.
	if _clock.visible:
		var remaining := float(_guide.time_left)
		_fill.anchor_right = clampf(remaining / window, 0., 1.)
		if _guide.mode == "rush" and remaining <= 5.:
			tone = Color("ffab88")
		_fill.color = tone
	_label.size = Vector2(width, 40. if _clock.visible else 34.)
	_label.add_theme_color_override("font_color", tone)
	_label.add_theme_font_size_override("font_size", 16 if portrait else clampi(int(size.x * .013), 13, 18))
	_label.text = _guide.name + "  ·  " + _guide.cue
	_mat.albedo_color = tone
	_ring.scale = Vector3.ONE * (1.26 if active else 1.)


func waiting(id: String) -> bool:
	if id == NIGHT_WATCH:
		return _watch.get("stage", 0) > 0
	return _guide.get("visit") == id and _guide.get("paused", false) and _guide.has("guide")


func escort(id: String) -> Dictionary:
	if id == NIGHT_WATCH:
		return _watch if waiting(id) else {}
	if id == "order_post_patient":
		return _patient
	if _guide.get("visit") != id or (_paused and not waiting(id) and not _guide.get("returning", false)):
		return {}
	return _guide.guide


func completed(id: String) -> bool:
	return _guide.get("visit") == id and not _guide.get("result", "").is_empty()


static func describe(state: Dictionary, lines: PackedStringArray) -> void:
	if not state.has("fellow"):
		return
	var guide: Dictionary = state.fellow
	var link := ""
	if guide.get("result", ""):
		lines.append("[color=#98dba5]" + guide.title + "[/color]   " + guide.result)
		return
	if state.get("combat", false) and (guide.active or guide.paused):
		var verb := "pause" if guide.active else "resume"
		lines.append("[color=#f3ce87]%s[/color]   Leave combat to %s this quest." % [guide.title, verb])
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
	if bag.state.get("combat", false) and (guide.active or guide.paused):
		return
	var action: String = "use:" + guide.visit
	if guide.active:
		action = "story:pause"
	elif guide.paused:
		action = "story:resume"
	elif not preload("res://field_journal.gd").nearby(bag.state, guide.visit):
		return
	bag.ordered.emit(action)
	bag.handle_escape()


func station_screen_rect(camera: Camera3D, available: Variant) -> Rect2:
	if not _station_available(camera, available):
		return Rect2()
	var bounds := _bench.global_transform * _bench.get_aabb()
	var screen := Rect2(camera.unproject_position(bounds.get_center()), Vector2.ZERO)
	for i in 8:
		var corner := bounds.get_endpoint(i)
		if camera.is_position_behind(corner):
			return Rect2()
		screen = screen.expand(camera.unproject_position(corner))
	return screen


func _station_available(camera: Camera3D, available: Variant) -> bool:
	if not _bench.is_visible_in_tree() or not available or _guide.get("pickup", "") not in available:
		return false
	return camera.global_position.distance_to(_bench.global_position) < _bench.visibility_range_end


func pick_station(camera: Camera3D, mouse: Vector2, available: Variant, touch: bool) -> String:
	if _ring.is_visible_in_tree() and available and _ring_id in available:
		var center := _ring.global_position
		var plane := Plane(Vector3.UP, center.y)
		var hit = plane.intersects_ray(camera.project_ray_origin(mouse), camera.project_ray_normal(mouse))
		if hit != null and center.distance_to(hit) <= _ring.scale.x * (.99 if touch else .87):
			return _ring_id
	if not _station_available(camera, available):
		return ""
	var bounds := _bench.global_transform * _bench.get_aabb()
	return _guide.pickup if preload("res://field_pick.gd").story_object(camera, mouse, bounds, touch) else ""


func _station(indoors: bool) -> void:
	var kind: String = _guide.get("station", "")
	var id: String = _guide.get("pickup", "")
	_bench.visible = not _paused and not indoors and not kind.is_empty() and _spot.has(id)
	if not _bench.visible:
		return
	if not _models.has(kind):
		_models[kind] = Supply.new(kind).workbench(kind)
	_bench.mesh = _models[kind]
	var at: Vector3 = _spot[id] - Vector3(0., .118, 1.18)
	if elevation.is_valid():
		at.y = elevation.call(at)
	_bench.position = at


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

	func workbench(kind: String) -> ArrayMesh:
		for x in [-.62, .62]:
			for z in [-.28, .28]:
				slab(Vector3(x, .36, z), Vector3(.105, .96, .105), "67422c")
				slab(Vector3(x, .72, z), Vector3(.12, .074, .12), "39404a")
			slab(Vector3(x, .25, 0.), Vector3(.09, .11, .68), "865439")
		slab(Vector3(0., .23, 0.), Vector3(1.37, .11, .085), "72452f")
		for i in 4:
			slab(Vector3(0., .86, (i - 1.5) * .217), Vector3(1.63, .095, .211), ["966239", "af7b49", "865534", "a56c3d"][i])
		var p := Y * .91
		var brass := "ce9046"
		var iron := "485664"
		var linen := "ead09e"
		var cord := "ae793c"
		match kind:
			"grain", "moss":
				for i in 3:
					var base := p + X * (i - 1) * .42
					var cloth: String = "639166" if kind == "moss" else ["ca995f", "ddbf89", "b18559"][i] as String
					beam(base, base + .28*Y, .155, cloth, .21, 11)
					beam(base + .28*Y, base + .43*Y, .21, cloth, .068, 11)
					beam(base + .43*Y, base + .52*Y, .06, cloth, .118)
					beam(base + .405*Y, base + .45*Y, .089, "63372a")
					rope(base + .43*Y, base + .23*Z + .22*Y, .06, .015, cord)
			"rivets", "tile", "lava", "wick":
				beam(p, p + .23*Y, .25, iron, .37, 12)
				beam(p + .23*Y, p + .25*Y, .38, brass, .38, 12)
				for i in 15:
					var a := p + X.rotated(Y, i * 2.4) * (.07 + i*.014) + Y*.26
					beam(a, a + Y * rng.randf_range(.08, .24), .064, ["fd9333", "ffcc60", "b9431d"][i%3], .014)
				slab(p + .56*X + .035*Y, Vector3(.24,.07,.52), "aa4d36" if kind == "tile" else iron)
			"brace", "rope", "hive":
				for i in 4:
					slab(p + Y*.05 + Z*(i-1.5)*.16, Vector3(1.4,.1,.15), "c28d56")
				for i in 8:
					var a := p + Y*(.14+i*.06)
					var radius := .31 - (i*.021 if kind == "hive" else 0.)
					beam(a, a + Y*.065, radius, cord if i%2 else "dbae63", radius*.98, 16)
			"slip", "rubbing":
				slab(p + Y*.009, Vector3(1.,.016,.58), linen)
				for side: float in [-1., 1.]:
					var a := p + X*.5*side + Y*.08
					beam(a - Z*.32, a + Z*.32, .084, linen)
				for i in 6:
					slab(p + Vector3(0.,.021,.065*(i-3)), Vector3(rng.randf_range(.3,.76),.005,.012), "59443a")
			"kite", "net":
				var a := p + .72*Y
				beam(p, a + .53*Y,.033,cord)
				beam(a - X*.54,a + X*.54,.03,cord)
				for side: float in [-1.,1.]:
					quad(a + .48*Y, a + .49*X*side, p + .06*Y, a, "a63624" if side > 0 else linen)
					rope(a + .48*X*side, p + .68*X*side, .15,.014,brass)
			_:
				for i in 3:
					var a := p + X*(i-1)*.41
					var glaze: String = ["487d83","517199","39796f"][i] as String
					beam(a, a + .25*Y, .115, glaze, .167, 12)
					beam(a + .25*Y, a + .34*Y, .167, glaze, .075, 12)
					beam(a + .34*Y, a + .43*Y, .079, brass)
					beam(a + .43*Y, a + .46*Y, .1, linen)
		var mat := StandardMaterial3D.new()
		mat.vertex_color_use_as_albedo = true
		mat.cull_mode = BaseMaterial3D.CULL_DISABLED
		mat.roughness = .78
		var mesh := finish()
		mesh.surface_set_material(0, mat)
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
