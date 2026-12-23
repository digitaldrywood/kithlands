extends RefCounted
## XZ anchors for side features and the three walk-through smugglers' cuts.
## The approach uses the server's roads. No new walkable or collidable area.
const GALLERY := preload("res://wild_galleries.gd")
const FORMS := preload("res://wild_relics.gd")
const FALLS := preload("res://wild_falls.gdshader")
const ANCHORS := {
	"wreck": Vector2(-46, 151.3),
	"chapel": Vector2(36, 151.3),
	"lock": Vector2(-10.5, 191.3),
	"cave": Vector2(66, 209),
	"pool": Vector2(-46, 231.3),
	"bole": Vector2(33, 231.3),
	"tax": Vector2(0, 271.3),
	"mine": Vector2(-66, 279),
	"hoist": Vector2(-8, 311.3),
	"flue": Vector2(51, 311.3),
	"thaw": Vector2(8, 351.3),
	"vault": Vector2(72, 362),
	"blue": Vector2(-51, 391.3),
	"choir": Vector2(30, 391.3),
}
const TUNNELS := ["cave", "mine", "vault"]
const BASINS := ["wreck", "chapel", "lock", "pool", "flue", "blue"]
const RUNS := ["pool", "flue", "blue"]
var _sites: Dictionary = {}
var _galleries: Dictionary = {}
var _walls: ShaderMaterial
var _roof: ShaderMaterial
var _valleys: Dictionary = {}
var _cache: Dictionary = {}


static func gallery_pose(area: Dictionary) -> Transform3D:
	var side := signf(area.x)
	return Transform3D(Basis.IDENTITY.scaled(Vector3(side, 1., side)), Vector3(area.x - side * area.w * .5, 0., area.z))


func prepare(scatter: Array, areas: Array = []) -> void:
	for area in areas:
		var kind: String = area.id.get_slice("_", 0)
		if kind not in TUNNELS or area.id not in [kind + "_adit", kind + "_gallery"]:
			continue
		var size := Vector2(area.w, area.d)
		scatter.append(Rect2(Vector2(area.x, area.z) - size * .5, size).grow(2.5))
		if area.id == kind + "_adit":
			var pose := gallery_pose(area)
			var middle := pose * Vector3(16., 0., -7.)
			var tile := Vector2i((Vector2(middle.x, middle.z) / 20.).floor())
			_galleries[tile] = {"kind": kind, "pose": pose}
	for kind: String in ANCHORS:
		var p: Vector2 = ANCHORS[kind]
		var cell := Vector2i((p / 20.).floor())
		if not _sites.has(cell):
			_sites[cell] = []
		_sites[cell].append(kind)
		var tunnel := kind in TUNNELS
		var extent := Vector2(10., 7.25) if tunnel else Vector2(6.4, 3.37)
		scatter.append(Rect2(p - extent, extent * 2))
		if tunnel:
			continue
		for i in range(-1, 2):
			for j in range(-1, 2):
				var k := cell + Vector2i(i, j)
				if not _valleys.has(k):
					_valleys[k] = []
				_valleys[k].append(Vector3(p.x, -.99 if kind in BASINS else -.022, p.y))


func basin(p: Vector2, bank: float, ground: float) -> float:
	var cell := Vector2i((p / 20.).floor())
	if not _valleys.has(cell):
		return ground
	for site: Vector3 in _valleys[cell]:
		var d := (p - Vector2(site.x, site.z)).abs()
		if d.x >= 17. or d.y >= 7.1:
			continue
		# Cut narrow channels along the verge, fading to the natural shore.
		var water := site.y < -.3
		var extent := 16. if water else 8.5
		var bend := sin(p.x * .74 + p.y * .28) * .71 if water else 0.
		var span := maxf(d.x / extent, (d.y + bend) / 6.8)
		var blend := (1. - smoothstep(.49, 1., span)) * smoothstep(.35, 1.64, bank)
		ground = lerpf(ground, site.y, blend)
	return ground


func _mount_gallery(region: Node3D, kind: String, pose: Transform3D) -> void:
	var key := kind + "_gallery"
	if not _cache.has(key):
		_cache[key] = GALLERY.new(kind).compose(kind)
		_cache[key + "_roof"] = GALLERY.new(kind).ceiling(kind)
	if not _walls:
		_walls = region.materials.Rock.duplicate()
		_walls.set_shader_parameter("gallery", 1)
		_roof = _walls.duplicate()
		_roof.set_shader_parameter("gallery", 2)
	var gallery := MeshInstance3D.new()
	gallery.name = key
	gallery.mesh = _cache[key]
	gallery.material_override = _walls
	gallery.transform = pose
	region.add_child(gallery)
	var roof := MeshInstance3D.new()
	roof.mesh = _cache[key + "_roof"]
	roof.material_override = _roof
	roof.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_DOUBLE_SIDED
	gallery.add_child(roof)
	var hue := Color("ff933d" if kind == "mine" else "76dfff" if kind == "vault" else "ffd589")
	for lantern in [Vector3(9., 2.1, -3.3), Vector3(16.5, 2.1, -5.), Vector3(24., 2.1, -18.4)]:
		var glow: Vector3 = pose * lantern
		region.lamp(glow.x, glow.z, hue, 3.8, glow.y)


func mount(region: Node3D, corner: Vector2) -> void:
	var cell := Vector2i((corner / 20.).floor())
	if _galleries.has(cell):
		var room: Dictionary = _galleries[cell]
		_mount_gallery(region, room.kind, room.pose)
	if not _sites.has(cell):
		return
	for kind: String in _sites[cell]:
		var p: Vector2 = ANCHORS[kind]
		if not _cache.has(kind):
			_cache[kind] = FORMS.new(kind).compose(kind)
		var relic := MeshInstance3D.new()
		relic.name = "Wayside_" + kind
		relic.mesh = _cache[kind]
		relic.set_surface_override_material(0, region.materials.Rock)
		if kind == "mine":
			relic.set_surface_override_material(1, region.materials.Wood)
		relic.position = Vector3(p.x, 0, p.y)
		relic.visibility_range_end = 33
		region.add_child(relic)
		if kind in RUNS:
			_stream(relic, region, kind)
		var hot := kind in ["flue", "hoist", "mine", "thaw"]
		var cold := kind in ["vault", "blue", "pool", "bole", "choir"]
		var hue := Color("ff8b34") if hot else Color("72defb" if cold else "ffbe77")
		if kind in TUNNELS:
			region.lamp(p.x, p.y - 3.36, hue, 1.46, 3.36)
			for side in [-1., 1.]:
				region.lamp(p.x + side * 3.23, p.y + 2.8, hue, 2.61, 1.86)
		else:
			region.lamp(p.x, p.y + 2.84, hue, 2.93 if kind in RUNS else 2.32, 1.56)


func _stream(relic: MeshInstance3D, region: Node3D, kind: String) -> void:
	var foam := MeshInstance3D.new()
	var sheet := QuadMesh.new()
	sheet.size = Vector2(2.04 if kind == "flue" else 2.62, 3.96)
	sheet.subdivide_depth = 24
	sheet.subdivide_width = 18
	foam.mesh = sheet
	foam.position = Vector3(0, 1.44, -.47)
	foam.extra_cull_margin = 2.2
	foam.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var paint := ShaderMaterial.new()
	paint.shader = FALLS
	paint.set_shader_parameter("grain", region.materials.Rock.get_shader_parameter("grain"))
	paint.set_shader_parameter("molten", kind == "flue")
	paint.set_shader_parameter("icy", kind == "blue")
	foam.material_override = paint
	relic.add_child(foam)
