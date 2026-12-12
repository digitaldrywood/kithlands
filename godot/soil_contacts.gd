extends RefCounted
## Bake ambient ground contact when a homeland streams in. Only fixed
## batches participate. Harvestables and the party can move or disappear.
const SIZE := Vector2i(576, 960)
const DENSITY := 6.
# Soft outer radius in metres at authored scale. Trunk and post footprints
# are narrower than their branching crowns or overhanging lanterns.
const RADIUS := {
	"Fir": 1.44,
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
	"Embers": .54,
	"Ember": .84
}

# The same field carries fixed light pools where adding hundreds of real
# lights would overflow the compatibility renderer. Positive radius in metres
# for amber, negative for turquoise. Only use actually emissive fixed props.
const POOLS := {
	"Votive": 3.4, "Embers": 1.46, "Glowcaps": -3.84, "Azurite": -3.12,
	"Scallop": -2.65, "Basalt": 3.36,
	"NacreLamp": -2.35, "KilnLamp": 1.85
}
# The pearl sits in the open lip of the shell, forward of the hinge.
# This is the shell-local centre of the oval in art/region_origins.py.
const PEARL := Vector3(0., .413, .25)
const NEUTRAL := 128. / 255.


static func bake(center: Vector2, batches: Dictionary) -> Image:
	var bed := Image.create_empty(SIZE.x, SIZE.y, false, Image.FORMAT_RGBA8)
	bed.fill(Color(1., NEUTRAL, 0.))
	# Draw light first so the existing contact stamps shade both the ground
	# and its reflected light. Each channel uses the same bilinear lookup.
	var lit := _stamp(bed, center, batches, POOLS, true)
	_stamp(bed, center, batches, RADIUS, false)
	bed.convert(Image.FORMAT_RG8 if lit else Image.FORMAT_R8)
	bed.generate_mipmaps()
	return bed


static func _stamp(
	bed: Image, center: Vector2, batches: Dictionary, radii: Dictionary, light: bool
) -> bool:
	var brushes := {}
	for key in batches:
		var kind: String = key[0]
		if not radii.has(kind):
			continue
		for item: Transform3D in batches[key]:
			var source := item * PEARL if light and kind == "Scallop" else item.origin
			var at := (
				(Vector2(source.x, source.z) - center) * DENSITY + Vector2(SIZE) * .5
			)
			var radius := clampi(
				roundi(absf(radii[kind]) * item.basis.x.length() * DENSITY), 2, 24 if light else 21
			)
			var pos := Vector2i(at.floor()) - Vector2i.ONE * radius
			var side := Vector2i.ONE * (2 * radius + 1)
			# Keep an unmodified border even for the low-resolution horizon. No
			# partial stamps that could smear along a clamped texture edge.
			if pos.x <= 0 or pos.y <= 0 or pos.x + side.x >= SIZE.x or pos.y + side.y >= SIZE.y:
				continue
			var brush_key := -radius if radii[kind] < 0 else radius
			if not brushes.has(brush_key):
				brushes[brush_key] = _brush(radius, light, brush_key < 0)
			bed.blend_rect(brushes[brush_key], Rect2i(Vector2i.ZERO, side), pos)
	return not brushes.is_empty()


static func _brush(radius: int, light: bool, cool: bool) -> Image:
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
					x, y, Color(0., NEUTRAL, 0., strength * minf(.95, .26 + radius * .105))
				)
	return stamp


# Offsets match the glass and brass collars in art/origin_habitats.py.
# Each @ suffix is a bit mask of missing rails at a playable junction.
static func span_lights(batches: Dictionary, span: String) -> Array[Transform3D]:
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
					lamps.append(item.translated_local(Vector3(side * 2.562, .789, 0.)))
				else:
					for z: float in [-1.157, .738]:
						lamps.append(item.translated_local(Vector3(side * 2.834, .823, z)))
	return lamps


static func _haze(lamps: Array[Transform3D], pearl: bool) -> MultiMeshInstance3D:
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
	haze.configure(lamps, pearl)
	haze.name = "BridgeLights"
	haze.multimesh = mesh
	haze.material_override = glow
	haze.extra_cull_margin = 1.6
	haze.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	return haze


static func apply(region: Node3D, id: String, center: Vector2, batches: Dictionary) -> void:
	var material: ShaderMaterial = region.materials[id]
	if id in ["rook", "fenn"]:
		var pearl := id == "fenn"
		var lamps := span_lights(batches, "NacreSpan" if pearl else "KilnSpan")
		if not lamps.is_empty():
			region.bridge_lights = _haze(lamps, pearl)
			region._scenery(region.bridge_lights)
			# Keep these synthetic light anchors out of the mesh batcher.
			batches = batches.duplicate()
			batches[["NacreLamp" if pearl else "KilnLamp", 0]] = lamps
	var map := bake(center, batches)
	var uv := Vector2.ONE * DENSITY / Vector2(SIZE)
	material.set_shader_parameter("bed_area", Vector4(center.x, center.y, uv.x, uv.y))
	material.set_shader_parameter("canopy_or_bed", ImageTexture.create_from_image(map))
	material.set_shader_parameter("ground_spill", map.get_format() == Image.FORMAT_RG8)
