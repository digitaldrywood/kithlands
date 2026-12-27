extends SceneTree
## Step real tweens deterministically through contact, motion and dismissal.
var failures := 0
const Feedback := preload("res://feedback.gd")


class ShotFeedback:
	extends Feedback
	var draws := 0

	func play_effect(id: String, _at := Vector2.INF, _trim := 0., _pitch := 0., _independent := false, _warning := false) -> void:
		if id == "bow":
			draws += 1


class Mark:
	extends Node3D
	var anchor_height := 2.


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, message: String) -> void:
	if not ok:
		failures += 1
		push_error(message)


func _resume_sigil() -> void:
	const Wave := preload("res://rupture.gd")
	var view := SubViewport.new()
	root.add_child(view)
	var feedback := Feedback.new()
	view.add_child(feedback)
	var sky := Environment.new()
	var pilot := {"hp": 3100, "radius": 2.5, "remaining": 2.3, "windup_cue": "keel"}
	feedback._warm_resume_sigil(sky, {"pilot": pilot}, true)
	check(feedback.get_child_count() == 0, "No warmup during play")
	view.disable_3d = true
	feedback._warm_resume_sigil(sky, {"pilot": pilot}, false)
	for change in [{"hp": 0}, {"radius": 0.}, {"remaining": 0.}, {"windup_cue": "dive"}]:
		feedback._warm_resume_sigil(sky, {"pilot": pilot.merged(change, true)}, true)
	check(feedback.get_child_count() == 0, "No active sigil on arrival")
	for cue in Wave.SIGILS:
		pilot.windup_cue = cue
		feedback._warm_resume_sigil(sky, {"pilot": pilot, "second": pilot}, true)
		check(feedback.get_child_count() == 1, "One private stage for simultaneous sigils")
		var stage := feedback.get_child(0) as SubViewport
		check(stage.own_world_3d and stage.render_target_update_mode == SubViewport.UPDATE_ONCE, "Isolated single draw")
		check(stage.get_camera_3d().environment == sky, "Use arriving fog mode")
		var samples := stage.find_children("*", "MeshInstance3D", false, false)
		check(samples.size() == 1 and samples[0].mesh == Wave.rubble(), "Only the active release mesh")
		var paint: ShaderMaterial = samples[0].material_override
		check(paint.shader == Wave.RECKONING and paint.get_shader_parameter("sigil") == Wave.SIGILS[cue], "Matching release shader")
		RenderingServer.force_draw(false)
		await process_frame
		check(feedback.get_child_count() == 0, "Resume stage survived the first draw")
	check(feedback._warmed_fog_modes.is_empty() and not feedback._trail_mesh, "Resume warmed unrelated combat resources")
	view.free()


