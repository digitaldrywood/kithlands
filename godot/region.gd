extends Node3D
# The server supplies the walkable rectangles and exact landmarks.
# Foliage and small stones are deterministic, renderer-only dressing.
const CELL := 13.0
const KIT := preload("res://assets/region.glb")
const VAULT := preload("res://assets/region_vault.glb")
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
const PEOPLE := {
	"warden": "Warden", "market": "Trader", "hermit": "Hermit", "shaft": "Miner", "farmer": "Weaver"
}
var villagers: Array[MeshInstance3D] = []
var harvest: Dictionary = {}
var library: Dictionary = {}
var materials: Dictionary = {}
var batches: Dictionary = {}
var rng := RandomNumberGenerator.new()
var masks: Array[Rect2] = []
var scatter: Array[Rect2] = []


func setup(world: Dictionary, weather: Node3D) -> void:
	for pack in [KIT, VAULT]:
		var templates: Node = pack.instantiate()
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
		if site.kind == "sigil":
			place("Bell", site.x, site.z - 0.4, 1.0, 0)
			lamp(site.x, site.z + 0.57, Color("ffba59"), 4)
			continue
		if site.id in ["vault_exit", "vault_return", "vault_seal"]:
			var x: float = site.x + (0.92 if site.id == "vault_return" else 0.0)
			place("Prism", x, site.z, 1.0, 0)
			place("Seal", x, site.z, 0.52, 0, 0.016)
			lamp(x, site.z, Color("4bdcff"), 3.25)
			continue
		if site.id == "mint":
			continue
		if PEOPLE.has(site.id):
			villagers.append(prop(PEOPLE[site.id], site.x, site.z - 0.38))
		var kind: String = SPECIAL.get(site.id, LANDMARKS.get(site.kind, ""))
		if kind.is_empty():
			continue
		if site.kind in ["mine", "chest", "herbs", "gather", "plant"]:
			harvest[site.id] = prop(kind, site.x, site.z - 0.46)
		else:
			place(kind, site.x, site.z - 0.46, 1, 0)
	rng.seed = 507
	woods()
	riverbed()
	settlements()
	if world.has("vault"):
		dungeon(world.vault)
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

	var t := Time.get_ticks_msec() * 0.001
	for npc in villagers:
		var diff := point - npc.position
		if diff.length_squared() > 125.0:
			continue
		npc.scale.y = 1.0 + 0.011 * sin(t * 2.9 + npc.position.x)
		if diff.length_squared() > 0.2:
			npc.rotation.y = lerp_angle(
				npc.rotation.y,
				atan2(diff.x, diff.z),
				clampf(get_process_delta_time() * 4.5, 0.0, 1.0)
			)


func prop(kind: String, x: float, z: float) -> MeshInstance3D:
	var item := MeshInstance3D.new()
	item.mesh = library[kind]
	item.material_override = materials.Rock
	item.position = Vector3(x, 0, z)
	item.visibility_range_end = 30
	add_child(item)
	return item


func refresh(data: Dictionary) -> void:
	var active: Array = data.get("available", [])
	for id in harvest:
		var item: MeshInstance3D = harvest[id]
		if id == "farm":
			item.visible = data.planted or data.ripe
			item.scale = Vector3.ONE if data.ripe else Vector3(0.63, 0.36, 0.63)
		else:
			item.visible = id in active


func lamp(x: float, z: float, tint: Color, energy: float = 1.4, height: float = 2.06) -> void:
	var glow := OmniLight3D.new()
	glow.light_color = tint
	glow.light_energy = energy
	glow.omni_range = 5.7
	glow.omni_attenuation = 1.35
	glow.position = Vector3(x, height, z)
	glow.distance_fade_enabled = true
	glow.distance_fade_begin = 22
	glow.distance_fade_length = 6
	add_child(glow)


func settlements() -> void:
	for x in range(-50, -30):
		if x in range(-45, -37):
			continue
		for z in range(-43, -37):
			place("Wheat", x, z, rng.randf_range(0.83, 1.12), rng.randf() * TAU)
	for x in [-49, -47, -37, -35, -33, -31]:
		place("Fence", x, -37.5, 1.0, 0)
	for p in [Vector2(-44, -39), Vector2(-45, -39), Vector2(-52, -38)]:
		place("Hay", p.x, p.y, 0.94, 0.17)
	for p in [Vector2(-34.6, -5), Vector2(-35.4, -5.1), Vector2(-51.8, -37.2)]:
		place("Bushel", p.x, p.y, 0.92, 0)
	for x in range(-5, 5):
		for z in range(-4, 3):
			place("Paving", -34 + (x + 0.5) * 2.28, (z + 0.5) * 1.34, 1.0, 0)
	for x in [-43.6, -38.55, -30.3, -23.76, -56.5, -38.3]:
		var z: float = -5.34 if x > -50 and x != -38.3 else -37.6
		place("Beacon", x, z, 1, 0)
		lamp(x, z, Color("ff9b43"))
	for bridge in [-36, 36]:
		for side in [-2.4, 2.4]:
			place("Beacon", side, bridge - 1.93, 1, 0)
			lamp(side, bridge - 1.93, Color("ffa549"))
	for x in [59.3, 64.7]:
		place("Rune", x, -57.8, 0.85, 0)
		lamp(x, -57.1, Color("69e6ff"), 2.6)
	for i in range(3):
		place("Track", 46, -38.6 + i * 2.4, 1, 0, -0.106)
	lamp(46, -38.8, Color("ff7631"), 4)


