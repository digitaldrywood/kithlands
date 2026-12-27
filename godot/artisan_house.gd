extends "res://council_house.gd"
## One local shop kit. Entrances, NPCs and facilities come from the same
## navigable world as the council. All animation and lighting here are local.
const KIT := preload("res://assets/artisan.glb")
const TEXTILES := {
	"alden": ["Copper", "c58237"],
	"rook": ["Ash", "b84423"],
	"mira": ["Jade", "c26e92"],
	"brin": ["Ash", "528cb3"],
	"kest": ["Copper", "438258"],
	"fenn": ["Jade", "4cbfca"],
	"vara": ["Ash", "a0abdc"],
	"oren": ["Jade", "9da945"],
	"sol": ["Copper", "cb6653"]
}
const SILK := """
shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform vec4 dye : source_color;
uniform float linen_weight;
uniform float repeat_count;
varying vec3 world;
void vertex() {
	world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}
void fragment() {
	if (cuts_view(world, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	vec2 pixel = fwidth(UV);
	float seam = min(UV.x, 1. - UV.x);
	float thread = 1. - smoothstep(.012, .027 + pixel.x, seam);
	float stitch = smoothstep(.2, .34, fract(UV.y * 24.));
	float hem = smoothstep(1.6, 1.64, UV.y) - smoothstep(1.77, 1.81, UV.y);
	float row = abs(UV.y - 1.38);
	float shuttle = abs(fract(UV.x * repeat_count) - .5);
	float motif = abs(row * 2.1 + shuttle - .34);
	float detail = 1. - smoothstep(.08, .36, max(pixel.y * 2.1, pixel.x * repeat_count));
	float brocade = (1. - smoothstep(.035, .085, motif)) * detail * smoothstep(1.15, 1.2, UV.y);
	vec3 linen = vec3(.86,.69,.42) * linen_weight;
	vec3 fabric = mix(dye.rgb, linen, COLOR.r);
	vec3 binding = mix(vec3(.75,.46,.15), dye.rgb * .54, COLOR.r);
	float weave = sin(UV.x * 180.) * sin(UV.y * 220.);
	float fade = clamp(1. - max(pixel.x * 40., pixel.y * 50.), 0., 1.);
	float trim = max(hem, max(thread * mix(.5, stitch, detail), brocade));
	ALBEDO = mix(fabric, binding, trim * .9) * COLOR.g * (1. + .075 * weave * fade);
	ROUGHNESS = .89;
}
"""
var awning: MeshInstance3D
var post_sign: MeshInstance3D
var mailbox: MeshInstance3D
var _merchant := ""
var flame: OmniLight3D


class Canopy extends "res://wild_carving.gd":
	func drape(style: String) -> ArrayMesh:
		var count := 12 if style == "Copper" else 10 if style == "Jade" else 16
		for panel in count:
			for col in 9:
				var u := col / 8.
				var x := 8. * (panel + u) / count - 4.
				var fold := sin(u * PI)
				var sag := .04 * cos(x * PI * .5)
				var depth := .12 * fold
				match style:
					"Ash":
						depth = .15 * (1. - absf(2. * u - 1.))
					"Jade":
						depth = .17 * sqrt(maxf(0., 1. - pow(2. * u - 1., 2.)))
				for row in 10:
					var t := minf(row / 6., 1.)
					var drop := maxf(0., (row - 6.) / 3.)
					var y := 3.12 - .31 * t - .115 * sin(t * PI) - t * (sag + .033 * fold)
					var z := 3.83 + .96 * t
					y -= drop * (.16 + depth)
					z += drop * (.046 + .058 * fold) + .024 * sin(drop * PI)
					var slope := -.31 - .115 * PI * cos(t * PI) - sag - .033 * fold
					var n := Vector3(.033 * PI * cos(u * PI) * t, .96, -slope)
					if row >= 6:
						n = Vector3(-.21 * cos(u * PI), .22 if row > 6 else .72, 1.)
					var k := _points.size()
					_points.append(Vector3(x, y, z))
					_normals.append(n.normalized())
					_texcoords.append(Vector2(u, t + drop))
					_paint.append(Color(.87 if panel % 2 else .015, .62 + .29 * fold + .08 * t, 0.))
					if col and row:
						_indices.append_array(PackedInt32Array([k-11, k-1, k, k-11, k, k-10]))
		return finish()


