extends SceneTree
## Benchmark and Reckoning releases reuse geometry, never their hit state.
const Wave := preload("res://rupture.gd")
const Grade := preload("res://homeland_grade.gd")
var failures := 0


class Ground extends RefCounted:
	var bank: RefCounted

	func grade(_position: Vector3) -> RefCounted:
		return bank


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _check_raised_deck() -> void:
	var floor_grid := preload("res://field_footing.gd").new()
	var deck := BoxMesh.new()
	deck.size = Vector3(4., .104, 4.)
	floor_grid.place(deck, Transform3D(Basis.IDENTITY, Vector3(0., .052, 0.)), true)
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.ground = floor_grid
	actor.spawn({"id": "study", "kind": "wolf", "x": 0., "z": 0.}, true)
	for x: float in [0., 2.7, 8.]:
		var raised := x < 4.
		actor.telegraph({"aoe_x": x, "aoe_z": 0., "radius": 1.5, "x": 0., "z": 0., "pulse_radius": 2.})
		var y := actor.warning.global_position.y
		check(y > .104 if raised else is_equal_approx(y, .086), "Warning deck clearance at " + str(x))
		check(actor._pulse_preview.global_position.y > .104, "Buried second warning")
		var impact := Wave.new()
		root.add_child(impact)
		impact.release({"x": x, "z": 0., "radius": 1.5, "label": "howl"}, floor_grid, true)
		check(is_equal_approx(impact.position.y + .086, y), "Warning and release disagree")
		impact.free()
	floor_grid.unload()
	actor.telegraph({"aoe_x": 0., "aoe_z": 0., "radius": 1.5})
	check(is_equal_approx(actor.warning.global_position.y, .086), "Stale deck under warning")
	actor.free()


func _check_den() -> void:
	var floor_grid := preload("res://field_footing.gd").new()
	var residents := preload("res://region_residents.gd").new()
	root.add_child(residents)
	var room := {"id": "hound", "x": 20., "z": 27., "w": 14., "d": 12.}
	var belfry := {"id": "belfry", "x": 90., "z": 0., "w": 14., "d": 14.}
	floor_grid.configure({"vault": [room, belfry]}, residents)
	check(floor_grid.cast_bounds(Vector3(94., 0., 5.)) == Vector4(83., -7., 97., 7.), "Belfry walls")
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.ground = floor_grid
	actor.spawn({"id": "study", "kind": "wolf", "x": 20., "z": 27.}, true)
	actor.telegraph({"aoe_x": 20., "aoe_z": 32., "radius": 4.2})
	var paint: ShaderMaterial = actor.warning.material_override
	var bounds := Vector4(13., 21., 27., 33.)
	check(paint.get_shader_parameter("bounds") == bounds, "Warning over den wall")
	var effect := Wave.new()
	root.add_child(effect)
	effect.release({"x": 20., "z": 32., "radius": 4.2, "label": "briar_fire"}, floor_grid, false)
	check(effect.material_override.get_shader_parameter("bounds") == bounds, "Fire over den wall")
	actor.telegraph({"aoe_x": 0., "aoe_z": 0., "radius": 2.})
	check(paint.get_shader_parameter("bounds") == Vector4.ZERO, "Clipped distant warning")
	effect.free()
	var fire_hit := {"actor":"hound", "x":20., "z":30., "radius":4.2, "label":"briar_fire"}
	var echo := {"id":"hound", "follow_up":true, "remaining":1.6, "aoe_x":21., "aoe_z":32., "radius":2.8}
	var other := echo.duplicate()
	other.id = "other"
	other.aoe_x = 26.
	for label in ["briar_fire", "forge", "choir", "keel"]:
		fire_hit.label = label
		for quiet in [false, true]:
			var strike := Wave.new()
			root.add_child(strike)
			strike.release(fire_hit, floor_grid, quiet, [other, echo])
			var overlap: Vector3 = strike.material_override.get_shader_parameter("next_impact")
			check(overlap.is_equal_approx(Vector3(21., 32., 2.8)), "Wrong follow-up area")
			var stale := echo.duplicate()
			stale.remaining = 0.
			var clean := Wave.new()
			root.add_child(clean)
			clean.release(fire_hit, floor_grid, quiet, [other, stale])
			check(clean.material_override.get_shader_parameter("next_impact") != overlap, "Stale follow-up")
			check(strike.mesh == clean.mesh, "Extra mesh for overlap")
			clean.free()
			strike.free()
	for label in ["rockfall", "lantern", "dive", "howl", "levy_seal", "levy_interest", "levy_debt", "forge", "choir", "keel"]:
		var strike := Wave.new()
		root.add_child(strike)
		strike.rotation.y = PI / 3.
		strike.release({"x": 20., "z": 32., "radius": 2.35, "label": label}, floor_grid, false)
		check(strike.material_override.get_shader_parameter("bounds") == bounds, label + " over den wall")
		check(is_equal_approx(strike.rotation.y, PI / 3.), label + " lost approach direction")
		strike.free()
	actor.free()
	residents.free()


