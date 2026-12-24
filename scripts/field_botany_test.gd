extends SceneTree

class TestWeather extends Node3D:
	var noise: Texture2D
	var surfaces := []


const BUDGET := {"Atoll": 3100, "Basalt": 800, "Caldera": 800, "Cinder": 1800, "Coral": 1650, "Fan": 1700, "Kelp": 900, "Scallop": 2300}


func _initialize() -> void:
	var scene := preload("res://assets/region_origins.glb").instantiate()
	var counts := {}
	for kind in BUDGET:
		var instance := scene.find_child(kind, true, false) as MeshInstance3D
		if not instance or not instance.mesh:
			return fail("Missing growth form " + kind)
		var mesh := instance.mesh
		var triangles := 0
		for surface in mesh.get_surface_count():
			var data := mesh.surface_get_arrays(surface)
			var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var normals: PackedVector3Array = data[Mesh.ARRAY_NORMAL]
			var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
			if vertices.size() != normals.size() or colors.size() != vertices.size():
				return fail("Incomplete vertex data on " + kind)
			for i in vertices.size():
				if not vertices[i].is_finite() or not normals[i].is_finite() or normals[i].length() < 0.9:
					return fail("Broken geometry on " + kind)
			var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
			if kind == "Atoll" and not _atoll_growth(data[Mesh.ARRAY_TEX_UV], vertices, colors, indices):
				return fail("Check growing fan tips and recessed polyp mouths")
			if kind == "Cinder" and not _orchard_blades(data[Mesh.ARRAY_TEX_UV], indices):
				return fail("Cinder leaves need independent veins from bud to tip")
			if kind == "Caldera" and not _vent_faces(vertices, normals, colors, indices):
				return fail("Caldera needs a separate molten center surrounded by inward-facing rock")
			if kind == "Scallop" and not _pearl(vertices, normals, colors, indices):
				return fail("Check pearl closure, curvature and alignment with the seabed light")
			if kind == "Basalt":
				if not _closed_mesh(vertices, normals, indices):
					return fail("Check basalt edges, triangle area and face normals")
				if not _basalt_shoulders(vertices, indices):
					return fail("Basalt needs fractured shoulders inside the coastal clearance envelope")
			triangles += indices.size() / 3
		if triangles <= 0 or triangles > BUDGET[kind]:
			return fail("%s has %d triangles" % [kind, triangles])
		counts[kind] = triangles
	scene.free()
	for variant in ["low", "high"]:
		if not _reef_fans(variant):
			return fail("Check rooted Fenn fans, winding and clearance on " + variant)
	const Shelves := preload("res://homeland_shelves.gd")
	var vent := Transform3D(Basis.IDENTITY.scaled(Vector3.ONE * 1.25), Vector3(-8., -.17, 4.))
	var vents := Shelves.vent_clearance({["Caldera", -1, 0]: [vent], ["Slate", 0, 0]: [Transform3D.IDENTITY]})
	if vents.size() != 1 or Shelves.fits_bluff(Vector2(-7.8, 4.2), 1., vents):
		return fail("Basalt columns would cover the vent")
	if Shelves.fits_bluff(Vector2(-4.6, 4.), 1., vents) or not Shelves.fits_bluff(Vector2(-4.6, 4.), .8, vents):
		return fail("Column clearance must respect both formation sizes")
	var near_tree := Transform3D(Basis(Vector3.UP, .72), Vector3(-5., -.27, 4.))
	var far_tree := near_tree.translated(Vector3(8., 0., 0.))
	var trees := [near_tree, far_tree]
	var lava := PackedVector2Array()
	lava.resize(93 * 155)
	Shelves.temper_orchard({["Cinder", 0, 0]: trees}, vents, Vector2.ZERO, lava)
	if trees[0] != near_tree:
		return fail("Keep the fruit-bearing orchard intact on solid ground")
	lava.fill(Vector2(0., -.15))
	Shelves.temper_orchard({["Cinder", 0, 0]: trees}, vents, Vector2.ZERO, lava)
	if trees[0].origin != near_tree.origin or not trees[0].basis.is_equal_approx(near_tree.basis.scaled(Vector3.ONE * .52)) or trees[1] != far_tree:
		return fail("Vent heat should stunt nearby trees without moving roots or changing distant trees")
	var roots := preload("res://caldera_shores.gd").new("vent-roots")
	roots._root_ball(Vector2(-5., 4.), trees[0], lava, 1.)
	if roots._points.is_empty():
		return fail("Short trees on hot banks need exposed roots")
	if not _orchard_roots():
		return fail("Check root clearance and independent orchard culling")
	if not _ribbon_beds():
		return fail("Check kelp normals and clearance at the glasshouse and dispensary")
	if not _display_clearance():
		return fail("Check shell and coral clearance beside the dispensary")
	if not _reef_clearance():
		return fail("Kelp crossed a shelf or shell, or lost its root")
	var weather := TestWeather.new()
	var materials := {}
	preload("res://region_materials.gd").create(materials, weather)
	for kind in ["Rock", "Basalt", "Caldera", "HotBasalt", "Shelf", "Colony"]:
		var orchard: bool = kind in ["Caldera", "HotBasalt"]
		if (materials[kind].get_shader_parameter("orchard_ash") == true) != orchard:
			return fail("Misplaced orchard ash on " + kind)
	for kind in ["Shelf", "Colony", "Atoll"]:
		var surface: ShaderMaterial = materials[kind]
		if (
			surface not in weather.surfaces
			or surface.get_shader_parameter("thicket")
			or surface.get_shader_parameter("foliage")
		):
			return fail("Reef surfaces need weather without canopy fading on " + kind)
	for kind in materials:
		var surface: ShaderMaterial = materials[kind]
		var transition := surface.next_pass as ShaderMaterial
		if kind not in ["Boulder", "Crown", "Grove", "Thicket", "Cinder"]:
			if transition:
				return fail("Unexpected camera pass on " + kind)
			continue
		if not transition or transition.next_pass or transition not in weather.surfaces:
			return fail("Missing isolated camera pass on " + kind)
		if transition.shader == surface.shader or transition.shader != materials.Boulder.next_pass.shader:
			return fail("Expected one shared blend shader for " + kind)
		for uniform in [
			"pool", "lava", "reef", "streamed_ground", "dressed", "deck", "framed", "market",
			"crafted", "atoll", "colony", "ground", "habitat", "furnace", "conservatory", "nursery",
			"wagon_span", "kiln", "ground_spill", "spring"
		]:
			if transition.get_shader_parameter(uniform):
				return fail("Camera fade omits %s shading on %s" % [uniform, kind])
		for uniform in ["canopy", "thicket", "boulder", "timber", "cinder", "canopy_or_bed", "geology"]:
			if transition.get_shader_parameter(uniform) != surface.get_shader_parameter(uniform):
				return fail("Mismatched camera pass on %s for %s" % [kind, uniform])
	if not materials.Thicket.get_shader_parameter("thicket"):
		return fail("Lost thicket fading")
	for id in ["alden", "mira", "oren", "brin", "kest", "vara", "sol"]:
		for variant in ["low", "high"]:
			var key: String = id + "-" + variant
			var bluff := preload("res://homeland_bluffs.gd").new(key)
			var arrays := bluff.carve(id, variant == "high").surface_get_arrays(0)
			var paint: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
			var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
			if id == "kest":
				if not arrays[Mesh.ARRAY_TEX_UV] is PackedVector2Array:
					return fail("Missing needle coordinates on " + key)
				var uv: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV]
				var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
				var starts := 0
				var ends := 0
				for i in paint.size():
					if not uv[i].is_finite() or normals[i].length() < .95:
						return fail("Invalid pine geometry on " + key)
					if uv[i].x > 0.:
						if absf(paint[i].a - .25) > .005:
							return fail("Needle texture on pine wood or granite")
						starts += int(uv[i].y == 0.)
						ends += int(uv[i].y == 1.)
				if starts < 60 or starts != ends or indices.size() > 1500 * 3:
					return fail("Broken or oversized pine sprays on " + key)
			var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
			var strata := {}
			for v in vertices.size():
				if absf(paint[v].a - .625) < .005:
					if strata.has(vertices[v]) and strata[vertices[v]] != paint[v]:
						return fail("Discontinuous rock tint on " + key)
					strata[vertices[v]] = paint[v]
			if id != "oren" and strata.size() < 20:
				return fail("Missing weathered stone on " + key)
			var leaves := 0
			for i in range(0, indices.size(), 3):
				var tag := paint[indices[i]].a
				if tag != paint[indices[i + 1]].a or tag != paint[indices[i + 2]].a:
					return fail("Blended bark and leaf tags on " + key)
				if absf(tag - .25) < .005:
					leaves += 1
			if (leaves > 0) != (id in ["alden", "oren", "kest", "mira"]) or leaves * 3 == indices.size():
				return fail("Broken canopy coverage on " + key)
	var masks := {"Atoll": "atoll", "Colony": "colony", "Kelp": "foliage", "Cinder": "canopy", "Spring": "natural_rock", "Basalt": "natural_rock", "Caldera": "natural_rock"}
	for kind in masks:
		if not materials[kind].get_shader_parameter(masks[kind]) or materials[kind] not in weather.surfaces:
			return fail("Lost sightline mask or weather on " + kind)
		for key in materials:
			var active: bool = key == kind or (kind == "Basalt" and key == "HotBasalt")
			if (materials[key].get_shader_parameter(kind.to_lower()) == true) != active:
				return fail("Wrong %s shader setting on %s" % [kind, key])
	for key in materials:
		if (materials[key].get_shader_parameter("lava_bounce") == true) != (key == "HotBasalt"):
			return fail("Lava reflection leaked onto " + key)
	weather.free()
	print("Verified vegetation, basalt and isolated materials ", counts)
	quit()


