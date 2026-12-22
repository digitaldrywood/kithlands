extends Node3D

const Carving := preload("res://wild_carving.gd")
const STONE := ["25212c", "433b48", "514752", "6a5556"]
const HEAT := preload("res://vent_signal.gdshader")
var spill := OmniLight3D.new()
var wheel := MeshInstance3D.new()
var vapor := MeshInstance3D.new()
var heat := ShaderMaterial.new()
var _offset := 0.


func build(n: int, cap: MeshInstance3D) -> void:
	_handwheel(cap, n)
	_offset = 2.7 * n
	var form := Carving.new("kiln collar " + str(n))
	var stone := MeshInstance3D.new()
	var stand := get_parent() as MeshInstance3D
	for i in 16:
		var angle := TAU * i / 16.
		var radial := Vector3.BACK.rotated(Vector3.UP, angle)
		var h := form.rng.randf_range(.23, .41)
		form.crag(radial * .98 - Vector3.UP * .09, Vector3(.241, h, .24), STONE, 6)
		if radial.z < -.33:
			form.crag(radial * 1.12 - Vector3.UP * .14, Vector3(.22, h * (2. + .43 * n), .21), STONE, 5)
	for i in 10:
		var angle := TAU * i / 10.
		var radial := Vector3.BACK.rotated(Vector3.UP, angle)
		var next := Vector3.BACK.rotated(Vector3.UP, angle + TAU / 10.)
		for y in [.55, .89]:
			var a: Vector3 = radial * .695 + Vector3.UP * y
			form.beam(a, next * .695 + Vector3.UP * y, .028, "ad663c", .029, 5)
			form.beam(a, a + radial * .061, .045, "593933", .033, 6)
		var center := radial * .703 + Vector3.UP * .667
		form.slab(center, Vector3(.098, .34, .071), "63453b", angle)
		form.slab(center + radial * .037, Vector3(.05, .22, .012), "c68649", angle)
		form.beam(radial * .543 + Vector3.UP * 1.54, radial * .54 + Vector3.UP * 1.68, .069, "a4633c", .066)
		_nozzle(form, radial, angle, i)
	stone.mesh = form.finish()
	stone.material_override = stand.material_override
	stone.visibility_range_end = stand.visibility_range_end
	add_child(stone)
	var jets := SurfaceTool.new()
	jets.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in 10:
		var dir := Vector3.BACK.rotated(Vector3.UP, TAU * (i + .5) / 10.)
		_sheet(jets, dir * .788 + Vector3.UP * 1.03, 0., i)
		for j in 3:
			_sheet(jets, dir * .788 + Vector3.UP * 1.03, 1., i * 3 + j)
		_sheet(jets, dir * .788 + Vector3.UP * 1.03, 3., i)
		_sheet(jets, dir * .497 + Vector3.UP * 1.14, 2., i)
	vapor.mesh = jets.commit()
	vapor.custom_aabb = AABB(Vector3(-1.9, .45, -1.9), Vector3(3.8, 4.4, 3.8))
	heat.shader = HEAT
	vapor.material_override = heat
	vapor.visibility_range_end = minf(32., stand.visibility_range_end) if stand.visibility_range_end > 0 else 32.
	vapor.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(vapor)
	spill.light_color = Color("ff974e")
	spill.omni_range = 5.7
	spill.omni_attenuation = 1.35
	spill.distance_fade_enabled = true
	spill.distance_fade_begin = 22.
	spill.distance_fade_length = 6.
	add_child(spill)
	pose(0., 0., true)


func _handwheel(cap: MeshInstance3D, n: int) -> void:
	var form := Carving.new("handwheel " + str(n))
	var hub := Vector3.UP * 1.126
	form.beam(Vector3.UP * .89, hub, .125, "542e24", .105, 10)
	form.beam(hub - Vector3.UP * .076, hub + Vector3.UP * .062, .174, "b27239", .17, 12)
	form.beam(hub + Vector3.UP * .062, hub + Vector3.UP * .119, .097, "543b34", .091, 6)
	var segments := 24
	for i in segments:
		var dir := Vector3.BACK.rotated(Vector3.UP, TAU * i / segments)
		var next := Vector3.BACK.rotated(Vector3.UP, TAU * (i + 1) / segments)
		var rim := hub + dir * .648
		form.beam(rim + dir.cross(Vector3.UP) * .012, hub + next * .648 - next.cross(Vector3.UP) * .012, .053, "d6954b" if i % 4 == 0 else "875238", .053, 7)
		if i % 4 == 0:
			form.beam(hub + dir * .14, rim, .048, "74412e", .036, 6)
			form.beam(rim - Vector3.UP * .058, rim + Vector3.UP * .065, .082, "db9f57", .068, 6)
	var grip := hub + Vector3.BACK * .648
	form.beam(grip, grip + Vector3.UP * .28, .038, "462f2a", .038)
	form.beam(grip + Vector3.UP * .09, grip + Vector3.UP * .26, .068, "633327", .076, 8)
	form.beam(grip + Vector3.UP * .26, grip + Vector3.UP * .3, .08, "e0ac63", .066, 8)
	wheel.mesh = form.finish()
	wheel.material_override = cap.material_override
	wheel.visibility_range_end = cap.visibility_range_end
	cap.add_child(wheel)


func _nozzle(form: Carving, radial: Vector3, angle: float, i: int) -> void:
	var dir := radial.rotated(Vector3.UP, PI / 10.)
	var p := dir * .788 + Vector3.UP * .782
	form.beam(dir * .62 + Vector3.UP * .737, p, .101, "48333a", .095, 8)
	form.beam(p, p + Vector3.UP * .214, .102, "866042" if i % 3 else "726154", .083, 8)
	form.beam(p + Vector3.UP * .181, p + Vector3.UP * .24, .104, "c08046", .11, 8)
	form.slab(p + Vector3.UP * .245, Vector3(.121, .009, .121), "311e29", angle)


func _sheet(jets: SurfaceTool, p: Vector3, kind: float, seed_index: int) -> void:
	for uv in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.ZERO, Vector2.ONE, Vector2.DOWN]:
		jets.set_uv(uv)
		jets.set_uv2(Vector2(kind, seed_index))
		jets.add_vertex(p)


func pose(t: float, clock: float, still: bool) -> void:
	spill.position.y = 1.35 + t * .47
	spill.light_energy = lerpf(.62, 5.2, t)
	vapor.visible = t > .001
	if vapor.visible:
		heat.set_shader_parameter(&"lift", t)
		heat.set_shader_parameter(&"phase", _offset + (0. if still else clock))