func _check_acid_spill() -> void:
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.spawn({"id": "ruin", "kind": "slime", "x": -49., "z": 39.}, true)
	var cast := {"aoe_x": -47., "aoe_z": 39., "radius": 3.15, "duration": 1.8, "remaining": .9,
		"windup_cue": "acid", "spill_origin_radius": 1.9}
	actor.telegraph(cast)
	var paint: ShaderMaterial = actor.warning.material_override
	check(paint.shader.get_shader_uniform_list().any(func(info): return info.name == "spill_origin"), "Missing spill shader")
	check(is_equal_approx(paint.get_shader_parameter("spill_origin"), 1.9 / 3.15), "Spill lost opener radius")
	check(is_equal_approx(paint.get_shader_parameter("charge"), .5), "Spill restarted on join")
	check(not paint.get_shader_parameter("follow_up"), "Spill became an echo")
	actor.update_ground_warning(.45)
	check(is_equal_approx(paint.get_shader_parameter("charge"), .75), "Spill clock drifted")
	check(actor.warning.scale.is_equal_approx(Vector3(3.15, 1., 3.15)), "Spill changed danger radius")
	cast.erase("spill_origin_radius")
	cast.radius = 1.9
	actor.telegraph(cast)
	check(paint.get_shader_parameter("spill_origin") == 0., "Spill leaked into next bloom")
	actor.free()


func _check_guardian_phases() -> void:
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.spawn({"id": "quicksilver", "kind": "slime", "x": 0., "z": 0.}, true)
	var cast := {"aoe_x": 0., "aoe_z": 1., "radius": 2.1, "duration": 2., "remaining": .8}
	actor.telegraph(cast)
	var paint: ShaderMaterial = actor.warning.material_override
	check(paint.get_shader_parameter("pattern") == 1, "Lost slime fallback")
	for phase in [
		["acid", 1], ["surge", 3], ["undertow", 3], ["choir", 7], ["forge", 8], ["keel", 9],
		["briar", 10], ["briar_fire", 11], ["briar_frost", 12], ["briar_swarm", 13],
		["toll", 14], ["toll_shards", 15], ["toll_final", 16], ["dive", 6], ["rigging_echo", 20], ["unknown", 0], ["acid", 1]
	]:
		cast.windup_cue = phase[0]
		actor.telegraph(cast)
		check(paint.get_shader_parameter("pattern") == phase[1], "Wrong warning for " + phase[0])
		check(is_equal_approx(paint.get_shader_parameter("charge"), .6), "Phase changed cast clock")
		check(actor.warning.scale.is_equal_approx(Vector3(2.1, 1., 2.1)), "Changed cast radius")
		check(actor.warning.global_position.is_equal_approx(Vector3(0., .086, 1.)), "Moved warning")
		cast.follow_up = true
		actor.telegraph(cast)
		check(paint.get_shader_parameter("follow_up"), "Lost echo arrows")
		cast.erase("follow_up")
		actor.telegraph(cast)
		check(not paint.get_shader_parameter("follow_up"), "Stale echo arrows")
	actor.free()


