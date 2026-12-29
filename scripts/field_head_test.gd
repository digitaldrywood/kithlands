extends SceneTree

const CAREERS := preload("field_career_data.gd")
## godot --headless --path godot --script "$PWD/scripts/field_head_test.gd"
## Actual fitting-room actors, starter props and catalog head pieces.
const ROOM := preload("res://equipment.gd")
const FIT := preload("res://headwear.gd").FIT
var failed := false
var count := 0
var lowest := 1.
var highest := 0.
var extent := 0.


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, why: String) -> void:
	if not ok:
		push_error(why)
		failed = true


func _check_contour(style: RefCounted, face: int) -> void:
	var up := Vector3(.19, .94, .12).normalized()
	var across := up.cross(Vector3(.13, .05, .94)).normalized()
	var n := across.cross(up)
	for side: float in [-1., 1.]:
		for height: float in [-.22, -.19, -.12, -.084, -.056, -.025, .002]:
			var p := Vector3(.038 * side, height, .081)
			var surface := []
			surface.resize(Mesh.ARRAY_MAX)
			surface[Mesh.ARRAY_VERTEX] = PackedVector3Array([p])
			surface[Mesh.ARRAY_NORMAL] = PackedVector3Array([n])
			surface[Mesh.ARRAY_TANGENT] = PackedFloat32Array([across.x, across.y, across.z, -1.])
			style._contour_surface(surface, 0., face)
			var normal: Vector3 = surface[Mesh.ARRAY_NORMAL][0]
			var t: PackedFloat32Array = surface[Mesh.ARRAY_TANGENT]
			var tangent := Vector3(t[0], t[1], t[2])
			var label := "face %d at %s" % [face, p]
			_check(normal.is_normalized() and tangent.is_normalized() and t[3] == -1., label)
			for direction in [across, up]:
				var a: Vector3 = p - direction * .00025
				var b: Vector3 = p + direction * .00025
				var delta: Vector3 = style._contour(b, b.y, face) - style._contour(a, a.y, face)
				_check(absf(normal.dot(delta.normalized())) < .001, label + " light misses plane")
				if direction == across:
					_check(tangent.dot(delta.normalized()) > .99999, label + " grain misses plane")


func _horn_clearance(actor: Node3D, styles: Array) -> void:
	var head: Node3D = actor.rig.find_child("Cowl", true, false)
	var socket := AABB(Vector3(.116, .168, -.034), Vector3(.048, .088, .085))
	for style in styles:
		actor.set_headwear(style.id)
		var piece := head.get_node("Headwear") as MeshInstance3D
		var vertices := piece.transform * piece.mesh.get_faces()
		var label: String = "Sol " + style.id
		var span := 0.
		var under_horn := false
		for i in vertices.size():
			var vertex := vertices[i]
			vertex.x = absf(vertex.x)
			vertices[i] = vertex
			span = maxf(span, vertex.x)
			if vertex.x > .12 and absf(vertex.z) < .02 and vertex.y > .14 and vertex.y < socket.position.y:
				under_horn = true
		_check(under_horn, label + " band missing between horn and ear")
		_check(span < .15, label + " hides the horn silhouette")
		for i in vertices.size():
			var next := i - 2 if i % 3 == 2 else i + 1
			if socket.intersects_segment(vertices[i], vertices[next]):
				_check(false, label + " crosses horn socket")
				break
	actor.set_headwear("")