func _run() -> void:
	await _resume_sigil()
	var feedback := Feedback.new()
	for mode in [Environment.FOG_MODE_EXPONENTIAL, Environment.FOG_MODE_DEPTH]:
		check(feedback._missing_effects(mode, false, false) == Feedback.COMMON_EFFECTS, "Starter effects")
		check(feedback._missing_effects(mode, false, false) == 0, "Repeated region warmup")
		check(feedback._missing_effects(mode, true, false) == Feedback.REEF_EFFECTS, "Reef after inland arrival")
		var coast := {"a": {"kind": "slime", "model": "reef_mantis"}, "b": {"kind": "bat"}}
		check(feedback._missing_effects(mode, true, false, false, coast) == (Feedback.SURGE_EFFECTS | Feedback.ACID_EFFECTS | Feedback.POUNCE_EFFECTS), "Reef and ordinary attacks")
		check(feedback._missing_effects(mode, true, false, false, coast) == 0, "Repeating creature preparation")
		var ash := {"c": {"kind": "wolf", "model": "kiln_newt"}}
		check(feedback._missing_effects(mode, false, false, false, ash) == (Feedback.VENT_EFFECTS | Feedback.ROCK_EFFECTS), "Newt after reef")
		check(feedback._missing_effects(mode, true, true) == Feedback.BOSS_EFFECTS, "Reef contract effects")
		check(feedback._missing_effects(mode, false, true) == 0, "Leaving reef forgot boss programs")
		check(feedback._missing_effects(mode, true, false) == 0, "Second reef visit repeated warmup")
		check(feedback._missing_effects(mode, false, false, true) == Feedback.SNOW_EFFECTS, "First snow")
		check(feedback._missing_effects(mode, false, true, true) == 0, "Repeated snow")
	var patrols := [
		{"id": "origin_alden_1", "kind": "bat"},
		{"id": "origin_alden_3", "kind": "slime"},
		{"id": "origin_rook_7", "kind": "goblin", "model": "kiln_newt"},
	]
	var home := feedback._arrival_effects("alden", patrols)
	check(home == (Feedback.POUNCE_EFFECTS | Feedback.ACID_EFFECTS), "Unrelated enemies at arrival")
	check(feedback._missing_effects(98, false, false, false, {}, home) == (Feedback.COMMON_EFFECTS | home), "Distant patrols")
	check(feedback._missing_effects(98, false, false, false, {"bat": patrols[0]}) == 0, "First encounter compiled late")
	var kiln := feedback._arrival_effects("rook", patrols)
	check(kiln == (Feedback.ROCK_EFFECTS | Feedback.VENT_EFFECTS | Feedback.SURGE_EFFECTS), "Ashfall patrols")
	var advanced := feedback._missing_effects(99, true, true)
	check(advanced == Feedback.COMMON_EFFECTS | Feedback.REEF_EFFECTS | Feedback.BOSS_EFFECTS | Feedback.ENCOUNTER_EFFECTS, "Resuming contract")
	feedback._prepare_trail()
	var stage := SubViewport.new()
	feedback._warm_light_variants(stage, false)
	var lamp_ready := false
	var support_ready := false
	var dismount_ready := false
	for part in stage.get_children():
		if part is MeshInstance3D and part.layers == 2 and part.material_override:
			dismount_ready = dismount_ready or part.material_override.shader == preload("res://field_mount.gd").release_shader()
			support_ready = support_ready or part.material_override.shader == preload("res://support_bloom.gdshader")
		if part is MultiMeshInstance3D and part.layers == 2 and part.multimesh.instance_count > 0:
			lamp_ready = lamp_ready or part.multimesh.mesh.material.shader == preload("res://amber_lamp.gdshader")
	check(lamp_ready, "Kiln lamp missing from unlit instance warmup")
	check(dismount_ready, "Dismount needs a pass outside lamp range")
	check(support_ready, "Guard and healing need a pass outside lamp range")
	stage.free()
	stage = SubViewport.new()
	root.add_child(stage)
	feedback._warm_light_variants(stage, true)
	var bubbles := false
	var particles := false
	for part in stage.get_children():
		if part is MultiMeshInstance3D and part.multimesh.visible_instance_count != 0:
			if part.layers == 2 and part.multimesh.use_custom_data and part.material_override:
				bubbles = part.material_override.shader == preload("res://field_trail.gdshader")
			if part.layers == 1 and part.multimesh.mesh.material:
				particles = part.multimesh.mesh.material.shader == preload("res://field_motes.gdshader")
	check(bubbles and particles, "Reef needs unlit footprints and lamp-overlapping motes")
	stage.free()
	var rig := Node3D.new()
	var plain := StandardMaterial3D.new()
	plain.emission_enabled = true
	var dyed := plain.duplicate() as StandardMaterial3D
	dyed.vertex_color_use_as_albedo = true
	var mail := StandardMaterial3D.new()
	mail.vertex_color_use_as_albedo = true
	preload("res://field_finish.gd").detail(mail, "ringmail")
	for material in [plain, dyed, mail, mail]:
		var piece := MeshInstance3D.new()
		piece.mesh = BoxMesh.new()
		piece.material_override = material
		rig.add_child(piece)
	var room := SubViewport.new()
	feedback._warm_party(room, {"0": {"hostile": false, "rig": rig}})
	var masks := {}
	for piece in room.get_children():
		var material: Material = piece.material_override
		masks[material] = masks.get(material, 0) | piece.layers
	check(masks.get(plain) == 3 and masks.get(dyed) == 3 and masks.get(mail) == 3, "Missing lit and unlit equipment variants")
	check(room.get_child_count() == 6, "Repeated equipment shader preparation")
	room.free()
	rig.free()
	feedback.free()
	for delta in [Vector3.UP, Vector3.DOWN, Vector3.ZERO, Vector3(.01, 3., .01), Vector3(3., -2., 1.)]:
		for step in 21:
			var t := step / 20.
			var pose := Feedback.VOLLEY.flight(delta, .26, t)
			var tip := pose * (Vector3.LEFT * Feedback.VOLLEY.LENGTH)
			var arc: Vector3 = delta * t + Vector3.UP * 4. * .26 * t * (1. - t)
			check(pose.is_finite() and is_equal_approx(pose.basis.determinant(), 1.), "Invalid shaft basis")
			check(tip.distance_to(arc) < .0001, "Shaft left flight path")
	for rate in [30, 60, 120]:
		_tide_release(rate)
	var shots := {"Springkeeper": "spring", "Field Alchemist": "distillate", "Fen Druid": "leaf", "Oathkeeper": "sun"}
	for career in shots:
		check(Feedback.school_shot("leaf", career) == shots[career], "Wrong school for " + career)
		check(Feedback.school_shot("ember", career) == "ember", "Replaced fire for " + career)
	for kind in ["arrow", "stone", "thief", "mend", "tide", "spring", "distillate", "leaf", "sun"]:
		for quiet in [true, false]:
			for mode in ["move", "warp", "disappear"]:
				_case(kind, quiet, mode)
	for quiet in [true, false]:
		for mode in ["move", "warp", "replace", "return", "close"]:
			_chain(quiet, mode)
		for mode in ["move", "warp", "replace"]:
			_cinders(quiet, mode)
		for mode in ["move", "warp", "close", "disappear"]:
			_siphon(quiet, mode)
	await process_frame
	print("Flight failures ", failures)
	quit(int(failures > 0))