func _run() -> void:
	_check_guardian_phases()
	_check_acid_spill()
	_check_den()
	_check_raised_deck()
	var ground := Ground.new()
	var fire := Wave.new()
	var sea := Wave.new()
	root.add_child(fire)
	root.add_child(sea)
	ground.bank = Grade.new("rook", Vector2.ZERO)
	fire.release({"x": 1., "z": 12., "radius": 2.5, "label": "vent"}, ground, false)
	var slope: Vector4 = ground.bank.parameters()
	var actor := preload("res://field_actor.gd").new()
	root.add_child(actor)
	actor.spawn({"id": "vent", "kind": "kiln_newt", "x": 4., "z": 12.}, true)
	actor.ground = ground
	actor.telegraph({"aoe_x": 1., "aoe_z": 12., "radius": 2.5})
	check(not actor._pulse_preview, "Allocated a pulse for a single hit")
	actor.telegraph({"aoe_x": 1., "aoe_z": 12., "radius": 2.5, "windup_cue": "forge"})
	check(not actor._surge.visible and not actor._cast_light.visible, "Forge inherited a vent")
	var first := {"x": 4., "z": 12., "aoe_x": 1., "aoe_z": 12., "radius": 2.5, "pulse_radius": 2.05}
	first.duration = 2.
	first.remaining = 1.5
	actor.telegraph(first)
	check(actor._surge.visible and actor._cast_light.visible, "Lost vent after phase change")
	for age in [0., .016, .033, .07, .07, 0., 1.6]:
		actor.update_ground_warning(age)
		var progress := minf(1., .25 + .5 * age)
		for surface in [actor.warning, actor._surge]:
			check(is_equal_approx(surface.material_override.get_shader_parameter("charge"), progress), "Ground cast drifted from timer")
		check(is_equal_approx(actor._cast_light.light_energy, .46 + 1.24 * progress), "Cast light lost the ring")
		check(actor.warning.visible and actor.warning.scale.x == 2.5, "Timer changed server danger area")
	var preview: MeshInstance3D = actor._pulse_preview
	check(preview.is_visible_in_tree(), "Missing second blast")
	check(preview.global_position.is_equal_approx(Vector3(4., .083, 12.)), "Preview followed the target")
	check(preview.global_basis.get_scale().is_equal_approx(Vector3(2.05, 1., 2.05)), "Wrong pulse reach")
	check(preview.material_override.get_shader_parameter("first_ring") == Vector3(1., 12., 2.5), "Preview overlaps first blast")
	check(preview.material_override.get_shader_parameter("shelf") == slope, "Preview missed slope")
	actor.telegraph({"radius": 0.})
	actor.update_ground_warning(.2)
	check(not actor.warning.visible and not actor._cast_light.visible, "Timer revived an interrupted warning")
	check(not preview.is_visible_in_tree(), "Interrupted cast retained a pulse")
	actor.telegraph(first)
	check(preview == actor._pulse_preview and preview.is_visible_in_tree(), "Failed to reuse preview")
	actor.telegraph({"aoe_x": 4., "aoe_z": 12., "radius": 2.05})
	check(not preview.is_visible_in_tree() and actor.warning.visible, "Pulse preview survived first impact")
	actor.free()
	ground.bank = Grade.new("fenn", Vector2.ZERO)
	sea.release({"x": 11., "z": 2., "radius": 3., "label": "surge"}, ground, true)
	check(fire.mesh == sea.mesh, "Redundant sheet allocation")
	check(fire.mesh.get_surface_count() == 1, "Extra wave draw")
	check(fire.mesh.get_faces().size() == (160 * 14 + Wave.FLECKS) * 6, "Unexpected wave geometry")
	var tags: PackedVector2Array = fire.mesh.surface_get_arrays(0)[Mesh.ARRAY_TEX_UV2]
	var fragments := 0
	for tag in tags:
		if tag.x > .5:
			fragments += 1
			check(tag.y > 0. and tag.y < 1., "Invalid fragment phase")
	check(fragments == 4 * Wave.FLECKS, "Missing wave fragments")
	check(fire.position == Vector3(1., 0., 12.), "Release moved off the cast")
	check(sea.scale == Vector3(3., 1., 3.), "Warning radius changed")
	var ash := fire.material_override as ShaderMaterial
	var foam := sea.material_override as ShaderMaterial
	check(ash != foam, "Shared hit state")
	check(ash.get_shader_parameter("shelf") == slope, "Forgot orchard slope")
	check(foam.get_shader_parameter("shelf") == ground.bank.parameters(), "Forgot reef slope")
	for flag in ["sea", "reduced"]:
		check(not ash.get_shader_parameter(flag) and foam.get_shader_parameter(flag), flag)
	var original := fire.mesh
	var output := OS.get_environment("STUDIO_OUT")
	var center := Vector3(-387.5, 0., 0.)
	ground.bank = Grade.new("kest", Vector2(-400., 0.))
	if output:
		var adjacent := _stage(center, ground.bank)
		adjacent.hide()
		var guardian := preload("res://field_actor.gd").new()
		guardian.process_mode = Node.PROCESS_MODE_DISABLED
		root.add_child(guardian)
		guardian.spawn({"id": "study", "kind": "wolf", "x": 20., "z": 27.}, true)
		guardian.ground = ground
		for cue in ["choir", "forge", "keel", "briar", "briar_fire", "briar_frost", "briar_swarm", "toll", "toll_shards", "toll_final"]:
			for echo in [false, true]:
				var cast := {"aoe_x": center.x, "aoe_z": center.z, "radius": 3., "duration": 2., "remaining": 1.16, "windup_cue": cue, "follow_up": echo}
				guardian.telegraph(cast)
				await process_frame
				await RenderingServer.frame_post_draw
				var path := output.path_join(cue + ("-echo" if echo else "-warning") + ".png")
				check(root.get_texture().get_image().save_png(path) == OK, "Write " + path)
		guardian.free()
		adjacent.show()
	var collar: ArrayMesh = preload("res://briar.gd").collar()
	check(collar.get_faces().size() == (14 * 18 * 6 * 2 + 256) * 3, "Thorn budget")
	for p in collar.get_faces():
		var r := Vector2(p.x, p.z).length()
		if not p.is_finite() or r > 1.001 or r < .4:
			check(false, "Outside collar footprint " + str(p))
			break
	var labels := ["choir", "forge", "keel", "briar", "briar_fire", "briar_frost", "briar_swarm", "vent", "vent_pulse", "surge", "acid", "rockfall", "lantern", "dive", "howl", "rigging_echo", "bolt", "scatter"]
	labels.append_array(Wave.TOLL.TYPES.keys())
	labels.append_array(Wave.WAVES.keys())
	labels.append_array(Wave.LEVIES.keys())
	for label in labels:
		for quiet in [false, true]:
			var release := Wave.new()
			root.add_child(release)
			release.release({"x": center.x, "z": center.z, "radius": 3., "label": label}, ground, quiet)
			var paint: ShaderMaterial = release.material_override
			check(paint.shader.get_shader_uniform_list().any(func(info): return info.name == "age"), label + " missing shader animation")
			if label == "briar_swarm":
				check(release.mesh == Wave.BRIAR.swarm(), "Extra swarm mesh")
				check(release.mesh.get_surface_count() == 1, "Extra swarm draw")
				check(release.mesh.get_faces().size() == (Wave.BRIAR.BEES * 6 + 256) * 3, "Swarm budget")
				check(paint.get_shader_parameter("season") == 3, "Missing swarm")
			elif label.begins_with("briar"):
				check(release.mesh == collar, "Extra collar for " + label)
				check(paint.get_shader_parameter("season") == labels.find(label) - 3, "Wrong season")
			elif Wave.LEVIES.has(label):
				check(release.mesh == original and paint.shader == Wave.LEVY, "Missing " + label)
				check(paint.get_shader_parameter("levy") == Wave.LEVIES[label], "Wrong levy phase")
			elif Wave.WAVES.has(label):
				check(release.mesh == original, "Redundant current mesh")
				check(paint.shader == Wave.CURRENT, "Missing Archivist effect")
				check(paint.get_shader_parameter("current") == Wave.WAVES[label], "Wrong current")
			elif Wave.TOLL.TYPES.has(label):
				check(release.mesh == Wave.TOLL.bell(), "Redundant bell mesh")
				check(release.mesh.get_surface_count() == 1, "Extra bell draw")
				check(release.mesh.get_faces().size() == 3024 * 3, "Unexpected bell geometry")
				check(paint.get_shader_parameter("peal") == Wave.TOLL.TYPES[label], "Wrong bell phase")
			elif label in ["dive", "howl", "rigging_echo"]:
				check(release.mesh == original and paint.shader == Wave.POUNCE, "Missing " + label)
				check(paint.get_shader_parameter("wolf") == (label == "howl"), "Wrong predator")
				check(paint.get_shader_parameter("resounding") == (label == "rigging_echo"), "Wrong echo")
			elif label in ["rockfall", "vent_pulse", "lantern", "bolt", "scatter"]:
				check(paint.get_shader_parameter("volley") == ["bolt", "scatter"].find(label) + 1, "Wrong volley release")
				check(paint.get_shader_parameter("lantern") == (label == "lantern"), "Wrong lantern release")
				check(paint.get_shader_parameter("crust") == (label == "vent_pulse"), "Wrong crust release")
				check(release.mesh == Wave.rubble() and paint.shader == Wave.ROCKFALL, "Missing rockfall")
				check(release.mesh.get_surface_count() == 1, "Extra rockfall draw")
				check(release.mesh.get_faces().size() == 160 * 14 * 6 + Wave.STONES * 24, "Unexpected rockfall geometry")
			elif label == "acid":
				check(release.mesh == original and paint.shader == Wave.ACID, "Missing acid splash")
				check(release.mesh.get_surface_count() == 1, "Extra acid draw")
			elif label in ["vent","surge"]:
				check(release.mesh == original, "Extra breaker")
				check(paint.get_shader_parameter("sea") == (label == "surge"), "Wrong release")
			else:
				check(release.mesh == Wave.rubble() and paint.shader == Wave.RECKONING, label + " missing shared facets")
				check(release.mesh.get_surface_count() == 1, label + " extra draw")
				check(release.mesh.get_faces().size() == 160 * 14 * 6 + Wave.STONES * 24, label + " facet count")
				check(paint.get_shader_parameter("sigil") == labels.find(label), "Wrong boss")
			check(paint.get_shader_parameter("reduced") == quiet, "Motion mismatch")
			check(paint.get_shader_parameter("shelf") == ground.bank.parameters(), "Slope mismatch")
			check(paint.render_priority < 0, "Obscured next warning")
			if output:
				release.process_mode = Node.PROCESS_MODE_DISABLED
				paint.set_shader_parameter("age", .38)
				await process_frame
				await RenderingServer.frame_post_draw
				var path := output.path_join(label + ("-still" if quiet else "") + ".png")
				check(root.get_texture().get_image().save_png(path) == OK, "Write " + path)
				release.free()
	await create_timer(.85).timeout
	await process_frame
	check(not is_instance_valid(fire) and not is_instance_valid(sea), "Expired cast retained")
	print("Rupture failures ", failures)
	quit(int(failures > 0))

