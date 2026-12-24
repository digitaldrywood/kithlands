extends SceneTree

const M := preload("res://field_mount.gd")

func _initialize():
	call_deferred("_run")

func _run():
	var folder := OS.get_environment("STUDIO_OUT")
	var stage := SubViewport.new()
	stage.size = Vector2i(340, 340)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283041"))
	for model in M.GAITS:
		for limb in 2:
			var mount := M.new()
			stage.add_child(mount)
			assert(mount.setup(model))
			var leg = mount._legs[limb]
			for part in mount.find_children("*","MeshInstance3D",true,false):
				if part != leg.thigh and part != leg.shin:
					part.layers = 0
			var peak := 0.
			var at := 0
			var delta := Vector3.BACK * (6.67 / 60.)
			for tick in 95:
				mount.position += delta
				mount.advance(1./60.,delta)
				if tick < 45 or absf(leg.shin.rotation.x) <= peak:
					continue
				peak = absf(leg.shin.rotation.x)
				at = tick
			for tick in 36:
				mount.position += delta
				mount.advance(1./60.,delta)
				if absf(leg.shin.rotation.x) < peak * .98 and tick < 35:
					continue
				var pivot: Vector3 = leg.shin.global_position
				camera.position = pivot + Vector3.LEFT * 3.
				camera.look_at(pivot)
				camera.size = .56
				for frame in 3:
					await RenderingServer.frame_post_draw
				print(model, " ", limb, " ", leg.shin.rotation.x, " ", at)
				assert(stage.get_texture().get_image().save_png(folder.path_join("%s-%d.png" % [model,limb])) == OK)
				break
			mount.free()
	stage.free()
	quit()