func _atoll_growth(uv: Variant, vertices: PackedVector3Array, colors: PackedColorArray, indices: PackedInt32Array) -> bool:
	if not uv is PackedVector2Array or uv.size() != vertices.size():
		return false
	var mouths := {}
	var buds := {}
	var roots := {}
	for i in range(0, indices.size(), 3):
		var fan: bool = uv[indices[i]].x > .5
		for j in 3:
			var index := indices[i + j]
			var point := vertices[index]
			if (uv[index].x > .5) != fan:
				return false
			if fan:
				if uv[index].y > .999:
					roots[point] = true
				if uv[index].y < .25 and colors[index].g > .45:
					buds[point] = true
			elif colors[index].r < .012 and colors[index].g < .02 and colors[index].b < .08:
				var a := vertices[indices[i + (j + 1) % 3]]
				var b := vertices[indices[i + (j + 2) % 3]]
				if minf(a.y, b.y) - point.y < .025 or (b - point).cross(a - point).y <= 0.:
					return false
				mouths[point] = mouths.get(point, 0) + 1
	return mouths.size() == 18 and mouths.values().min() == 6 and roots.size() == 8 and buds.size() >= 24


func _orchard_blades(uv: Variant, indices: PackedInt32Array) -> bool:
	if not uv is PackedVector2Array or uv.is_empty():
		return false
	var blades := 0
	for i in range(0, indices.size(), 3):
		var a: Vector2 = uv[indices[i]]
		var b: Vector2 = uv[indices[i + 1]]
		var c: Vector2 = uv[indices[i + 2]]
		if maxf(a.x, maxf(b.x, c.x)) < .001:
			continue
		var area := absf((b - a).cross(c - a))
		if area < .42 or area > .58:
			return false
		blades += 1
	return blades == 48 * 12 * 2


