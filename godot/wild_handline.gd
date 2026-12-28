extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const OAK := "663c2a"
const FROST := "caddda"
const BRASS := "d29b4d"
const HEMP := "eec483"
const ROADS := [["drum", "ash", "rail", "choir"], ["drum", "hook", "gate", "shed"]]
var _anchors := {}
var _ropes := []
var _pins := {}
var _state := {}


func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_line_")
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	if key == "drum":
		for side in [-.68, .68]:
			c.beam(Vector3(side, -.2, 0.), Vector3(side, 1.28, 0.), .129, OAK)
			c.beam(Vector3(side * .72, .95, 0.), Vector3(side * .89, .95, 0.), .62, OAK, .62, 14)
		for i in 13:
			var a := Vector3(i * .075 - .49, .95, 0.)
			c.beam(a, a + Vector3.RIGHT * .072, .48, HEMP, .48, 13)
		c.beam(Vector3(-.85, .95, 0.), Vector3(1., .95, 0.), .119, BRASS)
		c.beam(Vector3(1., .95, 0.), Vector3(1., 1.45, 0.), .077, OAK)
		c.beam(Vector3(1., 1.45, 0.), Vector3(1.34, 1.45, 0.), .082, BRASS)
	else:
		c.beam(Vector3.DOWN * .2, Vector3.UP * 1.82, .155, OAK, .114)
		c.beam(Vector3.UP * 1.8, Vector3.UP * 1.95, .17, FROST, .054)
		for h in [.26, .91, 1.18]:
			c.beam(Vector3.UP * h, Vector3.UP * (h + .082), .178, BRASS)
		for i in 3:
			c.beam(Vector3.UP * (.99 + .06 * i), Vector3.UP * (1.05 + .06 * i), .168, HEMP)
		c.slab(Vector3(.31, 1.58, 0.), Vector3(.52, .257, .051), "c84123" if key in ROADS[0] else "348c9c")
	_anchors[key] = at + Vector3.UP * (1.4 if key == "drum" else 1.08)
	Salt.add(land, c, at)
	var knot := Carving.new(site.id + "_tie")
	knot.beam(Vector3.UP * 1.29, Vector3.UP * 1.49, .169, "77db9c")
	_pins[key] = Salt.add(land, knot, at)
	_pins[key].visible = false
	if _ropes.is_empty():
		var cord := CylinderMesh.new()
		cord.top_radius = .052
		cord.bottom_radius = .052
		cord.height = 1.
		cord.radial_segments = 6
		var twine := StandardMaterial3D.new()
		twine.albedo_color = Color(HEMP)
		cord.material = twine
		for i in 3:
			var span := MeshInstance3D.new()
			span.mesh = cord
			span.visible = false
			span.visibility_range_end = 66.
			land.add_child(span)
			_ropes.append(span)


func refresh(state: Dictionary) -> void:
	_state = state
	var route := int(state.get("route", 0))
	var tied := int(state.get("tied", 0))
	for key in _pins:
		_pins[key].visible = route > 0 and key in ROADS[route - 1] and ROADS[route - 1].find(key) <= tied
	for span in _ropes:
		span.visible = false


func follow(point: Vector3) -> void:
	var route := int(_state.get("route", 0))
	if route == 0 or _anchors.size() < 7:
		return
	var pins: Array = ROADS[route - 1]
	var tied := int(_state.tied)
	for i in 3:
		if i > tied or (i == tied and _state.left <= 0.):
			break
		var a: Vector3 = _anchors[pins[i]]
		var b: Vector3 = _anchors[pins[i + 1]] if i < tied else point + Vector3.UP * .91
		var span: MeshInstance3D = _ropes[i]
		var delta := b - a
		span.visible = delta.length_squared() > .04 and delta.length_squared() < 1600.
		if span.visible:
			var axis := Quaternion(Vector3.UP, delta.normalized())
			span.transform = Transform3D(Basis(axis).scaled_local(Vector3(1., delta.length(), 1.)), (a + b) * .5)
