extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_labor_test.gd"
## For a native rig review, drop --headless and pass -- /absolute/proof/prefix

const ACTOR := preload("res://field_actor.gd")
const RACES := ["alden", "brin", "kest", "rook", "fenn", "mira", "oren", "sol", "vara"]
const LABOR := preload("res://field_labor.gd")
const WORK := [
	"forge",
	"mine",
	"plant",
	"water",
	"pumpkin",
	"sunroot",
	"flax",
	"sage",
	"blossom",
	"fish",
	"cook",
	"alchemy",
	"herbs",
	"apple",
	"apiary",
	"wheat",
	"grind",
	"bake",
	"redcap",
	"weave",
	"stitch",
	"leather",
	"inscribe"
]
var failed := 0
var checks := 0
var all: Array[Node3D] = []
var proof := ""
var movements := {}


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, actor: Node3D, kind: String, reason: String) -> void:
	checks += 1
	if not ok:
		failed += 1
		push_error("%s %s: %s" % [actor.kind + "/" + actor.bones.career, kind, reason])


func _scene() -> void:
	var sun := DirectionalLight3D.new()
	sun.rotation_degrees = Vector3(-46, 32, 0)
	sun.light_energy = 1.4
	sun.shadow_enabled = true
	root.add_child(sun)
	var fill := DirectionalLight3D.new()
	fill.rotation_degrees = Vector3(-23, 162, 0)
	fill.light_energy = .68
	root.add_child(fill)
	var floor_mesh := MeshInstance3D.new()
	var plane := PlaneMesh.new()
	plane.size = Vector2(34, 34)
	var stone := StandardMaterial3D.new()
	stone.albedo_color = Color("627674")
	plane.material = stone
	floor_mesh.mesh = plane
	root.add_child(floor_mesh)
	var cam := Camera3D.new()
	root.add_child(cam)
	cam.projection = Camera3D.PROJECTION_ORTHOGONAL
	cam.size = 8.4
	cam.position = Vector3(0, 8.9, 13)
	cam.look_at(Vector3(0, .84, .52))


func _run() -> void:
	if OS.get_cmdline_user_args().size():
		proof = OS.get_cmdline_user_args()[0]
		_scene()
	for i in RACES.size():
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.spawn(
			{
				"id": str(i),
				"hero_id": RACES[i],
				"x": 3.91 * (i % 3 - 1),
				"z": 4.31 * (floori(i / 3.) - 1)
			},
			false
		)
		actor.set_process(false)
		actor.ring.hide()
		actor.rotation.y = -.89
		all.append(actor)
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(
			get_script().resource_path.get_base_dir().get_base_dir().path_join("shared/field_roster.json")
		)
	)
	var heroes := {}
	var careers := {}
	for hero in roster:
		hero.starter_armor = hero.get("starter_armor", hero.armor_type)
		heroes[hero.id] = hero
		careers[hero.trait] = hero
	for index in 3:
		for actor in all:
			var career: Dictionary = careers[heroes[RACES[int(actor.actor_id)]].paths[index]]
			actor.attire.refresh([], career.role, career.title, career)
			actor.bones.career = actor.attire._title
			actor.bones.robed = actor.attire._armor == "Cloth"
			_check(actor.bones.job.career == career.title, actor, "work", "lost career")
		await _review(index)
		await _review_haul()
		await _review_extract()
		await _review_plants()
	var separation := INF
	for kind in WORK:
		var poses: Dictionary = movements[kind]
		_check(poses.size() == 9, all[0], kind, "missing career")
		for a in poses:
			for b in poses:
				if a >= b:
					continue
				var delta := 0.
				for i in poses[a].size():
					delta = maxf(delta, poses[a][i].distance_to(poses[b][i]))
				separation = minf(separation, delta)
				_check(delta > .034, all[0], kind, a + " and " + b + " too similar")
	print("Closest peak elbow separation (rig mm): ", separation * 1000.)
	print("Labor rig checks: ", checks, " failures: ", failed)
	quit(int(failed != 0))