func _vent_faces(vertices: PackedVector3Array, normals: PackedVector3Array, colors: PackedColorArray, indices: PackedInt32Array) -> bool:
	if colors.size() != vertices.size():
		return false
	var molten := PackedInt32Array()
	var coverage := PackedByteArray()
	coverage.resize(73)
	var walls := 0
	for triangle in range(0, indices.size(), 3):
		var count := 0
		for corner in range(triangle, triangle + 3):
			var i := indices[corner]
			var p := vertices[i]
			if colors[i].r > .79 and Vector2(p.x, p.z).length() < .5:
				count += 1
			elif colors[i].r < .79:
				var source := Vector3(0, 1.12, 0) - p
				if source.length_squared() < .48 and normals[i].dot(source.normalized()) > .45:
					var quadrant := int(p.x > 0.) + 2 * int(p.z > 0.)
					walls |= 1 << quadrant
		if count == 3:
			var a := vertices[indices[triangle]]
			var b := vertices[indices[triangle + 1]]
			var c := vertices[indices[triangle + 2]]
			molten.append_array(indices.slice(triangle, triangle + 3))
			if (c - a).cross(b - a).y <= 0.:
				continue
			for sample in coverage.size():
				var radius := .46 * ceilf(float(sample) / 24.) / 3.
				var p := Vector2.from_angle(float(sample) * TAU / 24.) * radius
				if Geometry2D.point_is_inside_triangle(p, Vector2(a.x, a.z), Vector2(b.x, b.z), Vector2(c.x, c.z)):
					coverage[sample] = 1
		elif count != 0:
			return false
	return walls == 15 and not coverage.has(0) and molten.size() < indices.size() and _closed_mesh(vertices, normals, molten)


