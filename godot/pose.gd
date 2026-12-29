extends RefCounted


# Animate pivot meshes inside the imported scene, leaving the root free for navigation.
static func blink(beat: float, interval: float) -> float:
	if interval <= .205 and beat > .1 and beat - interval < .075:
		return 1.
	return smoothstep(0., .075, beat) * (1. - smoothstep(.1, .205, beat))


static func reply_nod(since: float, phase: float) -> float:
	var beat := since * (1. + .08 * sin(phase))
	var dip := smoothstep(.025, .244, beat) * (1. - smoothstep(.27, .59, beat))
	var settle := smoothstep(.46, .63, beat) * (1. - smoothstep(.63, .82, beat))
	return (.165 + .018 * cos(phase)) * dip - .017 * settle


static func reply_expression(eyes: MeshInstance3D, since: float, phase: float) -> void:
	if eyes.get_blend_shape_count() < 5:
		return
	var beat := since * (1. + .08 * sin(phase))
	var lift := smoothstep(.045, .285, beat) * (1. - smoothstep(.41, .805, beat))
	eyes.set_blend_shape_value(4, lift)


static func pose(actor: Node3D, time: float, walking: bool, attack: float, bat: bool) -> void:
	if bat:
		var body := actor.find_child("Flitter", true, false) as Node3D
		var beat := sin(time * 16.0)
		body.position.y = sin(time * 8.0) * 0.09 - attack * 0.14
		body.rotation.x = attack * 0.31
		body.rotation.z = sin(time * 3.0) * 0.08
		body.get_node("WingL").rotation.z = -beat * 0.65
		body.get_node("WingR").rotation.z = beat * 0.65
		return

	traveler_pose(actor, time, time * 10.5, 1. if walking else 0., attack)


static func traveler_pose(actor: Node3D, time: float, phase: float, weight: float, attack := 0.) -> void:
	var traveler := actor.find_child("Traveler", true, false) as Node3D
	var step := sin(phase) * weight
	var breath := _breathe(traveler, time, step, attack)
	traveler.position.y = -0.072 * step * step
	traveler.rotation.y = step * 0.08 - attack * 0.31
	var tail := traveler.get_node_or_null("Tail") as Node3D
	if tail:
		traveler.position.y = 0.12 + breath * 0.055
		traveler.rotation.x = lerpf(.03, .24, weight)
		tail.rotation.y = sin(time * 5.4) * lerpf(.17, .39, weight)
		tail.rotation.x = 0.08 + breath * 0.075
		tail.get_node("Fluke").rotation.y = sin(time * 5.4 - 1.25) * 0.35
		tail.get_node("Fluke").rotation.x = cos(time * 4.8) * 0.18
	for side in ["L", "R"]:
		var sign_side := 1.0 if side == "L" else -1.0
		var stride := step * sign_side
		var bend := maxf(0, cos(phase) * sign_side) * 0.72 * weight
		if not tail:
			var thigh := traveler.get_node("Thigh" + side) as Node3D
			thigh.rotation.x = stride * 0.44 - bend * 0.6
			thigh.get_node("Boot" + side).rotation.x = bend
		var arm := traveler.get_node("Glove" + side) as Node3D
		arm.rotation.x = -stride * 0.43 - attack * (1.48 if side == "R" else 0.14)
		var elbow := -0.13 - absf(stride) * 0.15
		arm.get_node("Wrist" + side).rotation.x = elbow - (attack * 1.26 if side == "L" else 0.0)


static func planted_greeting(body: Node3D, time: float) -> void:
	body.position.y = 0.
	body.get_node(^"GloveR").rotation.x = 0.
	body.get_node(^"GloveR/WristR").rotation.x = -.13
	_breathe(body, time, 0., 0.)


static func _breathe(traveler: Node3D, time: float, step: float, attack: float) -> float:
	var breath := sin(time * 3.2)
	traveler.get_node(^"Cowl").rotation.x = breath * 0.036 + attack * 0.10
	var cloth := traveler.get_node(^"Mantle") as Node3D
	cloth.rotation.x = 0.042 * breath + absf(step) * 0.081 + attack * 0.19
	cloth.rotation.z = 0.048 * sin(time * 3.2 + 0.85) + step * 0.053
	return breath
