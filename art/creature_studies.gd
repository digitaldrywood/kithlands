extends SceneTree
## STUDIO_OUT=/absolute/new/path godot --path godot --script "$PWD/art/creature_studies.gd"
## Set STUDIO_GRADE=0.18778 to simulate the steepest starter crossing.
## STUDIO_LOOT=1 compares all ten held poses with their actual glints.
const ACTOR := preload("res://field_actor.gd")
const SIZE := {
	"reef_mantis": [2.78, .59],
	"kiln_newt": [3.21, .49],
	"wolf": [3.04, .62],
	"slime": [2.12, .48],
	"goblin": [2.02, .83],
	"bat": [3.21, 1.18],
	"boss": [4.84, 1.48],
	"lockjaw": [5.1, .98],
	"tollkeeper": [4.56, .88],
	"archivist": [4.70, 1.58]
}
var grade := clampf(OS.get_environment("STUDIO_GRADE").to_float(), -.3, .3)
var stage := SubViewport.new()
var lens := Camera3D.new()


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	stage.size = Vector2i(512, 512)
	stage.own_world_3d = true
	stage.msaa_3d = Viewport.MSAA_4X
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	stage.add_child(lens)
	lens.projection = Camera3D.PROJECTION_ORTHOGONAL
	var env := Environment.new()
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("343d47")
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .59
	lens.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-36, -37, 0), Vector3(-23, 138, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("accfde")][i]
		lamp.light_energy = [1.35, 1.08, .43][i]
		lamp.shadow_enabled = i == 0
	var floor_mesh := MeshInstance3D.new()
	floor_mesh.mesh = PlaneMesh.new()
	floor_mesh.mesh.size = Vector2(20., 20.)
	var stone := StandardMaterial3D.new()
	stone.albedo_color = Color("51585c")
	floor_mesh.material_override = stone
	stage.add_child(floor_mesh)
	floor_mesh.basis.z.y = grade
	if OS.has_environment("STUDIO_TARGETS"):
		floor_mesh.hide()
		stage.transparent_bg = true
		await targets(out)
		quit()
		return
	if OS.has_environment("STUDIO_LINEUP"):
		await lineup(out, floor_mesh)
		quit()
		return
	var filter := OS.get_environment("STUDIO_MODELS").split(",", false)
	for kind in SIZE:
		if not filter.is_empty() and kind not in filter:
			continue
		var actor := ACTOR.new()
		stage.add_child(actor)
		var info := {"kind": kind, "id": "study", "x": 0., "z": 0., "hp": 1, "cast": "", "level": 1}
		if kind in ACTOR.NATIVE_FAUNA:
			info.model = kind
			info.variant = OS.get_environment("STUDIO_VARIANT")
			info.kind = "slime"  # Actual encounter frames retain their legacy kind.
		actor.spawn(info, true)
		actor.set_process(false)
		actor.rotation.y = 0
		actor.phase = 1.03
		actor.shadow.basis.z.y = grade
		actor.ring.basis.z.y = grade
		if kind == "goblin" and OS.get_environment("STUDIO_THROW") == "1":
			await _throw(actor, out)
			actor.free()
			continue
		if kind == "wolf" and OS.get_environment("STUDIO_RUSH") == "1":
			await _charge(actor, info, out)
			actor.free()
			continue
		if kind == "wolf" and OS.get_environment("STUDIO_HOWL") == "1":
			await _howl(actor, info, out)
			actor.free()
			continue
		if kind == "bat" and OS.get_environment("STUDIO_TURN") == "1":
			await _turn(actor, out)
			actor.free()
			continue
		if kind == "bat" and OS.get_environment("STUDIO_LANDING") == "1":
			await _landing(actor, out)
			actor.free()
			continue
		if kind == "bat" and OS.get_environment("STUDIO_DIVE") == "1":
			await _dive(actor, out)
			actor.free()
			continue
		if OS.get_environment("STUDIO_EYES") == "1":
			if actor._creature._eyes:
				await _eyelids(actor, out)
			actor.free()
			continue
		var poses := ["idle", "run", "hit", "field", "brace", "recoil", "fall", "landed", "release"]
		if OS.get_environment("STUDIO_LOOT") == "1":
			poses = ["idle", "fall", "loot"]
		var stopped := OS.get_environment("STUDIO_STOPPED") == "1"
		if stopped:
			poses = ["hit"]
		for pose in poses:
			actor.motion = 1. if pose == "run" else 0.
			var falling: bool = pose in ["fall", "landed", "release", "loot"]
			if pose == "loot":
				info.name = kind
				actor.update(info, false, 1., null)
				info.loot_id = "sample"
				info.hp = 0
				actor.update(info, false, 1., null)
				actor._creature.fall(actor, 1.)
				var lights := preload("res://loot_lights.gd").new()
				actor.add_child(lights)
				var data := {
					"enemies": [{"id": "study", "loot_id": "sample"}],
					"loot": [{"id": "sample", "gold": 1, "x": 0., "z": 0.}]
				}
				lights.refresh(data, func(_at): return 0., {"study": actor})
			var frames := 12
			if falling:
				frames = 18 if kind in ["boss", "archivist"] else 14
			if pose == "release":
				frames = roundi(frames * 1.3)
			for i in frames:
				if falling:
					actor._creature.fall(actor, .016)
					continue
				actor.phase += .016
				actor._creature.advance(
					actor,
					Vector3.BACK * .054 * actor.motion,
					.016,
					(
						float(i) / 11 * (1. if pose == "hit" else .45)
						if pose in ["hit", "brace"]
						else 0.
					),
					float(i) / 18 if pose == "recoil" else 0.
				)
			lens.size = SIZE[kind][0] if pose != "field" else 6.5
			var point := Vector3.UP * float(SIZE[kind][1])
			if kind in ACTOR.NATIVE_FAUNA:
				point *= actor.rig.scale.y
				if pose != "field":
					lens.size *= actor.rig.scale.y
			if falling:
				lens.size *= 1.32
				point *= .57
			lens.position = (
				point
				+ {
					"idle": Vector3(2.4, 1.4, 5),
					"run": Vector3(6, 1.6, 1),
					"hit": Vector3(-2, 1.7, 6),
					"field": Vector3(-2.8, 6., 3.6),
					"brace": Vector3(-2, 1.7, 6),
					"recoil": Vector3(-2, 1.7, 6),
					"fall": Vector3(5, 1.6, 2),
					"landed": Vector3(5, 1.6, 2),
					"release": Vector3(5, 1.6, 2),
					"loot": Vector3(-2.8, 6., 3.6)
				}[pose]
			)
			lens.look_at(point)
			if stopped:
				await _stopped(actor, out.path_join(kind))
				continue
			await process_frame
			await RenderingServer.frame_post_draw
			var status := stage.get_texture().get_image().save_png(
				out.path_join(kind + "-" + pose + ".png")
			)
			assert(status == OK)
		actor.free()
	if filter.is_empty() and OS.get_environment("STUDIO_LOOT") != "1" and OS.get_environment("STUDIO_EYES") != "1":
		await wildlife(out)
	quit()


