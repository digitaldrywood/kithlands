extends Node3D

const Carving := preload("res://wild_carving.gd")
const HINGE := Vector3(.619, 2.893, -.603)
const PAINT := [
	["265b76", "316d85", "477e8c"],
	["417266", "518778", "306355"],
	["953e2e", "b25035", "c06843"]
]
const TILE := [
	["44505f", "49576a", "526179"],
	["874334", "a35b41", "ac6246"],
	["354c48", "43625b", "52736b"]
]
var leaves: Array[MeshInstance3D] = []
var panes: MeshInstance3D
var spill := OmniLight3D.new()


func _part(form: Carving, finish: Material) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.mesh = form.finish()
	node.material_override = finish
	node.visibility_range_end = (get_parent() as MeshInstance3D).visibility_range_end
	add_child(node)
	return node


func build(n: int) -> void:
	var wood: Material = (get_parent() as MeshInstance3D).material_override
	var frame := Carving.new("bakehouse" + str(n))
	var glass := Carving.new("honey " + str(n))
	_house(frame, n)
	frame.slab(Vector3(0., 2.89, -.778), Vector3(1.32, 1., .082), "3b241c")
	for i in 4:
		for row in 2:
			var x := (i - 1.5) * .28
			var p := Vector3(x, 2.69 + row * .4, -.726)
			glass.slab(p, Vector3(.246, .363, .032), "fed481" if row else "e37c37")
			frame.slab(p + Vector3(0, 0, .026), Vector3(.027, .422, .019), "6d3d22", 0., .57 if (i + row) % 2 == 0 else -.57)
	for sign_x: float in [-1., 1.]:
		frame.slab(Vector3(sign_x * .626, 2.89, -.736), Vector3(.125, 1.04, .165), "683d25")
		var wing := Carving.new("sash%d" % n)
		_leaf(wing, n)
		var leaf := _part(wing, wood)
		leaf.position = HINGE * Vector3(sign_x, 1., 1.)
		leaf.scale.x = -sign_x
		leaves.append(leaf)
	_part(frame, wood)
	var amber := StandardMaterial3D.new()
	amber.vertex_color_use_as_albedo = true
	amber.emission_enabled = true
	amber.emission = Color("e67729")
	amber.emission_energy_multiplier = 1.14
	panes = _part(glass, amber)
	panes.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	spill.position = Vector3(0., HINGE.y, HINGE.z + .78)
	spill.light_color = Color("ffb25e")
	spill.omni_range = 5.3
	spill.omni_attenuation = 1.25
	spill.distance_fade_enabled = true
	spill.distance_fade_begin = 21.
	spill.distance_fade_length = 7.
	panes.add_child(spill)
	pose(0.)


func _house(form: Carving, n: int) -> void:
	form.slab(Vector3(0., 1.64, -1.22), Vector3(2.35, 3.42, .75), "ad875f")
	form.slab(Vector3(0., .32, -1.22), Vector3(2.55, .83, .91), "766251")
	for y: float in [.73, 2.35, 3.44]:
		form.slab(Vector3(0., y, -1.22), Vector3(2.55, .133, 1.21), "5c3825")
	for s: float in [-1., 1.]:
		form.slab(Vector3(1.16 * s, 2.08, -1.22), Vector3(.156, 2.78, 1.04), "69412a")
		form.slab(Vector3(.89 * s, 1.57, -.819), Vector3(.14, 1.59, .146), "76462c", 0., -.33 * s)
		form.slab(Vector3(.919 * s, 2.89, -.785), Vector3(.098, 1., .12), "75462b", 0., .38 * s)
		for y: float in [1.03, 1.98, 2.85]:
			form.slab(Vector3(s * 1.16, y, -.69), Vector3(.19, .076, .047), "42362d")
		var angle := s * -.47
		form.slab(Vector3(.721 * s, 3.736, -1.201), Vector3(1.7, .14, 1.53), "482d23", 0., angle)
		for row in 5:
			var x := .158 + row * .286
			for j in 6:
				var p := Vector3(x * s, 4.196 - x * .507, -1.86 + j * .26)
				p.y += form.rng.randf_range(-.012, .012)
				form.slab(p, Vector3(.37, .077, .249), TILE[n - 1][form.rng.randi_range(0, 2)], 0., angle + s * .11)
	form.slab(Vector3(0., 4.213, -1.22), Vector3(.166, .115, 1.68), "694732")
	for row in 5:
		form.slab(Vector3(0., 3.54 + .11 * row, -1.22), Vector3(2.02 - .42 * row, .11, .94), "855436")
	form.slab(Vector3(0., 3.715, -.716), Vector3(.26, .26, .113), "472e23", 0., PI * .25)
	form.slab(Vector3(0., 3.715, -.653), Vector3(.17, .17, .04), "d79b4e", 0., PI * .25)


func _leaf(form: Carving, n: int) -> void:
	for i in 4:
		var x := .087 + .15 * i
		form.slab(Vector3(x, 0., 0.), Vector3(.145, .936, .066), PAINT[n - 1][i % 3])
		for j in 4:
			var p := Vector3(x + form.rng.randf_range(-.065, .065), form.rng.randf_range(-.3, .3), .034)
			form.slab(p, Vector3(.006, form.rng.randf_range(.064, .29), .003), "bc935f" if j == 1 else PAINT[n - 1][0])
	for s: float in [-1., 1.]:
		var y := .334 * s
		form.slab(Vector3(.308, y, 0.), Vector3(.591, .126, .112), "a16b41")
		form.slab(Vector3(.21, y, .061), Vector3(.45, .064, .019), "302d2b")
		form.beam(Vector3(0., y - .104, 0.), Vector3(0., y + .104, 0.), .038, "504236")
		for x: float in [.084, .373]:
			form.slab(Vector3(x, y, .076), Vector3(.032, .032, .016), "d29752", 0., .77)
		var center := Vector3(.31, .0, s * .036)
		match n:
			1:
				for wing: float in [-1., 1.]:
					form.slab(center + Vector3(wing * .092, .05, 0.), Vector3(.245, .034, .012), "ffe0ab", 0., wing * .52)
			2:
				form.slab(center, Vector3(.032, .4, .012), "f5c579")
				for j in 3:
					for side: float in [-1., 1.]:
						form.slab(center + Vector3(side * .048, j * .102 - .076, 0.), Vector3(.05, .145, .012), "efb958", 0., -side * .65)
			3:
				for a in 4:
					form.slab(center, Vector3(.035, .377 if a % 2 == 0 else .282, .012), "ebbd77", 0., a * PI / 4.)
				form.slab(center + Vector3(0, 0, s * .012), Vector3(.112, .112, .014), "ffe2a7", 0., .78)


func pose(t: float) -> void:
	leaves[0].rotation.y = -2.79 * t
	leaves[1].rotation.y = 2.79 * t
	var opening := 1. - maxf(0., cos(leaves[1].rotation.y))
	panes.visible = opening > .001
	spill.light_energy = 3.9 * opening
