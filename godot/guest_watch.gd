extends RefCounted
## Keep the plinth in the square when the neighbours take a step or turn.
const SIGN := preload("res://guest_sign.gd")


static func _raise(a: Dictionary, pick: int):
	var sign := MeshInstance3D.new()
	sign.name = "GuestWork"
	sign.mesh = SIGN.new(a.square).plinth()
	sign.top_level = true
	a.rig.add_child(sign)
	var metal := StandardMaterial3D.new()
	metal.vertex_color_use_as_albedo = true
	metal.cull_mode = BaseMaterial3D.CULL_DISABLED
	metal.albedo_color = Color("dbcbbf")
	metal.roughness = .57
	metal.metallic = .32
	sign.material_override = metal
	var moving := MeshInstance3D.new()
	moving.name = "Vane"
	var tint: String = a.visitor.choices[pick].tint
	moving.mesh = SIGN.new(a.square).vane(a.custom.works[pick].form, tint)
	var finish := metal.duplicate() as StandardMaterial3D
	finish.emission_enabled = true
	finish.emission = Color(tint)
	moving.material_override = finish
	sign.add_child(moving)
	moving.position.y = 2.23
	a.sign = sign
	a.vane = moving


static func tend(a: Dictionary, report: Dictionary, clock: float, watch: int) -> bool:
	if not a.has("custom"):
		return false
	var active: bool = watch == int(a.custom.watch)
	var open: bool = a.square in report.get("openings", [])
	if a.side < 0:
		var invite: bool = (
			report.get("place") == a.square
			and not report.get("work", {}).get("command", "").is_empty()
		)
		if invite and not a.cue.visible:
			a.cue.text = (
				"Sky   ·   Exchange"
				if DisplayServer.is_touchscreen_available()
				else "Exchange   ·   L"
			)
			a.cue.visible = true
		if open and not a.has("sign"):
			var pick := -int(report.get("mementos", {}).get(a.custom.source, 0)) - 1
			if pick in [0, 1]:
				_raise(a, pick)
		if a.has("sign"):
			a.sign.visible = open
			a.sign.position = Vector3(a.home.x + .74, a.rig.position.y, a.home.z - .5)
			var drift := .26 + .17 * sin(clock * .77)
			var wind := .18 if active else .07
			a.vane.rotation = Vector3(
				-.21,
				-.36 + wind * sin(clock * 1.17),
				drift * sin(clock * 1.94 if active else clock * .54)
			)
			a.vane.material_override.emission_energy_multiplier = (
				(.145 if active else .035) + (.075 if watch >= 2 else 0.)
			)
	return open and active