func wildlife(out: String) -> void:
	var hedgerow := preload("res://hedgerow.gd").new()
	stage.add_child(hedgerow)
	hedgerow.elevation = func(pos: Vector3): return pos.z * grade
	for species in ["Hare", "Fox", "Newt", "Crab"]:
		hedgerow.populate("alden", Vector2(0., -2.77), species)
		var animal: Dictionary = hedgerow.trails.back()
		animal.root.show()
		animal.pace = 1.
		for i in 6:
			animal.gait = TAU * i / 6.
			hedgerow._pose(animal, .65 + i / 12., i < 5, .12)
			lens.size = 1.86 if species == "Fox" else 1.29
			var point := Vector3.UP * (.48 if species in ["Hare", "Fox"] else .22)
			lens.position = point + Vector3(5., 1.7, 3.)
			lens.look_at(point)
			await process_frame
			await RenderingServer.frame_post_draw
			var status := stage.get_texture().get_image().save_png(
				out.path_join(species + "-%d.png" % i)
			)
			assert(status == OK)
		# Check the whole silhouette, including the tail, at gameplay pitch.
		lens.size *= 1.3
		lens.position = Vector3(-2.8, 6., 3.6)
		lens.look_at(Vector3.UP * .27)
		await process_frame
		await RenderingServer.frame_post_draw
		var result := stage.get_texture().get_image().save_png(
			out.path_join(species + "-field.png")
		)
		assert(result == OK)
		animal.root.hide()


