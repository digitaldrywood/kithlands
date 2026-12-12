extends SceneTree
## Disposable three-person camp. Test architecture occlusion against the party cutaway.
## See docs/proofs/expedition-motion/OCCLUSION.md. Never load this in a shipped scene.


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var output := OS.get_environment("OCCLUSION_OUT")
	if not output or not OS.get_environment("FIELD_PORT"):
		push_error("Set OCCLUSION_OUT and a disposable FIELD_PORT")
		quit(1)
		return
	var game := preload("res://expedition.tscn").instantiate()
	root.add_child(game)
	for i in 500:
		await process_frame
		if game.booted and game.state.get("party"):
			break
	if not game.booted or game.state.party.size() != 3:
		push_error("Start with a TestPartyFixture save")
		quit(1)
		return
	# Hold the camp sample so every camera angle sees the same patrols.
	game.link.set_process(false)
	for i in 24:
		await process_frame
	if game.curtain.visible:
		game.curtain.skip.pressed.emit()
	game.hud.hide()
	game.process_mode = Node.PROCESS_MODE_DISABLED
	var viewport := root.get_viewport_rid()
	RenderingServer.viewport_set_measure_render_time(viewport, true)
	root.use_occlusion_culling = true
	var started := Time.get_ticks_msec()
	var groups := {}
	var dims := {
		"Inn": Vector3(5.84, 4.08, 4.61),
		"Smithy": Vector3(4.36, 2.95, 4.5),
		"Lodge": Vector3(4.53, 2.76, 3.63),
		"Apothecary": Vector3(4.7, 3.46, 4.63),
		"Bazaar": Vector3(4.7, 2.79, 3.73),
		"Barn": Vector3(7.51, 3.08, 4.85),
		"Cabin": Vector3(3.13, 2.34, 2.96)
	}
	for m: MultiMeshInstance3D in game.region.find_children(
		"*", "MultiMeshInstance3D", true, false
	):
		if not m.is_visible_in_tree():
			continue
		var mm := m.multimesh
		var key = game.region.library.find_key(mm.mesh)
		if (
			key
			not in [
				"Slate", "Stone", "Inn", "Smithy", "Lodge", "Bazaar", "Cabin", "Barn", "Apothecary"
			]
		):
			continue
		for i in mm.instance_count:
			var t := m.global_transform * mm.get_instance_transform(i)
			if (t * mm.mesh.get_aabb()).size.y < 1.8:
				continue
			if key in ["Stone", "Slate"] and t.origin.distance_to(Vector3(44., 0., -33.)) > 25.:
				continue
			if key in ["Stone", "Slate"]:
				group(groups, "cliff", mm.mesh, t)
			else:
				var box := BoxMesh.new()
				box.size = dims[key] - Vector3.ONE * .16
				group(groups, "house", box, t.translated_local(Vector3.UP * dims[key].y * .5))
	for label in groups:
		print("group ", label, " ", groups[label].size())
	print("build ", Time.get_ticks_msec() - started, " ms")
	var zones := {"village": Vector3(-40.8, 0., -4.), "quarry": Vector3(44., 0., -33.)}
	var leader = game.actors[game.state.party[0].id]
	var origin: Vector3 = leader.position
	var protect := OS.get_environment("UNGUARDED") != "1"
	for zone in zones:
		var point: Vector3 = zones[zone]
		point.y = game.region.footing.height(point)
		for p in game.state.party:
			game.actors[p.id].position += point - origin
		origin = point
		game.center = point
		game._process(.016)
		for f in 65:
			await process_frame
		for i in 12:
			game.orbit = (i % 4) * PI * .5 + .36112
			game.lens = 1. if i < 8 else .315
			game.tilt = -.38 if i >= 4 and i < 8 else 0.
			game._process(.016)
			for f in 8:
				await process_frame
			# Keep proxy walls out of the party sight cones and camera fade.
			# This intentionally measures stable poses, excluding per-frame
			# rebuild overhead and any transient changes during the turn.
			if protect:
				for label in groups:
					for blocker in groups[label]:
						var bounds: AABB = blocker.get_meta("bounds")
						var eye: Vector3 = game.camera.position
						var safe := not bounds.grow(2.5).has_point(eye)
						for person in game.state.party:
							var head: Vector3 = game.actors[person.id].position + Vector3.UP * 1.02
							if bounds.grow(1.95).intersects_segment(eye, head) != null:
								safe = false
						blocker.visible = safe
			for mode in ["off", "on"] if i % 2 == 0 else ["on", "off"]:
				root.use_occlusion_culling = mode == "on"
				for f in 5:
					await process_frame
				var timings := []
				var gpu := []
				for f in 12:
					await RenderingServer.frame_post_draw
					timings.append(RenderingServer.viewport_get_measured_render_time_cpu(viewport))
					gpu.append(RenderingServer.viewport_get_measured_render_time_gpu(viewport))
				timings.sort()
				gpu.sort()
				var draws := root.get_render_info(
					Viewport.RENDER_INFO_TYPE_VISIBLE, Viewport.RENDER_INFO_DRAW_CALLS_IN_FRAME
				)
				var tris := root.get_render_info(
					Viewport.RENDER_INFO_TYPE_VISIBLE, Viewport.RENDER_INFO_PRIMITIVES_IN_FRAME
				)
				print(
					"frame ",
					zone,
					" ",
					mode,
					" ",
					i,
					" ",
					draws,
					" ",
					tris,
					" ",
					timings[6],
					" ",
					gpu[6]
				)
				root.get_texture().get_image().save_png(
					output.path_join("%s-%s-%d.png" % [zone, mode, i])
				)
	game.queue_free()
	for item in root.get_children():
		if item is OccluderInstance3D:
			item.queue_free()
	for i in 8:
		await process_frame
	quit()


var library := {}


func group(groups: Dictionary, label: String, mesh: Mesh, t: Transform3D) -> void:
	if not groups.has(label):
		groups[label] = []
	if not library.has(mesh):
		var verts := PackedVector3Array()
		var indices := PackedInt32Array()
		for i in mesh.get_surface_count():
			var a := mesh.surface_get_arrays(i)
			var offset := verts.size()
			verts.append_array(a[Mesh.ARRAY_VERTEX])
			var idx: PackedInt32Array = a[Mesh.ARRAY_INDEX]
			if idx.is_empty():
				for j in a[Mesh.ARRAY_VERTEX].size():
					indices.append(offset + j)
			else:
				for j in idx:
					indices.append(offset + j)
		print("mesh ", label, " ", indices.size() / 3)
		var data := ArrayOccluder3D.new()
		data.set_arrays(verts, indices)
		library[mesh] = data
	var oc := OccluderInstance3D.new()
	oc.occluder = library[mesh]
	oc.transform = t
	oc.set_meta("bounds", t * mesh.get_aabb())
	root.add_child(oc)
	groups[label].append(oc)