func _tide_release(rate: int) -> void:
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.set_process(false)
	var info := {"id": "cf_boss", "kind": "archivist", "x": 2., "z": -1., "hp": 100}
	actor.spawn(info, true)
	var target := Mark.new()
	root.add_child(target)
	target.position = actor.position + Vector3.BACK * 5.
	var iris: Node3D = actor.rig.find_child("Iris", true, false)
	var tip := Vector3(0., 0., .24)
	var rest := iris.to_global(tip)
	var label := "Tide %d Hz" % rate
	var releases: Array[Vector3] = []
	actor.spell_release.connect(func(at: Vector3, _color: Color): releases.append(at))
	var dt := 1. / rate
	actor.gesture("hit", "tide")
	actor.spell_recipient = target
	for tick in rate:
		var pending := releases.is_empty()
		target.position.x += dt
		actor._process(dt)
		if pending and not releases.is_empty():
			var point := iris.to_global(tip)
			check(point.distance_to(rest) > .01, "Static iris " + label)
			check(releases[0].distance_to(point) < .0001, "Detached release " + label)
			check(is_equal_approx(actor.attack, actor.THROW_PEAK), "Missed release pose " + label)
			var expected := (1. - actor.THROW_PEAK) / actor.ENEMY_ATTACK_RATE
			check(absf((tick + 1) * dt - expected) <= dt, "Release timing " + label)
	check(releases.size() == 1 and actor.spell_recipient == null, "Expected one release " + label)
	releases.clear()
	actor.gesture("hit", "tide")
	actor.spell_recipient = target
	actor._process(dt)
	info.hp = 0
	actor.update(info, false, 5., null)
	for tick in rate:
		actor._process(dt)
	check(releases == [Vector3.INF] and actor.spell_recipient == null, "Uncancelled release " + label)
	target.free()
	actor.free()


func _siphon(quiet: bool, mode: String) -> void:
	var feedback := Feedback.new()
	root.add_child(feedback)
	var caster := Mark.new()
	var victim := Mark.new()
	feedback.add_child(caster)
	feedback.add_child(victim)
	caster.position.x = 0. if mode == "close" else 2.
	var strike := {"actor": "0", "target": "wolf", "kind": "slash", "amount": 16}
	var heal := {"actor": "0", "target": "0", "kind": "mend", "amount": -4, "passive": true, "drained_from": "wolf"}
	var other := {"actor": "1", "target": "1", "kind": "mend", "amount": -1}
	var actors := {"0": caster, "wolf": victim}
	var ordered := Feedback.flights([strike, other, heal], actors)
	check(ordered.size() == 2 and ordered[0].get("siphon") == heal and ordered[1] == other, "misordered drain")
	check(not strike.has("siphon") and Feedback.flights([strike, heal], {}).size() == 2, "lost detached heal")
	var contacts := []
	feedback.siphon(victim, caster, func(): contacts.append(true), quiet)
	if mode == "close":
		check(contacts.size() == 1 and feedback.get_child_count() == 2, "overlapping drain")
	else:
		var stream: MeshInstance3D = feedback.get_child(-1)
		var motion: Tween = get_processed_tweens().back()
		motion.pause()
		var paint := stream.material_override as ShaderMaterial
		check(paint.get_shader_parameter("siphon") and paint.get_shader_parameter("quiet") == quiet, "drain style")
		motion.custom_step(.05)
		check(contacts.is_empty(), "early drain")
		if mode == "disappear":
			caster.free()
		else:
			caster.position.z = 4. if mode == "warp" else .25
		motion.custom_step(.26)
		check(contacts.size() == (1 if mode == "move" else 0), "drain arrival " + mode)
		if mode == "move":
			check(is_equal_approx(paint.get_shader_parameter("travel").z, .25), "drain missed caster")
		motion.custom_step(.5)
		check(stream.is_queued_for_deletion(), "lingering drain")
	feedback.free()


