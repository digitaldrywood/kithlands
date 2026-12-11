extends RefCounted

# Animate pivot meshes inside the imported scene, leaving the root free for navigation.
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

	var traveler := actor.find_child("Traveler", true, false) as Node3D
	var step := sin(time * 12.0) if walking else 0.0
	var breath := sin(time * 3.2)
	traveler.position.y = -0.048 * step * step
	traveler.rotation.y = step * 0.095 - attack * 0.36
	traveler.get_node("Cowl").rotation.x = breath * 0.036 + attack * 0.10
	traveler.get_node("BootL").rotation.x = step * 0.48
	traveler.get_node("BootR").rotation.x = -step * 0.48
	traveler.get_node("GloveL").rotation.x = step * 0.46 - attack * 1.1
	traveler.get_node("GloveR").rotation.x = -step * 0.46 - attack * 1.6
	traveler.get_node("Mantle").rotation.x = 0.055 * breath + absf(step) * 0.28 + attack * 0.25
