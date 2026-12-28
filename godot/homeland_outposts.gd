extends RefCounted
## Outlying villages and occupation-specific way stations. Each district
## shares its homeland's streamed kit and the main settlement's render batches.

const BOOTH_ANGLE := {
	"alden": 75., "rook": 180., "mira": 0., "brin": -150., "kest": -16.,
	"fenn": 8., "vara": 157., "oren": 32., "sol": 109.
}
const Apparatus := preload("res://homeland_apparatus.gd")
const Roost := preload("res://survey_roost.gd")
var roost: Roost
const QuayWork := preload("res://quay_work.gd")
var worksites: Dictionary = {}
var apparatus: Array[Apparatus] = []
var rows: Array
var lights: Array[MeshInstance3D] = []
var fire: ShaderMaterial
var bowl: ShaderMaterial
var kiln_bowl: ShaderMaterial
var coal_pan: ShaderMaterial
var flame: QuadMesh
var wisp: QuadMesh
var spirit_bowl: ShaderMaterial


func _prepare_fire() -> void:
	if not fire:
		fire = ShaderMaterial.new()
		fire.shader = preload("res://outpost_fire.gdshader")
		fire.set_shader_parameter("spirit", false)
		fire.set_shader_parameter("swell", preload("res://surfaces/swell.png"))
		bowl = ShaderMaterial.new()
		bowl.shader = preload("res://amber_lamp.gdshader")
		bowl.set_shader_parameter("coals", true)
		bowl.set_shader_parameter("spirit", false)
		flame = QuadMesh.new()
		flame.size = Vector2(1.38, 1.48)
		flame.material = fire


func plume_mesh() -> QuadMesh:
	_prepare_fire()
	return flame


static func flame_pose(post: Transform3D, pan := false) -> Transform3D:
	if pan:
		return post.translated_local(Vector3.UP * .49).scaled_local(Vector3.ONE * .89)
	return post.translated_local(Vector3.UP * 1.68)


func _prepare_kiln() -> void:
	_prepare_fire()
	if not kiln_bowl:
		kiln_bowl = bowl.duplicate()
		kiln_bowl.set_shader_parameter("kiln", true)
		kiln_bowl.set_shader_parameter("forged", preload("res://surfaces/forged.png"))
		coal_pan = kiln_bowl.duplicate()
		coal_pan.set_shader_parameter("pan", true)


func kindle_batch(lamps: MultiMeshInstance3D, posts: Array, pan: bool) -> void:
	_prepare_kiln()
	lamps.material_override = coal_pan if pan else kiln_bowl
	_plumes(lamps, posts, flame, pan)


func _prepare_bowls(cold: bool) -> void:
	_prepare_fire()
	if cold and not wisp:
		wisp = flame.duplicate()
		wisp.material = fire.duplicate()
		wisp.material.set_shader_parameter("spirit", true)
		spirit_bowl = bowl.duplicate()
		spirit_bowl.set_shader_parameter("spirit", true)


func light_bowls(lamps: MultiMeshInstance3D, posts: Array, cold: bool) -> void:
	_prepare_bowls(cold)
	lamps.material_override = spirit_bowl if cold else bowl
	_plumes(lamps, posts, wisp if cold else flame, false)


func still_flames(still: bool) -> void:
	if fire and fire.get_shader_parameter("still") != still:
		fire.set_shader_parameter("still", still)
	if wisp and wisp.material.get_shader_parameter("still") != still:
		wisp.material.set_shader_parameter("still", still)


func _plumes(lamps: MultiMeshInstance3D, posts: Array, mesh: QuadMesh, pan: bool) -> void:
	var batch := MultiMesh.new()
	batch.transform_format = MultiMesh.TRANSFORM_3D
	batch.mesh = mesh
	batch.instance_count = posts.size()
	for i in posts.size():
		batch.set_instance_transform(i, flame_pose(posts[i], pan))
	var plumes := MultiMeshInstance3D.new()
	plumes.multimesh = batch
	plumes.extra_cull_margin = .95
	plumes.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	plumes.visibility_range_end = lamps.visibility_range_end
	plumes.visibility_range_end_margin = lamps.visibility_range_end_margin
	lamps.add_child(plumes)


