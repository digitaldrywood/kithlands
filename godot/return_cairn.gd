extends Node3D

const Carving := preload("res://wild_carving.gd")
const Actor := preload("res://field_actor.gd")
const Y := Vector3.UP
const Z := Vector3.BACK
var remains: Actor
var beacon := OmniLight3D.new()


func mark(info: Dictionary, region) -> void:
	var ground = region.footing
	var stone := Carving.new("remember")
	var light := Carving.new("guide")
	var slate := ["536266", "879593", "778c85", "4a555f"]
	for i in 13:
		var at := Z.rotated(Y, TAU * i / 13.) * .55
		stone.crag(at, Vector3(.31, .18 + .09 * sin(i), .29), slate)
	stone.beam(-Y * .22, Y * .19, .58, "525963", .52, 8)
	stone.beam(Y * .19, Y * .28, .49, "a7b7af", .44, 8)
	stone.beam(Y * .28, Y * .94, .37, "495461", .25, 8)
	stone.beam(Y * .91, Y * .99, .32, "c79451", .34, 8)
	var center := Y * 1.41
	for i in 24:
		var a := Y.rotated(Z, i * TAU / 24.)
		var b := Y.rotated(Z, (i + 1) * TAU / 24.)
		stone.beam(center + a * .45, center + b * .45, .079, "aa783f")
		light.beam(center + a * .37, center + b * .37, .012, "93ffff")
	for i in 4:
		var arm := Y.rotated(Z, i * PI / 2.)
		light.beam(center, center + arm * .34, .104, "adeeea", .008)
		stone.beam(center + arm * .4, center + arm * .6, .087, "eabc72", .012)
	for i in 5:
		var base := Z.rotated(Y, (i - 2) * .49) * .48 + Y * .18
		var wick := base + Y * (.18 + .07 * cos(i * 2.))
		stone.beam(base, wick, .048, "fff3c4")
		light.beam(wick, wick + Y * .12, .034, "ffcc61", .003)
	var marker := Node3D.new()
	add_child(marker)
	marker.position = Vector3(info.grave_x + 1.35, 0., info.grave_z + .38)
	marker.position.y = ground.height(marker.position) + ground.sample(marker.position)
	for carving in [stone, light]:
		var part := MeshInstance3D.new()
		marker.add_child(part)
		part.mesh = carving.finish()
		if carving == stone:
			part.material_override = region.materials.Rock
			continue
		var surface := StandardMaterial3D.new()
		surface.vertex_color_use_as_albedo = true
		surface.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		surface.emission_enabled = true
		surface.emission = Color("7ef5ef")
		surface.emission_energy_multiplier = 2.
		part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		part.material_override = surface
	add_child(beacon)
	beacon.light_color = Color("74faff")
	beacon.omni_range = 2.35
	beacon.light_energy = 3.
	beacon.light_cull_mask |= 1 << 18


func follow(hero: Dictionary, actor: Node3D, info: Dictionary, ground, distance: float) -> void:
	beacon.position = actor.position + Y * 1.25
	if remains or distance > 20.:
		return
	var record := hero.duplicate()
	record.x = info.x
	record.z = info.z
	record.hp = 0
	remains = Actor.new()
	add_child(remains)
	remains.ground = ground
	remains.spawn(record, false)
	remains.bones.footing = remains.shoe
	remains.hide()
	remains.update(record, false, 0., null)
	remains._loss = 1.
	remains.badge.hide()
	remains.show()
