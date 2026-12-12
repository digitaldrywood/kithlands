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
		actor.free()
	print("Guardians attacking, recoiling and landing on 3 grades: ", failures, " failures")
	quit(1 if failures else 0)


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
