# Run with godot --headless --path godot --script "$PWD/scripts/field_landing_test.gd".
extends SceneTree
const KIT := preload("res://field_actor.gd")
const KINDS := [
	"wolf",
	"goblin",
	"slime",
	"bat",
	"boss",
	"archivist",
	"lockjaw",
	"tollkeeper",
	"reef_mantis",
	"kiln_newt"
]
# A single planted foot can hide a hovering chest or jaw.
const REST_CONTACTS := {
	"bat": ["Flitter", "WingL", "WingR"],
	"lockjaw": ["Beast", "Jaw", "ForeL", "ForeR", "HindL", "HindR", "Scull0", "Scull1"],
	"tollkeeper":
	[
		"Beast",
		"PincerL",
		"PincerR",
		"Stilt0L",
		"Stilt0R",
		"Stilt1L",
		"Stilt1R",
		"Stilt2L",
		"Stilt2R"
	]
}
var failures := 0
var max_error := 0.
var max_rest := 0.


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for kind in KINDS:
		for moving in [false, true]:
			_trial(kind, moving)
	print("Landing and revival, 3 grades, idle and recoil plus interrupted moving strikes")
	print(
		"Families ",
		KINDS.size(),
		", peak gap ",
		max_error,
		", rest ",
		max_rest,
		", failures ",
		failures
	)
	quit(1 if failures else 0)


func _trial(kind: String, moving: bool) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	var info := {"kind": kind, "id": "study", "x": 0., "z": 0.}
	if moving:
		info.model = kind
		info.variant = "guardian"
	actor.spawn(info, true)
	actor.rotation = Vector3.ZERO
	actor.set_process(false)
	for slope in [Vector2.ZERO, Vector2(.17, -.13), Vector2(-.16, .19)]:
		for recoil in [false, true]:
			_land(actor, slope, recoil, moving)
	actor.free()


func _land(actor: Node3D, slope: Vector2, recoil: bool, moving: bool) -> void:
	var plane := Basis.IDENTITY
	plane.z.y = slope.y
	plane.x.y = slope.x
	actor.shadow.basis = plane
	var start: Transform3D = actor.shadow.transform
	actor.phase = 3.7 if moving else 1.03
	actor.motion = .84 if moving else 0.
	for i in 12:
		actor.phase += .016
		actor._creature.advance(
			actor,
			Vector3.BACK * .05 if moving else Vector3.ZERO,
			.016,
			float(i) / 12. if moving else 0.,
			float(i) / 18. if recoil else 0.
		)
	var original := {}
	var samples := {}
	var weights := {}
	for node: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
		if node.is_visible_in_tree() and node.mesh:
			original[node] = node.material_override
			var points := PackedVector3Array()
			for j in node.mesh.get_surface_count():
				var data := node.mesh.surface_get_arrays(j)
				points.append_array(data[Mesh.ARRAY_VERTEX])
				if actor.kind in ["wolf", "goblin"] and node.skin:
					if not weights.has(node):
						weights[node] = PackedFloat32Array()
					weights[node].append_array(data[Mesh.ARRAY_WEIGHTS])
			samples[node] = points
	var duration := 1.12 if actor.kind in ["boss", "archivist"] else .86
	var normal := Vector3(-slope.x, 1., -slope.y).normalized()
	var worst := 0.
	var rest := 0.
	var at := 0
	for i in range(1, 21):
		var ended: bool = actor._creature.fall(actor, duration * .05)
		if ended != (i == 20):
			_fail(actor.kind + " changed release time")
		if i == 17:
			var chest: Vector3 = actor.body.global_transform * actor.body.get_aabb().get_center()
			var projection := plane.x * chest.x + plane.z * chest.z
			if not actor.shadow.position.is_equal_approx(start.origin + projection):
				_fail(actor.kind + " shadow left the fallen body")
			for node in original:
				if node.material_override != actor._creature._vanish:
					_fail(actor.kind + " missed dissolve")
		if actor.kind == "slime":
			# Collapse, rebound and puddle are separate readable beats.
			var shape: Vector3 = actor.rig.scale / actor._rest_scale
			if i == 9 and (shape.y > .22 or shape.x < 1.37):
				_fail("Gel did not spread on impact")
			if i == 11 and (shape.y < .4 or shape.x > 1.2):
				_fail("Gel rebound lost")
			if i == 14 and (shape.y > .25 or shape.x < 1.3):
				_fail("Gel not settled before release")
		if i in [1, 2, 15, 16, 18, 19, 20]:
			continue
		# A moving gel may be mid-hop when interrupted.
		if (
			(i < 11 and actor.kind in ["bat", "boss", "archivist"])
			or (i < 8 and actor.kind == "slime" and moving)
		):
			continue
		var contacts: Array = REST_CONTACTS.get(actor.kind, []) if i == 17 else []
		var checked := 0
		var low := INF
		for node in samples:
			var xform: Transform3D = node.global_transform
			var axis := xform.basis.transposed() * normal
			var floor_y := xform.origin.dot(normal)
			var depth := INF
			if weights.has(node):
				var skeleton: Skeleton3D = node.get_node(node.skeleton)
				var joint := 2 if actor.kind == "wolf" else 1
				var pose: Transform3D = skeleton.get_bone_global_pose(joint) * node.skin.get_bind_pose(joint)
				var blend: PackedFloat32Array = weights[node]
				var points: PackedVector3Array = samples[node]
				for j in points.size():
					var v := points[j].lerp(pose * points[j], blend[j * 4 + 1])
					depth = minf(depth, axis.dot(v))
			else:
				for v: Vector3 in samples[node]:
					depth = minf(depth, axis.dot(v))
			low = minf(low, depth + floor_y)
			if actor.kind == "bat" and i == 12:
				if node.name == &"WingL" and absf(depth + floor_y) > .01:
					_fail("Bat missed the leading wrist")
				if node.name == &"WingR" and depth + floor_y < .085:
					_fail("Bat landed both wrists together")
			if String(node.name) in contacts:
				checked += 1
				var gap := absf(depth + floor_y)
				var limit := .006 if node == actor.body or actor.kind == "bat" else .022
				if gap > limit:
					_fail("%s %s rest gap %.4f on %s" % [actor.kind, node.name, gap, slope])
		if checked != contacts.size():
			_fail(actor.kind + " missing landing contact")
		if not is_finite(low):
			_fail(actor.kind + " invalid floor gap")
		if absf(low) > absf(worst):
			worst = low
			at = i
		if i == 17:
			rest = low
	max_error = maxf(max_error, absf(worst))
	max_rest = maxf(max_rest, absf(rest))
	if absf(worst) > .035 or absf(rest) > .015:
		_fail(
			(
				"%s worst %.4f at %d rest %.4f on %s recoil=%s moving=%s"
				% [actor.kind, worst, at, rest, slope, recoil, moving]
			)
		)
	actor._creature.revive(actor.rig, actor._rest_scale)
	if not actor.shadow.transform.is_equal_approx(start):
		_fail(actor.kind + " shadow transform")
	for node in original:
		if node.material_override != original[node]:
			_fail(actor.kind + " material reset")


func _fail(message: String) -> void:
	failures += 1
	push_error(message)
