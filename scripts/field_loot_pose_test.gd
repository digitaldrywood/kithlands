extends SceneTree
## Exercise real enemy rigs with a partial pile, a fresh respawn over an
## older drop and the same kill without loot. No player save is involved.
const Actor := preload("res://field_actor.gd")
const Lights := preload("res://loot_lights.gd")
var failures := 0
var camera := Camera3D.new()


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failures += 1


func _run() -> void:
	root.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 6.
	camera.rotation.x = -PI / 2.
	await _rapid_pickups()
	if "--edges" in OS.get_cmdline_user_args():
		_ramp_drops()
	for kind in Actor.HEIGHTS:
		_moving_drop(kind)
		_trial(kind)
	print("Loot rests, release, respawn and fallback • ", Actor.HEIGHTS.size(), " families • ", failures, " failures")
	quit(1 if failures else 0)


func _rapid_pickups() -> void:
	var lights := Lights.new()
	root.add_child(lights)
	var ground := func(_p): return 0.
	var markers: Array[WeakRef] = []
	var mesh: WeakRef
	var body: WeakRef
	for i in 128:
		var pile := {"id": str(i), "x": 0., "z": 0., "gold": 1, "quest_items": {"oil": 1}}
		lights.refresh({"loot": [pile], "enemies": []}, ground, {})
		var marker := lights._drops[pile.id]
		markers.append(weakref(marker))
		if not mesh:
			mesh = weakref(marker.mesh)
			body = weakref(marker.mesh.surface_get_material(0))
		_check(mesh.get_ref() == marker.mesh, "Rebuilt the loot mesh")
		_check(body.get_ref() == marker.mesh.surface_get_material(0), "Rebuilt the pouch material")
		lights.refresh({"loot": []}, ground, {})
		_check(not marker.visible and lights._drops.is_empty(), "Collected bag still available")
	await process_frame
	_check(lights.get_child_count() == 0, "Collected bags remained in the scene")
	for marker in markers:
		_check(marker.get_ref() == null, "Collected bag retained a marker")
	lights.free()
	_check(mesh.get_ref() == null and body.get_ref() == null, "Pouch mesh or material leaked")


func _ramp_drops() -> void:
	var grid := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.))
	grid.grades.append(grade)
	var peak := 0.
	var count := 0
	for kind in Actor.HEIGHTS:
		for edge in [8., 17.]:
			for direction in [1., -1.]:
				for offset in [0., .6, 1.2]:
					for yaw in 8:
						var gap := _edge(grid, kind, grade.center.x + edge, direction, offset, yaw)
						peak = maxf(peak, absf(gap))
						count += 1
	print("Ramp drops ", count, " peak error ", peak)


func _edge(grid: RefCounted, kind: String, x: float, sign_x: float, offset: float, yaw: int) -> float:
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.ground = grid
	var info := {"id": "runner", "kind": kind, "x": x - sign_x * .65, "z": 0., "hp": 3, "name": kind, "level": 1, "cast": ""}
	actor.spawn(info, true)
	actor.rotation.y = sign_x * PI / 2.
	actor.update(info, true, 4., null)
	info.x += sign_x * .1
	actor.update(info, true, 3., null)
	actor._process(1. / 60.)
	actor.rotation.y = yaw * PI / 4.
	info.x = x + sign_x * offset
	info.hp = 0
	info.loot_id = "hill"
	actor.update(info, false, 1., null)
	for tick in 60:
		actor._process(1. / 60.)
	var lights := Lights.new()
	root.add_child(lights)
	var pile := {"id": "hill", "gold": 3, "items": [], "x": info.x, "z": 0.}
	lights.refresh({"loot": [pile], "enemies": [info]}, grid.resident_height, {"runner": actor})
	var low := INF
	var name := ""
	for node: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
		if not node.is_visible_in_tree() or not node.mesh:
			continue
		var sample := preload("field_skin_sample.gd").new(node)
		for p in node.global_transform * sample.posed():
			var gap: float = p.y - grid.height(p)
			if gap < low:
				low = gap
				name = node.name
	var center := actor.shadow.global_position
	var error: float = center.y - grid.height(center) - Actor.PATCH_HEIGHT
	var label := "%s at %.2f direction %.0f heading %d" % [kind, info.x, sign_x, yaw]
	_check(is_finite(low) and absf(low) < .012, "%s %s gap %.5f" % [label, name, low])
	_check(absf(error) < .0001, label + " shadow left the floor")
	var marker: MeshInstance3D = lights._drops[pile.id]
	_check(marker.global_position.is_equal_approx(center + Vector3.UP * actor.loot_lift), label + " misplaced light")
	var rest := actor.rig.transform
	actor._process(.5)
	_check(actor.visible and actor.rig.transform == rest, label + " lost the loot hold")
	lights.free()
	actor.free()
	return low


