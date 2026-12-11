extends Node3D
# The server supplies the walkable rectangles and exact landmarks.
# Foliage and small stones are deterministic, renderer-only dressing.
const CELL := 13.0
const KIT := preload("res://assets/region.glb")
const EARTH := preload("res://assets/region_ground.glb")
const OCCLUSION := preload("res://region.gdshader")
const FOREST := ["Alder", "Maple", "Fir", "Fir"]
const TIMBER := [
	"Inn", "Smithy", "Lodge", "Bazaar", "Cabin", "Barn", "Apothecary", "Crossing", "Banner", "Cache"
]
const TREES := ["Maple", "Alder", "Fir", "Fern", "Daisy", "Foxglove", "Tuft", "Wheat"]
const LANDMARKS := {
	"chest": "Cache",
	"forge": "Anvil",
	"mine": "Ore",
	"recruit": "Banner",
	"cook": "Kettle",
	"alchemy": "Elixirs",
	"herbs": "Foxglove",
	"gather": "Shrooms"
}
const SPECIAL := {"apple": "Apples", "apiary": "Hive", "farm": "Wheat"}
var library: Dictionary = {}
var materials: Dictionary = {}
var batches: Dictionary = {}
var rng := RandomNumberGenerator.new()
var masks: Array[Rect2] = []
var scatter: Array[Rect2] = []


func setup(world: Dictionary, weather: Node3D) -> void:
	var templates := KIT.instantiate()
	for item in templates.find_children("*", "MeshInstance3D", true, false):
		library[str(item.name)] = item.mesh
	templates.free()
	for kind in ["Ground", "Plant", "Rock", "Wood"]:
		var material := ShaderMaterial.new()
		material.shader = OCCLUSION
		material.set_shader_parameter("grain", weather.noise)
		material.set_shader_parameter("foliage", kind == "Plant")
		material.set_shader_parameter("timber", kind == "Wood")
		material.set_shader_parameter("ground", kind == "Ground")
		weather.surfaces.append(material)
		materials[kind] = material
	weather.set_look(weather.current)
	var soil := EARTH.instantiate()
	add_child(soil)
	for mesh in soil.find_children("*", "MeshInstance3D", true, false):
		mesh.material_override = materials.Ground
		mesh.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	for zone in world.areas:
		var extent := Vector2(zone.w, zone.d)
		masks.append(Rect2(Vector2(zone.x, zone.z) - extent / 2, extent).grow(0.58))
	for block in world.blocks:
		var extent := Vector2(block.w, block.d)
		scatter.append(Rect2(Vector2(block.x, block.z) - extent / 2, extent))
	for entry in world.get("decor", []):
		place(
			entry.kind, entry.x, entry.z, entry.get("size", 1.0), deg_to_rad(entry.get("angle", 0))
		)
	for site in world.sites:
		if site.id == "mint":
			continue
		var kind: String = SPECIAL.get(site.id, LANDMARKS.get(site.kind, ""))
		if not kind.is_empty():
			place(kind, site.x, site.z - 0.46, 1, 0)
	rng.seed = 507
	woods()
	riverbed()
	for i in 6:
		for k in 4:
			place("Wheat", -44 + i, -42 + k, 0.89, rng.randf() * TAU)
	for key in batches:
		var transforms: Array = batches[key]
		var kind: String = key[0]
		var instance := MultiMeshInstance3D.new()
		var mm := MultiMesh.new()
		mm.transform_format = MultiMesh.TRANSFORM_3D
		mm.mesh = library[kind]
		mm.instance_count = transforms.size()
		for i in transforms.size():
			mm.set_instance_transform(i, transforms[i])
		instance.multimesh = mm
		instance.material_override = (
			materials.Plant
			if kind in TREES
			else materials.Wood if kind in TIMBER else materials.Rock
		)
		instance.visibility_range_end = 38.0
		instance.visibility_range_end_margin = 4
		if kind in ["Tuft", "Pebbles", "Litter", "Fern", "Foxglove", "Daisy"]:
			instance.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(instance)
	batches.clear()


func place(kind: String, x: float, z: float, size: float, angle: float, h := 0.0) -> void:
	var key := [kind, floori(x / CELL), floori(z / CELL)]
	if not batches.has(key):
		batches[key] = []
	batches[key].append(
		Transform3D(Basis(Vector3.UP, angle).scaled(Vector3.ONE * size), Vector3(x, h, z))
	)


func contains(rects: Array[Rect2], p: Vector2) -> bool:
	for rect in rects:
		if rect.has_point(p):
			return true
	return false


func woods() -> void:
	for a in range(-44, 45):
		for b in range(-39, 40):
			var x := a * 2.0 + rng.randf_range(-0.8, 0.8)
			var z := b * 2.0 + rng.randf_range(-0.8, 0.8)
			if absf(x) < 1.95 or contains(scatter, Vector2(x, z)):
				continue
			var yaw := rng.randf() * TAU
			var n := rng.randf()
			if contains(masks, Vector2(x, z)):
				var kind: String = "Litter" if n < 0.53 else "Tuft" if n < 0.77 else "Pebbles"
				place(kind, x, z, rng.randf_range(0.4, 1.05), yaw, 0)
				continue
			var quarry := x - z > 48
			var scale_factor := rng.randf_range(0.7, 1.37)
			if n < (0.76 if quarry else 0.38):
				place(
					"Slate" if quarry else "Stone",
					x,
					z,
					scale_factor * (2.4 if quarry else 1.14),
					yaw
				)
			else:
				var tree: String = FOREST[rng.randi() % 4]
				if z < -23.0 and x > 0:
					tree = "Fir"
				if x < -12 and z < -10:
					tree = "Maple"
				place(tree, x, z, scale_factor, yaw)
			var herb: String = "Fern" if n > 0.44 else "Foxglove" if n < 0.2 else "Daisy"
			place(herb, x + 0.43, z + 0.13, scale_factor, yaw)
			place("Tuft", x - 0.5, z + 0.61, scale_factor, yaw)
	for i in 470:
		var x := rng.randf_range(-13, 13)
		var z := rng.randf_range(-7, 7)
		if absf(x) < 1.8 or absf(z) < 1.25 or contains(scatter, Vector2(x, z)):
			continue
		var kind: String = ["Tuft", "Fern", "Foxglove", "Litter"][rng.randi() % 4]
		place(kind, x, z, rng.randf_range(0.33, 0.87), rng.randf() * TAU)


func riverbed() -> void:
	for i in range(-240, 241):
		var z := i * 0.31
		if absf(z) < 1.53 or absf(absf(z) - 36) < 2.35:
			continue
		for side in [-1, 1]:
			if side == 1 and z < -2.4 and z > -5.7:
				continue
			var x: float = side * rng.randf_range(1.29, 1.63)
			place("Stone", x, z, rng.randf_range(0.28, 0.76), rng.randf() * TAU, -0.36)
			if i % 3 == 0:
				place("Fern", x * 1.17, z, 0.79, rng.randf() * TAU)
		if i % 9 == 0:
			place(
				"Slate",
				rng.randf_range(-1.07, 1.07),
				z,
				rng.randf_range(0.19, 0.6),
				rng.randf() * TAU,
				-0.57
			)


func follow(point: Vector3) -> void:
	for material in materials.values():
		material.set_shader_parameter("subject", point)