# art/enemy_review.py supplies encounter records and combines the captures.
# The transparent pass lets the sheet measure visible height without shadows.
func lineup(out: String, floor_mesh: MeshInstance3D) -> void:
	var rows: Array = JSON.parse_string(
		FileAccess.get_file_as_string(OS.get_environment("STUDIO_LINEUP"))
	)
	for index in rows.size():
		var info: Dictionary = rows[index]
		var actor := ACTOR.new()
		stage.add_child(actor)
		actor.spawn(info, true)
		actor.set_process(false)
		actor.rotation.y = 0.
		actor.phase = 1.03
		actor.ring.hide()
		actor.shadow.hide()
		floor_mesh.hide()
		stage.transparent_bg = true
		var size: Array = SIZE[actor.kind]
		var point := Vector3.UP * float(size[1]) * actor.rig.scale.y
		lens.size = float(size[0]) * (1.9 if actor.kind == "slime" else 1.6) * actor.rig.scale.y
		lens.position = point + Vector3(4., 1.9, 5.)
		lens.look_at(point)
		var prefix := out.path_join("%03d-" % index)
		var dt := 1. / 60.
		for frame in 20:
			actor._process(dt)
		await capture(prefix + "idle")
		# Local travel in body lengths as in field_actor, without moving the camera.
		actor.motion = 1.
		for frame in 17:
			actor.phase += dt * 1.33
			actor._creature.advance(actor, Vector3.BACK * .054, dt, 0., 0.)
		await capture(prefix + "pursuit")
		actor.motion = 0.
		actor.attack = 1.
		for frame in 7:
			actor._process(dt)
			if frame == 3:
				await capture(prefix + "tell")
		await capture(prefix + "impact")
		for frame in 17:
			actor._process(dt)
		actor.recoil = 1.
		for frame in 5:
			actor._process(dt)
		await capture(prefix + "recoil")
		actor.down = true
		for frame in 42 if actor.kind in ["boss", "archivist"] else 32:
			actor._process(dt)
		await capture(prefix + "collapse")
		actor.free()

		# Keep world scale and charge fixed here so large bodies can occlude the rim.
		actor = ACTOR.new()
		stage.add_child(actor)
		actor.spawn(info, true)
		actor.set_process(false)
		actor.rotation.y = 0.
		actor.phase = 1.03
		actor.ring.hide()
		floor_mesh.show()
		stage.transparent_bg = false
		for frame in 20:
			actor._process(dt)
		actor.telegraph(
			{"radius": 2.05, "duration": 1., "remaining": .22, "aoe_x": 0., "aoe_z": .55}
		)
		lens.size = 7.4
		lens.position = Vector3(3.8, 7.2, 4.7)
		lens.look_at(Vector3.UP * .52)
		await capture(prefix + "warning")
		actor.free()


func _stopped(actor: ACTOR, prefix: String) -> void:
	var hit := {"kind": "interrupt", "stopped_cast": "Gate barrage", "actor": "0", "amount": 5}
	for frame in ["rise", "break", "fall", "still"]:
		preload("res://cast_impact.gd").land(actor, hit, [], frame == "still")
		var effect = actor.get_node("CastImpact")
		effect.set_process(false)
		effect._process(effect.duration * {"rise": .12, "break": .39, "fall": .70, "still": .32}[frame])
		await capture(prefix + "-" + frame)
		effect._process(effect.duration)


func capture(path: String) -> void:
	await process_frame
	await RenderingServer.frame_post_draw
	var result := stage.get_texture().get_image().save_png(path + ".png")
	assert(result == OK)