func pick_post(camera: Camera3D, mouse: Vector2, touch: bool) -> String:
	var target := mailbox if inside else post_sign
	if not is_instance_valid(target) or not target.is_visible_in_tree() or not (target.layers & camera.cull_mask):
		return ""
	if not inside and to_local(camera.global_position).z < post_sign.position.z:
		return ""
	var shape := target.get_aabb() if inside else AABB(Vector3(-.525, -.55, -.056), Vector3(1.05, .79, .2))
	var bounds := target.global_transform * shape
	return _merchant if preload("res://field_pick.gd").story_object(camera, mouse, bounds, touch) else ""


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
	var layout: Dictionary = chapter.bench.layout
	var surface: Material = (
		materials.IndoorRock if id in ["brin", "rook", "sol", "vara", "fenn"] else materials.IndoorWood
	)
	ACTIVITY.mount(self, library[id + "Inlay"], surface)
	var counter := ACTIVITY.stall(self, layout.counter)
	ACTIVITY.mount(counter, library[id + "Counter"], surface)
	activity.display(counter, id, library, surface, true)
	for resident in chapter.residents:
		if resident.get("kind") == "merchant":
			_merchant = resident.id
			break
	mailbox = preload("res://artisan_sign.gd").mailbox(counter, id)
	ACTIVITY.mount(ACTIVITY.stall(self, layout.cot), library[id + "Cot"], surface)
	var work := ACTIVITY.stall(self, layout.bench)
	var sections := [
		"Door", "Left", "Right", "Rear", "Planks", "Silk", station, colors[0], id + "Trade"
	]
	for section in sections:
		var piece := kit.get_node(section) as MeshInstance3D
		piece.owner = null
		if section in [station, id + "Trade"]:
			# The source bench was built along the east wall, centred on (3.53,-.25).
			piece.reparent(work, false)
			piece.rotation.y = PI / 2
			piece.position = Vector3(.25, 0, 3.53)
		else:
			piece.reparent(self, false)
		var finish := "Rock" if section in ["forge", "alchemy", "cook", "Ash"] else "Wood"
		var sheltered: bool = section in ["Planks", station, id + "Trade"]
		piece.material_override = materials["Indoor" + finish] if sheltered else materials[finish]
		if section in CUT:
			walls[section] = piece
		elif section == colors[0]:
			roof = piece
		elif section == "Silk":
			awning = piece
			piece.transform = Transform3D.IDENTITY
			piece.mesh = Canopy.new(id + "-canopy").drape(colors[0])
			var dyed := ShaderMaterial.new()
			dyed.shader = Shader.new()
			dyed.shader.code = SILK
			dyed.set_shader_parameter("dye", Color(colors[1]).darkened(.1))
			dyed.set_shader_parameter("linen_weight", .52 if id in ["kest", "mira"] else .83 if id in ["rook", "oren", "brin"] else 1.)
			dyed.set_shader_parameter("repeat_count", 3. if colors[0] == "Jade" else 2. if colors[0] == "Copper" else 1.)
			piece.material_override = dyed
	var emblem := preload("res://artisan_sign.gd").build(awning, station, id)
	emblem.position = Vector3(3.12, 2.025, 4.88)
	post_sign = preload("res://artisan_sign.gd").build(awning, "mail", id)
	post_sign.position = Vector3(-3.12, 2.025, 4.88)
	var vent := kit.get_node(id + "Vent") as MeshInstance3D
	vent.owner = null
	vent.reparent(roof, false)
	vent.transform = roof.transform.affine_inverse() * vent.transform
	vent.material_override = materials.ExteriorRock
	kit.free()
	_tile_roof(id, materials.ExteriorRock)
	flame = OmniLight3D.new()
	add_child(flame)
	flame.position = work.transform * Vector3(0, 2.28, 1.2)
	flame.light_color = Color("77fff9") if station == "alchemy" else Color("ffb25a")
	flame.omni_range = 5.4
	var lamp := OmniLight3D.new()
	add_child(lamp)
	lamp.position = counter.transform * Vector3(0, 2.34, 1.21)
	lamp.light_color = Color("ffdbb2").lerp(ACTIVITY.TINT[id], .4)
	lamp.light_energy = 4.8
	lamp.omni_range = 6.3
	return center


