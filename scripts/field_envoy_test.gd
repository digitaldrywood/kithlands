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
