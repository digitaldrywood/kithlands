extends SceneTree

const Mount := preload("res://field_mount.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var folder := OS.get_environment("STUDIO_OUT")
	var stage := SubViewport.new()
	stage.size = Vector2i(340, 340)
	stage.own_world_3d = true
	stage.transparent_bg = true
	var failed := false
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283041"))
	for model in Mount.GAITS:
		if not await _summon(stage, camera, model):
			failed = true
		for limb in 2:
			var mount := Mount.new()
			stage.add_child(mount)
			assert(mount.setup(model))
			var leg = mount._legs[limb]
			for part in mount.find_children("*", "MeshInstance3D", true, false):
				if part != leg.thigh and part != leg.shin:
					part.layers = 0
			_flex(mount, leg)
			var pivot: Vector3 = leg.shin.global_position
			camera.position = pivot + Vector3.LEFT * 3.
			camera.look_at(pivot)
			camera.size = .56
			if not await _compare(stage, mount, folder, model, limb):
				failed = true
			mount.free()
	stage.free()
	quit(int(failed))


func _summon(stage: SubViewport, camera: Camera3D, model: String) -> bool:
	var mount := Mount.new()
	stage.add_child(mount)
	assert(mount.setup(model))
	mount.position.y = 7.
	for tick in 15:
		mount.advance(1. / 60., Vector3.ZERO)
	for part in mount.find_children("*", "MeshInstance3D", true, false):
		if part.material_override == mount._shade:
			part.layers = 0
	var seat := mount.seat.origin.y
	var center := mount.global_position + Vector3.UP * seat * .75
	camera.position = center + Vector3.LEFT * 5.
	camera.look_at(center)
	camera.size = 4.
	var lower := camera.unproject_position(mount.global_position + Vector3.UP * seat * .45).y
	var upper := camera.unproject_position(mount.global_position + Vector3.UP * seat * .95).y
	var full := Vector2.ZERO
	var rising := PackedByteArray()
	var valid := true
	for mode in ["full", "rise", "cancel"]:
		if mode == "rise":
			mount.reveal(.5, true)
		if mode == "cancel":
			mount.release(false)
			for tween in get_processed_tweens():
				tween.pause()
		for frame in 3:
			await RenderingServer.frame_post_draw
		var image := stage.get_texture().get_image()
		image.convert(Image.FORMAT_LA8)
		var pixels := image.get_data()
		if mode == "cancel":
			for i in range(1, pixels.size(), 2):
				if pixels[i] != rising[i]:
					push_error(model + " cancellation changed coverage")
					valid = false
					break
			continue
		var counts := Vector2.ZERO
		for y in image.get_height():
			if y > upper and y < lower:
				continue
			for x in image.get_width():
				if pixels[(y * image.get_width() + x) * 2 + 1] > 127:
					counts[0 if y >= lower else 1] += 1.
		if mode == "full":
			full = counts
			if full.x < 100. or full.y < 100.:
				push_error(model + " missing mount silhouette")
				valid = false
		else:
			rising = pixels
			var coverage := counts / full
			print(model, " lower and upper coverage ", coverage)
			valid = valid and coverage.x > .8 and coverage.y < .3
	mount.free()
	return valid


func _flex(mount: Mount, leg: Mount.Leg) -> void:
	var peak := 0.
	var delta := Vector3.BACK * (6.67 / 60.)
	for tick in 95:
		mount.position += delta
		mount.advance(1. / 60., delta)
		if tick < 45 or absf(leg.shin.rotation.x) <= peak:
			continue
		peak = absf(leg.shin.rotation.x)
	for tick in 36:
		mount.position += delta
		mount.advance(1. / 60., delta)
		if absf(leg.shin.rotation.x) < peak * .98 and tick < 35:
			continue
		break


func _compare(stage: SubViewport, mount: Mount, folder: String, model: String, limb: int) -> bool:
	var failed := false
	var body := BitMap.new()
	var outline := BitMap.new()
	for mode in ["opaque", "arrive", "depart"]:
		if mode == "arrive":
			mount.reveal(.5)
		if mode == "depart":
			mount.reveal(1.)
			mount.release(false)
			for tween in get_processed_tweens():
				tween.pause()
		for frame in 3:
			await RenderingServer.frame_post_draw
		var image := stage.get_texture().get_image()
		if mode == "opaque":
			body.create_from_image_alpha(image)
			if body.get_true_bit_count() <= 3000:
				return false
			continue
		outline.create_from_image_alpha(image)
		var outside := 0
		for y in image.get_height():
			for x in image.get_width():
				if outline.get_bit(x, y) and not body.get_bit(x, y):
					outside += 1
		var coverage := float(outline.get_true_bit_count()) / body.get_true_bit_count()
		print(model, ", ", limb, ", ", mode, ", ", outside, ", ", coverage)
		if outside > 50 or absf(coverage - (.5 if mode == "arrive" else 1.)) > .03:
			failed = true
		if folder:
			assert(image.save_png(folder.path_join("%s-%d-%s.png" % [model, limb, mode])) == OK)
	return not failed
