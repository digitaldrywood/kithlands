extends SceneTree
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
	var party := [{"id": "0", "class_name": "Oathkeeper"}, {"id": "2", "class_name": "Springkeeper"}]
	var mend := {"kind":"mend", "amount":-19, "actor":"2", "target":"0"}
	var guard := {"kind":"guard", "amount":0, "actor":"0"}
	var tick := {"kind":"mend", "amount":-2, "passive":true, "actor":"0"}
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
	var paint: ShaderMaterial = heal.material_override
	var schools := {"Field Alchemist": 2, "Springkeeper": 0, "Oathkeeper": 1, "Unknown": 0, "Fen Druid": 3}
	for career in schools:
		party[1].class_name = career
		Bloom.land(hero, mend, true, party)
		check(paint.get_shader_parameter("school") == schools[career], career + " recipient effect")
		check(paint.get_shader_parameter("still"), career + " reduced motion")
	heal.call("_process", .28)
	var at: float = heal.get("elapsed")
	Bloom.land(hero, tick, false, party)
	check(paint.get_shader_parameter("school") == 3, "passive recovery replaced druid cast")
	check(heal.get("elapsed") == at, "passive recovery restarted a full heal")
	Bloom.land(hero, guard, true, party)
	var shield := hero.get_node("GuardResponse") as MeshInstance3D
	check(shield.get("paint").get_shader_parameter("school") == 0, "guard used healer effect")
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
	Bloom.land(hero, mend, false, party)
	check(paint.get_shader_parameter("school") == 3, "caster effect after expiry")
	heal.call("_process", 1.)
	Bloom.land(hero, tick, true, party)
	check(paint.get_shader_parameter("school") == 0, "passive recovery reused previous school")
	check(heal.visible and heal.get("paint").get_shader_parameter("subtle"), "passive pulse")
	var proc := {"kind": "technique", "actor": "0", "target": "0", "amount": 0}
	Bloom.land(hero, proc, false)
	proc.finisher = "unknown"
	Bloom.land(hero, proc, false)
	check(not hero.has_node("TalentResponse"), "ordinary technique triggered a final talent")
	var previous: MeshInstance3D
	for effect in Bloom.FINISHERS:
		proc.finisher = effect
		for quiet in [true, false]:
			Bloom.land(hero, proc, quiet)
			var active := hero.get_node("TalentResponse") as MeshInstance3D
			check(not previous or active == previous, "extra talent allocation")
			check(active.visible and active.mesh == heal.mesh and heal.visible, "replaced recovery")
			check(active.material_override.get_shader_parameter("school") == Bloom.FINISHERS[effect], effect)
			check(active.material_override.get_shader_parameter("still") == quiet, "motion " + effect)
			active.call("_process", .69)
			check(not active.visible and not active.is_processing(), "stale " + effect)
			previous = active
	hero.free()
	await process_frame
	print("Support bloom failures: ", failures)
	quit(1 if failures else 0)