func _pearl(vertices: PackedVector3Array, normals: PackedVector3Array, colors: PackedColorArray, indices: PackedInt32Array) -> bool:
	var center := preload("res://soil_contacts.gd").PEARL
	var surface := PackedInt32Array()
	for i in indices:
		if colors[i].g - colors[i].r < .26:
			continue
		var offset := vertices[i] - center
		if absf(offset.length() - .22) > .002 or normals[i].dot(offset.normalized()) < .99:
			return false
		surface.append(i)
	return surface.size() % 3 == 0 and _closed_mesh(vertices, normals, surface)


func _reef_fans(variant: String) -> bool:
	var bluff := preload("res://homeland_bluffs.gd").new("fenn-" + variant)
	var mesh := bluff.carve("fenn", variant == "high")
	var surface := mesh.surface_get_arrays(0)
	var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = surface[Mesh.ARRAY_NORMAL]
	var indices: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
	const STONE := 8 * 7 * 3
	const BRANCHES := 5 * 9 * 20 * 3
	const FAN := 108 * 3
	var end := indices.size() - BRANCHES
	if indices.size() > 3014 * 3 or end < STONE + 7 * FAN or (end - STONE) % FAN != 0:
		return false
	for start in range(STONE, end, FAN):
		var fan := indices.slice(start, start + FAN)
		if not _closed_mesh(points, normals, fan):
			return false
		var root := points[fan[0]]
		var volume := 0.
		for k in range(0, fan.size(), 3):
			var a := points[fan[k]] - root
			var b := points[fan[k + 1]] - root
			var c := points[fan[k + 2]] - root
			volume += a.dot(c.cross(b)) / 6.
		if volume <= 0.:
			return false
		var center := Vector3.UP * root.y
		var axis := center.direction_to(root)
		var attached := false
		for k in range(0, STONE, 3):
			var hit = Geometry3D.segment_intersects_triangle(
				center, root + axis * .30, points[indices[k]], points[indices[k + 1]], points[indices[k + 2]]
			)
			if hit != null and (hit - root).dot(axis) > .12:
				attached = true
		if not attached:
			return false
		var extent := 0.
		for index in fan:
			var point := points[index]
			if Vector2(point.x, point.z).length() > 2.54:
				return false
			extent = maxf(extent, (point - root).dot(axis))
		if extent < .48:
			return false
	print("Fenn ", variant, " ", (end - STONE) / FAN, " anchored fans, ", indices.size() / 3, " triangles")
	return true


func _basalt_shoulders(vertices: PackedVector3Array, indices: PackedInt32Array) -> bool:
	var bounds := AABB(vertices[0], Vector3.ZERO)
	for vertex in vertices:
		bounds = bounds.expand(vertex)
	if not AABB(Vector3(-.92, -.71, -1.10), Vector3(2.41, 3.15, 2.48)).encloses(bounds):
		return false
	var chips := 0
	for i in range(0, indices.size(), 3):
		var a := vertices[indices[i]]
		var b := vertices[indices[i + 1]]
		var c := vertices[indices[i + 2]]
		var face := (c - a).cross(b - a)
		if face.length() > .002 and face.normalized().y > .10 and face.normalized().y < .45:
			chips += 1
	return chips >= 20


func _closed_mesh(vertices: PackedVector3Array, normals: PackedVector3Array, indices: PackedInt32Array) -> bool:
	var points := {}
	var edges := {}
	for vertex in vertices:
		if not points.has(vertex):
			points[vertex] = points.size()
	for i in range(0, indices.size(), 3):
		var a := vertices[indices[i]]
		var b := vertices[indices[i + 1]]
		var c := vertices[indices[i + 2]]
		var normal := (c - a).cross(b - a)
		if normal.length_squared() < 1.e-14:
			return false
		normal = normal.normalized()
		for j in 3:
			if normal.dot(normals[indices[i + j]]) < .9:
				return false
			var start := vertices[indices[i + j]]
			var end := vertices[indices[i + (j + 1) % 3]]
			var edge := Vector2i(points[start], points[end])
			if edges.has(edge):
				return false
			edges[edge] = true
	for edge in edges:
		if not edges.has(Vector2i(edge.y, edge.x)):
			return false
	return not edges.is_empty()


