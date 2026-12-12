extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_support_test.gd"

const ACTOR := preload("res://field_actor.gd")
const STEP := 1. / 60.
var failed := false
var drift := 0.
var min_block := 1.
var change := 0.
var builds := 0
var widest := {}


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failed = true


func _run() -> void:
	var data := ProjectSettings.globalize_path("res://../shared/field_roster.json")
	var roster: Array = JSON.parse_string(FileAccess.get_file_as_string(data))
	var classes := {}
	for row in roster:
		classes[row.trait] = row
	for hero in roster:
		for trait_name in hero.paths:
			var card: Dictionary = classes[trait_name].duplicate()
			if card.role == "DPS":
				continue
			card.starter_armor = card.get("starter_armor", card.armor_type)
			_check_build(hero.id, card)
			builds += 1
	print(
		(
			"Support builds %d, minimum shield forward %.3f, peak wrist turn %.2f rad, slide %.6f m"
			% [builds, min_block, change, drift]
		)
	)
	print("Maximum palm-to-prop distance in mm ", widest)
	check(builds == 18, "Missing classes")
	check(min_block > .65, "Guard turned shield away")
	check(drift < .002, "A planted ankle slipped")
	check(change < .42, "Sudden wrist turn")
	quit(1 if failed else 0)


func _check_build(id: String, card: Dictionary) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	a.set_process(false)
	a.spawn({"id": "0", "hero_id": id, "x": 0., "z": 0.}, false)
	var bones: Skeleton3D = a.bones
	var build := id + "/" + str(card.title)
	var guarding: bool = card.role == "Tank"
	a.facing_target = true
	a.aim = Vector3.BACK
	var gear := {
		"equipped": true, "role": card.role, "slot": "off_hand", "rarity": "rare", "level": 9
	}
	for kit in [[], [gear]]:
		a.attire.refresh(kit, card.role, card.title, card)
		if kit:
			_grip(a.attire.relics.harness._left, card.title)
		for grade in [-.16, .16]:
			bones.footing = func(p: Vector3) -> float: return p.z * grade
			for i in 65:
				a._process(STEP)
			var feet := {}
			for leg in bones._legs:
				feet[leg.foot] = bones.get_bone_global_pose(leg.foot).origin
			var wrist := bones.find_bone("WristL")
			var previous := bones.get_bone_pose_rotation(wrist)
			a.gesture("guard" if guarding else "mend")
			a.gesture("technique")
			for frame in 55:
				a._process(STEP)
				var current := bones.get_bone_pose_rotation(wrist)
				change = maxf(change, previous.angle_to(current))
				previous = current
				for foot in feet:
					var now := bones.get_bone_global_pose(foot).origin
					drift = maxf(drift, now.distance_to(feet[foot]))
				if frame == 14:
					check(bones.support.weight > .95 and a.attack == 0., build + " lost gesture")
					if guarding and kit:
						var shield: MeshInstance3D = a.attire.relics.harness._left
						check(shield.visible, build + " missing shield")
						var normal := shield.global_basis.z.normalized()
						min_block = minf(min_block, normal.dot(a.global_basis.z))
			check(
				bones.support.weight == 0. and bones.support.hips.is_zero_approx(),
				build + " stalled"
			)
	a.gesture("attack")
	a._process(STEP)
	var clock := a.attack
	a.gesture("mend")
	check(a.attack == clock and clock > 0., build + " interrupted attack")
	a.free()


func _grip(item: MeshInstance3D, title: String) -> void:
	var faces := item.mesh.get_faces()
	var palm := item.transform.affine_inverse() * Vector3(-.024, -.323, .132)
	var gap := INF
	for i in range(0, faces.size(), 3):
		for j in 3:
			var p := Geometry3D.get_closest_point_to_segment(
				palm, faces[i + j], faces[i + (j + 1) % 3]
			)
			gap = minf(gap, p.distance_to(palm))
	widest[title] = maxf(widest.get(title, 0.), snappedf(gap * 1000, .1))
	check(gap < .03, title + " off-hand disconnected")
