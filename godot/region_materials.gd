extends RefCounted
## All streamed regions share the same sampler set and weather uniforms.
const OCCLUSION := preload("res://region.gdshader")
static var _camera_blend: Shader
# Slab centres, including the split courses in art/region.py vault().
const COURSE := {
	"Paving": Vector2(.38, .335),
	"Flag0": Vector2.ONE,
	"Flag1": Vector2(1., .5),
	"Flag2": Vector2.ONE,
	"Flag3": Vector2(1., .5),
	"Sun": Vector2.ZERO,
	"Tide": Vector2.ZERO,
}


static func weathered_slate(mesh: Mesh) -> ArrayMesh:
	var arrays := mesh.surface_get_arrays(0)
	var points: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
	var pigments: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
	var joined := {}
	var blended := {}
	var counts := {}
	for i in points.size():
		counts[points[i]] = counts.get(points[i], 0) + 1
		joined[points[i]] = joined.get(points[i], Vector3.ZERO) + normals[i]
		blended[points[i]] = blended.get(points[i], Color(0., 0., 0., 0.)) + pigments[i]
	for i in points.size():
		var average: Vector3 = joined[points[i]].normalized()
		normals[i] = normals[i].lerp(average, .91).normalized()
		var pigment: Color = blended[points[i]]
		pigments[i] = pigment / float(counts[points[i]])
	arrays[Mesh.ARRAY_COLOR] = pigments
	arrays[Mesh.ARRAY_NORMAL] = normals
	var stone := ArrayMesh.new()
	stone.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	return stone


static func pave_inlay(mesh: Mesh, stone: Color) -> ArrayMesh:
	var arrays := mesh.surface_get_arrays(0)
	var points: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
	var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
	var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
	for i in points.size():
		points[i].y += .008
	var courses := [Vector3(.01, .56, 6), Vector3(.69, 1.29, 12), Vector3(1.29, 2.04, 16), Vector3(2.25, 2.46, 24), Vector3(2.65, 3.04, 32)]
	for row in courses.size():
		var course: Vector3 = courses[row]
		var count := int(course.z)
		var subdivisions := floori(96. / count)
		for block in count:
			var angle := TAU * (block + .5 * (row % 2)) / count
			var wear := sin(53.7 * block + 11.9 * row)
			var shade := stone * (1. + .112 * wear)
			shade.a = .5
			for step in range(-1, subdivisions + 2):
				var edge := step < 0 or step > subdivisions
				var fraction := float(clampi(step, 0, subdivisions)) / subdivisions
				var inward := 1. if step <= 0 else -1.
				var start := points.size()
				for band in 4:
					var rim := band == 0 or band == 3
					var radius := course.x if band < 2 else course.y
					var bevel := minf(.029 + wear * .007, radius * .025)
					var theta := angle + TAU * fraction / count
					if step <= 0 or step >= subdivisions:
						theta += inward * (minf(.004, bevel * .2) if edge else bevel) / radius
					if not rim:
						radius += bevel if band == 1 else -bevel
					var direction := Vector3(cos(theta), 0., sin(theta))
					var tilt := direction * (-.42 if band == 0 else .42) if rim else Vector3.ZERO
					if edge:
						tilt += Vector3(direction.z, 0., -direction.x) * inward * .38
					points.append(direction * radius + Vector3.UP * (-.019 if rim or edge else -.003))
					normals.append((Vector3.UP + tilt).normalized())
					var tint := shade.darkened(.55) if rim or edge else shade
					colors.append(tint)
				if step >= 0:
					for band in 3:
						var k := start + band
						indices.append_array(PackedInt32Array([k - 4, k - 3, k, k, k - 3, k + 1]))
	arrays[Mesh.ARRAY_VERTEX] = points
	arrays[Mesh.ARRAY_NORMAL] = normals
	arrays[Mesh.ARRAY_TANGENT] = null
	arrays[Mesh.ARRAY_COLOR] = colors
	arrays[Mesh.ARRAY_INDEX] = indices
	var paved := ArrayMesh.new()
	paved.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	return paved


