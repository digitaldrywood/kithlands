extends SceneTree
## Run against the source project or its disposable browser export copy.
## Pass the wilderness JSON after -- and optionally the actual frontier zip.
const EXHIBITS := preload("res://road_props.gd")
var failed := false


class Display:
	extends Node3D
	var scatter: Array[Rect2] = []
	var meshes := {}
	var placed := {}
	var materials := {"Craft": StandardMaterial3D.new(), "Rock": ShaderMaterial.new()}

	func place(key: String, x: float, z: float, amount: float, yaw: float) -> void:
		var model := prop(key, x, z)
		model.rotation.y = yaw
		model.scale = Vector3.ONE * amount

	func prop(key: String, x: float, z: float) -> MeshInstance3D:
		var model := MeshInstance3D.new()
		model.mesh = meshes.get(key)
		add_child(model)
		model.position = Vector3(x, 0, z)
		placed[key] = model
		return model


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _initialize() -> void:
	call_deferred("verify")


func _workshops(world: Dictionary, host: Display) -> void:
	var road := EXHIBITS.new()
	var bounds := {}
	for block in world.blocks:
		if block.has("hunt"):
			bounds[block.hunt] = Vector2(block.w, block.d) * .5
			road.workshop(host, block)
	check(road.workshops.size() == world.regions.size(), "Expected one workshop per district")
	for region in world.regions:
		var key: String = region.hunt.host
		if not road.workshops.has(key):
			check(false, "No workshop for " + key)
			continue
		var stand: Node3D = road.workshops[key].stand
		check(stand.get_child_count() == 0, key + " built before first approach")
		var before := PackedVector3Array()
		for done in [false, true, false]:
			road.sync([{"id": key, "steps_done": region.hunt.goal, "done": done}])
			road.follow(stand.position)
			await process_frame
			check(stand.get_child_count() == 1, "Wrong mesh count at " + key)
			var model: MeshInstance3D = stand.get_child(0)
			var data := model.mesh.surface_get_arrays(0)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var triangles := int(data[Mesh.ARRAY_INDEX].size() / 3.)
			print(key, " restored=", done, " triangles=", triangles, " ", model.mesh.get_aabb())
			check(triangles > 0 and triangles <= 3500, "Workshop triangle budget at " + key)
			check(model.has_node("GroundContact"), "Missing contact shadow at " + key)
			var floor_y := model.mesh.get_aabb().position.y
			check(floor_y >= -.06 and floor_y <= 0., "Floating or buried workshop at " + key)
			for vertex in points:
				var local := stand.basis * vertex
				if not local.is_finite() or absf(local.x) > bounds[key].x or absf(local.z) > bounds[key].y:
					check(false, "Workshop extends beyond collision at " + key)
					break
			if before.is_empty():
				before = points
			check((points != before) == done, "Wrong restoration state at " + key)
			road.follow(stand.position)
			check(stand.get_child(0) == model, "Rebuilt unchanged mesh at " + key)


