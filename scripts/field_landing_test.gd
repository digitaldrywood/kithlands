# Run with godot --headless --path godot --script "$PWD/scripts/field_landing_test.gd".
extends SceneTree
const KIT := preload("res://field_actor.gd")
const KINDS := ["wolf", "goblin", "slime", "bat", "boss", "archivist", "lockjaw", "tollkeeper"]
var failures := 0


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for kind in KINDS:
		var actor := KIT.new()
		root.add_child(actor)
		actor.spawn({"kind": kind, "id": "study", "x": 0., "z": 0.}, true)
		actor.rotation = Vector3.ZERO
		actor.set_process(false)
		actor.phase = 1.2
		for slope in [Vector2.ZERO, Vector2(.17, -.13), Vector2(-.16, .19)]:
			_land(actor, slope)
		actor.free()
	print("Landing and revival: ", KINDS.size(), " families on 3 grades, ", failures, " failures")
	quit(1 if failures else 0)


func _land(actor: Node3D, slope: Vector2) -> void:
	var plane := Basis.IDENTITY
	plane.z.y = slope.y
	plane.x.y = slope.x
	actor.shadow.basis = plane
	for i in 20:
		actor._creature.advance(actor, Vector3.ZERO, 1. / 60., 0., 0.)
	var original := {}
	for node: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
		if node.is_visible_in_tree() and node.mesh:
			original[node] = node.material_override
	var duration := 1.12 if actor.kind in ["boss", "archivist"] else .86
	for i in 20:
		actor._creature.fall(actor, duration * .05)
		if i == 12 or i == 16:
			var low := INF
			for node in original:
				for j in node.mesh.get_surface_count():
					var points: PackedVector3Array = (
						node.global_transform * node.mesh.surface_get_arrays(j)[Mesh.ARRAY_VERTEX]
					)
					for point in points:
						low = minf(low, point.y - slope.dot(Vector2(point.x, point.z)))
				if i == 16 and not node.material_override == actor._creature._vanish:
					_fail(actor.kind + " missed dissolve")
			if not is_finite(low) or absf(low) > .035:
				_fail("%s clearance %.4f on %s" % [actor.kind, low, slope])
	actor._creature.revive(actor.rig, actor._rest_scale)
	if not actor.shadow.basis.is_equal_approx(plane):
		_fail(actor.kind + " shadow plane")
	for node in original:
		if node.material_override != original[node]:
			_fail(actor.kind + " material reset")


func _fail(message: String) -> void:
	failures += 1
	push_error(message)
