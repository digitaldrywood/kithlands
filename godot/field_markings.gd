extends "res://wild_carving.gd"
## Field guide details for the existing shared/field_almanac.json animals.
## Positions below are local to the articulated parts in art/hedgerow.py.
## Cache the rigid sections across the two courts. Never add a pick shape.
var _forms := {}
var _skin := StandardMaterial3D.new()


func attach(body: MeshInstance3D, id: String, model: String) -> void:
	if not (
		(id in ["rook", "brin", "oren"] and model == "Newt")
		or (id in ["sol", "fenn"] and model == "Crab")
	):
		return
	if not _forms.has(id):
		_skin.vertex_color_use_as_albedo = true
		_skin.cull_mode = BaseMaterial3D.CULL_DISABLED
		_skin.roughness = .61
		var forms := {}
		if model == "Newt":
			_back(id)
			forms["."] = _part()
			if id == "brin":
				_ribbon()
			elif id == "oren":
				_fan()
			else:
				_throat()
			forms["NewtTail" if id == "brin" else "NewtHead"] = _part(id == "rook")
		else:
			_mantle(id == "fenn")
			forms["."] = _part()
			_fragment(id == "fenn")
			forms["PinchR"] = _part()
		_forms[id] = forms
	for joint: String in _forms[id]:
		var mark := MeshInstance3D.new()
		mark.name = "FieldMark"
		mark.mesh = _forms[id][joint]
		mark.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		body.get_node(joint).add_child(mark)


func _part(warm := false) -> Mesh:
	var shape := finish()
	if warm:
		var glow := _skin.duplicate() as StandardMaterial3D
		glow.emission_enabled = true
		glow.emission = Color("ff7024")
		glow.emission_energy_multiplier = .16
		shape.surface_set_material(0, glow)
	else:
		shape.surface_set_material(0, _skin)
	_points.clear()
	_normals.clear()
	_paint.clear()
	_indices.clear()
	return shape


# A curved, tapered scute with a raised medial ridge.
func _scute(p: Vector3, w: Vector3, d: Vector3, lift: Vector3, base: String, edge: String) -> void:
	var a := p - d * .5
	var tip := p + d * .67
	var mid := p + lift
	for s: float in [-1., 1.]:
		var shoulder := a + w * s * .64
		var rim := p + w * s
		var end := tip + w * s * .34
		quad(a, shoulder, rim, mid, base)
		quad(mid, rim, end, tip, edge)
		quad(shoulder, a - lift * .48, p - lift * .55, rim, base)
		quad(rim, p - lift * .55, tip - lift * .36, end, base)


func _back(id: String) -> void:
	if id == "oren":
		# A flexible dorsal sail with narrow golden tips.
		for i in 7:
			var z := .175 - i * .057
			var y := .094 - .66 * z * z
			var p := Vector3(0., y, z)
			var high := .08 + .087 * sin(PI * i / 7.)
			_scute(
				p + Y * high * .46 - Z * .035,
				Z * .048,
				Y * high - Z * .071,
				X * .018,
				"13695d",
				"559b72"
			)
			beam(p, p + Y * high - Z * .074, .011, "dda84e", .003, 5)
		return
	for side: float in [-1., 1.]:
		for i in 8:
			var z := .154 - i * .052
			var p := Vector3(side * (.074 - .39 * z * z), .091 - .61 * z * z, z)
			var cross := Vector3(.062 * side, -.041, 0.)
			if id == "rook":
				_scute(p, cross, -Z * .09, Y * .047, "262532", "563436")
				beam(p + Y * .035, p + Y * .045 - Z * .024, .012, "ee8335", .008, 5)
			else:
				_scute(p, cross, -Z * .092, Y * .033, "55878d", "b0bbac")
				_scute(
					p + cross * .84 - Y * .014, cross * .61, -Z * .078, Y * .021, "a66c32", "bf9e68"
				)


func _ribbon() -> void:
	for i in 8:
		var k := float(i) / 8.
		var p := Vector3(.127 * k * k, .083 - .114 * k, -.53 * k)
		_scute(p, X * (.069 - .045 * k), Vector3(.027 * k, 0., -.111), Y * .031, "679ca3", "c3ba98")