# The study camera frames are expressed in a 152-unit square.
# Pan in the camera plane so flying creatures retain their true pose.
func targets(out: String) -> void:
	var views := {
		"archivist": Vector3(66, 57, 82),
		"bat": Vector3(72, 78, 31),
		"boss": Vector3(72, 69, 69),
		"goblin": Vector3(73, 55, 70),
		"kiln_newt": Vector3(65, 80, 56),
		"lockjaw": Vector3(65, 89, 45),
		"reef_mantis": Vector3(65, 75, 76),
		"slime": Vector3(72, 78, 84),
		"tollkeeper": Vector3(79, 74, 86),
		"wolf": Vector3(58, 67, 57),
	}
	assert(views.size() == SIZE.size())
	var regional := OS.get_environment("STUDIO_TARGETS") == "regional"
	var homelands := OS.get_environment("STUDIO_TARGETS") == "homelands"
	var portraits := preload("res://quarry_portrait.gd")
	var entries: Array[Dictionary] = []
	if homelands:
		var roster: Array = JSON.parse_string(FileAccess.get_file_as_string(OS.get_environment("FIELD_ENEMY_ROSTER")))
		entries.resize(portraits.HOMELANDS.size() * 4)
		for subject in roster:
			var slot := portraits.homeland_slot(subject)
			if slot >= 0:
				assert(entries[slot].is_empty())
				entries[slot] = subject
		views.wolf = Vector3(58, 61, 70)
		views.goblin = Vector3(68, 48, 96)
		views.slime = Vector3(72, 65, 115)
		views.bat = Vector3(72, 77, 33)
	elif regional:
		var path := ProjectSettings.globalize_path("res://../shared/field_wilderness.json")
		var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
		views.wolf = Vector3(60, 61, 74)
		views.goblin = Vector3(73, 49, 85)
		views.slime = Vector3(72, 73, 99)
		entries.resize(portraits.PATROLS.size())
		for region in world.regions:
			for target in region.hunt.targets:
				var info := {
					"id": region.id + "_study", "kind": target.kind,
					"variant": "regional", "livery": target.livery
				}
				var slot := portraits.patrol_slot(info)
				assert(slot >= 0 and entries[slot].is_empty())
				entries[slot] = info
		var quarry := ProjectSettings.globalize_path("res://../shared/field_world.json")
		var field: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(quarry))
		var plan: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(quarry.get_base_dir().path_join("field_vault.json")))
		for id in portraits.QUARRY_GUARDS:
			for guard in field.patrols:
				if guard.id == id:
					var kind: String = plan.sentinel if guard.kind == "boss" else guard.kind
					entries.append({"id": id, "kind": kind, "variant": "quarry", "livery": guard.get("livery", "")})
		assert(entries.size() == portraits.PATROLS.size() + portraits.QUARRY_GUARDS.size())
	else:
		for kind in portraits.FAMILIES:
			entries.append({"kind": kind, "id": "study"})
	var columns := 4 if homelands else 5
	var atlas := Image.create(columns * 96, 96 * ceili(entries.size() / float(columns)), false, Image.FORMAT_RGBA8)
	for slot in entries.size():
		var info := entries[slot]
		var kind: String = info.get("model", info.kind)
		info.merge({"x": 0., "z": 0., "hp": 1, "cast": "", "level": 1})
		var actor := ACTOR.new()
		stage.add_child(actor)
		actor.spawn(info, true)
		actor.set_process(false)
		actor.rotation.y = 0.
		actor.phase = 1.03
		actor.ring.hide()
		actor.shadow.hide()
		for frame in 20:
			actor._process(1./60.)
		var point := Vector3.UP * float(SIZE[kind][1]) * actor.rig.scale.y
		lens.size = float(SIZE[kind][0]) * actor.rig.scale.y
		lens.position = point + Vector3(3., 1.2, 5.)
		lens.look_at(point)
		var frame: Vector3 = Vector3(73, 42, 98) if info.get("variant") == "quarry" else views[kind]
		lens.translate_object_local(Vector3(frame.x - 76, 76 - frame.y, 0) * lens.size / 152.)
		lens.size *= frame.z / 152.
		await process_frame
		await RenderingServer.frame_post_draw
		var icon := stage.get_texture().get_image()
		icon.convert(Image.FORMAT_RGBA8)
		icon.resize(96, 96, Image.INTERPOLATE_LANCZOS)
		for y in 96:
			for x in 96:
				var c := icon.get_pixel(x, y)
				var d := Vector2(x - 47.5, y - 47.5).length()
				if kind == "bat" and homelands:
					c = c.lightened(.075)
				c.a *= clampf(47.5 - d, 0., 1.)
				icon.set_pixel(x, y, c)
		icon.fix_alpha_edges()
		var cell := Vector2i(slot % columns, floori(slot / float(columns)))
		atlas.blit_rect(icon, Rect2i(0, 0, 96, 96), cell * 96)
		actor.free()
	var file := "homelands.webp" if homelands else ("patrols.webp" if regional else "quarry.webp")
	var err := atlas.save_webp(out.path_join(file), true, .94)
	assert(err == OK)