func _kindle(light: MeshInstance3D, kiln: bool, cold: bool) -> void:
	if kiln:
		_prepare_kiln()
	else:
		_prepare_bowls(cold)
	light.material_override = kiln_bowl if kiln else spirit_bowl if cold else bowl
	var plume := MeshInstance3D.new()
	plume.mesh = wisp if cold else flame
	plume.transform = flame_pose(Transform3D.IDENTITY)
	plume.extra_cull_margin = .95
	plume.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	plume.visibility_range_end = light.visibility_range_end
	light.add_child(plume)
	var glow := OmniLight3D.new()
	glow.position.y = 1.96
	glow.light_color = Color("65dfff" if cold else "ff963c")
	glow.light_energy = 2.15
	glow.omni_range = 3.36
	glow.light_bake_mode = Light3D.BAKE_DISABLED
	glow.distance_fade_enabled = true
	glow.distance_fade_begin = 13.
	glow.distance_fade_length = 5.
	light.add_child(glow)


func chapter(story: Dictionary) -> Dictionary:
	return {
		"center": Vector2(story.x, story.z),
		"rooms": [],
		"residents": [],
		"evidence": [],
		"outposts": [],
		"worksites": [],
		"springs": [],
		"hollows": []
	}


func auxiliary(key: String) -> bool:
	return (
		key.get_slice("_", 0)
		in [
			"trail",
			"cut",
			"landing",
			"terrace",
			"hall",
			"door",
			"shop",
			"porch",
			"gallery",
			"steps"
		]
	)


func _booth(region: Node3D, id: String, p: Vector2) -> MeshInstance3D:
	var angle := deg_to_rad(BOOTH_ANGLE[id])
	var outward := Vector2.UP.rotated(angle)
	var stand := p + outward * 3.4
	var booth: MeshInstance3D = region.prop(id + "Booth", stand.x, stand.y)
	booth.rotation.y = -angle
	booth.material_override = region.materials.Craft
	var light := stand - outward * .91
	region.lamp(light.x, light.y, Color(region.BIOMES[id][2]), 2.62, 1.67)
	return booth


func build(region: Node3D, id: String, land: Dictionary, buildings: Array[Vector2]) -> void:
	roost = null
	lights.clear()
	apparatus.clear()
	worksites.clear()
	rows = range(-21, 22)
	if land.outposts.is_empty():
		return
	var host: Dictionary = land.outposts[0]
	rows.append_array(range(-35, -21) if host.z < 0 else range(22, 36))
	if land.hollows:
		rows.append_array(range(22, 36) if host.z < 0 else range(-35, -21))
		preload("res://homeland_hollows.gd").new(id).mount(region, id, land, buildings)
	preload("res://homeland_tracks.gd").new(id + "track").weather_paths(region, id, land)
	region.residents.populate(id, [host], [])
	for room in land.rooms:
		if (
			room.key == "terrace_0"
			or (id == "sol" and room.key == "terrace_2")
			or (id == "alden" and room.key == "terrace_1")
			or (id == "kest" and room.key == "terrace_3")
		):
			region.neighborhood(id, room, land.rooms, buildings)
	if id in ["kest", "sol"]:
		roost = Roost.new()
		region._scenery(roost)
		roost.prepare(land, region.footing, id == "sol")
	for site in land.worksites:
		var bench := QuayWork.new()
		bench.position = Vector3(site.x, 0., site.z)
		bench.position.y = region.footing.height(bench.position)
		region._scenery(bench)
		bench.build(site)
		if not bench.stand.mesh:
			push_warning("No quay geometry for " + str(site.model))
			bench.queue_free()
			continue
		preload("res://harvest_contact.gd").attach(bench.stand, region.footing.grade(bench.position))
		worksites[site.id] = bench
	for site in land.springs:
		var plant: MeshInstance3D = region.prop(site.spring, site.x, site.z - .46)
		plant.scale = Vector3.ONE * 1.25
		plant.material_override = region.materials.Craft
		plant.hide()
		region.harvest[site.id] = plant
		preload("res://harvest_contact.gd").attach(plant, region.footing.grade(plant.position))
	for site in land.outposts:
		var p := Vector2(site.x, site.z)
		var n := int(site.index)
		if n == 0:
			_booth(region, id, p)
		else:
			var control := Apparatus.new()
			control.site_id = site.id
			control.install(region, id, n, p, land.rooms)
			apparatus.append(control)
		_dress(region, id, p, n)
		if n > 0 and id in ["vara", "brin", "sol", "kest", "mira", "oren"]:
			continue
		var warm := id in ["rook", "kest", "alden"]
		var light: MeshInstance3D = region.prop(
			"KilnTorch" if id == "rook" else "Ember", p.x + 1.44, p.y - .45
		)
		_kindle(light, id == "rook", not warm)
		light.scale = Vector3.ONE * .73
		light.visible = false
		lights.append(light)


