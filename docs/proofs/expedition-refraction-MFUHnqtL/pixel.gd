extends SceneTree

func _initialize() -> void:
	call_deferred("_run")

func _run() -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(512, 320)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var weather := preload("res://atmosphere.gd").new()
	var climate := preload("res://field_climate.gd").new()
	var camera := Camera3D.new()
	var region := preload("res://region.gd").new()
	stage.add_child(weather)
	weather.add_child(camera)
	weather.add_child(region)
	weather.setup(region, camera)
	region.setup({"areas": [], "blocks": [], "sites": [], "vault": []}, weather)
	stage.add_child(climate)
	climate.environment = weather
	climate.add_child(climate.daylight)
	climate.add_child(climate.ground_weather)
	var packet := {"minute":720,"look":"sun","weather":"Fair","place":"vale"}
	climate.update(Vector3(720.,0.,-100.),"",true,false,packet)
	for node in weather.find_children("*", "GeometryInstance3D", true, false):
		node.hide()
	var rock := MeshInstance3D.new()
	rock.mesh = region.library.Stone
	rock.material_override = region.materials.Boulder
	stage.add_child(rock)
	var target := Vector3(0., .37, 0.)
	rock.position = Vector3(0., 6., 0.)
	target.y += 6.
	camera.position = target + Vector3(0., 2., 3.)
	camera.look_at(target)
	camera.set_perspective(31., .05, 80.)
	camera.current = true
	var paint := Environment.new()
	paint.background_mode = Environment.BG_COLOR
	paint.background_color = Color("0e2026")
	paint.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	paint.ambient_light_color = Color("b5bfc9")
	paint.ambient_light_energy = .65
	camera.environment = paint
	weather.sun.light_energy = 1.72
	var blend: ShaderMaterial = region.materials.Boulder.next_pass
	print("BOULDER ",rock.mesh.get_aabb(), " ",blend.get_shader_parameter("reef_weight"))
	for sample in [2, 8]:
		RenderingServer.global_shader_parameter_set("field_tide_clock",float(sample))
		for index in 4:
			var gap: float = [1.35, 1.3, 1.235, 1.16][index]
			var lo := 0.
			var hi := 6.
			for j in 21:
				var vec := Vector3((lo+hi)*.5,-3.,-4.5)
				var offset := target-camera.position
				var depth := offset.dot(vec)/vec.length_squared()
				var radius := Vector3(.87,.46,.87) + Vector3.ONE*.65*(.30+.39*depth)
				if ((offset-vec*depth)/radius).length() > gap:
					hi = vec.x
				else:
					lo = vec.x
			var pos := camera.position + Vector3(lo,-3.,-4.5)
			RenderingServer.global_shader_parameter_set("field_lead", Vector4(pos.x,pos.y,pos.z,.65))
			for mode in ["old", "new"]:
				blend.set_shader_parameter("reef_weight",0.)
				if mode == "new":
					climate._skyline(true)
				for frame in 4:
					await RenderingServer.frame_post_draw
				var label := "%d-%s-%d" % [sample,mode,index]
				var shot := stage.get_texture().get_image()
				var result := shot.save_png(OS.get_environment("STUDIO_OUT").path_join(label+".png"))
				print(label, " ", result, " ", shot.get_pixel(235,138))
	stage.free()
	quit()