func _check_crown(kind: String, cut: int) -> void:
	var rig: Node3D = load("res://assets/%s.glb" % kind).instantiate()
	var head := rig.find_child("Cowl", true, false) as MeshInstance3D
	var source := head.mesh
	var style := preload("res://lineage_style.gd").new()
	style.sculpt(rig, kind, "000%d00" % cut)
	var label := "%s crest %d" % [kind, cut]
	var moved := 0
	var drift := 0.
	var change := Vector3.ZERO
	var bad_normals := 0
	for i in source.get_surface_count():
		var original := source.surface_get_arrays(i)
		var shaped := head.mesh.surface_get_arrays(i)
		var points: PackedVector3Array = original[Mesh.ARRAY_VERTEX]
		var vertices: PackedVector3Array = shaped[Mesh.ARRAY_VERTEX]
		var normals: PackedVector3Array = shaped[Mesh.ARRAY_NORMAL]
		var peak := 0.
		for j in points.size():
			var delta := vertices[j] - points[j]
			if points[j].y <= FIT[kind].x + .02:
				drift = maxf(drift, delta.length())
			else:
				peak = maxf(peak, delta.length())
				change = change.max(Vector3(absf(delta.x), delta.y, -delta.z))
				if absf(normals[j].length() - 1.) > .001:
					bad_normals += 1
		if peak > .005:
			moved += 1
	print(label, " surfaces ", moved, " displacement ", change, " brow drift ", drift)
	_check(moved >= 2 and drift < .0001 and bad_normals == 0, label + " split crown or moved brow")
	match cut:
		1:
			_check(change.z > .075, label + " lost sweep")
		2:
			_check(change.y > .05, label + " lost height")
		3:
			_check(change.x > .025, label + " lost flare")
	rig.free()


func _body_tones(hero: Dictionary, card: Dictionary) -> void:
	const Actor := preload("res://field_actor.gd")
	const Style := preload("res://lineage_style.gd")
	var actors := []
	for tone in Style.SKIN.size():
		var actor := Actor.new()
		root.add_child(actor)
		actor.spawn({"id": "0", "hero_id": hero.id, "hp": 100, "x": 0., "z": 0., "status": "", "appearance": "00%d000" % tone}, false)
		actors.append(actor)
	for kit in [null, [], CAREERS.fitted(card), []]:
		for tone in actors.size():
			var actor: Actor = actors[tone]
			if kit != null:
				actor.attire.refresh(kit, card.role, card.title, card)
			var exposed := {}
			for part: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
				if not part.mesh or not part.layers:
					continue
				for i in part.mesh.get_surface_count():
					var mat := part.mesh.surface_get_material(i) as StandardMaterial3D
					var bark: bool = hero.id == "oren" and part.name in ["WristL", "WristR", "ArticulatedBootL", "ArticulatedBootR"]
					if not mat or (mat.resource_name not in ["skin", "Obsidian", "Deep current", "Lagoon"] and not (bark and mat.resource_name == "cloth")):
						continue
					var active := part.get_active_material(i) as StandardMaterial3D
					if not active:
						continue
					var label := "%s %d %s" % [hero.id, tone, part.name]
					if bark:
						var grain := preload("res://surfaces/bark.png")
						_check(active.normal_texture == grain and active.roughness_texture == grain, label + " lost bark")
					var color := mat.albedo_color.srgb_to_linear()
					if mat.resource_name in ["Deep current", "Lagoon"]:
						if part.name in ["Tail", "ArticulatedTail", "Fluke"]:
							color *= Color.WHITE.lerp(Style.SKIN[tone], .72)
					elif part.name not in ["Cowl", "Throat", "Expression", "Mantle"] and hero.id in ["rook", "fenn", "oren"]:
						exposed[part.name] = true
						color *= Style.SKIN[tone]
					_check(color.is_equal_approx(active.albedo_color.srgb_to_linear()), label + " mismatched skin")
					_check(mat.albedo_color == Color.WHITE, label + " changed the template")
			if not kit:
				var required := {"rook": ["WristL", "WristR"], "oren": ["ArticulatedBootR", "WristL", "WristR"], "fenn": ["ArticulatedTail", "WristL"]}
				if kit == null and hero.id == "rook":
					_check(exposed.has("GloveL"), "Missing bare obsidian arm")
				for key in required.get(hero.id, []):
					_check(exposed.has(key), hero.id + " missing " + key)
	for actor in actors:
		actor.free()


