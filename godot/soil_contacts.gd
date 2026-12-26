extends RefCounted
## Bake ambient ground contact when a homeland streams in. Only fixed
## batches participate. Harvestables and the party can move or disappear.
const SIZE := Vector2i(576, 960)
const DENSITY := 6.
const ROAD_DENSITY := 3
const ROAD_MARGIN := 6
const TABLES := [
	"rookTrace8", "miraTrace8", "miraTrace9", "brinTrace8", "brinTrace9", "kestTrace8",
	"fennTrace0", "fennTrace8", "varaTrace8", "orenTrace8", "solTrace0", "solTrace8"
]
# Soft outer radius in metres at authored scale. Trunk and post footprints
# are narrower than their branching crowns or overhanging lanterns.
const RADIUS := {
	"Fir": 1.44,
	"DatePalm": 1.48,
	"SunFan": .84,
	"Rune": .87,
	"Alder": 1.6,
	# Oren root feet reach 1.42 m with a 0.41 m flare at authored scale.
	"Elder": 1.84,
	"Maple": 1.6,
	"Rosewood": 1.65,
	"Silverleaf": 1.6,
	"Cinder": 1.55,
	"Slate": 1.36,
	"Stone": 1.33,
	"Basalt": 1.48,
	"Frost": .98,
	"Ore": .91,
	"SunkenWinch": 1.52,
	"SlagSluice": 1.66,
	"Azurite": 1.,
	"Kelp": .92,
	"Coral": 1.12,
	"Fan": 1.1,
	"Scallop": 1.25,
	"Starfish": .42,
	"PearlBed": 1.45,
	"Reeds": .65,
	"Glowcaps": 1.42,
	"Fern": .74,
	"Tuft": .5,
	"Anemone": .62,
	"Rime": .46,
	"Pyrite": .47,
	"Scoria": .43,
	"Briar": .53,
	"Clover": .45,
	"Campion": .46,
	"Straw": .47,
	"Column": 1.12,
	"Spirit": .89,
	"Beacon": .76,
	"StreetLamp": .84,
	"Banner": .66,
	"Candles": .85,
	"Votive": 1.1,
	"Bushel": 1.02,
	"Coal": 1.12,
	"Anvil": 1.03,
	"Kettle": .96,
	"Roost": .91,
	"Botanist": 1.09,
	"Elixirs": 1.05,
	"Cache": 1.1,
	"NacreLamp": .68,
	"KilnLamp": .51,
	"PilgrimLamp": .56,
	"Embers": .54,
	"Ember": .84
}

# The same field carries fixed light pools where adding hundreds of real
# lights would overflow the compatibility renderer. Positive radius in metres
# for amber, negative for turquoise. Only use actually emissive fixed props.
const POOLS := {
	"Votive": 3.4, "Embers": 1.46, "Glowcaps": -3.84, "Azurite": -3.12,
	"Scallop": -2.65, "Basalt": 3.36, "Rune": -2.18,
	"NacreLamp": -2.35, "KilnLamp": 1.85, "PilgrimLamp": 2.15
}
# The pearl sits in the open lip of the shell, forward of the hinge.
# This is the shell-local centre of the oval in art/region_origins.py.
const PEARL := Vector3(0., .413, .25)
const AZURITE_TIPS := Vector3(.0075, 1.5784, .1577)
const NEUTRAL := 128. / 255.
static var _shadows := {}
static var _lights := {}
static var _foundations := {}
static var _wall_brushes := {}


static func bake(
	center: Vector2, batches: Dictionary, houses: Dictionary = {}, market: MeshInstance3D = null
) -> Image:
	var bed := Image.create_empty(SIZE.x, SIZE.y, false, Image.FORMAT_RGBA8)
	bed.fill(Color(1., NEUTRAL, 0.))
	# Draw light first so the existing contact stamps shade both the ground
	# and its reflected light. Each channel uses the same bilinear lookup.
	var lit := _stamp(bed, center, batches, POOLS, true)
	lit = _thresholds(bed, center, batches) or lit
	_walls(bed, center, batches, houses)
	_workbenches(bed, center, batches)
	if market:
		_market_supports(bed, center, market)
	_stamp(bed, center, batches, RADIUS, false)
	bed.convert(Image.FORMAT_RG8 if lit else Image.FORMAT_R8)
	bed.generate_mipmaps()
	return bed


