extends Node3D

const Carving := preload("res://wild_carving.gd")
const HUES := [["ff9974", "bb3354"], ["aee9ff", "625bcc"], ["ffdc7d", "ce632b"]]
const CREAM := "fff8cd"
const INK := "301f42"
var _pair: Array[MeshInstance3D] = []
var _offset := 0.
var _scout: MeshInstance3D


func build(n: int, scout: MeshInstance3D) -> void:
	_offset = n * 1.41
	var body := Carving.new("garden silk")
	body.beam(Vector3(0, 0, -.215), Vector3.ZERO, .008, "704755", .046)
	body.beam(Vector3.ZERO, Vector3(0, 0, .091), .056, "ecd1ad", .036)
	body.beam(Vector3(0, 0, .091), Vector3(0, 0, .137), .042, INK, .011)
	for side: float in [-1., 1.]:
		var bend := Vector3(.063 * side, .068, .155)
		body.beam(Vector3(0, .022, .11), bend, .008, CREAM, .007, 4)
		body.beam(bend, Vector3(.102 * side, .076, .222), .012, "facc88", .002, 4)
	var thorax := body.finish()
	var silk := StandardMaterial3D.new()
	silk.vertex_color_use_as_albedo = true
	silk.cull_mode = BaseMaterial3D.CULL_DISABLED
	silk.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	silk.albedo_color = Color(.98, .98, .98)
	var wings: Array[ArrayMesh] = []
	for side: float in [-1., 1.]:
		var wing := Carving.new("silk")
		_lobe(wing, side, Vector2(.244, .105), .213, .147, .49, HUES[n - 1], false)
		_lobe(wing, side, Vector2(.185, -.137), .159, .12, -.64, HUES[n - 1], true)
		wings.append(wing.finish())
	_scout = scout
	_scout.mesh = thorax
	_scout.material_override = silk
	_scout.scale = Vector3.ONE * 1.36
	for wing in wings:
		_part(_scout, wing, silk)
	for i in 2:
		var moth := _part(self, thorax, silk)
		for wing in wings:
			_part(moth, wing, silk)
		_pair.append(moth)
	pose(0., 0., true)


func _part(parent: Node3D, shape: ArrayMesh, finish: Material) -> MeshInstance3D:
	var part := MeshInstance3D.new()
	part.mesh = shape
	part.material_override = finish
	part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	part.visibility_range_end = (get_parent() as MeshInstance3D).visibility_range_end
	parent.add_child(part)
	return part


func _lobe(form: Carving, side: float, center: Vector2, length: float, width: float, tilt: float, hues: Array, tail: bool) -> void:
	var eye := Vector3(side * center.x, .04 if tail else .058, center.y)
	var bands := [0., .19, .29, .46, .77, .86, .96, 1.]
	var colors := [INK, CREAM, hues[1], hues[0], INK, CREAM, hues[1]]
	var rim: Array[Vector3] = []
	for j in 20:
		var angle := TAU * j / 20.
		var radius := Vector2(cos(angle) * length, sin(angle) * width).rotated(tilt)
		var p := center + radius
		if tail and j == 18:
			p += Vector2(.042, -.153)
		if j == 10:
			p = Vector2(.012, -.04 if tail else .039)
		rim.append(Vector3(side * p.x, p.x * p.x * .31 + (.0 if tail else .016), p.y))
	for j in 20:
		var a := rim[j]
		var b := rim[(j + 1) % 20]
		for k in colors.size():
			var color: String = hues[1] if k == 3 and j % 4 == 0 else colors[k]
			form.quad(eye.lerp(a, bands[k]), eye.lerp(a, bands[k + 1]), eye.lerp(b, bands[k + 1]), eye.lerp(b, bands[k]), color)


func pose(t: float, phase: float, still: bool) -> void:
	var clock := 0. if still else phase
	var flutter := .41 + .76 * sin(clock * 29. + _offset) + .09 * sin(clock * 58.)
	_scout.get_child(0).rotation.z = -flutter
	_scout.get_child(1).rotation.z = flutter
	visible = t > .01
	if not visible:
		return
	for i in _pair.size():
		var moth := _pair[i]
		var a := _offset + i * PI + clock * 1.55 + i * .24 * sin(clock * .93)
		var radius := .78 + t * (.51 + .15 * sin(2. * a + i))
		var altitude := 1.68 + t * (.69 + .36 * i + .21 * sin(a * 3. + i))
		moth.position = Vector3(cos(a) * radius, altitude, sin(a) * radius)
		moth.rotation = Vector3(-.12 + .16 * cos(3. * a + i), -a, .28 + .18 * sin(a))
		moth.scale = Vector3.ONE * maxf(.001, t * (.94 - .14 * i))
		var beat := .38 + .76 * sin(clock * (31. + 2. * i) + i * 1.9)
		moth.get_child(0).rotation.z = -beat
		moth.get_child(1).rotation.z = beat
