extends SceneTree
## Use the same disposable field init frame as field_terrain_test.gd.
## godot --headless --path godot --script "$PWD/scripts/field_water_test.gd" -- "$frame"
const SOIL := preload("res://soil_contacts.gd")
const PROFILE := preload("res://graphics_profile.gd")
var failed := false


class Shore:
	extends "res://region.gd"
	var elders := {}

	func flush() -> void:
		if _building_land and _active_land == "oren":
			for key in batches:
				if key[0] == "Elder":
					elders[key] = batches[key]
		super.flush()


func _check_elders(region: Shore, center: Vector2) -> void:
	var roots := SOIL.bake(center, region.elders)
	var count := 0
	var clearance := INF
	for key in region.elders:
		for tree: Transform3D in region.elders[key]:
			var at := Vector2(tree.origin.x, tree.origin.z)
			var texel := Vector2i(((at - center) * SOIL.DENSITY + Vector2(SOIL.SIZE) * .5).floor())
			if not Rect2i(Vector2i.ZERO, SOIL.SIZE).grow(-22).has_point(texel):
				continue
			var reach: float = tree.basis.x.length() * SOIL.RADIUS.Elder + 2. / SOIL.DENSITY
			var gap := region.distance_to_floor(at, region.prologues.oren.rooms) - reach
			clearance = minf(clearance, gap)
			if roots.get_pixelv(texel).r > .4 or gap < 0.:
				push_error("Missing or encroaching Oren reflection at " + str(at))
				failed = true
				return
			count += 1
	if count == 0:
		push_error("No Oren root contacts tested")
		failed = true
	print(count, " elder contacts, minimum route clearance ", clearance)


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Expected an isolated field init frame")
		quit(1)
		return
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0])).world
	var sky := preload("res://atmosphere.gd").new()
	var camera := Camera3D.new()
	var region := Shore.new()
	root.add_child(sky)
	root.add_child(camera)
	root.add_child(region)
	sky.setup(region, camera, true)
	_check_stall(sky)
	_check_race(sky)
	region.setup(world, sky)
	_check_fishing(region, world)
	for id in region.FLOOR:
		if region.materials[id].get_shader_parameter("limestone") != (id == "sol"):
			push_error(id + " has the wrong limestone treatment")
			failed = true
	region.residents.configure(world)
	for id in ["alden", "fenn", "rook", "oren", "sol"]:
		var lean: bool = id == "sol"
		root.set_meta(PROFILE.LEAN, lean)
		var center: Vector2 = region.prologues[id].center
		region._stream_homeland(Vector3(center.x, 0, center.y))
		var ground: ShaderMaterial = region.materials[id]
		var water: ShaderMaterial = region.materials.Pool
		var field: Texture2D = ground.get_shader_parameter("canopy_or_bed")
		var area: Vector4 = water.get_shader_parameter("bed_area")
		var floor_mesh: MeshInstance3D = region._hall.get_node("Floor")
		var bed := field.get_image()
		for point in SOIL._foundation("CouncilFloor", floor_mesh.mesh):
			var foot := region._hall.transform * floor_mesh.transform * point
			var uv := (Vector2(foot.x, foot.z) - center) * SOIL.DENSITY + Vector2(SOIL.SIZE) * .5
			if bed.get_pixelv(Vector2i(uv.floor())).r > .7:
				push_error(id + " council floor is missing from the contact map")
				failed = true
				break
		if (
			field == null
			or water.get_shader_parameter("canopy_or_bed") != field
			or Vector2(area.x, area.y) != center
		):
			push_error(id + " lost the current bank field")
			failed = true
		var count := 0
		var lava := 0
		for part in region._landscape_root.get_children():
			if part is MeshInstance3D and part.material_override == water:
				count += 1
			if (
				part is MeshInstance3D and part.material_override is ShaderMaterial
				and part.material_override.shader == preload("res://caldera.gdshader")
			):
				if part.extra_cull_margin < .58:
					push_error("Missing heat shimmer bounds")
					failed = true
				lava += 1
		if lava != (1 if id == "rook" else 0):
			push_error(id + " incorrect molten surface count")
			failed = true
		if id == "oren":
			_check_elders(region, center)
		if id in ["fenn", "rook"]:
			if count != 0:
				push_error("Unexpected pool surface over " + id)
				failed = true
		elif (
			count != (15 if lean else 1)
			or water.get_shader_parameter("estuary") != region.FLOOR[id]
		):
			push_error("Incorrect surface material in " + id)
			failed = true
		print(id, " shared field ", field.get_size(), " on ", count, " water meshes")
	region._stream_homeland(Vector3.ZERO)
	if region.materials.Pool.get_shader_parameter("canopy_or_bed") != null:
		push_error("Pool retained the last district on return to camp")
		failed = true
	await process_frame
	quit(int(failed))


func _check_fishing(region: Shore, world: Dictionary) -> void:
	var count := 0
	for site in world.sites:
		if site.kind != "fish":
			continue
		count += 1
		var bank := Vector3(site.x, 0, site.z)
		var spot := region.add_fishing_pool(site.id, bank)
		var pool: MeshInstance3D = region.harvest[site.id]
		var radius := pool.mesh.get_aabb().size.z / 2.0
		if (
			spot != pool.position
			or absf(spot.x) + radius > 1.65
			or not is_equal_approx(spot.y, -.255)
			or spot.distance_to(bank) > 3.0
			or absf(spot.z) < radius + 1.25
		):
			push_error("Fishing target outside clear water at " + site.id)
			failed = true
		for boat in world.sites:
			if boat.kind == "ferry" and absf(boat.z - spot.z) < radius + 2.1:
				push_error("Ferry covers fishing target at " + site.id)
				failed = true
	if count == 0:
		push_error("No fishing banks tested")
		failed = true
	print(count, " fishing banks checked")