static func _market_supports(bed: Image, center: Vector2, market: MeshInstance3D) -> void:
	var surface := market.mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	var indices: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
	var caps := {}
	for i in range(0, indices.size(), 3):
		var hub := vertices[indices[i]]
		if hub.y > .001:
			continue
		var a := vertices[indices[i + 1]]
		var b := vertices[indices[i + 2]]
		if a.y <= .001 and b.y <= .001:
			caps[hub] = maxf(hub.distance_to(a), hub.distance_to(b))
	var supports: Array[Transform3D] = []
	for hub: Vector3 in caps:
		var radius: float = caps[hub] + .46
		supports.append(market.transform * Transform3D(Basis.from_scale(Vector3.ONE * radius), hub))
	_stamp(bed, center, {["Support", 0]: supports}, {"Support": 1.}, false)


static func _foundation(kind: String, mesh: Mesh) -> PackedVector3Array:
	if _foundations.has(kind):
		return _foundations[kind]
	var feet := {}
	for surface in mesh.get_surface_count():
		var vertices: PackedVector3Array = mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		for vertex in vertices:
			if vertex.y <= .18:
				var point := Vector2(vertex.x, vertex.z)
				feet[Vector2i((point * 3.).round())] = point
	var samples := PackedVector3Array()
	if kind in ["Eyrie", "Heartwood", "Nesthouse", "MotherTree"]:
		for point: Vector2 in feet.values():
			samples.append(Vector3(point.x, 0., point.y))
	else:
		var hull := Geometry2D.convex_hull(PackedVector2Array(feet.values()))
		var offset := 0.
		for i in range(1, hull.size()):
			var a := hull[i - 1]
			var b := hull[i]
			var length := a.distance_to(b)
			while offset < length:
				var point := a.lerp(b, offset / length)
				samples.append(Vector3(point.x, 0., point.y))
				offset += .33
			offset -= length
	_foundations[kind] = samples
	return samples


static func _walls(bed: Image, center: Vector2, batches: Dictionary, houses: Dictionary) -> void:
	for key in batches:
		var kind: String = key[0]
		if not houses.has(kind) or kind in ["Kiln", "Glasshouse", "Dispensary"]:
			continue
		var samples := _foundation(kind, houses[kind])
		for pose: Transform3D in batches[key]:
			var radius := roundi(pose.basis.x.length() * DENSITY * .86)
			var side := Vector2i.ONE * (radius * 2 + 1)
			if not _wall_brushes.has(radius):
				_wall_brushes[radius] = _brush(radius, false, false, .43)
			var brush: Image = _wall_brushes[radius]
			for point in samples:
				var world := pose * point
				var at := (Vector2(world.x, world.z) - center) * DENSITY + Vector2(SIZE) * .5
				var pos := Vector2i(at.floor()) - Vector2i.ONE * radius
				if pos.x > 0 and pos.y > 0 and pos.x + side.x < SIZE.x and pos.y + side.y < SIZE.y:
					bed.blend_rect(brush, Rect2i(Vector2i.ZERO, side), pos)


static func _workbenches(bed: Image, center: Vector2, batches: Dictionary) -> void:
	for key in batches:
		if key[0] not in TABLES:
			continue
		for item: Transform3D in batches[key]:
			var at := (Vector2(item.origin.x, item.origin.z) - center) * DENSITY + Vector2(SIZE) * .5
			var radius := ceili(item.basis.x.length() * DENSITY * 1.6)
			var pos := Vector2i(at.floor()) - Vector2i.ONE * radius
			var end := pos + Vector2i.ONE * (2 * radius + 1)
			if pos.x <= 0 or pos.y <= 0 or end.x >= SIZE.x or end.y >= SIZE.y:
				continue
			var inverse := item.basis.inverse()
			for y in range(pos.y, end.y):
				for x in range(pos.x, end.x):
					var local := inverse * Vector3(x + .5 - at.x, 0., y + .5 - at.y) / DENSITY
					var pixel := bed.get_pixel(x, y)
					var p := Vector2(local.x, local.z).abs()
					var leg := p.distance_to(Vector2(.51, .27))
					var edge := (p - Vector2(.47, .21)).max(Vector2.ZERO).length()
					var shade := .55 * (1. - smoothstep(0., .68, edge))
					shade = lerpf(shade, .97, 1. - smoothstep(.06, .32, leg))
					pixel.r *= 1. - shade
					pixel.g = lerpf(pixel.g, NEUTRAL, shade)
					bed.set_pixel(x, y, pixel)