func _review_plants() -> void:
	var roles := {"mira": "listen", "oren": "reap", "kest": "trace"}
	for actor in all:
		if not roles.has(actor.kind):
			continue
		var kind: String = roles[actor.kind]
		var job = actor.bones.job
		var focus := actor.to_global(Vector3(0., .35, .69))
		job.begin(kind, focus)
		if kind != "trace":
			_check(job.plant_clearance(actor.position, actor.basis.x, 1.) == 0., actor, kind, "side view lifted")
			_check(job.plant_clearance(actor.position, -actor.basis.z, 1.) == 1., actor, kind, "rear view blocked")
		for frame in 44:
			job.advance(1. / 30., true, false, false)
			actor.bones.animate(1. / 30., 0., 0., true, actor.attire.casting, false)
			await process_frame
			var hand: Vector3 = job._ik.left.to_global(job._ik.LEFT)
			if frame == 13:
				_check(hand.distance_to(focus) < .17, actor, kind, "missed plant " + str(hand.distance_to(focus)))
				_check(job._tool.visible == (kind == "reap"), actor, kind, "wrong cutter")
			if frame == 25 and kind == "trace":
				_check(actor.rig.to_local(hand).x < -.11, actor, kind, "fronds not brushed aside")
			if frame == 40:
				_check(job._sprig.visible == (kind != "trace"), actor, kind, "wrong specimen")
				if kind == "listen":
					_check(actor.rig.to_local(hand).y > 1.41, actor, kind, "flower held too low")
		job.advance(.32, false, false, true)
		_check(not job._tool.visible and not job._sprig.visible, actor, kind, "gear visible after cancellation")


func _review_extract() -> void:
	var miners := {}
	for actor in all:
		if actor.kind not in ["rook", "brin", "sol", "vara"]:
			continue
		var focus := actor.to_global(Vector3(0, .76, 1.08))
		actor.bones.job.begin("extract", focus)
		miners[actor] = {"focus": focus, "gap": INF, "peak": -INF}
	_check(miners.size() == 4, all[0], "extract", "missing miner")
	var dt := 1. / 30.
	for frame in 45:
		for actor in miners:
			actor.bones.job.advance(dt, true, false, false)
			actor.bones.animate(dt, 0., 0., true, actor.attire.casting, false)
		await process_frame
		for actor in miners:
			var job = actor.bones.job
			_check(job._stand.mesh == null, actor, "extract", "duplicate ore")
			if frame < 5:
				continue
			var tool: MeshInstance3D = job._tool
			var support: Vector3 = job._ik.left.to_global(job._ik.LEFT)
			var grip := tool.to_global(Vector3(0, 0, -.117))
			_check(tool.visible and tool.position.is_equal_approx(job._ik.RIGHT), actor, "extract", "right grip")
			_check(support.distance_to(grip) < .005, actor, "extract", "released shaft at frame " + str(frame))
			var tip := tool.to_global(Vector3(0, -.14, .59))
			if job._stroke > .99:
				_check(job._marks.is_visible_in_tree(), actor, "extract", "missing impact")
				_check(tip.distance_to(job.focus) < .15, actor, "extract", "impact off target")
			var sample: Dictionary = miners[actor]
			sample.gap = minf(sample.gap, tip.distance_to(sample.focus))
			sample.peak = maxf(sample.peak, tip.y - sample.focus.y)
	for actor in miners:
		var job = actor.bones.job
		var sample: Dictionary = miners[actor]
		_check(sample.peak > .35, actor, "extract", "weak swing " + str(sample.peak))
		_check(sample.gap < .15, actor, "extract", "missed ore by " + str(sample.gap))
		job.advance(.32, false, false, true)
		_check(not job._tool.visible and not job._marks.is_visible_in_tree(), actor, "extract", "visible after cancellation")