func _stage(center: Vector3, bank: RefCounted) -> MeshInstance3D:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.fov = 45.
	camera.position = center + Vector3(-1., 8., 9.)
	camera.look_at(center + Vector3.UP * bank.height(Vector2(center.x,center.z)))
	var floor_mesh := MeshInstance3D.new()
	var grid := PlaneMesh.new()
	grid.size = Vector2(30., 30.)
	grid.subdivide_width = 59
	grid.subdivide_depth = 59
	floor_mesh.mesh = grid
	floor_mesh.position = center
	var mat := ShaderMaterial.new()
	mat.shader = Shader.new()
	mat.shader.code = """
shader_type spatial;
render_mode unshaded;
uniform vec4 shelf;
void vertex(){
	vec2 p = (MODEL_MATRIX * vec4(VERTEX,1.)).xz;
	VERTEX.y += clamp(dot(p,shelf.xy)+shelf.z,0.,shelf.w);
}
void fragment(){
	vec2 line = abs(fract(UV*30.)-.5);
	ALBEDO = vec3(.024,.043,.064) * (1.+.4*step(.48,max(line.x,line.y)));
}
"""
	mat.set_shader_parameter("shelf", bank.parameters())
	floor_mesh.material_override = mat
	root.add_child(floor_mesh)
	var warning := MeshInstance3D.new()
	var disc := PlaneMesh.new()
	disc.size = Vector2(3., 3.)
	disc.subdivide_width = 15
	disc.subdivide_depth = 15
	warning.mesh = disc
	warning.position = center + Vector3(2.4, .086, .8)
	var danger := ShaderMaterial.new()
	danger.shader = preload("res://danger.gdshader")
	danger.set_shader_parameter("charge", .66)
	danger.set_shader_parameter("shelf", bank.parameters())
	warning.material_override = danger
	root.add_child(warning)
	return warning