func _ribbon_beds() -> bool:
	const Shoal := preload("res://shoal.gd")
	var mesh := Shoal.new("ribbon_kelp")._tuft()
	var normals: PackedVector3Array = mesh.surface_get_arrays(0)[Mesh.ARRAY_NORMAL]
	for blade in 11:
		for joint in range(1, 10):
			var start := blade * 40 + joint * 4
			for i in range(start - 2, start + 2):
				if not normals[i].is_normalized() or not normals[i].is_equal_approx(normals[start]):
					return false
	for kind in ["Glasshouse", "Dispensary"]:
		for yaw in [0., PI / 2., -PI / 2.]:
			for size: float in [.86, 1.]:
				var house := Transform3D(Basis(Vector3.UP, yaw).scaled(Vector3.ONE * size), Vector3(8., .4, -12.))
				var doors := Shoal.entrances({[kind, 1, -2]: [house]})
				for x: float in [-1.6, 0., 1.6]:
					var root := house * Vector3(x, 0., 2.591)
					if not Shoal.blocks_entry(doors, root, 1.):
						return false
					if x != 0. and Shoal.blocks_entry(doors, root, .25):
						return false
				if Shoal.blocks_entry(doors, house * Vector3(0., 0., -2.591), 1.):
					return false
	return true


func _display_clearance() -> bool:
	var display := Transform3D(Basis(Vector3.UP, PI / 2.), Vector3(8., .4, -12.))
	var near := display.translated(Vector3(.65, .1, .15))
	var far := display.translated(Vector3(2., 0., 0.))
	var shells := ["Scallop", 0, -1]
	var coral := ["Coral", 1, -1]
	var fan := ["Fan", 0, -1]
	var batches := {shells: [near, display, far], coral: [near], fan: [far, near]}
	preload("res://homeland_shelves.gd").clear_displays(batches, [display])
	return not batches.has(coral) and batches[shells] == [display, far] and batches[fan] == [far]


func _reef_clearance() -> bool:
	var rock := BoxMesh.new()
	rock.size = Vector3(2., 1., 4.)
	var kelp := BoxMesh.new()
	var scallop := BoxMesh.new()
	scallop.size = Vector3(2., 1., 4.)
	var shell := Transform3D(Basis(Vector3.UP, PI / 2.).scaled(Vector3.ONE * .5), Vector3(20., .018, 0.))
	var inside := Transform3D(Basis.IDENTITY, Vector3(20.8, 0., 0.))
	var beside := Transform3D(Basis.IDENTITY, Vector3(21.85, 0., 0.))
	var beyond := Transform3D(Basis.IDENTITY, Vector3(22.2, 0., 0.))
	var shelf := Transform3D(Basis(Vector3.UP, PI / 2.), Vector3(10., 0., 0.))
	var buried := Transform3D(Basis.IDENTITY, Vector3(11.9, 0., 0.))
	var exposed := Transform3D(Basis(Vector3.UP, .6), Vector3(12.85, 0., 0.))
	var clear := Transform3D(Basis.IDENTITY, Vector3(13.2, 0., 0.))
	for reverse in [false, true]:
		var batches := {}
		var reef := ["Atoll", 0, 0]
		var bed := ["Kelp", 1, 0]
		var blocked := ["Kelp", 0, 0]
		var shells := ["Scallop", 2, 0]
		var fringe := ["Kelp", 3, 0]
		if reverse:
			batches[reef] = [shelf]
			batches[shells] = [shell]
		batches[fringe] = [inside, beside, beyond]
		batches[shells] = [shell]
		batches[bed] = [buried, exposed, clear]
		batches[blocked] = [buried]
		batches[reef] = [shelf]
		preload("res://homeland_shelves.gd").fit_kelp(batches, rock, kelp, scallop)
		if batches[shells] != [shell] or batches[fringe].size() != 2 or batches[fringe][1] != beyond:
			return false
		var trimmed: Transform3D = batches[fringe][0]
		var radius := trimmed.basis.x.length()
		if trimmed.origin != beside.origin or radius * sqrt(.5) + radius * radius * Vector2(.21, .086).length() >= .85:
			return false
		if batches.has(blocked) or batches[bed].size() != 2 or batches[bed][1] != clear:
			return false
		var fit: Transform3D = batches[bed][0]
		if fit.origin != exposed.origin or not fit.basis.orthonormalized().is_equal_approx(exposed.basis):
			return false
		var scale := fit.basis.x.length()
		if scale <= .5 or scale * sqrt(.5) + scale * scale * Vector2(.21, .086).length() >= .85:
			return false
	return true