static func _thresholds(bed: Image, center: Vector2, batches: Dictionary, density := DENSITY) -> bool:
	var size := bed.get_size()
	var lit := false
	for key in batches:
		var kind: String = key[0]
		if kind not in ["Kiln", "Glasshouse", "Dispensary"]:
			continue
		var kiln := kind == "Kiln"
		var wall := 2.04 if kiln else (2.55 if kind == "Glasshouse" else 2.33)
		for house: Transform3D in batches[key]:
			var origin := (Vector2(house.origin.x, house.origin.z) - center) * density + Vector2(size) * .5
			var scale := house.basis.x.length() * density
			var radius := ceili(scale * 5.6)
			var inverse := house.basis.inverse()
			for y in range(maxi(1, floori(origin.y) - radius), mini(size.y - 1, ceili(origin.y) + radius)):
				for x in range(maxi(1, floori(origin.x) - radius), mini(size.x - 1, ceili(origin.x) + radius)):
					var local := inverse * Vector3(x + .5 - origin.x, 0., y + .5 - origin.y) / density
					var r := local.length()
					if r > 5.6 or r < wall - .42:
						continue
					var pixel := bed.get_pixel(x, y)
					var contact := 1. - smoothstep(wall - .12, wall + .77, r)
					pixel.r *= 1. - .74 * contact
					if kiln:
						var depth := local.z - 2.18
						if depth > -.18:
							var u := local.x / (1. + .53 * maxf(depth, 0.))
							var fan := 1. - smoothstep(.59, .88, absf(u))
							var bars := .5 if density < DENSITY else smoothstep(.01, .085, absf(wrapf(u + .093, 0., .186) - .093))
							var fire := fan * (.44 + .56 * bars) * (1. - smoothstep(0., 3.05, depth))
							pixel.g = maxf(pixel.g, NEUTRAL + .46 * fire)
					else:
						var lamps := Vector2(absf(local.x) - .998, local.z - 2.39)
						var lantern := 1. - smoothstep(.24, 2.17, lamps.length())
						var panes := smoothstep(-.27, .84, -cos(14. * atan2(local.z, local.x)))
						var light := panes * (1. - smoothstep(.82, .9, local.z / r))
						light *= 1. - smoothstep(2.56, 4.9, r)
						pixel.g = minf(pixel.g, NEUTRAL - .34 * maxf(lantern, light * .68))
					bed.set_pixel(x, y, pixel)
					lit = true
	return lit


static func road_patch(center: Vector2, span: int, batches: Dictionary, fixed := {}) -> Image:
	var side := (span + ROAD_MARGIN * 2) * ROAD_DENSITY
	var patch := Image.create_empty(side, side, false, Image.FORMAT_RGBA8)
	_stamp(patch, center, batches, POOLS, true, ROAD_DENSITY)
	_stamp(patch, center, fixed, POOLS, true, ROAD_DENSITY)
	_stamp(patch, center, batches, RADIUS, false, ROAD_DENSITY)
	_stamp(patch, center, fixed, RADIUS, false, ROAD_DENSITY)
	return patch


