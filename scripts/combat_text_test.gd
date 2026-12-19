extends SceneTree
const CombatText := preload("res://combat_text.gd")


func _initialize() -> void:
	call_deferred("_test")


func _test() -> void:
	var view := SubViewport.new()
	root.add_child(view)
	var camera := Camera3D.new()
	view.add_child(camera)
	var tag := Label3D.new()
	view.add_child(tag)
	tag.pixel_size = .006
	tag.font_size = 33
	tag.outline_size = 8
	tag.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	var floating := CombatText.new()
	view.add_child(floating)
	var button := Control.new()
	view.add_child(button)
	var game := {
		"camera": camera,
		"actors": {"boss": {"badge": tag}},
		"hud": {"info": {}, "pursue": button, "target": button, "guide_bottom": 0., "journal_button": button}
	}
	for size in [Vector2i(1280, 720), Vector2i(840, 1020)]:
		view.size = size
		await process_frame
		floating.canvas = Vector2(size)
		var unit: float = size.x / 1280.
		for distance in [5., 10., 18.]:
			camera.position = Vector3(1, 2, distance)
			camera.look_at(Vector3.ZERO)
			var center := camera.unproject_position(Vector3.ZERO)
			for caption in ["Scrip, the Iron Steward  ·  8", "Seize cargo"]:
				tag.text = caption
				tag.show()
				var labels: Array[Rect2] = []
				floating._reserve_badges(game, labels)
				assert(labels.size() == 1 and labels[0].has_point(center))
				for room in [Vector2(50, 48) * unit, Vector2(64, 35) * unit]:
					floating.active.clear()
					for i in 3:
						var pos := floating._slot(center, room, game, unit)
						var rect := Rect2(pos, room)
						assert(pos.is_finite() and not rect.intersects(labels[0]))
						for item in floating.active:
							assert(not rect.intersects(item.box))
						floating.active.append({"box": rect})
					floating.active.clear()
				tag.hide()
				labels.clear()
				floating._reserve_badges(game, labels)
				assert(labels.is_empty())
	print("Combat labels cleared visible badges in both aspect ratios at three distances")
	quit()
