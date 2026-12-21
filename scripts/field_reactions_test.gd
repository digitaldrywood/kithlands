# Check live mesh contacts through two attacks, a hit and an interrupted recovery.
extends SceneTree

const KIT := preload("res://field_actor.gd")
const STEP := 1. / 60.
var failures := 0


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for kind in ["lockjaw", "tollkeeper"]:
		var actor := KIT.new()
		root.add_child(actor)
		actor.spawn({"kind": kind, "id": "study", "x": 0., "z": 0.}, true)
		actor.rotation = Vector3.ZERO
		actor.set_process(false)
		var parts := {}
		for part: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
			if part.is_visible_in_tree() and part.mesh:
				var vertices := PackedVector3Array()
				for surface in part.mesh.get_surface_count():
					vertices.append_array(part.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX])
				parts[part] = vertices
		for slope in [Vector2.ZERO, Vector2(.17, -.13), Vector2(-.16, .19)]:
			_sequence(actor, parts, slope)
		_stride(actor)
		actor.free()
	print("Guardians attacking, recoiling and landing on 3 grades: ", failures, " failures")
	quit(1 if failures else 0)


func _stride(actor: Node3D) -> void:
	var croc: bool = actor.kind == "lockjaw"
	for side in [-1., 1.]:
		for leg in range(2 if croc else 3):
			var key := ("Fore" if leg == 0 else "Hind") if croc else "Stilt" + str(leg)
			key += "R" if side > 0. else "L"
			var toe := Vector3((.692 - .036 * leg) * side, -.518, .391 - .446 * leg)
			if croc:
				toe = Vector3(.401 * side, -.415, .094 if leg == 0 else -.094)
			var offset := .5 if (side < 0.) == (leg % 2 == 0) else 0.
			_step(actor, key, toe, offset, .588 if croc else .412)


func _step(actor: Node3D, key: String, toe: Vector3, offset: float, stride: float) -> void:
	var travel := stride / (.57 * 200.)
	var part := actor.body.find_child(key, true, false) as Node3D
	actor.shadow.basis = Basis.IDENTITY
	actor.motion = 1.
	actor._creature._guardian._time = offset
	actor.phase = 0.
	var previous := 0.
	var speed := 0.
	var jump := 0.
	var swing := 0.
	for tick in range(-600, 202):
		actor.phase += .0025
		actor._creature.advance(actor, Vector3.BACK * travel, .0025, 0., 0.)
		var point := part.to_global(toe)
		var forward := point.z + tick * travel
		var current := (forward - previous) / travel
		if tick in [114, 200]:
			jump = maxf(jump, absf(current - speed))
		if tick >= 114 and tick < 200:
			swing = maxf(swing, point.y)
		previous = forward
		speed = current
	print(actor.kind, " ", key, " contact speed change ", jump, " relative to body, peak toe height ", swing)
	if jump > .28 or swing < .07:
		_fail("Abrupt or low step for " + actor.kind + " " + key)


func _sequence(actor: Node3D, parts: Dictionary, slope: Vector2) -> void:
	var plane := Basis.IDENTITY
	plane.x.y = slope.x
	plane.z.y = slope.y
	actor.shadow.basis = plane
	actor.phase = 1.2
	var left := actor.rig.find_child("PincerL", true, false) as Node3D
	var lead := 0.
	for i in 54:
		var attack := maxf(0., 1. - (i % 24 if i < 48 else 24) * STEP * 2.7)
		var hit := smoothstep(0., .69, attack) * (1. - smoothstep(.69, 1., attack))
		var recoil := clampf(1. - (i - 48) * STEP * 3.9, 0., 1.)
		actor.phase += STEP
		actor._creature.advance(actor, Vector3.ZERO, STEP, hit, sin(PI * recoil) * recoil)
		if i in [4, 8, 18, 28, 32, 53]:
			_contact(actor, parts, slope, i)
		if left and i == 8:
			lead = left.rotation.y
		if left and i == 32 and lead - left.rotation.y < .23:
			_fail("The second strike must switch pincers")
	for i in 13:
		actor._creature.fall(actor, .043)
		if i in [0, 12]:
			_contact(actor, parts, slope, 54 + i)
	actor._creature.revive(actor.rig, actor._rest_scale)


func _contact(actor: Node3D, parts: Dictionary, slope: Vector2, frame: int) -> void:
	var low := INF
	var normal := Vector3(-slope.x, 1., -slope.y).normalized()
	for part in parts:
		var vertices: PackedVector3Array = part.global_transform * parts[part]
		for vertex in vertices:
			low = minf(low, normal.dot(vertex))
	if not is_finite(low) or absf(low) > .035:
		_fail("%s frame %d clearance %.4f on %s" % [actor.kind, frame, low, slope])


func _fail(message: String) -> void:
	push_error(message)
	failures += 1
