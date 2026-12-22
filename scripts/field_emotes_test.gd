extends SceneTree

const ACTOR := preload("res://field_actor.gd")
const DATA := preload("field_career_data.gd")
var failed := false
var count := 0
var low := INF


func _initialize() -> void:
	call_deferred("_run")


func check(valid: bool, message: String) -> void:
	if not valid:
		if not failed:
			push_error(message)
		failed = true


func _run() -> void:
	var stories: Array = JSON.parse_string(FileAccess.get_file_as_string(DATA.SHARED + "field_origins.json")).stories
	var mounts: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(DATA.SHARED + "field_economy.json")).mounts
	var heroes := DATA.roster()
	var cards := DATA.classes(heroes)
	for story in stories:
		var hero: Dictionary = heroes.filter(func(h): return h.id == story.id)[0]
		for grade: Vector2 in [Vector2.ZERO, Vector2(.12, -.16), Vector2(-.12, .16)]:
			_sample(story, mounts[story.id].model, cards[hero.paths[0]], grade)
	print("Emote checks ", count, " minimum clearance ", low)
	quit(int(failed or count != 27))


func _sample(story: Dictionary, model: String, card: Dictionary, grade: Vector2) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	a.spawn({"id": "hero", "hero_id": story.id, "x": 0., "z": 0.}, false)
	card.starter_armor = card.get("starter_armor", card.armor_type)
	a.attire.refresh([], card.role, card.title, card)
	a.set_process(false)
	a.rotation = Vector3.ZERO
	a.reduced_windup = grade.x > 0.
	var b = a.bones
	b.footing = func(p: Vector3) -> float: return grade.dot(Vector2(p.x, p.z))
	for i in 12:
		a._process(.033)
	var contact := {}
	if b._swimmer:
		var fin: MeshInstance3D = a.rig.find_child("Fluke", true, false)
		var points := PackedVector3Array()
		for i in fin.mesh.get_surface_count():
			points.append_array(fin.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
		contact[b._ids.Fluke] = points
	else:
		for leg in b._legs:
			var points := PackedVector3Array()
			for i in leg.full_boot.get_surface_count():
				for vertex in leg.full_boot.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]:
					var local: Vector3 = vertex - leg.lower
					if local.y <= -.075 and not points.has(local):
						points.append(local)
			contact[leg.foot] = points
	var normal := Vector3(-grade.x, 1., -grade.y)
	var label: String = story.id + str(grade)
	check(not a.emote("bad"), label + " unknown")
	for cmd: String in ["sit", "stand", "laugh", "wave", "bow", "cheer", "dance"]:
		check(a.emote(cmd), label + " rejected " + cmd)
		var initial: Quaternion = b.get_bone_pose_rotation(b._ids.GloveR)
		var turn := 0.
		var t := 0.
		var n := 0
		while t < 8.:
			var dt := .021 if n % 2 else .046
			a._process(dt)
			t += dt
			n += 1
			turn = maxf(turn, initial.angle_to(b.get_bone_pose_rotation(b._ids.GloveR)))
			if b._swimmer:
				var joint: Transform3D = a.rig.global_transform * b.get_bone_global_pose(b._ids.Tail)
				var gap: float = b._swimmer._clearance(b.footing, joint, b.get_bone_pose_rotation(b._ids.Fluke), 0.)
				low = minf(low, gap)
				check(gap > -.003, label + " tail " + cmd + str(gap))
			for bone in contact:
				var segment: Transform3D = a.rig.global_transform * b.get_bone_global_pose(bone)
				var axis := segment.basis.transposed() * normal
				var gap := INF
				for vertex: Vector3 in contact[bone]:
					gap = minf(gap, axis.dot(vertex))
				gap += normal.dot(segment.origin)
				low = minf(low, gap)
				check(gap > -.003, label + " ground " + cmd + str(gap))
			if a.social.action == "":
				break
			check(not a.attire.relics.hand.visible or not a.attire.relics.hand.mesh, label + " weapon")
		check(turn > .16, label + " no pose " + cmd)
		check(a.social.action == ("sit" if cmd == "sit" else ""), label + " duration " + cmd)
	check(a.emote("bow"), label + " bow interruption")
	for i in 15:
		a._process(.033)
	check(a.social._settled, label + " stiff bow")
	check(a.emote("wave"), label + " interrupt bow")
	a._process(.033)
	check(not a.social._settled, label + " lingering bow")
	a.cancel_emote()
	check(a.emote("sit") and a.jump(story.jump, false) and a.social.action == "", label + " jump")
	check(not a.emote("wave"), label + " airborne")
	for i in 60:
		a._process(.033)
	for state: String in ["attack", "down", "manual_heading", "gathering"]:
		check(a.emote("cheer"), label + " before " + state)
		var previous = a.get(state)
		match state:
			"attack": a.attack = 1.
			"manual_heading": a.manual_heading = Vector3.RIGHT
			_: a.set(state, true)
		a._process(.033)
		check(a.social.action == "", label + " during " + state)
		a.set(state, previous)
		for i in 30:
			a._process(.033)
	a.set_mount(model)
	check(not a.emote("sit"), label + " mounted")
	a.free()
	count += 1