func _check_neighbors(kind: String) -> void:
	const Style := preload("res://lineage_style.gd")
	var builder := Style.new()
	var scene := load("res://assets/%s.glb" % kind) as PackedScene
	var first: MeshInstance3D
	var residents: Array[Node3D] = []
	for code in ["111121", "013132", "211243", "021142", "131311", "111121"]:
		var resident := scene.instantiate()
		var reference := scene.instantiate()
		residents.append(resident)
		builder.sculpt(resident, kind, code)
		Style.new().sculpt(reference, kind, code)
		for part in ["Cowl", "Expression"]:
			var a := resident.find_child(part, true, false) as MeshInstance3D
			var b := reference.find_child(part, true, false) as MeshInstance3D
			var label := "%s %s %s" % [kind, code, part]
			_check(a.mesh.get_surface_count() == b.mesh.get_surface_count(), label + " surface count")
			for i in b.mesh.get_surface_count():
				var actual := a.mesh.surface_get_arrays(i)
				var expected := b.mesh.surface_get_arrays(i)
				for channel in actual.size():
					_check(actual[channel] == expected[channel], label + " inherited another resident's channel " + str(channel))
				if part == "Expression":
					_check(a.mesh.surface_get_blend_shape_arrays(i) == b.mesh.surface_get_blend_shape_arrays(i), label + " changed expression states")
			if part == "Expression":
				if first == null:
					first = a
				else:
					_check((first.mesh == a.mesh) == (code.substr(1, 2) == "11"), label + " expression reuse")
					first.set_blend_shape_value(0, .76)
					_check(a.get_blend_shape_value(0) == b.get_blend_shape_value(0), label + " shared blink")
		reference.free()
	var expression: WeakRef = weakref(first.mesh)
	for resident in residents:
		resident.free()
	builder = null
	_check(expression.get_ref() == null, kind + " retained expressions after unloading")


func _neighbors_gallery(out: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(384, 384)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var residents := preload("res://region_residents.gd").new()
	stage.add_child(residents)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	var sites := []
	for role in ["Trader", "Warden", "Courier"]:
		sites.append({"id": role, "x": sites.size() * 4., "z": 1., "model": role})
	for hero in CAREERS.roster():
		var id: String = hero.id
		residents.populate(id, sites, [])
		_check(residents._portraits == null, id + " kept the source arrays")
		camera.size = 1.24 if id == "oren" else .93 if id == "sol" else .76
		for actor in residents.locals:
			var focus: Vector3 = actor.eyes.global_transform * actor.eyes.get_aabb().get_center()
			focus.y += .085 if id in ["oren", "sol"] else .025
			camera.position = focus + Vector3(.2, .12, 2.1)
			camera.look_at(focus)
			await RenderingServer.frame_post_draw
			var file := out.path_join(id + "-" + actor.role + ".png")
			_check(stage.get_texture().get_image().save_png(file) == OK, file)
		residents.unload(id)
		await process_frame
	stage.free()


func _check_party_portraits() -> void:
	var hud := preload("res://field_hud.gd").new()
	root.add_child(hud)
	var studio := hud.cameos
	for id in ["alden", "mira", "rook"]:
		studio.remember({"hero_id": id, "headwear": "laurel"})
	studio.leader = "rook"
	var key: String = studio.current.rook
	_check(studio._next_key() == key, "leader in last slot waited for companions")
	var portrait := GradientTexture1D.new()
	hud._rail_layout.assign([1])
	studio._finish(key, portrait)
	_check(hud.portrait("rook") == portrait and hud._rail_layout.is_empty(), "portrait waited for another snapshot")
	_check(studio._next_key() == studio.current.alden, "cached leader blocked companion portraits")
	studio.leader = "mira"
	_check(studio._next_key() == studio.current.mira, "handoff did not reprioritize pending portraits")
	studio.gallery.erase(key)
	studio.current.clear()
	hud.free()


func _run() -> void:
	_check_party_portraits()
	if "--neighbors" in OS.get_cmdline_user_args():
		var out := OS.get_environment("STUDIO_OUT")
		if out.is_empty() or not DirAccess.dir_exists_absolute(out) or not DirAccess.get_files_at(out).is_empty():
			push_error("STUDIO_OUT must be an empty output directory")
			quit(2)
			return
		await _neighbors_gallery(out)
		quit(int(failed))
		return
	for kind in FIT:
		_check_neighbors(kind)
	for kind in ["rook", "fenn"]:
		for cut in [1, 2, 3]:
			_check_crown(kind, cut)
	var style := preload("res://lineage_style.gd").new()
	for face in [1, 2, 3]:
		_check_contour(style, face)
	var sample := Vector3(.06, -.08, .055)
	for face in [2, 3]:
		_check(style._contour(sample, -.24, face) == sample, "collar moved with jaw")
		_check(style._contour(sample, -.13, face) != sample, "jaw lost its contour")
	var shared := ProjectSettings.globalize_path("res://../shared/")
	var roster := CAREERS.roster()
	var gear: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(shared + "field_economy.json")
	)
	var classes := CAREERS.classes(roster)
	var room := ROOM.new()
	root.add_child(room)
	for hero in roster:
		var first: Dictionary = classes[hero.paths[0]].duplicate()
		first.starter_armor = first.get("starter_armor", first.armor_type)
		_body_tones(hero, first)
		room.who = hero.id
		room.slot = "head"
		room.current = hero
		room._spawn()
		_check_expression(style, room.actor)
		if hero.id == "sol":
			_horn_clearance(room.actor, JSON.parse_string(
				FileAccess.get_file_as_string(shared + "field_headwear.json")
			))
		for path in hero.paths:
			var card: Dictionary = classes[path].duplicate()
			card.starter_armor = card.get("starter_armor", card.armor_type)
			room.current = card
			for item in gear.equipment:
				if (
					item.slot == "head"
					and item.role == card.role
					and item.armor_type == card.starter_armor
				):
					var piece: Dictionary = item.duplicate()
					piece.merge({"rarity": "legendary", "level": 11, "equipped": true}, true)
					_inspect(room, card, piece)
					break
		await process_frame
	print(
		(
			"Fittings %d, brow height from top %.3f..%.3f, largest half-span %.3f"
			% [count, lowest, highest, extent]
		)
	)
	_check(count == 38, "Missing fittings")
	quit(1 if failed else 0)