func verify() -> void:
	var args := OS.get_cmdline_user_args()
	if not args:
		push_error("Pass shared/field_wilderness.json after --")
		quit(1)
		return
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var source := "res://homelands/frontier.scn"
	if args.size() > 1:
		check(ProjectSettings.load_resource_pack(args[1]), "Unable to open frontier pack")
		check(ResourceLoader.exists(source), "Frontier scene absent from pack")
	else:
		source = "res://assets/region_origins.glb"
	if failed:
		quit(1)
		return
	var scene: Node = load(source).instantiate()
	var host := Display.new()
	root.add_child(host)
	for piece: MeshInstance3D in scene.find_children("*", "MeshInstance3D", true, false):
		host.meshes[str(piece.name)] = piece.mesh
	scene.free()
	await _workshops(world, host)
	var view := EXHIBITS.new()
	for site in world.sites:
		if site.kind != "search" and site.prop.begins_with("Road"):
			view.mount(host, site)
	check(
		view.props.size() == 16 and host.placed.size() == 32, "Each station needs two unique meshes"
	)
	for item in world.wilderness.decor:
		if item[0] == "LanternWindow":
			view.window(host, item)
	check(view.glass != null, "Missing lamplighter window")
	if view.glass:
		for progress in [4, 5, 6, 0]:
			view.sync([{"id": "brine", "steps_done": progress}])
			check(view.glass.get_shader_parameter("returned") == (progress >= 5), "Wrong seventh light")
	view.connect_foundry(host, world.blocks)
	check(view.pipes != null, "Missing glass heat line")
	if view.pipes:
		for progress in [4, 5, 6, 0]:
			view.sync([{"id": "clinker", "steps_done": progress}])
			var heated: bool = progress >= 5
			check(view.pipes.get_shader_parameter("heated") == heated, "Wrong heat in glass line")
			var chimney := host.placed.RoadHearthAct.get_node("Chimney") as MultiMeshInstance3D
			check(chimney.is_visible_in_tree() == heated, "Wrong chimney state")
	var flowers := host.get_node_or_null("HartwoodWindflowers") as MeshInstance3D
	check(flowers != null and flowers.mesh != null, "Missing Hartwood flowers")
	var wreck := host.get_node_or_null("Cricket") as MeshInstance3D
	check(wreck != null and wreck.visible and wreck.mesh != null, "Missing wreck and fishing net")
	if wreck:
		var cloth := wreck.get_node_or_null("Sail") as MeshInstance3D
		check(cloth != null and cloth.material_override is ShaderMaterial, "Missing torn sail")
		check(wreck.transform.is_equal_approx(host.placed.RoadKeel.transform), "Net detached from hull")
	for key in host.placed:
		var mesh: Mesh = host.placed[key].mesh
		check(mesh != null and mesh.get_aabb().size.length() > .15, "Missing or tiny model " + key)
	for district in world.regions:
		for index in range(1, district.steps.size() - 1):
			var site: String = district.steps[index].site
			var entry := {}
			for prop in view.props:
				if prop.route == district.id and prop.index == index + 1:
					entry = prop
			if not entry:
				check(false, "Missing stage " + site)
				continue
			var part: MeshInstance3D = entry.part
			view.sync([{"id": district.id, "steps_done": index}])
			view.follow(entry.pivot)
			if entry.kind == "RoadFont":
				check(view.basin.get_shader_parameter("wick") == Vector3.ZERO, "Light before reed")
			if entry.kind == "RoadSeed":
				check(view.smoke.visible, "Cold roots before restoring the oak")
			if entry.kind in ["RoadLens", "RoadStair"]:
				check(entry.chart.get_shader_parameter("reveal") == 0., "Early stars at " + site)
			var first := part.transform
			var shown := part.visible
			check(not entry.finished, site + " completed too soon")
			view.sync([{"id": district.id, "steps_done": index + 1}])
			entry.since -= 3.0
			view.follow(entry.pivot)
			check(entry.finished and part.visible, site + " missing restoration")
			if entry.kind in ["RoadLens", "RoadStair"]:
				check(entry.chart.get_shader_parameter("reveal") == 1., "Missing stars at " + site)
			if entry.kind == "RoadStair":
				check(part.get_node("ChoirLights").multimesh.instance_count == 6, "Missing stair lights")
			if entry.kind == "RoadSeed":
				check(not view.smoke.visible, "Burning roots after planting")
			if entry.kind == "RoadFont":
				var drift: Vector3 = part.position - entry.pivot
				var wick: Vector3 = view.basin.get_shader_parameter("wick")
				check(wick.is_equal_approx(Vector3(drift.x, drift.z, 1.)), "Detached wake")
				check(part.material_override.get_shader_parameter("raft"), "Missing lantern finish")
			check(
				(
					part.transform.is_finite()
					and (not shown or not first.is_equal_approx(part.transform))
				),
				site + " did not change"
			)
			view.sync([{"id": district.id, "steps_done": district.steps.size()}])
			check(entry.finished and part.visible, site + " lost after turn-in")
	view.sync([{"id": "brine", "steps_done": 0}])
	check(not host.placed.RoadFontAct.visible, "Lantern leaked into a fresh quest")
	check(view.basin.get_shader_parameter("wick") == Vector3.ZERO, "Wake survived a fresh quest")
	host.free()
	if not failed:
		print("16 road landmarks and 32 meshes verified before, after and at turn-in in ", source)
	quit(int(failed))