func _eyelids(actor: ACTOR, out: String) -> void:
	var rig = actor._creature
	rig.advance(actor, Vector3.ZERO, .016, 0., 0.)
	var center: Vector3 = {
		"wolf": Vector3(0., .143, .413),
		"goblin": Vector3(0., .274, .27),
		"bat": Vector3(0., 1.199, .227),
	}[actor.kind]
	var point: Vector3 = rig._eyes.to_global(center)
	lens.size = .42 if actor.kind == "bat" else .68
	lens.position = point + Vector3(1.6, .44, 4.)
	lens.look_at(point)
	for tick in 3:
		rig._close_eyes(.5 * tick)
		await process_frame
		await RenderingServer.frame_post_draw
		var path := out.path_join("%s-eyes-%d.png" % [actor.kind, tick])
		var result := stage.get_texture().get_image().save_png(path)
		assert(result == OK)


func _charge(actor: ACTOR, info: Dictionary, out: String) -> void:
	info.name = "Wolf"
	info.level = 3
	info.aoe_x = 0.
	info.aoe_z = 5.45
	info.duration = 1.7
	lens.size = 3.65
	for tick in range(-78, 49):
		var casting := tick < 29
		info.cast = "Bank rush" if casting else ""
		info.windup_cue = "howl" if casting else ""
		info.opener_travel = .48 if casting else 0.
		info.radius = 1.55 if casting else 0.
		info.remaining = maxf(0., .48 - tick / 60.)
		info.z = 4. * clampf(tick / 28.8, 0., 1.)
		actor.update(info, false, 2., Vector3.BACK * info.aoe_z)
		if tick == 29:
			actor.gesture("rupture")
		actor._process(1. / 60.)
		if tick not in [0, 6, 12, 18, 24, 29, 34, 39, 48]:
			continue
		actor.badge.hide()
		if actor.warning:
			actor.warning.hide()
		var center := actor.position + Vector3.UP * .89
		lens.position = center + Vector3(-5., .53, .2)
		lens.look_at(center)
		print(tick, " pos ", actor.position, " rig ", actor.rig.position)
		await process_frame
		await RenderingServer.frame_post_draw
		var path := out.path_join("rush-%03d.png" % tick)
		var result := stage.get_texture().get_image().save_png(path)
		assert(result == OK)


func _howl(actor: ACTOR, info: Dictionary, out: String) -> void:
	info.name = "Wolf"
	info.level = 4
	info.aoe_x = 0.
	info.aoe_z = .8
	info.duration = 2.1
	var release := roundi(info.duration * 60.)
	var samples := [0, roundi(release * .4), release - 1, release + 36]
	var point := Vector3(0., .78, 0.)
	lens.size = 3.48
	for tick in range(-30, release + 37):
		var casting := tick > 0 and tick < release
		info.cast = "Cinder howl" if casting else ""
		info.windup_cue = "howl" if casting else ""
		info.radius = 2.25 if casting else 0.
		info.remaining = (release - tick) / 60. if casting else 0.
		actor.update(info, false, 2., Vector3.BACK)
		if tick == release:
			actor.gesture("rupture")
		actor._process(1. / 60.)
		if tick not in samples:
			continue
		actor.badge.hide()
		if actor.warning:
			actor.warning.hide()
		for side in 2:
			lens.position = point + (Vector3(5., .66, .5) if side else Vector3(-2.8, 1.9, 4.))
			lens.look_at(point)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("howl-%d-%03d.png" % [side, tick])
			var result := stage.get_texture().get_image().save_png(path)
			assert(result == OK)