func dungeon(pieces: Array) -> void:
	# Build the union once. Shared edges disappear even when passages overlap.
	var tiles: Dictionary = {}
	for room in pieces:
		var origin := Vector2i(room.x - room.w * 0.5, room.z - room.d * 0.5)
		for dx in int(room.w):
			for dz in int(room.d):
				tiles[origin + Vector2i(dx, dz)] = room.kind
		if room.kind == "passage":
			arcade(room)
		else:
			chamber(room)
	var axes: Array[Vector2i] = [Vector2i.LEFT, Vector2i.RIGHT, Vector2i.UP, Vector2i.DOWN]
	for cell: Vector2i in tiles:
		var center := Vector2(cell) + Vector2(0.5, 0.5)
		var variant := rng.randi() % 4
		place("Flag%d" % variant, center.x, center.y, 1, PI * 0.5 * (rng.randi() % 4))
		for step in axes:
			if tiles.has(cell + step):
				continue
			var p := center + Vector2(step) * 0.99
			var high: bool = step in [Vector2i.UP, Vector2i.RIGHT] and tiles[cell] != "passage"
			place("Bastion" if high else "Parapet", p.x, p.y, 1, PI * 0.5 * step.x)
	var bed := MeshInstance3D.new()
	var slab := PlaneMesh.new()
	slab.size = Vector2(180, 180)
	var darkness := StandardMaterial3D.new()
	darkness.albedo_color = Color("060913")
	slab.material = darkness
	bed.mesh = slab
	bed.position = Vector3(250, -1.1, 0)
	add_child(bed)


func arcade(room: Dictionary) -> void:
	var center := Vector2(room.x, room.z)
	var along := Vector2.RIGHT if room.w > room.d else Vector2.DOWN
	var span := along.orthogonal()
	var yaw := PI * 0.5 if room.w > room.d else 0.0
	for end in [-1, 1]:
		var p := center + along * float(end) * (maxf(room.w, room.d) / 2 - 0.56)
		place("Arcade", p.x, p.y, 1, yaw)
		for side in [-1, 1]:
			var foot := p + span * float(side) * 2.49
			place("Column", foot.x, foot.y, 1, yaw)
	for side in [-1, 1]:
		var flame := center + span * float(side) * 2.5
		place("Ember", flame.x, flame.y, 1, 0, 0.89)
		lamp(flame.x, flame.y, Color("ff8a36"), 4.4)
	place("Seal", center.x, center.y, 0.46, 0, 0.011)


func chamber(room: Dictionary) -> void:
	var motifs := {
		"shrine": "Sun",
		"forge": "Forge",
		"cistern": "Tide",
		"vault": "Crown",
		"entrance": "Seal",
		"hall": "Sun"
	}
	var motif: String = motifs.get(room.kind, "Seal")
	place(motif, room.x, room.z, 1.56 if room.kind == "vault" else 1, 0, 0.007)
	var blue: bool = room.kind in ["cistern", "shrine", "vault"]
	var tint := Color("48dafa") if blue else Color("ff8639")
	for sx in [-1, 1]:
		for sz in [-1, 1]:
			var wall: float = room.z + sz * (room.d / 2 + 0.49)
			var x: float = room.x + sx * (room.w / 2 - 2)
			if sz < 0:
				place("Indigo" if blue else "Wine", room.x + sx * 3.15, wall + 0.432, 1, 0)
				place("Spirit" if blue else "Ember", x, wall + 0.56, 0.58, 0, 1.13)
			else:
				place("Spirit" if blue else "Ember", x, wall, 0.79, 0, 0.89)
			lamp(x, wall - sz * 0.85, tint, 5)
			if sz < 0:
				place("Column", room.x + sx * (room.w / 2 + 0.49), wall, 1, 0)
			var edge: float = room.x + sx * (room.w / 2 + 0.49)
			place("Column", edge, room.z + sz * 4, 1, 0)