func _moving_drop(kind: String) -> void:
	var grid := preload("res://field_footing.gd").new()
	for x in range(-20, 45):
		for z in range(-16, 17):
			grid._land[Vector2i(x, z)] = .4 + .0125 * x
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.ground = grid
	var info := {"id": "runner", "kind": kind, "x": 0., "z": 0., "hp": 3, "name": kind, "level": 1, "cast": ""}
	actor.spawn(info, true)
	actor.update(info, true, 4., null)
	info.x = 1.
	actor.update(info, true, 3., null)
	actor._process(1. / 60.)
	info.x = 3.
	info.hp = 0
	info.loot_id = "hill"
	actor.update(info, false, 1., null)
	actor._process(.99)
	_check(actor.visible and actor.position.is_equal_approx(Vector3(3., .7, 0.)), kind + " dropped at " + str(actor.position))
	actor.free()


func _trial(kind: String) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	var info := {"id": "foe", "kind": kind, "x": 1., "z": 2., "hp": 3, "name": kind, "level": 1, "cast": ""}
	actor.spawn(info, true)
	actor.set_process(false)
	var lights := Lights.new()
	root.add_child(lights)
	var pile := {"id": "first", "gold": 3, "items": [{"id": "gear-1", "slot": "ring_1"}], "x": 1., "z": 2.}
	var packet := {"loot": [pile], "enemies": [info]}
	var actors := {"foe": actor}
	var ground := func(_p): return 0.
	for revive in [false, true]:
		pile.gold = 3
		pile.items = [{"id": "gear-1", "slot": "ring_1"}]
		actor.update(info, true, 1., null)
		info.hp = 0
		info.loot_id = pile.id
		actor.update(info, false, 1., null)
		actor._process(.15)
		lights.refresh(packet, ground, actors)
		_probe(actor, lights, pile.id, kind + " falling")
		actor._process(.99)
		var pose := actor.rig.transform
		lights.refresh(packet, ground, actors)
		var original: MeshInstance3D = lights._drops[pile.id]
		_check(original.get_instance_shader_parameter("loot_kind") == 1., kind + " missed equipment with coins")
		if revive:
			pile.items = []
		else:
			pile.gold = 0
		actor.update(info, false, 1., null)
		actor._process(2.)
		lights.refresh(packet, ground, actors)
		var marker: MeshInstance3D = lights._drops[pile.id]
		_check(marker == original and marker.visible, kind + " lost glow on partial pickup")
		_check(marker.get_instance_shader_parameter("loot_kind") == (-1. if revive else 1.), kind + " wrong glow after partial pickup")
		_check(actor.visible and actor.down and not actor.ring.visible, kind + " should rest without target")
		_check(is_equal_approx(actor._creature._fall, .70) and actor.rig.transform == pose, kind + " drift")
		_check(marker.mesh == lights._glints and marker.mesh.get_surface_count() == 1, kind + " duplicate pouch")
		var offset := marker.global_position - actor.shadow.global_position
		_check(offset.is_equal_approx(Vector3.UP * actor.loot_lift), kind + " misplaced glints")
		var torso: AABB = actor.body.global_transform * actor.body.get_aabb()
		_check(marker.global_position.y + marker.scale.y * .5 >= torso.end.y, kind + " buried sparks")
		_check(_gold(actor), kind + " missing glow")
		var tip := _probe(actor, lights, pile.id, kind + " resting")
		_check(tip != Vector2.INF, kind + " missing resting probe")
		actor.rig.hide()
		_check(lights.pick(camera, tip, false).is_empty(), kind + " hidden body")
		actor.rig.show()
		info.erase("loot_id")
		if not revive:
			packet.loot = []
			actor.update(info, false, 1., null)
			lights.refresh(packet, ground, actors)
			actor._process(.4)
			_check(not actor.visible and lights._drops.is_empty(), kind + " stayed after pickup")
			packet.loot = [pile]
		info.hp = 3
		actor.update(info, false, 1., null)
		lights.refresh(packet, ground, actors)
		_check(actor.visible and not _gold(actor) and actor._creature._fall == 0., kind + " stale glow")
		_check(lights._drops[pile.id].mesh == lights._mesh, kind + " no pouch after respawn")
		marker = lights._drops[pile.id]
		_check(marker.get_instance_shader_parameter("loot_kind") == (-1. if revive else 1.), kind + " lost glow after respawn")
		pile.items = [{"id": "potion", "slot": ""}]
		lights.refresh(packet, ground, actors)
		_check(marker.get_instance_shader_parameter("loot_kind") == 0., kind + " potion treated as coins")
		pile.items.append({"id": "gear-2", "slot": "head"})
		pile.quest_items = {"potion": "night_ferry"}
		lights.refresh(packet, ground, actors)
		_check(marker.get_instance_shader_parameter("loot_kind") == 1. and marker.badge.visible, kind + " mixed bag missed equipment or quest badge")
		if tip != Vector2.INF:
			_check(lights.pick(camera, tip, false).is_empty(), kind + " stale body")
		pile.erase("quest_items")
		pile.gold = 1
		pile.items = null
		lights.refresh(packet, ground, actors)
		_check(marker.get_instance_shader_parameter("loot_kind") == -1. and not marker.badge.visible, kind + " null items lost the coin light")
		pile.id = "second"
	info.hp = 0
	actor.update(info, false, 1., null)
	actor._process(1.3)
	_check(not actor.visible, kind + " delayed auto-loot")
	lights.free()
	actor.free()