class Tilework extends "res://wild_carving.gd":
	func cover(reef: bool) -> ArrayMesh:
		var rise := 1.24 if reef else 2.26
		var arch := 2.3 if reef else .77
		var palette := (
			["357a79", "35696c", "428987", "347679", "497f73"]
			if reef else ["743f31", "854635", "964937", "613837", "713832"]
		)
		for side: float in [-1., 1.]:
			var ridge := Y * (3.16 + rise)
			for row in 8:
				var t := (row + 1.) / 8.
				var eave := Vector3(side * t * 4.67, 3.16 + rise * (1. - pow(t, arch)), 0.)
				var slope := ridge.direction_to(eave)
				var normal := Z.cross(slope) * side
				var stagger := .3 if reef and row % 2 else 0.
				for slot in range(14 + int(stagger > 0.)):
					var start := slot * .6 - 4.2 - stagger
					var left := maxf(-4.2, start) + .006
					var right := minf(4.2, start + .6) - .006
					var color: String = palette[rng.randi_range(0, palette.size() - 1)]
					var crown := ridge + normal * .034
					var lip := eave + normal * rng.randf_range(.101, .121)
					var prior := Vector3.ZERO
					var prior_end := Vector3.ZERO
					for i in 5:
						var u := i * .25
						var z := Z * (lerpf(left, right, u) * side)
						var curve := sin(PI * u)
						var relief := .037 * curve if reef else .061 * (1. + sin(TAU * u))
						var top := crown + z + normal * relief * .56
						var tip := lip + z + normal * relief + slope * (.025 + .13 * curve if reef else .07)
						if i:
							quad(prior, prior_end, tip, top, color)
							var tint := _paint[-1]
							var shade := tint.darkened(.53 if reef else .69)
							_paint[-4] = shade
							_paint[-1] = shade
							if not reef and i <= 2:
								_paint[-3] = tint.lightened(.054)
							var edge := normal * .029
							var trim := "93bbaa" if reef else "b86537"
							quad(prior_end, prior_end - edge, tip - edge, tip, trim)
							quad(prior_end - edge, prior_end - edge * 3., tip - edge * 3., tip - edge, "193638" if reef else "321f25")
						prior = top
						prior_end = tip
				ridge = eave
		return finish()