static func cover_road(
	material: ShaderMaterial, tiles: Dictionary, center: Vector2i, span: int, houses := {}
) -> Image:
	var side := (span * 7 + ROAD_MARGIN * 2) * ROAD_DENSITY
	var bed := Image.create_empty(side, side, false, Image.FORMAT_RGBA8)
	bed.fill(Color(1., NEUTRAL, 0.))
	var cells := tiles.keys()
	cells.sort()
	for cell: Vector2i in cells:
		var patch: Image = tiles[cell].get_meta("road_patch")
		var offset := (cell - center + Vector2i(3, 3)) * span * ROAD_DENSITY
		bed.blend_rect(patch, Rect2i(Vector2i.ZERO, patch.get_size()), offset)
	var point := (Vector2(center) + Vector2.ONE * .5) * span
	_thresholds(bed, point, houses, ROAD_DENSITY)
	bed.convert(Image.FORMAT_RG8)
	bed.generate_mipmaps()
	var field: ImageTexture = material.get_shader_parameter("canopy_or_bed")
	if field:
		field.update(bed)
	else:
		material.set_shader_parameter("canopy_or_bed", ImageTexture.create_from_image(bed))
		material.set_shader_parameter("ground_spill", true)
	var uv := float(ROAD_DENSITY) / side
	material.set_shader_parameter("bed_area", Vector4(point.x, point.y, uv, uv))
	return bed


static func _stamp(
	bed: Image, center: Vector2, batches: Dictionary, radii: Dictionary, light: bool, density := DENSITY
) -> bool:
	var size := bed.get_size()
	var brushes := _lights if light else _shadows
	var stamped := false
	for key in batches:
		var kind: String = key[0]
		if not radii.has(kind):
			continue
		for item: Transform3D in batches[key]:
			var source := item * PEARL if light and kind == "Scallop" else item.origin
			var at := (
				(Vector2(source.x, source.z) - center) * density + Vector2(size) * .5
			)
			var radius := clampi(
				roundi(absf(radii[kind]) * item.basis.x.length() * density), 2, roundi((4. if light else 3.5) * density)
			)
			var pos := Vector2i(at.floor()) - Vector2i.ONE * radius
			var side := Vector2i.ONE * (2 * radius + 1)
			# Keep an unmodified border even for the low-resolution horizon. No
			# partial stamps that could smear along a clamped texture edge.
			if pos.x <= 0 or pos.y <= 0 or pos.x + side.x >= size.x or pos.y + side.y >= size.y:
				continue
			var brush_key := -radius if radii[kind] < 0 else radius
			if not brushes.has(brush_key):
				brushes[brush_key] = _brush(radius, light, brush_key < 0)
			bed.blend_rect(brushes[brush_key], Rect2i(Vector2i.ZERO, side), pos)
			stamped = true
	return stamped


static func _brush(radius: int, light: bool, cool: bool, opacity := .95) -> Image:
	var span := radius * 2 + 1
	var stamp := Image.create_empty(span, span, false, Image.FORMAT_RGBA8)
	for y in span:
		for x in span:
			var d := Vector2(x - radius, y - radius).length() / radius
			if light:
				# Point source at a third of the radius above the surface.
				var fade := (1. - smoothstep(.58, 1., d)) / pow(1. + 9. * d * d, 1.5)
				stamp.set_pixel(x, y, Color(1., 0. if cool else 1., 0., fade * .9))
			else:
				var strength := 1. - smoothstep(.1, 1., d)
				stamp.set_pixel(
					x, y, Color(0., NEUTRAL, 0., strength * minf(opacity, .26 + radius * .105))
				)
	return stamp


# Offsets match the glass and brass collars in art/origin_habitats.py.
# Each @ suffix is a bit mask of missing rails at a playable junction.
static func span_lights(batches: Dictionary, span: String, setback: float) -> Array[Transform3D]:
	var lamps: Array[Transform3D] = []
	for key in batches:
		var kind: String = key[0]
		if kind.get_slice("@", 0) != span:
			continue
		var missing := kind.get_slice("@", 1).to_int() if "@" in kind else 0
		for item: Transform3D in batches[key]:
			for side: float in [-1., 1.]:
				if missing & (1 if side < 0. else 2):
					continue
				if span == "NacreSpan":
					lamps.append(item.translated_local(Vector3(side * (2.562 + setback), .789, 0.)))
				elif span == "PilgrimSpan":
					lamps.append(item.translated_local(Vector3(side * (2.533 + setback), 1.086, 0.)))
				elif span == "KilnSpan":
					for z: float in [-1.157, .738]:
						lamps.append(item.translated_local(Vector3(side * (2.834 + setback), .823, z)))
	return lamps