func _cinders(quiet: bool, mode: String) -> void:
	var feedback := Feedback.new()
	root.add_child(feedback)
	var bodies := {"a": Mark.new(), "b": Mark.new(), "c": Mark.new()}
	for body in bodies.values():
		feedback.add_child(body)
	bodies.a.position = Vector3.RIGHT * 5.
	bodies.b.position = Vector3(5., 0., 3.)
	bodies.c.position = Vector3(5., 0., -3.)
	var events := [
		{"actor": "1", "target": "a", "kind": "spark", "projectile": "ember"},
		{"actor": "1", "target": "b", "kind": "link", "projectile": "ember", "bounce_from": "a"},
		{"actor": "2", "target": "c", "projectile": "leaf"},
		{"actor": "1", "target": "c", "kind": "link", "projectile": "ember", "bounce_from": "a"},
	]
	var shots := Feedback.flights(events, bodies)
	check(shots.size() == 2 and shots[0].branches.size() == 2 and not events[0].has("branches"), "ember grouping")
	var hits := []
	var contact := func(hit: Dictionary, _body: Node3D): hits.append(hit.target)
	feedback.linked_shot(Vector3.UP, shots[0], bodies.a, bodies, contact, quiet)
	var primary: Tween = get_processed_tweens().back()
	primary.pause()
	primary.custom_step(.06)
	var fire: ShaderMaterial = feedback.get_child(-1).material_override
	check(fire.get_shader_parameter("shape") == 7 and fire.get_shader_parameter("quiet") == quiet, "wrong primary flame")
	check(hits.is_empty(), "early cinders")
	bodies.a.position.z += .25
	primary.custom_step(.21)
	check(hits == ["a"], "lost first impact")
	var arcs := get_processed_tweens().slice(-2)
	for index in 2:
		var stream: MeshInstance3D = feedback.get_child(index - 2)
		check(stream.position.is_equal_approx(bodies.a.position + Vector3.UP * 1.1), "wrong cinder start")
		check(stream.material_override.get_shader_parameter("shape") == 0, "full flame on a split")
		check((stream.material_override.get_shader_parameter("cinder") == true) != quiet, "cinder motion setting")
	if mode == "replace":
		bodies.b = Mark.new()
		feedback.add_child(bodies.b)
	bodies.b.position.x += 4. if mode == "warp" else .4
	for arc: Tween in arcs:
		arc.pause()
		arc.custom_step(.5)
	check(hits == (["a", "b", "c"] if mode == "move" else ["a", "c"]), "wrong cinder recipients")
	feedback.free()