class Shingles extends "res://wild_carving.gd":
	const PITCH := {"Copper": Vector2(1.61, 1.), "Jade": Vector2(1.24, 2.3), "Ash": Vector2(2.26, .77)}
	const COURSES := {
		"alden": {
			"count": 14, "relief": [.07, .012, .008, .012, .07], "overhang": [.03, .045, .048, .045, .03],
			"colors": ["895039", "a26143", "935335", "7d493c"], "rim": "c28b5a",
		},
		"kest": {
			"count": 17, "relief": [.0, .024, .032, .018, .0], "overhang": [.095, .075, .015, .075, .095],
			"colors": ["694537", "845537", "654237", "774735"], "rim": "ad8050",
		},
		"sol": {
			"count": 13, "relief": [.0, .084, .112, .084, .0], "overhang": [.02, .067, .085, .067, .02],
			"colors": ["a45038", "874938", "995039", "b06542"], "rim": "ce8e5a",
		},
		"brin": {
			"count": 11, "relief": [.0, .025, .028, .025, .0], "overhang": [.0, .066, .066, .066, .0],
			"colors": ["374863", "475673", "344057", "465468"], "rim": "8492a4",
		},
		"vara": {
			"count": 14, "relief": [.0, .036, .087, .036, .0], "overhang": [.0, .085, .17, .085, .0],
			"colors": ["49557d", "596384", "45516d", "5f7097"], "rim": "adcada",
		},
		"mira": {
			"count": 12, "relief": [.0, .034, .079, .034, .0], "overhang": [.0, .14, .189, .14, .0],
			"colors": ["3b7255", "508157", "356547", "597e50"], "rim": "acc57a",
		},
		"oren": {
			"count": 16, "relief": [.0, .064, .018, .064, .0], "overhang": [.0, .052, .045, .052, .0],
			"colors": ["615f37", "786f42", "665f3a", "827344"], "rim": "b7a263",
		},
	}

	func cover(base: Mesh, style: String, id: String) -> ArrayMesh:
		var data := base.surface_get_arrays(0)
		data[Mesh.ARRAY_TANGENT] = null
		_points = data[Mesh.ARRAY_VERTEX]
		_normals = data[Mesh.ARRAY_NORMAL]
		_paint = data[Mesh.ARRAY_COLOR]
		_indices = data[Mesh.ARRAY_INDEX]
		var far_indices := _indices.duplicate()
		var pitch: Vector2 = PITCH[style]
		var course: Dictionary = COURSES[id]
		var count: int = course.count
		var width := 8.4 / count
		for side: float in [-1., 1.]:
			var ridge := Y * (3.16 + pitch.x)
			for row in 8:
				var t := (row + 1.) / 8.
				var eave := Vector3(side * t * 4.67, 3.16 + pitch.x * (1. - pow(t, pitch.y)), 0.)
				var slope := ridge.direction_to(eave)
				var normal := Z.cross(slope) * side
				var shift := row % 2 if id not in ["alden", "sol", "oren"] else 0
				for slot in range(count + shift):
					var start := (slot - shift * .5) * width - 4.2
					var left := maxf(-4.2, start) + .008
					var right := minf(4.2, start + width) - .008
					var tint: String = course.colors[rng.randi_range(0, course.colors.size() - 1)]
					var lip := eave + normal * rng.randf_range(.104, .121)
					var prior := Vector3.ZERO
					var prior_end := Vector3.ZERO
					for i in 5:
						var z := Z * (lerpf(left, right, i * .25) * side)
						var height: float = course.relief[i]
						var top := ridge + z + normal * (.034 + height * .48)
						var tip := lip + z + normal * height + slope * float(course.overhang[i])
						if i:
							quad(prior, prior_end, tip, top, tint)
							_paint[-4] = _paint[-4].darkened(.54)
							_paint[-1] = _paint[-1].darkened(.54)
							var edge := normal * .084
							quad(prior_end, prior_end - edge, tip - edge, tip, course.rim)
							_paint[-3] = _paint[-3].darkened(.87)
							_paint[-2] = _paint[-2].darkened(.87)
						prior = top
						prior_end = tip
				ridge = eave
		var mesh := ArrayMesh.new()
		data[Mesh.ARRAY_VERTEX] = _points
		data[Mesh.ARRAY_NORMAL] = _normals
		data[Mesh.ARRAY_COLOR] = _paint
		data[Mesh.ARRAY_INDEX] = _indices
		mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data, [], {.038: far_indices})
		return mesh


func _tile_roof(id: String, surface: Material) -> void:
	if id in Shingles.COURSES:
		roof.mesh = Shingles.new(id + "-shingles").cover(roof.mesh, TEXTILES[id][0], id)
		return
	var tiles := MeshInstance3D.new()
	tiles.name = "Tilework"
	tiles.mesh = Tilework.new(id + "-tiles").cover(id == "fenn")
	tiles.material_override = surface
	tiles.transform = roof.transform.affine_inverse()
	tiles.visibility_range_end = 32.
	roof.add_child(tiles)


func follow(point: Vector3) -> void:
	super.follow(point)
	awning.visible = roof.visible if roof else not inside
	if inside:
		var t := Time.get_ticks_msec() * .001
		flame.light_energy = 4.1 + .23 * sin(t * 6.8) + .13 * cos(t * 10.1)
	else:
		flame.light_energy = 1.8
