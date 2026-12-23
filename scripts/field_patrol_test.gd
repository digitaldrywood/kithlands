extends SceneTree
## Matched patrols. Only the control always evaluates all joint transforms.

const Actor := preload("res://field_actor.gd")
const STEP := 1. / 60.
const KINDS := [
	"bat", "slime", "goblin", "wolf", "reef_mantis", "kiln_newt",
	"boss", "archivist", "lockjaw", "tollkeeper"
]
var camera := Camera3D.new()
var stage := SubViewport.new()
var failures := 0
var comparisons := 0
var poses := HashingContext.new()
var samples := 0
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		failures += 1
		if failures < 7:
			push_error(message)


func _run() -> void:
	stage.size = Vector2i(500, 360)
	stage.msaa_3d = Viewport.MSAA_4X
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	stage.add_child(camera)
	camera.current = true
	if out:
		DirAccess.make_dir_recursive_absolute(out)
		camera.fov = 16.
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	for kind in ["kiln_newt", "reef_mantis"]:
		for form in ["hunter", "hatchling", "guardian", "hatchling"]:
			_traces(kind, form)
	poses.start(HashingContext.HASH_SHA256)
	for kind in KINDS:
		await _route(kind)
	await _route("wolf", "", true)
	await _route("goblin", "", true)
	var args := OS.get_cmdline_user_args()
	if args.size() and args[0] != "--timing":
		var roads: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
		var forms := 0
		for region in roads.regions:
			for target in region.hunt.targets:
				await _route(target.kind, target.livery)
				forms += 1
		_check(forms == 8, "Expected eight regional forms")
	print("Wolf transforms ", samples, " SHA256 ", poses.finish().hex_encode())
	if args.has("--timing"):
		for moving in [false, true]:
			for deferred in [true, false]:
				_timing(moving, deferred)
	print("Patrol re-entry checks ", comparisons, " mesh comparisons, ", failures, " failures")
	quit(int(failures > 0))


