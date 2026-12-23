extends SceneTree
## A single local draw, loaded once on entry to the den.
const Court := preload("res://amber_court.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var court := Court.new()
	root.add_child(court)
	court.den = Vector3(350., 0., -44.)
	var data := {"court": "Amber Court", "party": [{"x": 350., "z": 0.}], "leader": 0}
	court.refresh(data)
	assert(not court.roots, "Built the den from a different chamber")
	data.party[0].z = -38.
	court.refresh(data)
	var roots := court.roots
	assert(roots and roots.position == court.den and roots.mesh.get_surface_count() == 1)
	assert(roots.mesh.get_faces().size() <= 13000 * 3)
	var geometry := roots.mesh.surface_get_arrays(0)
	for vertex: Vector3 in geometry[Mesh.ARRAY_VERTEX]:
		assert(vertex.is_finite())
		assert(vertex.x > 3.5 or vertex.z < -3.5, "Roots obscure the central seal")
		if vertex.y > .4:
			assert(vertex.x > 5. or vertex.z < -5., "High roots on the fighting floor")
	for normal: Vector3 in geometry[Mesh.ARRAY_NORMAL]:
		assert(normal.is_normalized())
	court.refresh(data)
	assert(court.roots == roots, "Rebuilt the mesh on the next snapshot")
	for width in [672., 688., 820., 939., 940., 1024., 1280.]:
		var box := Court.guide_box(width, 76., true)
		assert(box.position.x > 309. and box.end.x <= width - 12. and box.size.x >= 310.)
		assert(box.position.y >= (220. if width < 940. else 96.))
	_check_trees(court, data)
	_check_workshops()
	_check_caverns()
	_check_vault_fire()
	court.free()
	if DisplayServer.get_name() != "headless":
		await _wall_response()
	print("Den clearance, tree geometry, lighting and reuse passed")
	quit()


func _check_workshops() -> void:
	const Buried := preload("res://buried.gd")
	var region := preload("res://region.gd").new()
	root.add_child(region)
	region.add_child(region.residents)
	for key in ["Wood", "Rock", "Craft"]:
		region.materials[key] = StandardMaterial3D.new()
	var kit := Buried.KIT.instantiate()
	var signs := preload("res://ninth_lock.gd").SIGNS
	assert(signs.size() == 3)
	for key in signs:
		var mesh: Mesh = kit.get_node(signs[key]).mesh
		var bounds := mesh.get_aabb()
		assert(bounds.size.x > 1.9 and bounds.size.x < 2.4)
		assert(bounds.position.y * .82 + 1.39 > .4)
		assert(bounds.end.y * .82 + 1.39 > 2.7)
		assert(mesh.get_surface_count() == 1)
		print(signs[key], " triangles ", mesh.get_faces().size() / 3)
	kit.free()
	var names := {
		"foyer": "SluiceGate", "loom": "CopperLoom", "nave": "RopeHoist",
		"pool": "CloisterArcade", "flood": "UndertowIntake", "seal": "SilentDoor",
		"dawn": "DawnWatch", "dusk": "DuskWatch", "toll": "TollWindow", "choir": "ReedOrgan",
	}
	for id in names:
		var room := {"id": id, "x": 230., "z": -22., "w": 14., "d": 14.}
		var blocked := {"foyer": Vector2i(230, -30), "nave": Vector2i(235, -30), "flood": Vector2i(235, -30)}
		var bays := {}
		Buried.workshop(region, room, {blocked.get(id, Vector2i(237, -22)): "passage"}, bays)
		assert(bays.is_empty() and not region.has_node(names[id]))
		var tiles := {}
		for i in range(-2, 2):
			if id != "foyer":
				tiles[Vector2i(230 + i, -30)] = "passage"
			if id in ["foyer", "nave", "flood"]:
				tiles[Vector2i(237, -22 + i)] = "passage"
		Buried.workshop(region, room, tiles, bays)
		var model := region.get_node(names[id]) as MeshInstance3D
		assert(model and model.mesh.get_surface_count() == 1)
		assert(bays.size() == {"foyer": 4, "loom": 6, "pool": 6, "seal": 6, "choir": 6, "toll": 6}.get(id, 0))
		for cell in bays:
			assert(not tiles.has(cell))
		if id == "pool":
			var extent := model.transform * model.mesh.get_aabb()
			assert(extent.position.y < .5 and extent.end.y < 4.)
		var points := model.mesh.get_faces()
		var inside := 0.
		for point in points:
			var offset: Vector3 = model.transform * point - Vector3(room.x, 0., room.z)
			assert(offset.is_finite())
			if offset.y < 2.7:
				inside = maxf(inside, 7. - maxf(absf(offset.x), absf(offset.z)))
		print(model.name, " triangles ", points.size() / 3, " floor intrusion ", inside)
		assert(inside < .05 and points.size() < 30000)
	assert(region.door_lights.size() == 2)
	for rung in [[], ["dawn"], ["dusk"], ["dawn", "dusk"], []]:
		region.show_bells(rung)
		for id in ["dawn", "dusk"]:
			assert(region.door_lights[id].is_visible_in_tree() == (id in rung))
	region.free()


func _wall_response() -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(0., 2.1, 0.)
	camera.fov = 57.
	var light := OmniLight3D.new()
	root.add_child(light)
	light.omni_attenuation = 1.35
	light.omni_range = 5.7
	light.light_energy = 5.
	for room in ["belfry", "amber_lock_boss", "hound"]:
		var wall := preload("res://buried.gd").cavern({"id": room, "w": 14, "d": 14, "x": 0, "z": 0}, {})
		root.add_child(wall)
		light.light_color = Color("ed7333" if room == "hound" else "48dafa")
		var samples := []
		for side in [0, -1, 1]:
			light.visible = side != 0
			light.position = Vector3(side * 5., 2.1, -6.69)
			await RenderingServer.frame_post_draw
			var image := root.get_texture().get_image()
			var out := OS.get_environment("STUDIO_OUT")
			if out:
				assert(image.save_png(out.path_join("%s-%d.png" % [room, side])) == OK)
			var halves := []
			var width := image.get_width() >> 1
			for x in [0, width]:
				var half := image.get_region(Rect2i(x, 0, width, image.get_height()))
				half.resize(1, 1, Image.INTERPOLATE_LANCZOS)
				halves.append(half.get_pixel(0, 0))
			samples.append(halves)
		for index in 2:
			var lit: Color = samples[index + 1][index] - samples[0][index]
			var far: Color = samples[2 - index][index] - samples[0][index]
			print(room, " wall response ", lit, " opposite ", far)
			assert(lit.get_luminance() > .002 + far.get_luminance())
			assert(lit.r > lit.b if room == "hound" else lit.b > lit.r)
		wall.free()
	light.free()
	camera.free()


func _check_caverns() -> void:
	const Buried := preload("res://buried.gd")
	for axis: Vector2i in Buried.DIRECTIONS:
		var across := Vector2i(-axis.y, axis.x)
		var center := Vector2i(350, -44)
		var tiles := {}
		for i in range(-2, 2):
			var opening := Vector2(center) + Vector2(axis) * 7.5 + Vector2(across) * (i + .5)
			tiles[Vector2i(opening.floor())] = "passage"
		var chamber := "hound" if axis.y else ("belfry" if axis.x > 0 else "amber_lock_boss")
		var room := {"x": center.x, "z": center.y, "w": 14, "d": 14, "id": chamber}
		var wall := Buried.cavern(room, tiles)
		assert(wall.material_override.get_shader_parameter("resin") == (chamber == "hound"))
		var surface := wall.mesh.surface_get_arrays(0)
		var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var planes: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV2]
		assert(planes.size() == vertices.size())
		assert(vertices.size() == 76 * 7 * 6)
		for i in vertices.size():
			var p := Vector2(vertices[i].x, vertices[i].z)
			var plane := planes[i]
			assert(plane == planes[i - i % 3])
			assert(is_equal_approx(plane.length(), 10.) and plane.x * plane.y == 0.)
			assert(absf(p.dot(plane.normalized()) - plane.length()) < 1.4)
			assert(maxf(absf(p.x), absf(p.y)) > 8.)
			assert(p.dot(Vector2(axis)) < 8. or absf(p.dot(Vector2(across))) >= 2.)
			var n: Vector3 = surface[Mesh.ARRAY_NORMAL][i]
			assert(n.is_normalized() and n.dot(vertices[i].slide(Vector3.UP)) < 0.)
		wall.free()