class Orchard extends Node3D:
	var batches := {}
	var materials := {}

	func distance_to_floor(at: Vector2, rooms: Array) -> float:
		var plaza: Rect2 = rooms[0].rect
		return at.x - plaza.end.x

	func _scenery(model: MeshInstance3D) -> void:
		add_child(model)


func _orchard_roots() -> bool:
	var region := Orchard.new()
	var shore := PackedVector2Array()
	shore.resize(93 * 155)
	var plaza := Rect2(-4., -4., 8., 8.)
	var chapter := {"center": Vector2.ZERO, "rooms": [{"key": "court", "rect": plaza}]}
	var trees := []
	for x: float in [3., 5., 9., 31.]:
		trees.append(Transform3D(Basis(Vector3.UP, x), Vector3(x, -.27, 1.)))
	region.batches[["Cinder"]] = trees
	region.materials.Rock = StandardMaterial3D.new()
	preload("res://caldera_shores.gd").build(region, chapter, shore)
	var ok := region.get_child_count() == 2
	var raised := 0
	for grove in region.get_children():
		var bounds: AABB = grove.mesh.get_aabb()
		if bounds.size.y > 1.:
			raised += 1
		ok = ok and bounds.size.x < 7. and bounds.size.y > .3
		for vertex: Vector3 in grove.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
			ok = ok and vertex.is_finite() and not plaza.has_point(Vector2(vertex.x, vertex.z))
	region.free()
	var tree := preload("res://caldera_shores.gd").new("graft-test")
	shore.fill(Vector2(0., -.25))
	var stock := Transform3D(Basis.IDENTITY, Vector3(5., -.27, 0.))
	tree._graft(Vector2(5., 0.), stock, shore, chapter)
	var before_submerged := tree.rng.state
	tree._understory(Vector2(5., 0.), stock, shore, chapter)
	tree.rng.state = before_submerged
	ok = ok and tree._points.is_empty()
	shore.fill(Vector2.ZERO)
	tree._graft(Vector2(5., 0.), stock, shore, chapter)
	ok = ok and tree._indices.size() > 0 and tree._indices.size() <= 256 * 3
	for i in range(0, tree._indices.size(), 3):
		var a := tree._indices[i]
		var b := tree._indices[i + 1]
		var c := tree._indices[i + 2]
		var normal := (tree._points[c] - tree._points[a]).cross(tree._points[b] - tree._points[a])
		ok = ok and normal.dot(tree._normals[a] + tree._normals[b] + tree._normals[c]) > 0.
	for vertex: Vector3 in tree._points:
		ok = ok and vertex.x > plaza.end.x
	var before := tree._points.size()
	var faces := tree._indices.size()
	tree._understory(Vector2(5., 0.), stock, shore, chapter)
	var added := tree._indices.size() - faces
	ok = ok and added > 0 and added <= 672 * 3
	ok = ok and tree._points.size() - before <= 624
	for i in range(before, tree._points.size()):
		var vertex: Vector3 = tree._points[i]
		ok = ok and vertex.is_finite() and vertex.x > plaza.end.x and vertex.y < .94 and tree._normals[i].is_normalized()
	for i in range(faces, tree._indices.size(), 3):
		var a := tree._indices[i]
		var b := tree._indices[i + 1]
		var c := tree._indices[i + 2]
		var normal := (tree._points[c] - tree._points[a]).cross(tree._points[b] - tree._points[a])
		ok = ok and normal.dot(tree._normals[a] + tree._normals[b] + tree._normals[c]) > .000001
	tree._root_ball(Vector2(5., 0.), stock, shore, 1.)
	var high := preload("res://caldera_shores.gd").new("graft-test")
	stock.origin.y += 1.17
	shore.fill(Vector2(0., 1.17))
	high._graft(Vector2(5., 0.), stock, shore, chapter)
	high._understory(Vector2(5., 0.), stock, shore, chapter)
	high._root_ball(Vector2(5., 0.), stock, shore, 1.)
	if high._points.size() != tree._points.size():
		return false
	for i in high._points.size():
		ok = ok and high._points[i].distance_to(tree._points[i] + Vector3.UP * 1.17) < .001
	return ok and raised == 1


func fail(message: String) -> void:
	push_error(message)
	quit(1)