func _chain(quiet: bool, mode: String) -> void:
	var feedback := ShotFeedback.new()
	root.add_child(feedback)
	feedback.listener = AudioListener3D.new()
	feedback.add_child(feedback.listener)
	var bodies := {"a": Mark.new(), "b": Mark.new(), "c": Mark.new()}
	for id in bodies:
		feedback.add_child(bodies[id])
	bodies.a.position = Vector3.RIGHT * 5.
	bodies.b.position = Vector3(5., 0., 3.)
	bodies.c.position = Vector3(2., 0., 3.)
	var end := "a" if mode == "return" else "c"
	var events := [
		{"actor": "1", "target": "a", "projectile": "arrow"},
		{"actor": "2", "target": "c", "projectile": "leaf"},
		{"actor": "1", "target": "b", "projectile": "arrow", "bounce_from": "a"},
		{"actor": "1", "target": end, "projectile": "arrow", "bounce_from": "b"},
	]
	var shots := Feedback.flights(events, bodies)
	check(shots.size() == 2 and shots[1] == events[1] and not events[0].has("branches"), "shot grouping")
	var hits := []
	var contact := func(hit: Dictionary, _body: Node3D): hits.append(hit.target)
	var start: Vector3 = bodies.a.position + Vector3.UP * 1.1 if mode == "close" else Vector3.UP
	feedback.linked_shot(start, shots[0], bodies.a, bodies, contact, quiet)
	if mode == "close":
		check(hits == ["a"] and feedback.get_child_count() == 5, "point-blank shot should only launch the bounce")
	for id in ["b", end] if mode == "close" else ["a", "b", end]:
		var stream: MeshInstance3D = feedback.get_child(-1)
		check(stream.position.is_equal_approx(start), "wrong release point " + id)
		var motion: Tween = get_processed_tweens().back()
		motion.pause()
		var paint := stream.material_override as ShaderMaterial
		var tracer := not quiet and not hits.is_empty()
		check((paint.get_shader_parameter("ricochet") == true) == tracer, "wrong trail " + id)
		var before := hits.size()
		motion.custom_step(.04)
		check(before == hits.size(), "early impact")
		var shaft := stream.get_child(0) as MeshInstance3D
		check(shaft.is_visible_in_tree(), "missing shaft in flight " + id)
		if mode == "replace":
			bodies.b = Mark.new()
			feedback.add_child(bodies.b)
		bodies[id].position.z += 10. if mode == "warp" else .3
		if tracer:
			motion.custom_step(.29)
			var age: float = paint.get_shader_parameter("age")
			check(hits.size() == before + 1 and not shaft.visible, "delayed ricochet impact " + id)
			check(age > .74 and age < 1. and not stream.is_queued_for_deletion(), "lost ricochet trail " + id)
		motion.custom_step(.6)
		check(stream.is_queued_for_deletion(), "lingering shot " + id)
		if mode in ["warp", "replace"]:
			check(hits.size() == (0 if mode == "warp" else 1) and feedback.get_child_count() <= 6, "retired chain continued")
			break
		check(hits.size() == before + 1 and hits.back() == id, "out of order " + id)
		start = bodies[id].position + Vector3.UP * 1.1
		var tip := shaft.to_global(Vector3.LEFT * Feedback.VOLLEY.LENGTH)
		check(not shaft.visible and tip.distance_to(start) < .0001, "missed bounce " + id)
	check(feedback.draws == 1, "expected one bow release per chain")
	feedback.free()