func _turn(actor: ACTOR, out: String) -> void:
	lens.size = 3.2
	actor.motion = 1.
	for tick in range(-30, 50):
		var turn := PI / 40. if tick >= 0 and tick < 20 else 0.
		actor.rotation.y += turn
		actor.phase += 1.33 / 60.
		actor._creature.advance(actor, Vector3.BACK * .05, 1. / 60., 0., 0., false, turn)
		if tick not in [-1, 3, 8, 13, 18, 24, 42]:
			continue
		var focus := Vector3.UP * 1.12
		for side in 2:
			lens.position = focus + actor.basis * (Vector3(0., 4., 1.) if side else Vector3(0., .6, 4.))
			lens.look_at(focus)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("turn-%d-%03d.png" % [side, tick + 1])
			var result := stage.get_texture().get_image().save_png(path)
			assert(result == OK)


func _landing(actor: ACTOR, out: String) -> void:
	var motion = actor._creature
	lens.size = 2.55
	var point := Vector3(0., .74, 0.)
	for tick in range(-36, 110):
		if tick == 0:
			motion.stun_left = 1.6
		motion.prepare_dive({"duration": 2.5, "remaining": -tick / 60., "radius": 2.6}, false)
		actor.phase += 1. / 60.
		motion.advance(actor, Vector3.ZERO, 1. / 60., 0., 0.)
		if tick not in [-1, 6, 15, 40, 87, 105]:
			continue
		for side in 2:
			lens.position = point + (Vector3(4., 1., 1.2) if side else Vector3(.8, .94, 4.))
			lens.look_at(point)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("landing-%d-%03d.png" % [side, tick + 1])
			var result := stage.get_texture().get_image().save_png(path)
			assert(result == OK)


func _dive(actor: ACTOR, out: String) -> void:
	var motion = actor._creature
	var samples := [0, 60, 117, 156]
	lens.size = .45
	for tick in 157:
		motion.prepare_dive({"duration": 2., "remaining": 2. - tick / 60., "radius": 2.}, false)
		actor.phase += 1. / 60.
		motion.advance(actor, Vector3.ZERO, 1. / 60., 0., 0.)
		if tick not in samples:
			continue
		var point := actor.body.to_global(Vector3(0., 1.14, .189))
		for side in 2:
			lens.position = point + Vector3(4., .05, 1.2) if side else point + Vector3(.5, .08, 4.)
			lens.look_at(point)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("bat-%d-%03d.png" % [side, tick])
			var result := stage.get_texture().get_image().save_png(path)
			assert(result == OK)


func _throw(actor: ACTOR, out: String) -> void:
	var motion = actor._creature
	var glove: Node3D = motion._parts.ElbowR
	actor.throwing = true
	for tick in 51:
		actor.attack = 1. - tick / 50.
		var hit := smoothstep(0., actor.THROW_PEAK, actor.attack) * (1. - smoothstep(actor.THROW_PEAK, 1., actor.attack))
		motion.advance(actor, Vector3.ZERO, 1. / 60., hit, 0.)
		if tick not in [13, 23, 26, 32, 49]:
			continue
		for wide in 2:
			lens.size = 2.24 if wide else .55
			var point := Vector3(0., .81, .18) if wide else glove.to_global(Vector3(.01, -.01, .29))
			lens.position = point + (Vector3(4., 1., 2.) if wide else glove.global_basis * Vector3(4., 1.4, 2.))
			lens.look_at(point, Vector3.UP if wide else glove.global_basis.y)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("grip-%d-%03d.png" % [wide, tick])
			var result := stage.get_texture().get_image().save_png(path)
			assert(result == OK)