func _probe(actor: Actor, lights: Lights, id: String, label: String) -> Vector2:
	var center := actor.shadow.global_position
	camera.position = center + Vector3.UP * 8.
	var farthest := .70 * lights._drops[id].scale.x
	var tip := Vector2.INF
	for node in actor.rig.find_children("*", "MeshInstance3D", true, false):
		var part := node as MeshInstance3D
		if not part.is_visible_in_tree() or not part.mesh:
			continue
		var faces := part.mesh.get_faces()
		if part.has_meta("flexible_wing"):
			var lift := part.global_basis.x.normalized().y
			for j in faces.size():
				var vertex := faces[j]
				var hinge := Vector3(.39 * signf(vertex.x), .35, vertex.z)
				var angle := -lift * maxf(0., absf(vertex.x) - .39) * 1.37
				faces[j] = hinge + (vertex - hinge).rotated(Vector3.BACK, angle)
		for i in range(0, faces.size(), 3):
			var point := part.to_global((faces[i] + faces[i + 1] + faces[i + 2]) / 3.)
			var distance := Vector2(point.x - center.x, point.z - center.z).length()
			if distance > farthest:
				farthest = distance
				tip = camera.unproject_position(point)
	if tip != Vector2.INF:
		for touch in [false, true]:
			_check(lights.pick(camera, tip, touch) == id, label + " missed extremity")
	return tip


func _gold(actor: Node3D) -> bool:
	for node in actor.rig.find_children("*", "MeshInstance3D", true, false):
		for i in node.get_surface_override_material_count():
			var mat := node.get_surface_override_material(i) as ShaderMaterial
			if mat and mat.get_shader_parameter("lootable"):
				return true
	return false