func _check_trees(court, data: Dictionary) -> void:
	var region := preload("res://region.gd").new()
	court.add_child(region)
	region.add_child(region.residents)
	region.materials.Rock = StandardMaterial3D.new()
	var kit := region.VAULT.instantiate()
	for item in kit.find_children("*", "MeshInstance3D", true, false):
		region.library[str(item.name)] = item.mesh
	kit.free()
	for bit in Court.TREES.size():
		court.site(region, {"id": Court.TREES[bit], "kind": "dial", "x": 328. + bit * 22., "z": 0.})
		var lamp: MeshInstance3D = court.lamps[bit]
		assert(lamp.mesh == region.library.Ember and lamp.material_override == court.torch)
		var light := lamp.get_child(0) as OmniLight3D
		assert(light and not (light.light_cull_mask & lamp.layers))
		assert(light.light_cull_mask & 1 and light.light_energy > 0.)
		var arrays := lamp.mesh.surface_get_arrays(0)
		var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
		var height := Vector2(INF, -INF)
		var fire := 0
		for i in colors.size():
			if colors[i].r >= .97:
				var y: float = arrays[Mesh.ARRAY_VERTEX][i].y
				height = Vector2(minf(height.x, y), maxf(height.y, y))
				fire += 1
		assert(fire > 0 and fire < colors.size() and height.x < light.position.y and height.y > light.position.y)
		var crown: float = region.library.Prism.get_aabb().end.y * .68
		assert(lamp.position.y < crown and lamp.position.y > crown - .24)
	court.refresh(data)
	assert(court.shrines.is_empty(), "Distant shrines loaded inside the den")
	for bit in Court.TREES.size():
		data.party[0] = {"x":328. + bit * 22., "z":1.}
		court.refresh(data)
		assert(court.shrines.size() == bit + 1)
		var mesh: ArrayMesh = court.shrines[bit].mesh
		assert(mesh.get_surface_count() == (1 if Court.TREES[bit] == "ash_key" else 2))
		assert(mesh.get_faces().size() <= 16000 * 3)
		for surface in mesh.get_surface_count():
			var arrays := mesh.surface_get_arrays(surface)
			for point: Vector3 in arrays[Mesh.ARRAY_VERTEX]:
				assert(point.is_finite() and absf(point.x) < 3.6 and point.y < 4.8)
				assert(point.y < .35 or point.z < -.25 or absf(point.x) > .44)
			for normal: Vector3 in arrays[Mesh.ARRAY_NORMAL]:
				assert(normal.is_normalized())
	var trees: Dictionary = court.shrines.duplicate()
	for mask in 8:
		data.lights = mask
		var tracker := Court.tracker(data, {"action": "use:ash_key"}, "Sample Ash")
		var count := [0, 1, 1, 2, 1, 2, 2, 3][mask] as int
		assert(tracker == ("Sample Ash" if mask == 7 else "Trees lit    %d/3" % count))
		assert(Court.tracker(data, {"action": "use:amber_exit"}, "Leave") == "Leave")
		court.refresh(data)
		for bit in Court.TREES.size():
			assert(court.shrines[bit] == trees[bit])
			var active := (mask & (1 << bit)) != 0
			var bark: ShaderMaterial = trees[bit].mesh.surface_get_material(0)
			assert((bark.get_shader_parameter("glow") > 0.) == active)
			assert(court.lamps[bit].visible == active)