func _check_expression(style: RefCounted, actor: Node3D) -> void:
	var eyes := actor.rig.find_child("Expression", true, false) as MeshInstance3D
	var source := eyes.mesh as ArrayMesh
	var height: float = FIT[actor.kind].x
	style._scale_eyes(eyes, height, 1, 3)
	var tinted := eyes.mesh as ArrayMesh
	eyes.mesh = source
	style._scale_eyes(eyes, height, 1, 0)
	var natural := eyes.mesh as ArrayMesh
	eyes.mesh = source
	var changed := false
	var drift := 0.
	for i in source.get_surface_count():
		var original := source.surface_get_arrays(i)
		var first := tinted.surface_get_arrays(i)
		var second := natural.surface_get_arrays(i)
		var colors := Mesh.ARRAY_COLOR
		changed = changed or first[colors] != original[colors]
		_check(second[colors] == original[colors], actor.kind + " inherited another complexion")
		_check(first[Mesh.ARRAY_VERTEX] == second[Mesh.ARRAY_VERTEX], actor.kind + " expression drift")
		var left: PackedVector3Array = first[Mesh.ARRAY_NORMAL]
		var right: PackedVector3Array = second[Mesh.ARRAY_NORMAL]
		for j in left.size():
			drift = maxf(drift, left[j].distance_to(right[j]))
		_check(natural.surface_get_blend_shape_arrays(i).size() == source.get_blend_shape_count(), actor.kind + " lost expressions")
	_check(drift < .0002, actor.kind + " normal drift " + str(drift))
	_check(changed == (actor.kind not in ["kest", "oren"]), actor.kind + " unexpected moving skin")