func _case(kind: String, quiet: bool, mode: String) -> void:
	var feedback := Feedback.new()
	root.add_child(feedback)
	var actor := Node3D.new()
	root.add_child(actor)
	actor.position = Vector3.RIGHT * 6.
	var contacts := []
	var arrival := func(): contacts.append(actor.position)
	var healing := kind == "mend"
	var origin := Vector3.UP
	var label := "%s quiet=%s %s" % [kind, quiet, mode]
	var held: MeshInstance3D
	var released := Basis.IDENTITY
	if kind == "thief":
		var hand := Node3D.new()
		feedback.add_child(hand)
		hand.rotation = Vector3(.67, -.3, .18)
		hand.scale = Vector3.ONE * 1.34
		held = MeshInstance3D.new()
		hand.add_child(held)
		held.mesh = BoxMesh.new()
		held.set_surface_override_material(0, StandardMaterial3D.new())
		held.global_position = origin
		held.hide()
		released = held.global_basis
	var projectile := "stone" if held else "" if healing else kind
	var tween := feedback.spell(origin, actor.position + origin, Color.WHITE, healing, false,
		arrival, actor, projectile, kind in ["stone", "thief", "tide", "arrow"], quiet, false, held)
	var stream: MeshInstance3D = feedback.get_child(-1)
	var paint: ShaderMaterial = stream.material_override
	tween.pause()
	var stone := stream.get_node_or_null("ThrownStone") as MeshInstance3D
	if held:
		check(stream.name == "Shot_stone" and stone != null, "Missing thrown mesh " + label)
		if stone:
			check(stone.mesh == held.mesh and stone.get_active_material(0) == held.get_active_material(0), "Stone changed appearance " + label)
			check(stone.global_transform.is_equal_approx(held.global_transform), "Stone jumped on release " + label)
		held.get_parent().free()
	else:
		check(stone == null, "Unexpected stone " + label)
	tween.custom_step(.04)
	if stone:
		check(stone.global_basis.is_equal_approx(released) == quiet, "Stone spin " + label)
		check(stone.global_basis.get_scale().is_equal_approx(released.get_scale()), "Stone size " + label)
	check(contacts.is_empty(), "Premature contact " + label)
	if kind == "tide":
		check(paint.get_shader_parameter("shape") == 6, "Wrong crest " + label)
		check(is_equal_approx(paint.get_shader_parameter("lift"), Feedback.VOLLEY.QUIET_LIFT if quiet else .55), "Tide arc " + label)
		check(paint.get_shader_parameter("quiet") == quiet, "Tide motion " + label)
	if kind in ["spring", "distillate", "leaf", "sun"]:
		check(paint.get_shader_parameter("shape") == Feedback.SHOTS[kind][1], "Wrong silhouette " + label)
		check(paint.get_shader_parameter("hue") == Feedback.SHOTS[kind][0], "Wrong tint " + label)
		check(paint.get_shader_parameter("quiet") == quiet, "Wrong motion " + label)
		check(is_equal_approx(paint.get_shader_parameter("lift"), Feedback.VOLLEY.QUIET_LIFT if quiet else Feedback.SHOTS[kind][2]), "Wrong arc " + label)
	if healing:
		check(paint.get_shader_parameter("mending") == true, "Missing healing strand " + label)
		check(is_equal_approx(paint.get_shader_parameter("lift"), .08 if quiet else .82), "Arc " + label)
		if quiet:
			check(paint.get_shader_parameter("quiet") == true, "Animated heal " + label)
	if kind == "arrow":
		var shaft := stream.get_child(0) as MeshInstance3D
		var volley := preload("res://field_volley.gd")
		check(shaft.mesh == volley.shaft(), "Changed arrow mesh " + label)
		var progress: float = paint.get_shader_parameter("age") * 1.36
		var lift: float = paint.get_shader_parameter("lift")
		var tip := Vector3.RIGHT * 6. * progress + Vector3.UP * 4. * lift * progress * (1. - progress)
		var travel := Vector3.RIGHT * 6. + Vector3.UP * 4. * lift * (1. - 2. * progress)
		check(shaft.visible and shaft.basis.orthonormalized().is_equal_approx(shaft.basis), "Rigid flight " + label)
		check(shaft.to_global(Vector3.LEFT * volley.LENGTH).is_equal_approx(origin + tip), "Tip " + label)
		check((-shaft.basis.x).is_equal_approx(travel.normalized()), "Tangent " + label)
	if mode == "disappear":
		actor.free()
	else:
		actor.position.z += 14. if mode == "warp" else 1.
	for i in 45:
		tween.custom_step(.01)
		if contacts or not stream.visible:
			break
		if stone and mode == "move":
			var progress: float = paint.get_shader_parameter("age") * 1.36
			var lift: float = paint.get_shader_parameter("lift")
			var arc := origin + actor.position * progress + Vector3.UP * 4. * lift * progress * (1. - progress)
			check(stone.is_visible_in_tree() and stone.global_position.distance_to(arc) < .0001, "Stone left moving arc " + label)
	if mode == "move":
		check(contacts == [actor.position], "Contact count " + label)
		if stone:
			check(not stone.visible, "Stone lingered after impact " + label)
			check(stone.global_position.distance_to(origin + actor.position) < .0001, "Stone missed receiver " + label)
		if kind == "arrow":
			var landed := stream.get_child(0) as MeshInstance3D
			check(not landed.visible, "Shaft lingered after impact " + label)
			var point := landed.to_global(Vector3.LEFT * Feedback.VOLLEY.LENGTH)
			check(point.distance_to(origin + actor.position) < .0001, "Missed point " + label)
		var at := actor.position
		check(paint.get_shader_parameter("travel") == at, "Missed moving target " + label)
		actor.position.z += .45
		tween.custom_step(.02)
		check(paint.get_shader_parameter("travel") == at, "Dragged after contact " + label)
		tween.custom_step(1.)
		check(contacts.size() == 1, "Double contact " + label)
	else:
		check(not stream.visible and contacts.is_empty(), "Stale target " + label)
		if stone:
			check(not stone.is_visible_in_tree(), "Stone followed stale target " + label)
		tween.custom_step(1.)
		check(contacts.is_empty(), "Delayed stale contact " + label)
	if is_instance_valid(actor):
		actor.free()
	feedback.free()