func _review_haul() -> void:
	var samples := {}
	for actor in all:
		var knot: Vector3 = actor.to_global(Vector3(0, .25, 2.4))
		actor.channel("rack", {"work_spot": knot, "haul_pose": {"pull": 0., "knot": knot}}, false)
		samples[actor] = []
	for frame in 31:
		var progress := frame / 30.
		for actor in all:
			var job = actor.bones.job
			job.haul_pose.pull = progress
			job.haul_pose.knot = actor.to_global(Vector3(.1, .25 + .75 * progress, 2.4 - .6 * progress))
			var dt := 0. if frame == 0 else .05
			job.advance(dt, true, false, false)
			if job.weight > 0.:
				_check(job.focus == job.haul_pose.knot and job._stroke == progress, actor, "haul", "lagged behind the knot")
			actor.bones.animate(dt, 0., 0., true, actor.attire.casting, false)
		await process_frame
		if frame < 4:
			continue
		for actor in all:
			var job = actor.bones.job
			var left: Vector3 = job._ik.left.to_global(job._ik.LEFT)
			var right: Vector3 = job._ik.right.to_global(job._ik.RIGHT)
			var points: Array[Vector3] = [job.focus, left, right]
			var pose := Vector3(actor.rig.to_local(left).z, actor.rig.to_local(right).z, job.spine.x)
			samples[actor].append(pose)
			_check(job.weight >= .99, actor, "haul", "lost the pull")
			_check(job._haul_lines.size() == 2, actor, "haul", "missing strands")
			for i in mini(2, job._haul_lines.size()):
				var line: MeshInstance3D = job._haul_lines[i]
				_check(line.visible and line.top_level, actor, "haul", "hidden or inherited strand")
				var rope := line.mesh as CylinderMesh
				_check(
					rope != null and is_equal_approx(rope.height, 1.),
					actor, "haul", "unexpected rope mesh"
				)
				var start := line.to_global(Vector3.DOWN * .5)
				var end := line.to_global(Vector3.UP * .5)
				_check(
					start.distance_to(points[i]) < .003 and end.distance_to(points[i + 1]) < .003,
					actor, "haul", "detached strand %d at frame %d" % [i, frame]
				)
	for actor in all:
		var job = actor.bones.job
		var reach: Vector3 = samples[actor][0]
		var draw := Vector3.ZERO
		for pose: Vector3 in samples[actor]:
			reach = reach.max(pose)
			draw = draw.max(reach - pose)
		_check(minf(draw.x, draw.y) > .12, actor, "haul", "weak hand draw " + str(draw))
		_check(draw.z > .12, actor, "haul", "rigid back " + str(draw))
		actor.channel("", {}, false)
		job.advance(.32, false, false, true)
		for line in job._haul_lines:
			_check(not line.visible, actor, "haul", "rope visible after cancellation")


func _review(index: int) -> void:
	for kind in WORK:
		for actor in all:
			var job = actor.bones.job
			movements.get_or_add(kind, {}).get_or_add(job.career, [])
			job.begin(kind, actor.to_global(Vector3(0, 0, 1.2 if kind == "water" else 3.)), 1.5, true)
			_check(not job.advance(.12, false, true, false), actor, kind, "covered action")
		for i in 22:
			for actor in all:
				actor.bones.job.advance(.05, false, false, false)
				actor.bones.animate(.05, 0., 0., true, actor.attire.casting, false)
				actor.attire.relics.animate(.05, 0., 0., 0., true, actor.bones.flourish)
			await process_frame
			if i in [4, 10, 19]:
				for a in all:
					var job = a.bones.job
					var samples: Array = movements[kind][job.career]
					if samples.size() < 6:
						for wrist in [job._ik.left, job._ik.right]:
							samples.append(a.rig.to_local(wrist.global_position))
			if proof != "" and ((i == 4 and kind == "forge") or (i == 19 and kind == "herbs")):
				await RenderingServer.frame_post_draw
				root.get_texture().get_image().save_png(
					proof + "-" + str(index) + "-" + kind + "-lift.png"
				)
			if i >= 4 and kind in ["mine", "plant"]:
				for actor in all:
					var work = actor.bones.job
					var support := work._ik.left.to_global(work._ik.LEFT) as Vector3
					var mark := work._tool.to_global(Vector3(0, 0, -.117)) as Vector3
					_check(
						support.distance_to(mark) < .005,
						actor,
						kind,
						"released the shaft at frame " + str(i)
					)
			if i == 17 and kind in LABOR.HARVEST:
				for actor in all:
					var work = actor.bones.job
					var held: Vector3 = actor.rig.to_local(work._sprig.global_position)
					_check(held.y > 1.0, actor, kind, "sample not lifted")
			if i == (7 if kind == "forge" else 10):
				for actor in all:
					_contact(actor, kind)
				if proof != "":
					await RenderingServer.frame_post_draw
					root.get_texture().get_image().save_png(
						proof + "-" + str(index) + "-" + kind + ".png"
					)
		for actor in all:
			var job = actor.bones.job
			if kind == "water":
				job.begin(kind, job.focus, .96, false)
				job.advance(.55, false, false, false)
				actor.bones.animate(.05, 0., 0., true, actor.attire.casting, false)
				await process_frame
				_check(job._pour.visible, actor, kind, "second pour")
				job.advance(.016, false, false, true)
				actor.bones.animate(.016, 0., 0., true, actor.attire.casting, false)
				await process_frame
				_check(not job._pour.visible, actor, kind, "still pouring")
			job.advance(.32, false, false, true)
			_check(
				not job._stand.visible and not job._tool.visible and job.weight == 0.,
				actor,
				kind,
				"cancelled"
			)


