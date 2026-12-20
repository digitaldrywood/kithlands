extends SceneTree

const Envoy := preload("res://field_envoy.gd")
const Sign := preload("res://field_sign.gd")


class Clearing:
	extends Node3D
	var region := {"footing": null}


func _initialize() -> void:
	call_deferred("_check")


func _check() -> void:
	var game := Clearing.new()
	root.add_child(game)
	var envoy := Envoy.new()
	var frame := {
		"story": {"action": "meet"},
		"combat": false,
		"envoy": {
			"id": "guide",
			"kind": "tollkeeper",
			"name": "Guide",
			"level": 1,
			"hp": 1,
			"x": 1.0,
			"z": 1.0,
			"cast": ""
		}
	}
	envoy.refresh(game, frame, Vector3.ZERO)
	var guide = envoy.guide
	if (
		envoy.meeting != frame.story.action
		or not guide.ring.visible
		or guide.rim.get_shader_parameter("hostile") != false
		or guide.ring.layers != Sign.HUD_MASK
		or guide.badge.layers != Sign.HUD_MASK
		or guide.badge.text != "Guide"
	):
		push_error("The envoy must display friendly markers on the first frame.")
		quit(1)
		return
	var camera := Camera3D.new()
	game.add_child(camera)
	var feet: Vector3 = guide.global_position
	var height: Vector3 = Vector3.UP * guide.anchor_height
	camera.position = feet + Vector3(0., 1.1, 3.)
	camera.look_at(feet + height * .5)
	for part in [.04, .54, .91]:
		var cursor := camera.unproject_position(feet + height * part)
		if envoy.pick(camera, cursor, false) != "meet":
			push_error("Missed friendly guardian at height " + str(part))
			quit(1)
			return
	var beside := camera.unproject_position(feet + Vector3.RIGHT * 1.3)
	if envoy.pick(camera, beside, true) != "":
		push_error("Adjacent ground selected the guardian")
		quit(1)
		return
	guide.badge.text = "The Cinder Tollman"
	envoy.caption(camera, [])
	var bounds := Sign.caption_bounds(camera, guide.badge)
	if not guide.badge.visible or bounds.size.y > 48.:
		push_error("Guardian caption grew past the close camera limit")
		quit(1)
		return
	envoy.caption(camera, [camera.get_viewport().get_visible_rect()])
	if guide.badge.visible:
		push_error("Guardian caption covered a reserved screen region")
		quit(1)
		return
	envoy.caption(camera, [])
	guide.rig.hide()
	var middle := camera.unproject_position(feet + height * .5)
	var nameplate := Sign.caption_bounds(camera, guide.badge).get_center()
	if envoy.pick(camera, middle, false) != "" or envoy.pick(camera, nameplate, true) != "meet":
		push_error("Covered guardian should only accept its visible nameplate")
		quit(1)
		return
	guide.rig.show()
	frame.combat = true
	envoy.refresh(game, frame, Vector3.ZERO)
	if guide.ring.visible or guide.badge.visible:
		push_error("The envoy must yield to combat cues.")
		quit(1)
		return
	frame.erase("envoy")
	envoy.refresh(game, frame, Vector3.ZERO)
	if not envoy.leaving or envoy.meeting:
		push_error("A departing envoy cannot be selected.")
		quit(1)
		return
	print("Friendly selection, combat and departure passed.")
	quit()
