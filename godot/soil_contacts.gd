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
	"Embers": .54,
	"Ember": .84
}


static func bake(center: Vector2, batches: Dictionary) -> Image:
	var bed := Image.create_empty(SIZE.x, SIZE.y, false, Image.FORMAT_RGBA8)
	bed.fill(Color.WHITE)
	var brushes := {}
	for key in batches:
		var kind: String = key[0]
		if not RADIUS.has(kind):
			continue
		for item: Transform3D in batches[key]:
			var at := (
				(Vector2(item.origin.x, item.origin.z) - center) * DENSITY + Vector2(SIZE) * .5
			)
			var radius := clampi(roundi(RADIUS[kind] * item.basis.x.length() * DENSITY), 2, 21)
			var pos := Vector2i(at.floor()) - Vector2i.ONE * radius
			var side := Vector2i.ONE * (2 * radius + 1)
			# Keep a white border even for the low-resolution horizon. No
			# partial stamps that could smear along a clamped texture edge.
			if pos.x <= 0 or pos.y <= 0 or pos.x + side.x >= SIZE.x or pos.y + side.y >= SIZE.y:
				continue
			if not brushes.has(radius):
				brushes[radius] = _brush(radius)
			bed.blend_rect(brushes[radius], Rect2i(Vector2i.ZERO, side), pos)
	bed.convert(Image.FORMAT_R8)
	bed.generate_mipmaps()
	return bed


static func _brush(radius: int) -> Image:
	var span := radius * 2 + 1
	var stamp := Image.create_empty(span, span, false, Image.FORMAT_RGBA8)
	for y in span:
		for x in span:
			var d := Vector2(x - radius, y - radius).length() / radius
			var strength := 1. - smoothstep(.1, 1., d)
			stamp.set_pixel(x, y, Color(0., 0., 0., strength * minf(.95, .26 + radius * .105)))
	return stamp


static func apply(material: ShaderMaterial, center: Vector2, batches: Dictionary) -> void:
	var map := bake(center, batches)
	var uv := Vector2.ONE * DENSITY / Vector2(SIZE)
	material.set_shader_parameter("bed_area", Vector4(center.x, center.y, uv.x, uv.y))
	material.set_shader_parameter("canopy_or_bed", ImageTexture.create_from_image(map))