func _timing(moving: bool, deferred: bool) -> void:
	var actor := Actor.new()
	stage.add_child(actor)
	actor.spawn({"id": "hunt", "kind": "wolf", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation.y = 0.
	actor.motion = .8 if moving else 0.
	var travel := Vector3.BACK * .025 if moving else Vector3.ZERO
	var times := PackedFloat64Array()
	for batch in 8:
		var start := Time.get_ticks_usec()
		for i in 3000:
			actor.position += travel
			actor.phase += STEP
			actor._creature.advance(actor, travel, STEP, 0., 0., deferred)
		if batch > 0:
			times.append((Time.get_ticks_usec() - start) / 3000.)
	times.sort()
	print("Moving ", moving, " deferred ", deferred, " median us ", times[3])
	actor.free()


func _traces(kind: String, form: String) -> void:
	var actor := Actor.new()
	stage.add_child(actor)
	actor.set_process(false)
	var data := {"id": "test", "kind": "slime", "model": kind, "variant": form, "hp": 16, "name": kind, "level": 1, "x": 0., "z": 0., "cast": ""}
	actor.spawn(data, true)
	var young := form == "hatchling"
	for selected in [false, true, false]:
		actor.update(data, selected, 1., null)
		actor._process(STEP)
		if kind == "kiln_newt":
			var coal := actor.rig.find_child("StolenCoal", true, false) as MeshInstance3D
			_check((coal != null) == young, "Unexpected coal on " + form)
			if coal:
				var faces := coal.mesh.get_faces()
				_check(faces.size() == 64 * 3, "Unexpected coal topology")
				for i in range(0, faces.size(), 3):
					_check(not (faces[i + 1] - faces[i]).cross(faces[i + 2] - faces[i]).is_zero_approx(), "Degenerate coal face")
				_check(coal.get_parent().name == &"Chin" and coal.get_active_material(0).emission_enabled, "Coal lost jaw attachment or fire")
		else:
			for side in ["L", "R"]:
				var claw := actor.rig.find_child("Hammer" + side, true, false) as MeshInstance3D
				var dyed := false
				for i in claw.mesh.get_surface_count():
					var surface := claw.get_active_material(i) as ShaderMaterial
					if surface and surface.get_shader_parameter("stained"):
						dyed = true
				_check(dyed == (young and side == "R"), form + " incorrect stain on " + side)
	actor.free()


func _route(kind: String, livery := "", braking := false) -> void:
	var actor := Actor.new()
	var reference := Actor.new()
	var data := {
		"id": "study", "kind": kind, "hp": 16, "name": kind,
		"level": 1, "x": 0., "z": 12., "cast": ""
	}
	if livery:
		data.livery = livery
		data.variant = "regional"
	for a in [actor, reference]:
		stage.add_child(a)
		a.spawn(data, true)
		if livery:
			var pieces: Array = a.rig.find_children("E" + livery + "_*", "MeshInstance3D", true, false)
			_check(not pieces.is_empty(), kind + " missing regional form " + livery)
			if kind == "slime":
				_check(not a.rig.find_child("Fronds", true, false).visible, "shoots through shell")
		a.set_process(false)
		a.shadow.basis = Basis(Vector3(1., .14, 0.), Vector3.UP, Vector3(0., -.09, 1.))
	var eligible := kind in ["bat", "slime", "goblin", "wolf", "reef_mantis", "kiln_newt"]
	camera.rotation.y = 0.
	var reentry := 20 if braking and kind == "goblin" else 30
	for frame in 146:
		if frame % 6 == 0:
			if not braking or frame < 18 or frame >= 42:
				data.x += -.19 if braking and frame >= 42 else .19
				data.z += .14 * sin(frame * .09)
			if frame == 132:
				data.hp = 0
			for a in [actor, reference]:
				a.update(data, frame == 66, 12., null)
		reference.badge.show()
		# Sweep the camera near a creature behind the eye. Its center is
		# outside, but the padded volume still intersects the near plane.
		if frame == reentry:
			camera.position = actor.position + Vector3.UP - Vector3.BACK
		if frame == reentry + 6:
			camera.position = Vector3.ZERO
		if frame == 78:
			actor.attack = 1.
			reference.attack = 1.
		if frame == 48:
			camera.rotation.y = PI
			if out:
				camera.position = Vector3(1.5, 2.7, .3)
				camera.look_at(actor.position + Vector3.UP * .93)
		if frame == 60:
			camera.position = Vector3.ZERO
			camera.rotation = Vector3.ZERO
		var delta: float = [1. / 30., 1. / 120., STEP][frame % 3] if braking else STEP
		var paw: Node3D = actor._creature._parts.ForeL if kind == "wolf" else null
		var before := paw.transform if paw else Transform3D.IDENTITY
		for a in [actor, reference]:
			a._process(delta)
		if paw:
			for part: Node3D in reference.rig.find_children("*", "MeshInstance3D", true, false):
				poses.update(var_to_bytes(part.global_transform))
				samples += 1
		if paw and actor._deferred_pose:
			_check(before.is_equal_approx(paw.transform), "Offscreen paw updated its mesh")
		_check(actor.position.is_equal_approx(reference.position), kind + " lost position")
		_check(actor.phase == reference.phase, kind + " lost clock")
		if frame in [reentry - 6, 125]:
			_check(actor._deferred_pose == eligible, kind + " incorrect defer")
		if frame in [reentry, 48, 49, 66, 78, 132, 140]:
			_check(not actor._deferred_pose, kind + " missed action")
			var parts := actor.rig.find_children("*", "MeshInstance3D", true, false)
			var targets := reference.rig.find_children("*", "MeshInstance3D", true, false)
			for i in parts.size():
				var a: Transform3D = parts[i].global_transform
				var b: Transform3D = targets[i].global_transform
				_check(a.is_equal_approx(b), "%s frame %d %s pose mismatch" % [kind, frame, parts[i].name])
				comparisons += 1
			if out and frame == 48 and eligible and not braking:
				await _proof(actor, reference)
	if livery:
		actor._coat("", kind)
		_check(actor.rig.find_children("E" + livery + "_*", "MeshInstance3D", true, false).is_empty(), "old form retained")
		if kind == "slime":
			_check(actor.rig.find_child("Fronds", true, false).visible, "missing shoots")
	actor.free()
	reference.free()


func _proof(actor: Actor, reference: Actor) -> void:
	for subject: Actor in [reference, actor]:
		actor.visible = subject == actor
		reference.visible = subject == reference
		subject.badge.hide()
		await RenderingServer.frame_post_draw
		var image := stage.get_texture().get_image()
		var label := "full" if subject == reference else "return"
		var path := out.path_join("%s-%s.png" % [subject.kind, label])
		_check(image.save_png(path) == OK, path)
	actor.show()
	reference.show()