func objective_anchor(id: String) -> Vector3:
	var base: MeshInstance3D
	var height := 0.
	if worksites.has(id) and is_instance_valid(worksites[id]):
		base = worksites[id].stand
	else:
		for control in apparatus:
			if is_instance_valid(control) and control.site_id == id:
				base = control.get_parent() as MeshInstance3D
				if control.moths:
					height = 3.1
				elif control.vent:
					height = control.position.y + control.vent.wheel.get_aabb().end.y
				break
	if not base or not base.is_visible_in_tree():
		return Vector3.INF
	var bounds := base.get_aabb()
	var anchor := bounds.get_center()
	anchor.y = maxf(height, bounds.end.y)
	return base.to_global(anchor)


func pick(camera: Camera3D, mouse: Vector2, available: Variant, touch: bool) -> String:
	if not available:
		return ""
	var origin := camera.project_ray_origin(mouse)
	var ray := camera.project_ray_normal(mouse)
	var nearest := 24.
	var selected := ""
	for id in worksites:
		if id not in available or not is_instance_valid(worksites[id]):
			continue
		var bench: QuayWork = worksites[id]
		if bench.hit(camera, mouse, touch):
			var distance := origin.distance_to(bench.global_position)
			if distance < nearest:
				nearest = distance
				selected = id
	for control in apparatus:
		if not is_instance_valid(control) or control.site_id not in available:
			continue
		var base := control.get_parent() as MeshInstance3D
		var parts: Array[MeshInstance3D] = [base, control]
		if control.vent:
			parts.append(control.vent.wheel)
		if control.moths:
			for wing in control.get_children():
				parts.append(wing)
		if control.shutters:
			for part in control.shutters.get_children():
				parts.append(part)
		for part in parts:
			if not part.is_visible_in_tree() or not (part.layers & camera.cull_mask):
				continue
			var local := part.global_transform.affine_inverse()
			var bounds := part.get_aabb().grow(.15 if touch else .04)
			var hit: Variant = bounds.intersects_ray(local * origin, local.basis * ray)
			if hit == null:
				continue
			var distance := origin.distance_to(part.to_global(hit))
			if distance < nearest and (not part.visibility_range_end or distance < part.visibility_range_end):
				nearest = distance
				selected = control.site_id
	return selected


