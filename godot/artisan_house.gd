extends "res://council_house.gd"
## One local shop kit. Entrances, NPCs and facilities come from the same
## navigable world as the council. All animation and lighting here are local.
const KIT := preload("res://assets/artisan.glb")
const TEXTILES := {
	"alden": ["Copper", "c58237"],
	"rook": ["Ash", "b84423"],
	"mira": ["Jade", "e995b4"],
	"brin": ["Ash", "528cb3"],
	"kest": ["Copper", "67a973"],
	"fenn": ["Jade", "4cbfca"],
	"vara": ["Ash", "a0abdc"],
	"oren": ["Jade", "9da945"],
	"sol": ["Copper", "cb6653"]
}
var awning: MeshInstance3D
var flame: OmniLight3D
var ornament: MeshInstance3D
var turning := false


func open_shop(
	id: String, chapter: Dictionary, library: Dictionary, materials: Dictionary
) -> Vector2:
	var center := Vector2.ZERO
	var sill := Vector2.ZERO
	for room in chapter.rooms:
		if room.key == "shop":
			center = room.rect.get_center()
		elif room.key == "porch":
			sill = room.rect.get_center()
	position = Vector3(center.x, 0, center.y)
	rotation.y = atan2(sill.x - center.x, sill.y - center.y)
	var kit := KIT.instantiate()
	var colors: Array = TEXTILES[id]
	var station: String = chapter.bench.kind
	var sections := [
		"Door",
		"Left",
		"Right",
		"Rear",
		"Planks",
		"Goods",
		"Home",
		"Silk",
		"Rug",
		station,
		colors[0]
	]
	sections.append(id + "Trade")
	for section in sections:
		var piece := kit.get_node(section) as MeshInstance3D
		piece.owner = null
		piece.reparent(self, false)
		piece.material_override = (
			materials.Rock if section in ["forge", "alchemy", "cook", "Ash"] else materials.Wood
		)
		if section in CUT:
			walls[section] = piece
		elif section == colors[0]:
			roof = piece
		elif section in ["Silk", "Rug"]:
			if section == "Silk":
				awning = piece
			var dyed := StandardMaterial3D.new()
			dyed.albedo_color = Color(colors[1]).darkened(.37 if section == "Rug" else .1)
			dyed.vertex_color_use_as_albedo = true
			dyed.cull_mode = BaseMaterial3D.CULL_DISABLED
			dyed.roughness = .89
			piece.material_override = dyed
	kit.free()
	# Culture-specific pieces on the back wall identify goods at play distance.
	for i in 3:
		var prop := MeshInstance3D.new()
		prop.mesh = library[BENCHES[id][i]]
		prop.material_override = materials.Rock
		add_child(prop)
		var bounds := prop.mesh.get_aabb()
		var factor := minf(1.1, 1.14 / maxf(bounds.size.x, bounds.size.z))
		factor = minf(factor, 1.25 / maxf(bounds.size.y, .001))
		prop.scale = Vector3.ONE * factor
		prop.position = (
			Vector3(2.16, 0, -3.13)
			if i == 0
			else Vector3(-3.551, 0, 2.314) if i == 1 else Vector3(3.54, 0, 2.274)
		)
		prop.position -= (
			Vector3(bounds.get_center().x, bounds.position.y, bounds.get_center().z) * factor
		)
		if i == 0:
			ornament = prop
			turning = id == "alden"
	flame = OmniLight3D.new()
	add_child(flame)
	flame.position = Vector3(2.24, 2.28, -.35)
	flame.light_color = Color("77fff9") if station == "alchemy" else Color("ffb25a")
	flame.omni_range = 5.4
	var lamp := OmniLight3D.new()
	add_child(lamp)
	lamp.position = Vector3(-2.15, 2.34, .04)
	lamp.light_color = Color("ffdbb2")
	lamp.light_energy = 4.8
	lamp.omni_range = 6.3
	return center


func follow(point: Vector3) -> void:
	super.follow(point)
	awning.visible = not inside
	if inside:
		var t := Time.get_ticks_msec() * .001
		flame.light_energy = 4.1 + .23 * sin(t * 6.8) + .13 * cos(t * 10.1)
		if turning:
			ornament.rotation.z = t * .37
	else:
		flame.light_energy = 1.8
