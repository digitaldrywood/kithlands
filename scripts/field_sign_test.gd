extends SceneTree
const Sign := preload("res://field_sign.gd")


class Member:
	extends Node3D
	var anchor_height := 2.4


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(0, 1.5, 4)
	camera.current = true
	var actor := Member.new()
	root.add_child(actor)
	var site := {"kind": "npc", "x": 0., "z": 0., "name": "Instructor"}
	var marker := Sign.new()
	root.add_child(marker)
	marker.prepare(site)
	var objective := "Follow the tide"
	var party := [{"id": "lead"}]
	var actors := {"lead": actor}
	var areas := Sign.clearances(camera, party, actors)
	marker.present(camera, site, objective, true, areas)
	assert(marker.text == "" and marker.badge.visible and not marker.badge.no_depth_test)
	actor.position.x = 3.
	areas = Sign.clearances(camera, party, actors)
	marker.present(camera, site, objective, true, areas)
	assert(marker.text == objective and not marker.badge.visible)
	# Another landmark in the same place should not layer text on text.
	marker.present(camera, site, objective, true, areas)
	assert(marker.text == "" and marker.badge.visible)
	var instructor := Label3D.new()
	root.add_child(instructor)
	instructor.font_size = 32
	instructor.text = "Instructor"
	instructor.position = Vector3(0., 1.5, 2.)
	Sign.instructor(instructor, camera)
	assert(instructor.visible and instructor.pixel_size < .007)
	var cursor := camera.unproject_position(instructor.global_position)
	var host := {"cue": instructor}
	assert(Sign.resident_page([host], camera, cursor) == "circle")
	host.exchange = true
	assert(Sign.resident_page([host], camera, cursor) == "exchange")
	var lesson := {"nameplate": instructor}
	assert(Sign.resident_page([lesson], camera, cursor) == "mentor")
	assert(Sign.resident_page([lesson], camera, cursor + Vector2.DOWN * 55) == "")
	instructor.position.y = 4.
	Sign.instructor(instructor, camera)
	assert(not instructor.visible)
	assert(Sign.resident_page([lesson], camera, cursor) == "")
	print("Landmark captions clear actors and labels, instructor size and cropping passed")
	quit()