func _check_stall(sky: Node3D) -> void:
	var stall: Node3D = load("res://assets/camp.glb").instantiate()
	root.add_child(stall)
	var before: int = sky.surfaces.size()
	sky.fit_camp(stall)
	sky.fit_camp(stall)
	var maps := {"Kiln oak": "oak", "Waxed canvas": "twill", "Hallmarked brass": "forged"}
	var lit := false
	for mesh: MeshInstance3D in stall.find_children("*", "MeshInstance3D", true, false):
		for i in mesh.mesh.get_surface_count():
			var key := mesh.mesh.surface_get_material(i).resource_name
			var surface := mesh.get_surface_override_material(i) as ShaderMaterial
			if key == "Tallow glow":
				lit = surface.get_shader_parameter("glow").length() > 0. and surface not in sky.surfaces
				continue
			if not maps.has(key) or surface not in sky.surfaces or surface.get_shader_parameter("relief") != load("res://surfaces/%s.png" % maps[key]):
				push_error("Missing stall finish on " + key)
				failed = true
				continue
			maps.erase(key)
			for look in [1, 0]:
				sky.set_look(look)
				if not is_equal_approx(surface.get_shader_parameter("wet"), [1., .13][look]):
					push_error("Stall missed weather on " + key)
					failed = true
	if not lit or maps or sky.surfaces.size() != before + 3:
		push_error("Stall lamp or surface registration failed " + str(maps))
		failed = true
	stall.free()
	if sky.surfaces.size() != before:
		push_error("Stall finishes retained after unload")
		failed = true


func _check_race(sky: Node3D) -> void:
	var valley: Node3D = load("res://assets/mill.glb").instantiate()
	root.add_child(valley)
	sky.fit_valley(valley)
	var eye := Vector3(7., 6., -8.)
	var bridge := Vector4(0., 1., 0., 1.)
	var clear := Vector3(-5., 5., 3.)
	for slot in 4:
		sky.sightlines[slot] = bridge
		for hz: int in [30, 60, 120]:
			var dt := 1. / hz
			sky.frame_mill(eye, dt, false)
			if sky.mill_cut <= 0. or sky.mill_cut > .21:
				push_error("Abrupt mill transition")
				failed = true
			for i in hz / 4:
				sky.frame_mill(eye, dt, false)
			if sky.mill_cut != 1. or sky.mill_shell.size() != 2:
				push_error("Mill still blocks sightline %d" % slot)
				failed = true
			for material in sky.mill_shell:
				if material.get_shader_parameter("mill_cut") != 1.:
					push_error("Mill shell and lanterns out of sync")
					failed = true
			for i in hz / 2:
				sky.frame_mill(clear, dt, false)
			if sky.mill_cut != 0.:
				push_error("Mill did not return")
				failed = true
		sky.frame_mill(eye, .01, true)
		if sky.mill_cut != 1.:
			push_error("Reduced motion still animates the mill")
			failed = true
		sky.sightlines[slot] = Vector4.ZERO
		sky.frame_mill(eye, 0., false)
	if sky.mill_cut != 0. or sky.mill_blocks(Vector3(7., 10., -8.), Vector3(2., 8., -4.)):
		push_error("Mill hidden without a blocked sightline")
		failed = true
	var wheel: Node3D = valley.find_child("MillWheel", true, false)
	var hub := wheel.global_position
	if hub.distance_to(Vector3(1.2, 1.14, -4.)) > .001:
		push_error("Wheel no longer above the millrace")
		failed = true
	var jammed := wheel.basis
	if sky.turn_wheel(wheel, 1., false) or sky.spray.emitting or wheel.basis != jammed or sky.water.get_shader_parameter("paddle") != Vector2.ZERO:
		push_error("Jammed mill is still turning or throwing spray")
		failed = true
	for hz in [30, 60, 120]:
		var beats := 0
		wheel.rotation = Vector3.ZERO
		var phase := Vector2.RIGHT
		for tick in 14 * hz:
			var before := wheel.basis.inverse() * Vector3.DOWN
			if sky.turn_wheel(wheel, 1. / hz):
				beats += 1
			var axle: Vector2 = sky.water.get_shader_parameter("axle")
			var paddle: Vector2 = sky.water.get_shader_parameter("paddle")
			var motion := wheel.basis * before
			var reflected := Vector2(wheel.basis.y.y, wheel.basis.y.z)
			if (
				absf(motion.z * hz - .48) > .001
				or axle.distance_to(reflected) > .0001
				or absf(phase.angle_to(paddle) - 24. * .48 / hz) > .0001
			):
				push_error("Mill current, shaft or wake lost sync at %d Hz, tick %d" % [hz, tick])
				failed = true
				break
			phase = paddle
		if beats != 6 or not sky.spray.emitting:
			push_error("Restored wheel lost its paddle rhythm or spray")
			failed = true
		sky.turn_wheel(wheel, 0.)
		if phase != sky.water.get_shader_parameter("paddle"):
			push_error("Paused mill advanced its wake")
			failed = true
	valley.free()