func _contact(actor: Node3D, kind: String) -> void:
	var job = actor.bones.job
	var rig: Node3D = actor.rig
	var tool: MeshInstance3D = job._tool
	var kit: MeshInstance3D = job._stand
	var grip := tool.position
	if kind in LABOR.HARVEST:
		var hand: Node3D = job._ik.left
		var reach := rig.to_local(hand.to_global(job._ik.LEFT))
		if kind in ["apiary", "wheat"]:
			_check(reach.y > .62 and reach.y < .9, actor, kind, "missed the hive")
		else:
			_check(reach.y < .36, actor, kind, "plant out of reach")
		_check(
			job._sprig.visible and job._sprig.position == job._ik.LEFT, actor, kind, "lost sprig"
		)
		return
	_check(tool.visible and grip.is_equal_approx(job._ik.RIGHT), actor, kind, "right grip")
	if kind == "water":
		var support: Vector3 = job._ik.left.to_global(job._ik.LEFT)
		var gap := support.distance_to(tool.to_global(job.WATER.GRIP))
		_check(gap < .005, actor, kind, "bail gap " + str(gap))
		var stream = job._pour
		_check(stream.visible and stream.multimesh.visible_instance_count > 0, actor, kind, "dry")
		for i in stream.emitted:
			var start: Vector3 = stream.origins[i]
			var height: float = start.y - job.focus.y - .02
			var end: Vector3 = start + stream.speeds[i] * sqrt(maxf(0., height / 4.905))
			end.y -= height + .02
			_check(height > 0. and end.distance_to(job.focus) < .45, actor, kind, "missed bed")
		return
	if kind in ["grind", "bake"]:
		var hand := rig.to_local(tool.global_position)
		_check(hand.y > .78 and hand.y < 1.65, actor, kind, "missed work surface")
		_check(not kit.visible, actor, kind, "duplicate workstation")
		return
	if kind == "fish":
		var tip := tool.to_global(Vector3(0, -.27, 1.53))
		var line: MeshInstance3D = job._line
		_check(
			line.to_global(Vector3.DOWN * .5).distance_to(tip) < .002, actor, kind, "line detached"
		)
		_check(
			line.to_global(Vector3.UP * .5).distance_to(job._bob.global_position) < .002,
			actor,
			kind,
			"float detached"
		)
		return
	if kind in ["forge", "cook", "alchemy", "leather", "weave", "stitch", "inscribe"]:
		_check(
			job._marks.visible and job._marks.mesh.get_surface_count() == 1,
			actor,
			kind,
			"missing material feedback"
		)
	if kind != "plant":
		_check(kit.visible and absf(kit.position.y) < .01, actor, kind, "unrooted station")
	var tip := Vector3(0, 0, -.268)
	var target := Vector3.ZERO
	match kind:
		"mine":
			tip = Vector3(0, -.14, .59)
			target = Vector3(0, .184, 0)
		"forge":
			tip = Vector3(0, -.117, .39)
			target = Vector3(0, .754, 0)
		"plant":
			tip = Vector3(0, -.13, .656)
			target = Vector3(0, .046, .933)
			_check(
				rig.to_local(tool.to_global(tip)).distance_to(target) < .046,
				actor,
				kind,
				"soil contact"
			)
			return
		"cook", "alchemy":
			tip = Vector3(0, 0, -.35)
			var contact := kit.to_local(tool.to_global(tip))
			_check(
				contact.y < .876 and Vector2(contact.x, contact.z).length() < .192,
				actor,
				kind,
				"missed pot"
			)
			return
		_:
			var work := kit.to_local(tool.to_global(tip))
			_check(
				work.y >= .797 and Vector2(work.x, work.z).length() < .237,
				actor,
				kind,
				"missed workpiece"
			)
			return
	_check(
		kit.to_local(tool.to_global(tip)).distance_to(target) < .023, actor, kind, "strike missed"
	)