static func _deposits(batches: Dictionary, kind: String) -> Array[Transform3D]:
	var out: Array[Transform3D] = []
	var bulb := PEARL if kind == "Scallop" else AZURITE_TIPS
	for key in batches:
		if key[0] == kind:
			for pose: Transform3D in batches[key]:
				out.append(pose.translated_local(bulb).scaled_local(Vector3.ONE * absf(POOLS[kind])))
	return out


static func _haze(lamps: Array[Transform3D], pearl: bool, stones: Array[Transform3D] = []) -> MultiMeshInstance3D:
	var quad := QuadMesh.new()
	quad.size = Vector2.ONE * (2.55 if pearl else 1.78)
	var mesh := MultiMesh.new()
	mesh.transform_format = MultiMesh.TRANSFORM_3D
	mesh.mesh = quad
	mesh.instance_count = lamps.size()
	for i in lamps.size():
		mesh.set_instance_transform(i, lamps[i])
	var glow := ShaderMaterial.new()
	glow.shader = preload("res://span_glow.gdshader")
	glow.set_shader_parameter("pearl", pearl)
	var haze := preload("res://bridge_lights.gd").new()
	haze.configure(lamps, pearl, stones)
	haze.name = "BridgeLights"
	haze.multimesh = mesh
	haze.material_override = glow
	haze.extra_cull_margin = 1.6
	haze.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	return haze


static func apply(region: Node3D, id: String, center: Vector2, batches: Dictionary) -> void:
	var material: ShaderMaterial = region.materials[id]
	if id == "brin":
		region.bridge_lights = _haze([], true, _deposits(batches, "Azurite"))
		region._scenery(region.bridge_lights)
	elif id in ["rook", "fenn", "sol"]:
		var pearl := id == "fenn"
		var span: String = region.TRADES.SPANS[id]
		var deck: Mesh = region.library.get(span)
		var setback := float(deck.get_meta("rail_setback", 0.)) if deck else 0.
		var lamps := span_lights(batches, span, setback)
		if not lamps.is_empty():
			var stones: Array[Transform3D] = []
			if pearl:
				stones = _deposits(batches, "Scallop")
			region.bridge_lights = _haze(lamps, pearl, stones)
			region.bridge_lights.add_doorways(batches)
			region._scenery(region.bridge_lights)
			# Keep these synthetic light anchors out of the mesh batcher.
			batches = batches.duplicate()
			batches[[span.trim_suffix("Span") + "Lamp", 0]] = lamps
	var houses := {}
	for kind in region.BIOMES[id].slice(3, 5):
		houses[kind] = region.library[kind]
	var floor_mesh := region._hall.get_node_or_null("Floor") as MeshInstance3D
	if floor_mesh:
		houses["CouncilFloor"] = floor_mesh.mesh
		batches = batches.duplicate()
		batches[["CouncilFloor", 0]] = [region._hall.transform * floor_mesh.transform]
	var market := region._landscape_root.get_node_or_null(id + "Market") as MeshInstance3D
	bind_map(material, center, bake(center, batches, houses, market))


static func vault_map(bounds: Rect2, batches: Dictionary) -> Image:
	var size := Vector2i((bounds.grow(6.).size * DENSITY).ceil())
	var bed := Image.create_empty(size.x, size.y, false, Image.FORMAT_RGBA8)
	bed.fill(Color(1., NEUTRAL, 0.))
	var center := bounds.get_center()
	_stamp(bed, center, batches, {"VaultFire": 4.5, "VaultWisp": -4.5}, true)
	_stamp(bed, center, batches, {"VaultFire": .83, "VaultWisp": .83, "Column": 1.12}, false)
	bed.convert(Image.FORMAT_RG8)
	bed.generate_mipmaps()
	return bed


static func bind_map(material: ShaderMaterial, center: Vector2, map: Image) -> void:
	var uv := Vector2.ONE * DENSITY / Vector2(map.get_size())
	material.set_shader_parameter("bed_area", Vector4(center.x, center.y, uv.x, uv.y))
	material.set_shader_parameter("canopy_or_bed", ImageTexture.create_from_image(map))
	material.set_shader_parameter("ground_spill", map.get_format() == Image.FORMAT_RG8)
