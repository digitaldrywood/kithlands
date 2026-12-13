extends SceneTree
## Run with godot --headless --path godot --script "$PWD/scripts/field_garden_test.gd" -- "$frame"
var failed := false


func _initialize() -> void:
	call_deferred("run")


func check(condition: bool, message: String) -> void:
	if not condition:
		failed = true
		push_error(message)


func run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.size() != 1:
		push_error("Pass a server init frame after --")
		quit(1)
		return
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0])).world
	var sky := preload("res://atmosphere.gd").new()
	var region := preload("res://region.gd").new()
	var camera := Camera3D.new()
	for part in [sky, region, camera]:
		root.add_child(part)
	sky.setup(region, camera, true)
	region.setup(world, sky)
	region.residents.configure(world)
	check(region.beds.size() == 4, "Expected four sites")
	var count := region.get_child_count()
	for plot in region.beds:
		var bed: Dictionary = region.beds[plot]
		var plant: MeshInstance3D = bed.plant
		var shade: ShaderMaterial = bed.soil.material_override
		var models := {}
		for seed in ["apple", "pumpkin", "sage", "flax", "blossom", "sunroot"]:
			var crop := {"id": seed, "plot": plot, "duration": 45., "watered": false}
			var height := 0.
			for remaining in [45., 20., 0.]:
				crop.remaining = remaining
				crop.ripe = remaining == 0.
				crop.watered = remaining < 45.
				var frame := {"crops": [crop]}
				region._garden.refresh(region.beds, region.library, region.materials, frame)
				var model := plant.mesh
				var box := plant.transform * model.get_aabb()
				var label := "%s %s %s" % [plot, seed, remaining]
				check(plant.visible and bed.soil.visible, label)
				check(box.position.y >= .045 and box.position.y < .2, label + str(box))
				if remaining != 20.:
					check(not models.has(model), label + " duplicated silhouette")
					models[model] = true
				else:
					check(box.size.y > height, label + " did not grow")
				height = box.size.y
				check(shade.get_shader_parameter("wet") == crop.watered, label + " water")
				check(bed.soil.mesh == bed.bed.mesh, label + " bed")
				check(shade.get_shader_parameter("footprint") != null, label + " mask")
				region._garden.refresh(region.beds, region.library, region.materials, frame)
				check(plant.mesh == model, label + " rebuilt")
			region._garden.refresh(region.beds, region.library, region.materials, {})
			check(not plant.visible and not bed.soil.visible, "Harvest left a crop")
	region._garden.refresh(region.beds, region.library, region.materials, {"ripe": true})
	check(region.beds.plot.plant.visible, "Missing legacy flax")
	check(region.get_child_count() == count, "Duplicate plants")
	print("Garden: 6 crops × 4 sites × 3 stages, harvest and legacy flax. Failed: ", failed)
	quit(1 if failed else 0)