func refresh(state: Dictionary, still := false, gathering := "", party: Array = []) -> void:
	if is_instance_valid(roost):
		roost.refresh(state.get("roost", ""), party, still)
	for id in worksites:
		var bench: QuayWork = worksites[id]
		if is_instance_valid(bench):
			if state.get("harvest", {}).has(id):
				bench.harvest(int(state.harvest[id]), int(state.capacity))
			bench.activity(id == gathering, still)
	for n in apparatus.size():
		apparatus[n].still = still
		apparatus[n].engaged = bool(int(state.get("lit", 0)) & (1 << n))
	still_flames(still)
	for i in lights.size():
		lights[i].visible = (
			state.get("complete", false)
			if i == 0
			else bool(int(state.get("lit", 0)) & (1 << (i - 1)))
		)


func _dress(r: Node3D, id: String, p: Vector2, n: int) -> void:
	var x := p.x
	var z := p.y
	match id:
		"alden":
			if n == 3:
				r.place("Capstan", x + 3.8, z - 2.9, .87, .45)
			for i in [0, 1, 8, 0][n]:
				r.place("Wheat", x - 3.1 - i % 2 * .58, z - 2.5 + (i / 2) * .64, 1.16, i * .45)
			if n != 2:
				r.place("Bushel", x - 2., z + .72, .91, -.32)
		"rook":
			for i in [3, 3, 6, 4][n]:
				var d := Vector2.from_angle(PI + i * PI / 6.)
				r.place("Basalt", x + 4.36 * d.x, z + 3.87 * d.y, .44 + absf(d.y) * .44, i * .83)
				r.place("Embers", x + 2.54 * d.x, z + 2.4 * d.y, 1., i)
		"mira":
			if n in [0, 2]:
				r.place("RainChimes", x + 3, z - 3, .91, -.45)
			for i in 20:
				var d := Vector2.from_angle(i * TAU / 20.) * (3.18 + sin(i * 1.2) * .52)
				r.place(
					"Daisy" if (i + n) % 3 == 0 else "Foxglove",
					x + d.x,
					z + d.y,
					.67 + .27 * absf(d.x),
					i * .34
				)
		"brin":
			for i in [-1, 1]:
				r.place("Slate", x + 4.02 * i, z - 3.58, .84, i * .7)
				r.place("Azurite", x + 4.45 * i, z - 2.71, .52 + .14 * n, i * .48)
			if n == 0:
				r.place("Cache", x + 2.76, z + .69, .92, -.46)
		"kest":
			if n == 0:
				r.place("Roost", x + 3.76, z - 2., 1, .37)
			r.place("Fence", x - 3.15, z - 2.86, .94, .24)
			if n == 0:
				r.place("Banner", x - 2.42, z - 2., .85, -.61)
		"fenn":
			for i in 11:
				var d := Vector2.from_angle(i * .34 - PI - .2)
				r.place(
					"Coral" if i % 3 == 0 else "Fan",
					x + d.x * 3.8,
					z + d.y * 3.37,
					.87 + .38 * sin(i),
					.67 * i
				)
				r.place("Starfish", x + d.x * 2.77, z + d.y * 2.25, 1., i)
			r.place("Scallop", x + 2.73, z + 1.12, .92, .71)
		"vara":
			for i in [-1, 1]:
				if n > 0 and i == (-1 if n == 2 else 1):
					continue
				r.place("Column", x + i * 3.6, z - 3.49, .95, 0)
				r.place("Frost", x + i * 3.32, z - 1.59, 1.06, .72 * i)
				r.place("Prism", x + i * 3.6, z - 3.49, .46, 0, 3.61)
		"oren":
			for i in 5:
				var d := Vector2.from_angle(PI + i * .785)
				r.place("Glowcaps", x + d.x * 4.51, z + d.y * 4.53, .5 + .21 * sin(i + n), .73 * i)
				r.place("Reeds", x + d.x * 2.82, z + d.y * 2.44, .79, .4 * i)
		"sol":
			for i in [-1, 1]:
				if n == 0:
					r.place("Column", x + i * 3.2, z - 3., 1., 0)
				if n != 3:
					r.place("Votive", x + i * 4.21, z - 2.85, .62, .23 * i)
				r.place("Candles", x + i * 3.69, z - .86, .6 + .09 * n, i)