func _fan() -> void:
	# Filament fans on the two external gill arches.
	for side: float in [-1., 1.]:
		for i in 5:
			var p := Vector3(.131 * side, .008, .077)
			var tip := Vector3(side * (.13 + .009 * i), .142 - .035 * i, -.107 - .026 * i)
			_scute(p + tip * .46, Y * .031, tip, X * .011, "2c8172", "62b78f")
			beam(p, p + tip, .011, "c28d37", .002, 5)


func _throat() -> void:
	# Paired rounded folds under the jaw. Dark seams separate the lobes.
	for side: float in [-1., 1.]:
		var last := PackedVector3Array()
		for i in 8:
			var section := PI * (.025 + .95 * i / 7.)
			var band := PackedVector3Array()
			var mid := Vector3(.112 * side, -.036, .092 - .092 * cos(section))
			for j in 10:
				var a := TAU * j / 10.
				band.append(mid + Vector3(.057 * sin(a), .062 * cos(a), 0.) * sin(section))
			if i > 0:
				for j in 10:
					var color := "6f2d24" if i in [1, 4, 7] else "d14d1e" if j % 3 else "f79535"
					quad(last[j - 1], last[j], band[j], band[j - 1], color)
			last = band


func _mantle(nacre: bool) -> void:
	for i in range(-5, 6):
		var a := i * .261
		var d := Vector3(sin(a), 0., -cos(a))
		var p := Vector3(0., .155, .062) + d * .125
		p.y -= .038 * absf(sin(a))
		var slope := d + Y * (.21 if nacre else -.28)
		var rib: Vector3 = Y.cross(d) * .036
		_scute(
			p,
			rib,
			slope * .19,
			Y * .042,
			"193e54" if nacre else "873b25",
			"5a9eae" if nacre else "d07c40"
		)
		beam(
			p - slope * .092 + Y * .014,
			p + slope * .124 + Y * .024,
			.012,
			"709e9b" if nacre else "b25b2d",
			.005,
			5
		)


func _fragment(nacre: bool) -> void:
	# The right pincer closes around the base of the shell shard or wax.
	var base := Vector3(.044, .099, .379)
	if nacre:
		for i in range(-3, 4):
			var ray := Vector3(.027 * i, .095 - .009 * abs(i), .109)
			_scute(base + ray * .42, X * .021, ray, -Z * .016, "296ea7", "7de2ef")
			beam(base, base + ray, .008, "d5f7ec", .003, 5)
	else:
		for i in 4:
			_scute(
				base + Vector3(.03 * i - .05, .022, .014 * sin(i)),
				X * .032,
				Y * (.134 - .012 * i),
				Z * .028,
				"cf822d",
				"ffdb87"
			)


static func display(a: Dictionary, t: float, present: bool) -> void:
	var body: Node3D = a.body
	var calm: float = (1. - a.pace) * clampf(1. - a.alert, 0., 1.)
	var attention := calm * (1. if present else .44)
	var breath := .5 + .5 * sin(t * 3.7)
	if a.species == "Crab":
		# Examine the fragment at rest. Draw it back while scuttling.
		var claw: Node3D = body.get_node("PinchR")
		claw.rotation.x = lerpf(claw.rotation.x, -.32 - .31 * breath, attention)
		claw.rotation.y = -attention * (.09 + .12 * breath)
		claw.rotation.z = attention * .22 * sin(t * 1.6)
		return
	var head: Node3D = body.get_node("NewtHead")
	match a.id:
		"rook":
			var flare := attention * breath
			head.rotation.x = -.31 * flare
			head.get_node("FieldMark").scale = Vector3(1. + .12 * flare, .81 + .49 * flare, 1.)
		"brin":
			body.get_node("NewtTail").rotation.y += attention * .38 * sin(t * 5.1)
		"oren":
			var call := attention * pow(breath, 3.)
			head.rotation.x = -.41 * call
			head.get_node("FieldMark").scale = Vector3(1. + .09 * call, .84 + .46 * call, 1.)
