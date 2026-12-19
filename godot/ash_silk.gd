extends Node3D
## A pair of kiln silkmoths visit the Last Bloom. Local +Z is the nose.
## Forewings lead the hindwings through the stroke. No new textures or lights.
var parts: Array[MultiMesh] = []
var clock := 0.
var lift := 0.


class Silk extends "res://plaza_species.gd":
	func carve(part: int, left: bool) -> ArrayMesh:
		if part == 0:
			_insect()
			for side: float in [-1., 1.]:
				for i in 7:
					var p := Vector3(side * (.032 + .006 * i), .047 + .0014 * i, .112 + .0064 * i)
					beam(p, p + Vector3(side * .017, 0., -.011), .0026, STRAW, .001, 3)
			return finish()
		var front := part == 1
		var previous := Vector3.ZERO
		for i in 21:
			var u := i / 20.
			var angle := lerpf(-.44, .98, u) if front else lerpf(-1.49, -.32, u)
			var span := .15 + .166 * sin(PI * u)
			if front:
				span += .122 * exp(-pow((u - .78) * 6., 2.))
			else:
				span *= .82
				span += .23 * exp(-pow((u - .19) * 15., 2.))
			var rim := Vector3(cos(angle) * span, .034 * sin(PI * u), sin(angle) * span)
			if i:
				var a := Vector3.ZERO
				var b := Vector3.ZERO
				for band in 5:
					var k: float = [.28, .62, .71, .93, 1.][band]
					var shade: String = ["b56c34", "fff1c7", "433245", "f4ce82", INK][band]
					quad(a, previous * k, rim * k, b, shade)
					a = previous * k
					b = rim * k
				if i % 3 == 0:
					beam(ZERO, rim, .002, "7e4b36", .001, 3)
				if i == (12 if front else 10):
					var eye := rim * .46
					_spot(eye, rim, .041, INK)
					_spot(eye + Y * .001, rim, .028, "bc4a22")
					_spot(eye + Y * .002, rim, .014, IVORY)
			previous = rim
		# A negative instance scale reverses face winding on WebGL.
		if left:
			for i in _points.size():
				_points[i].x *= -1.
				_normals[i].x *= -1.
			for i in range(0, _indices.size(), 3):
				var first := _indices[i]
				_indices[i] = _indices[i + 1]
				_indices[i + 1] = first
		return finish()


func _init() -> void:
	name = "AshSilk"
	var mat := StandardMaterial3D.new()
	mat.vertex_color_use_as_albedo = true
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	mat.roughness = .74
	for i in 5:
		var mm := MultiMesh.new()
		mm.transform_format = MultiMesh.TRANSFORM_3D
		mm.mesh = Silk.new("ash-silk").carve((i + 1) >> 1, i % 2 == 1)
		mm.instance_count = 2
		var node := MultiMeshInstance3D.new()
		node.multimesh = mm
		node.material_override = mat
		node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(node)
		parts.append(mm)
	pose(0.)


func follow(point: Vector3, delta: float) -> void:
	clock += delta
	var distance := Vector2(point.x - position.x, point.z - position.z).length()
	visible = distance < 18.
	if not visible:
		lift = 0.
		return
	# Leave headroom while the player works the bed. Take off quickly,
	# then drift back down once the party is past the kiln.
	var goal := 1. - smoothstep(2.6, 4., distance)
	lift = move_toward(lift, goal, delta * (4. if goal > lift else .68))
	pose(clock)


func _place_part(part: int, index: int, transform: Transform3D) -> void:
	parts[part].set_instance_transform(index, transform)


func pose(t: float) -> void:
	for i in 2:
		# Slow over the flower, then climb and bank into a wider circuit.
		var phase := .88 * t + PI * i + .31 * sin(2. * t + i)
		var radius := .92 - .32 * cos(phase)
		var rise := 1.14 + .38 * (radius - .54) + .13 * sin(3. * t + i)
		var at := Vector3(radius * sin(phase), rise + 1.74 * lift, radius * cos(phase))
		var yaw := phase + atan2(radius, .32 * sin(phase))
		var size := 1.1 - .22 * i
		var basis := Basis.from_euler(Vector3(.14 * sin(3. * t + i), yaw, -.24))
		var torso := Transform3D(basis.scaled(Vector3.ONE * size), at)
		_place_part(0, i, torso)
		var beat := (15. + i) * t + i + .47 * sin(3. * t)
		for part in range(1, 3):
			var roll := .32 + .89 * sin(beat - .43 * (part - 1))
			for j in 2:
				var side := 2. * j - 1.
				var pivot := Vector3(.012 * side, .012, .026 if part == 1 else -.019)
				var wing := Basis(Vector3.BACK, side * roll)
				_place_part(2 * part - 1 + j, i, torso * Transform3D(wing, pivot))