func _inspect(room: Control, card: Dictionary, piece: Dictionary) -> void:
	var a: Node3D = room.actor
	a.attire.refresh([piece], card.role, card.title, card)
	var head := a.rig.find_child("Cowl", true, false) as MeshInstance3D
	var hat := head.get_node("FittedHead") as MeshInstance3D
	var label: String = room.who + "/" + card.title
	_check(hat.visible and hat.mesh != null, label + " missing headgear")
	var portraits := preload("res://cameo.gd").new()
	var member := {"hero_id": room.who, "headwear": "laurel"}
	portraits.remember(member)
	var original: String = portraits.current[room.who]
	portraits.remember(member, null, a.attire.relics.harness.helmet)
	var key: String = portraits.current[room.who]
	_check(key != original, label + " portrait retained the cosmetic hat")
	var rig: Node3D = load("res://assets/%s.glb" % a.kind).instantiate()
	var camera := Camera3D.new()
	root.add_child(rig)
	root.add_child(camera)
	var fitted := portraits._dress(rig, a.kind, member.headwear, key)
	_check(fitted.mesh == hat.mesh, label + " portrait mesh mismatch")
	portraits._frame(camera, rig, room.who, fitted)
	var radius := 0.
	var top := 0.
	for point in fitted.global_transform * fitted.mesh.get_faces():
		var delta: Vector3 = (point - camera.position) / camera.size
		radius = maxf(radius, Vector2(delta.x, delta.y).length())
		if absf(delta.x) <= .16:
			top = maxf(top, delta.y)
	print(label, " portrait radius ", radius, " top ", top)
	_check(radius < .465 and top < .42, label + " portrait clipped")
	camera.free()
	_check(fitted.transform == hat.transform and fitted.material_override == hat.material_override, label + " portrait fit mismatch")
	portraits.remember(member)
	_check(portraits.current[room.who] == original, label + " cosmetic portrait not restored")
	rig.free()
	portraits.free()
	var faces := hat.mesh.get_faces()
	for side: float in [-1., 1.]:
		var eye := Vector3(.047 * side, -.035, .082)
		_check(_clear(faces, eye, eye + Vector3.BACK * .2), label + " blocks eye")
	if a.kind in ["kest", "rook", "oren", "sol", "fenn"]:
		_check(_clear(faces, Vector3.ZERO, Vector3.UP * .38), label + " sealed crest")
	a.bones._time = .5
	room.turn = 0.
	a.rotation.y = 0.
	room.closeup = true
	room._frame()
	for j in 64:
		a._process(1. / 60.)
		room._process(1. / 60.)
	var fit: Vector3 = FIT[a.kind]
	var brow := head.to_global(Vector3(0., fit.x, fit.z))
	var height: float = room.camera.unproject_position(brow).y / room.figures.size.y
	lowest = minf(lowest, height)
	highest = maxf(highest, height)
	_check(height > .33 and height < .64, label + " misplaced brow " + str(height))
	_span(room, head, label)
	_span(room, hat, label)
	room.closeup = false
	room._frame()
	for node in a.rig.find_children("*", "MeshInstance3D", true, false):
		if node.is_visible_in_tree() and node.layers != 0 and node.mesh:
			_span(room, node, label)
	count += 1


func _clear(faces: PackedVector3Array, start: Vector3, end: Vector3) -> bool:
	for i in range(0, faces.size(), 3):
		if (
			Geometry3D.segment_intersects_triangle(start, end, faces[i], faces[i + 1], faces[i + 2])
			!= null
		):
			return false
	return true


# The largest projection during a complete yaw is the distance from
# the turntable axis. Account for camera pitch on the vertical edge.
func _span(room: Control, node: MeshInstance3D, label: String) -> void:
	var camera: Camera3D = room.camera
	var pivot := camera.global_position - Vector3(0., 1.22, 7.)
	var limit := 0.
	var poses: Array[Transform3D] = []
	if node.skin:
		var skeleton := node.get_node(node.skeleton) as Skeleton3D
		for i in node.skin.get_bind_count():
			var pose := skeleton.get_bone_global_pose(node.skin.get_bind_bone(i))
			poses.append(skeleton.global_transform * pose * node.skin.get_bind_pose(i))
	for j in node.mesh.get_surface_count():
		var arrays := node.mesh.surface_get_arrays(j)
		var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var pts := node.global_transform * vertices
		if not poses.is_empty() and arrays[Mesh.ARRAY_BONES] != null:
			var indices: PackedInt32Array = arrays[Mesh.ARRAY_BONES]
			var weights: PackedFloat32Array = arrays[Mesh.ARRAY_WEIGHTS]
			var width := indices.size() / vertices.size()
			for i in vertices.size():
				var point := Vector3.ZERO
				for k in range(i * width, (i + 1) * width):
					point += (poses[indices[k]] * vertices[i]) * weights[k]
				pts[i] = point
		for p in pts:
			var r := Vector2(p.x - pivot.x, p.z - pivot.z).length()
			var y := absf(pivot.y - p.y) * camera.basis.y.y + r * absf(camera.basis.y.z)
			limit = maxf(limit, maxf(y, r) / camera.size)
	extent = maxf(extent, limit)
	_check(limit < .493, "%s %s crop %.3f" % [label, node.name, limit])