static func create(materials: Dictionary, weather: Node3D) -> void:
	for kind in (
		[
			"Ground",
			"Deck",
			"Plant",
			"Rock",
			"Wood",
			"Vernacular",
			"Pool",
			"Lava",
			"Reef",
			"Crown",
			"Craft",
			"Grove",
			"Shelf",
			"Thicket"
		]
		+ COURSE.keys()
	):
		var material := ShaderMaterial.new()
		material.shader = OCCLUSION
		material.set_shader_parameter("natural_rock", kind == "Rock")
		material.set_shader_parameter("framed", kind == "Vernacular")
		material.set_shader_parameter("crafted", kind == "Craft")
		if kind in COURSE:
			material.set_shader_parameter("dressed", true)
			material.set_shader_parameter("course", COURSE[kind])
		material.set_shader_parameter("deck", kind == "Deck")
		material.set_shader_parameter("lithic", preload("res://surfaces/lithic.png"))
		material.set_shader_parameter("cleft", preload("res://surfaces/cleft.png"))
		material.set_shader_parameter("oak", preload("res://surfaces/oak.png"))
		material.set_shader_parameter("moraine", preload("res://surfaces/moraine.png"))
		material.set_shader_parameter("grain", weather.noise)
		material.set_shader_parameter("scatter", preload("res://surfaces/sward.png"))
		material.set_shader_parameter("swell", preload("res://surfaces/swell.png"))
		material.set_shader_parameter("geology", preload("res://surfaces/geology.png"))
		material.set_shader_parameter("lava", kind == "Lava")
		material.set_shader_parameter("reef", kind == "Reef")
		material.set_shader_parameter("pool", kind == "Pool")
		material.set_shader_parameter("foliage", kind in ["Plant", "Crown"])
		material.set_shader_parameter("canopy", kind == "Crown")
		material.set_shader_parameter("canopy_or_bed", preload("res://surfaces/leaflets.png"))
		material.set_shader_parameter("timber", kind in ["Wood", "Grove"])
		material.set_shader_parameter("thicket", kind in ["Thicket", "Grove"])
		material.set_shader_parameter("ground", kind in ["Ground", "Reef"])
		weather.surfaces.append(material)
		materials[kind] = material
	# Reuse the existing surface maps and sightline masks. A whole
	# instanced bed or orchard only needs one material per growth form.
	var variants := {
		"Tabletop": "Craft", "Hearth": "Craft", "Nursery": "Rock", "Boulder": "Rock", "Colony": "Shelf", "Atoll": "Shelf", "Kelp": "Plant", "Cinder": "Crown", "Spring": "Rock", "Basalt": "Rock", "Caldera": "Rock"
	}
	for key in variants:
		var surface: ShaderMaterial = materials[variants[key]].duplicate(false)
		surface.set_shader_parameter(key.to_lower(), true)
		weather.surfaces.append(surface)
		materials[key] = surface
	var glass: ShaderMaterial = materials.Rock.duplicate(false)
	glass.set_shader_parameter("conservatory", true)
	glass.set_meta("exterior", true)
	materials.Conservatory = glass
	weather.surfaces.append(glass)
	var furnace: ShaderMaterial = materials.Rock.duplicate(false)
	furnace.set_shader_parameter("furnace", true)
	furnace.set_meta("exterior", true)
	materials.Furnace = furnace
	weather.surfaces.append(furnace)
	var hot: ShaderMaterial = materials.Basalt.duplicate(false)
	hot.set_shader_parameter("lava_bounce", true)
	hot.set_shader_parameter("orchard_ash", true)
	materials.Caldera.set_shader_parameter("orchard_ash", true)
	materials.HotBasalt = hot
	weather.surfaces.append(hot)
	for kind in ["Wood", "Rock", "Deck", "Flag2", "Paving"]:
		var exposed: ShaderMaterial = materials[kind].duplicate(false)
		exposed.set_meta("exterior", true)
		weather.surfaces.append(exposed)
		materials["Exterior" + kind] = exposed
	for kind in ["Wood", "Rock"]:
		var sheltered: ShaderMaterial = materials[kind].duplicate(false)
		sheltered.set_shader_parameter("indoor_finish", true)
		sheltered.set_shader_parameter("wet", 0.)
		weather.surfaces.append(sheltered)
		materials["Indoor" + kind] = sheltered
		var hall: ShaderMaterial = sheltered.duplicate(false)
		hall.set_shader_parameter("hall_finish", true)
		weather.surfaces.append(hall)
		materials["Hall" + kind] = hall
		var carpet: ShaderMaterial = hall.duplicate(false)
		carpet.set_shader_parameter("hall_carpet", true)
		weather.surfaces.append(carpet)
		materials["Carpet" + kind] = carpet
		var jamb: ShaderMaterial = materials[kind].duplicate(false)
		jamb.set_shader_parameter("entrance", true)
		weather.surfaces.append(jamb)
		materials["Door" + kind] = jamb
		var relief: ShaderMaterial = jamb.duplicate(false)
		relief.set_meta("exterior", true)
		weather.surfaces.append(relief)
		materials["Portal" + kind] = relief
	# Radial masonry has physical joints, so skip the rectangular grout grid.
	var kiln: ShaderMaterial = materials.ExteriorPaving.duplicate(false)
	kiln.set_meta("exterior", true)
	kiln.set_shader_parameter("course", Vector2.ZERO)
	kiln.set_shader_parameter("kiln", true)
	kiln.set_shader_parameter("scatter", preload("res://surfaces/strandline.png"))
	materials.KilnPaving = kiln
	const Court := preload("res://caldera_plaza.gd")
	kiln.set_shader_parameter("vent_radius", Court.VENT_RADIUS)
	weather.surfaces.append(kiln)
	var nursery: ShaderMaterial = kiln.duplicate(false)
	nursery.set_shader_parameter("vent_radius", Court.VENT_RADIUS * Court.NURSERY_SCALE)
	materials.NurseryPaving = nursery
	weather.surfaces.append(nursery)
	var firebrick: ShaderMaterial = kiln.duplicate(false)
	firebrick.set_shader_parameter("vent_radius", 0.)
	materials.Firebrick = firebrick
	weather.surfaces.append(firebrick)
	# Only the active crossing uses the ground light map. Never project
	# that texture onto nearby buildings sharing ExteriorRock.
	var span: ShaderMaterial = materials.ExteriorRock.duplicate(false)
	span.set_meta("exterior", true)
	span.set_shader_parameter("bridge_span", true)
	span.set_shader_parameter("scatter", kiln.get_shader_parameter("scatter"))
	weather.surfaces.append(span)
	for finish in [materials.ExteriorWood, materials.ExteriorRock, materials.ExteriorDeck, glass, furnace]:
		finish.set_shader_parameter("exterior_finish", true)
	var market: ShaderMaterial = materials.ExteriorRock.duplicate(false)
	market.set_meta("exterior", true)
	market.set_shader_parameter("market", true)
	weather.surfaces.append(market)
	materials.Market = market
	for kind in ["Wood", "Rock"]:
		var crossing: ShaderMaterial = materials["Exterior" + kind].duplicate(false)
		crossing.set_meta("exterior", true)
		crossing.set_shader_parameter("bridge_span", true)
		weather.surfaces.append(crossing)
		materials["Span" + kind] = crossing
	materials.LitSpan = span
	for key in ["Boulder", "Crown", "Grove", "Thicket", "Cinder"]:
		camera_blend(materials[key], weather)


static func camera_blend(surface: ShaderMaterial, weather: Node3D) -> void:
	if not _camera_blend:
		_camera_blend = Shader.new()
		_camera_blend.code = "#define CAMERA_BLEND\n" + OCCLUSION.code
	var transition := surface.duplicate(false) as ShaderMaterial
	transition.next_pass = null
	transition.shader = _camera_blend
	surface.next_pass = transition
	weather.surfaces.append(transition)


static func expose(materials: Dictionary, source: Material) -> Material:
	return materials.ExteriorWood if source == materials.Wood else materials.ExteriorRock
