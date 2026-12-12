extends SceneTree
## Check the two impact shapes without a server or persistent game state.
const Bloom := preload("res://support_bloom.gd")
var failures := 0


class Recipient extends Node3D:
	var hostile := false


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var hero := Recipient.new()
	root.add_child(hero)
	var mend := {"kind":"mend", "amount":-19}
	var guard := {"kind":"guard", "amount":0}
	var tick := {"kind":"mend", "amount":-2, "passive":true}
	hero.hostile = true
	Bloom.land(hero, mend, false)
	hero.hostile = false
	Bloom.land(hero, {"kind":"hit","amount":8}, false)
	Bloom.land(hero, {"kind":"mend","amount":0}, false)
	check(not hero.has_node("MendResponse"), "hostile drain, damage or zero recovery")
	Bloom.land(hero, mend, false)
	var heal := hero.get_node("MendResponse") as MeshInstance3D
	check(heal.visible and heal.mesh.get_faces().size() == 954, "shared triangle budget")
	hero.position = Vector3(2, 0, -3)
	check(heal.global_position == hero.global_position, "effect left behind by moving recipient")
	heal.call("_process", .28)
	var at: float = heal.get("elapsed")
	Bloom.land(hero, tick, false)
	check(heal.get("elapsed") == at, "passive recovery restarted a full heal")
	Bloom.land(hero, guard, true)
	var shield := hero.get_node("GuardResponse") as MeshInstance3D
	check(heal.mesh == shield.mesh, "geometry should be shared")
	check(heal.material_override != shield.material_override, "independent effect clocks")
	check(shield.get("paint").get_shader_parameter("still"), "reduced motion not respected")
	check(shield.get("paint").get_shader_parameter("guarded"), "guard missing")
	check(not heal.get("paint").get_shader_parameter("guarded"), "guard on mend")
	for i in 30:
		Bloom.land(hero, guard, false)
		Bloom.land(hero, mend, false)
	check(heal == hero.get_node("MendResponse"), "heal allocation per hit")
	check(shield == hero.get_node("GuardResponse"), "guard allocation per hit")
	heal.call("_process", 1.)
	shield.call("_process", 1.)
	check(not heal.visible and not shield.visible, "impact visible after expiry")
	check(not heal.is_processing() and not shield.is_processing(), "idle processing")
	Bloom.land(hero, tick, true)
	check(heal.visible and heal.get("paint").get_shader_parameter("subtle"), "passive pulse")
	hero.free()
	await process_frame
	print("Support bloom failures: ", failures)
	quit(1 if failures else 0)
