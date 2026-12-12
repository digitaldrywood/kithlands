extends SceneTree
const Pick := preload("res://field_pick.gd")


class Foe extends Node3D:
	var actor_id := "near"
	var anchor_height := 2.4
	var down := false
	var hostile := true


func _initialize() -> void:
	call_deferred("_test")


func _test() -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	var close := Foe.new()
	var far := Foe.new()
	far.actor_id = "far"
	root.add_child(close)
	root.add_child(far)
	await process_frame
	for yaw in [0., 1.57, 3.14]:
		var center := Vector3.UP * 1.2
		camera.position = center + Vector3(0, 3, 7).rotated(Vector3.UP, yaw)
		camera.look_at(center)
		far.position = -camera.global_basis.z * 3.
		var spot := camera.unproject_position(center)
		for touch in [false, true]:
			for actors in [[far, close], [close, far]]:
				assert(Pick.enemy(camera, actors, spot, 1., touch) == "near")
				close.down = true
				assert(Pick.enemy(camera, actors, spot, 1., touch) == "far")
				close.down = false
				close.hide()
				assert(Pick.enemy(camera, actors, spot, 1., touch) == "far")
				close.show()
		far.position = camera.position + camera.global_basis.z * 5.
		assert(Pick.enemy(camera, [far], spot, 1., true) == "")
		var head := camera.unproject_position(Vector3.UP * 2.)
		assert(Pick.enemy(camera, [close], head, 1., false) == "near")
		assert(Pick.enemy(camera, [close], spot + Vector2(220, 0), .315, true) == "")
		close.hostile = false
		assert(Pick.enemy(camera, [close], spot, 1., false) == "")
		close.hostile = true
	print("Projected picking passed for desktop and touch across three camera angles")
	quit()
