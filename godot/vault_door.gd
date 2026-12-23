extends "res://wild_carving.gd"

const GRANITE := ["585866", "696878", "77727b", "757584"]
const COPPER := "b88748"
const IRON := "3e3b46"
const SLATE := "272936"
const TONES := {"dawn": "ffb946", "dusk": "55e3ed"}


static func build(region: Node, room: Dictionary, tiles: Dictionary, bays: Dictionary) -> void:
	var edge := Vector2i(room.x + room.w * .5, room.z)
	for i in range(-3, 3):
		if tiles.has(edge + Vector2i(0, i)):
			return
	for i in range(-3, 3):
		bays[edge + Vector2i(0, i)] = "FloodCoping"
	var door := MeshInstance3D.new()
	door.name = "SilentDoor"
	door.mesh = new(room.id)._compose()
	door.material_override = region.materials.Craft
	door.position = Vector3(edge.x + 1., 0., edge.y)
	door.rotation.y = -PI * .5
	door.visibility_range_end = 40.
	region.add_child(door)
	for id in TONES:
		var light := OmniLight3D.new()
		light.name = id
		light.visible = false
		light.position = Vector3(-.83 if id == "dawn" else .83, 2.22, 1.04)
		light.light_color = Color(TONES[id])
		light.light_energy = 2.8
		light.omni_range = 2.4
		light.shadow_enabled = false
		light.distance_fade_enabled = true
		light.distance_fade_begin = 20.
		light.distance_fade_length = 5.
		door.add_child(light)
		var lens := MeshInstance3D.new()
		var jewel := SphereMesh.new()
		jewel.radius = .145
		jewel.height = .37
		jewel.radial_segments = 8
		jewel.rings = 3
		lens.mesh = jewel
		lens.position.z = -.22
		var glass := StandardMaterial3D.new()
		glass.albedo_color = light.light_color
		glass.emission_enabled = true
		glass.emission = light.light_color
		glass.emission_energy_multiplier = 2.8
		lens.material_override = glass
		light.add_child(lens)
		region.door_lights[id] = light


func _compose() -> ArrayMesh:
	slab(Vector3(0., 2., .06), Vector3(6., 4.4, .23), SLATE)
	var center := Vector3(0., 2.7, .5)
	arch(center, 1.78, .48, .66, GRANITE, 19)
	arch(center + Z * .23, 1.68, .105, .19, [COPPER, "91703c"], 23)
	for i in range(-12, 12):
		var x := (i + .5) * .14
		var height := 2.7 + sqrt(1.78 * 1.78 - x * x)
		slab(Vector3(x, height * .5, .47), Vector3(.134, height, .19), "554034" if i % 3 else "634536")
	for side: float in [-1., 1.]:
		var jamb := X * side * 2.03 + Z * .47
		for i in 6:
			slab(jamb + Y * (.225 + .45 * i), Vector3(.48, .437, .78), GRANITE[i % 4])
			slab(X * side * 2.63 + Z * .4 + Y * (.35 + i * .7), Vector3(.73, .69, .72), GRANITE[(i+2) % 4])
		for h: float in [.42, 2.64]:
			slab(jamb + Y * h, Vector3(.69, .19, .94), "8b8175")
		for h: float in [1.04, 3.04]:
			var bar := X * side * .87 + Y * h + Z * .605
			slab(bar, Vector3(1.63, .179, .09), IRON)
			for i in 5:
				var rivet := bar + X * (.33 * i - .66)
				beam(rivet, rivet + Z * .081, .046, COPPER, .036)
		var boss := Vector3(.83 * side, 2.22, .66)
		beam(boss - Z * .13, boss + Z * .04, .45, IRON, .4, 16)
		var tint: String = TONES.dawn if side < 0. else TONES.dusk
		arch(boss + Z * .08, .26, .063, .08, [tint], 18, TAU)
		for i in 12:
			var ray := X.rotated(Z, i * TAU / 12.)
			beam(boss + Z * .095 + ray * .34, boss + Z * .095 + ray * (.57 if i % 3 == 0 else .43), .035, COPPER, .012)
		slab(boss - X * side * .766, Vector3(.08, 3.6, .065), COPPER)
	slab(center + Y * 2.04, Vector3(.45, .7, .93), "9d927c")
	return finish()
