extends SceneTree
const Sign := preload("res://field_sign.gd")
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
	floating.hide()
	var button := Control.new()
	view.add_child(button)
	var sheet := Control.new()
	view.add_child(sheet)
	var game := {
		"camera": camera,
		"actors": {"boss": {"badge": tag}},
		"hud": {"sheet": sheet, "info": {}, "pursue": button, "target": button, "guide_bottom": 0., "journal_button": button}
	}
	for size in [Vector2i(1280, 720), Vector2i(840, 1020)]:
		view.size = size
		await process_frame
		floating.canvas = Vector2(size)
		var unit: float = size.x / 1280.
		sheet.scale = Vector2.ONE * unit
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
			for room in [Vector2(54, 48) * unit, Vector2(70, 35) * unit]:
				camera.position = Vector3(1, 2, distance)
				camera.look_at(Vector3.ZERO)
				var hits: Array[Dictionary] = []
				for i in 3:
					var pos := floating._slot(center, room, game, unit)
					var hit := {"point": center, "box": Rect2(pos, room), "age": .12, "word": str(-30 - i)}
					floating.active.append(hit)
					hits.append(hit)
				var columns := hits.map(func(hit): return hit.box.position.x)
				tag.text = "Scrip, the Iron Steward\nSeize cargo  ·  1.3s"
				for j in 6:
					camera.look_at(Vector3(0., j * distance * .026, 0.))
					var reserved: Array[Rect2] = [Rect2(0., 0., 140., 60.)]
					Sign.cast_caption(camera, tag, reserved, size.x < 1000)
					assert(reserved.size() == 2 and tag.visible)
					var warning := reserved[1]
					if j == 0:
						assert(hits[0].box.intersects(warning))
					floating.clear_casts(game, reserved, 1)
					assert(floating.active.size() == hits.size())
					for i in hits.size():
						var hit := hits[i]
						assert(not warning.intersects(hit.box), "Cast warning obscured by damage")
						if j == 0 and room.x == 54. * unit:
							assert(is_equal_approx(hit.box.position.x, columns[i]))
						assert(hit.age == .12 and hit.word == str(-30 - i))
						for k in i:
							assert(not hit.box.intersects(hits[k].box))
				var boxes := floating.active.duplicate(true)
				var safe: Array[Rect2] = [Rect2(Vector2.ZERO, Vector2(50, 50))]
				floating.clear_casts(game, safe, 0)
				assert(floating.active == boxes)
				var packed: Array[Rect2] = [Rect2(Vector2.ZERO, floating.canvas)]
				floating.clear_casts(game, packed, 0)
				assert(floating.active.is_empty() and tag.visible)
				tag.hide()
	print("Combat labels cleared visible badges in both aspect ratios at three distances")
	quit()