func _check_vault_fire() -> void:
	var region := preload("res://region.gd").new()
	root.add_child(region)
	region.add_child(region.residents)
	region.materials.Rock = StandardMaterial3D.new()
	var kit := region.VAULT.instantiate()
	region.library.Ember = kit.find_child("Ember", true, false).mesh
	kit.free()
	region.chamber({"kind": "vault", "x": 16., "z": 16., "w": 14., "d": 14.})
	region.arcade({"x": 16., "z": 29., "w": 4., "d": 12.})
	for key in region.batches.keys():
		if key[0] not in ["VaultFire", "VaultWisp"]:
			region.batches.erase(key)
	const Contacts := preload("res://soil_contacts.gd")
	var bounds := Rect2(9., 9., 14., 26.)
	var map := Contacts.vault_map(bounds, region.batches)
	assert(map.has_mipmaps() and map.get_format() == Image.FORMAT_RG8)
	var batches := region.batches.values()
	region.flush()
	var sources := region.find_children("*", "OmniLight3D", false, false)
	assert(sources.size() == 6)
	var cold := 0
	for stand in region.find_children("*", "MultiMeshInstance3D", false, false):
		var plumes: MultiMesh = stand.get_child(0).multimesh
		assert(plumes.instance_count == stand.multimesh.instance_count)
		var mat: ShaderMaterial = plumes.mesh.material
		for still in [true, false]:
			region._outposts.still_flames(still)
			assert(mat.get_shader_parameter("still") == still)
		var posts: Array = batches.pop_front()
		for i in plumes.instance_count:
			var base: Transform3D = posts[i]
			var fire := region._outposts.flame_pose(base).origin
			assert(fire.is_equal_approx(base * (Vector3.UP * 1.68)))
			if DisplayServer.get_name() != "headless":
				assert(stand.multimesh.get_instance_transform(i).is_equal_approx(base))
				assert(plumes.get_instance_transform(i).origin.is_equal_approx(fire))
			var nearest := sources.filter(func(light): return light.position.distance_to(fire) < .25)
			assert(nearest.size() == 1)
			var blue: bool = nearest[0].light_color.b > nearest[0].light_color.r
			assert(mat.get_shader_parameter("spirit") == blue)
			assert(stand.material_override.get_shader_parameter("spirit") == blue)
			var pixel := Vector2(map.get_size()) * .5 + (Vector2(base.origin.x, base.origin.z) - bounds.get_center()) * Contacts.DENSITY
			assert(map.get_pixelv(Vector2i(pixel)).r < .6)
			var spill := map.get_pixelv(Vector2i(pixel) + Vector2i(5, 0)).g
			assert(spill < .42 if blue else spill > .58)
			cold += int(blue)
			sources.erase(nearest[0])
	assert(sources.is_empty() and cold == 4)
	region.free()
