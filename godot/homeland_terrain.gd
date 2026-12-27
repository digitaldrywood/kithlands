extends RefCounted
## Shared walkable floor and waterline mesh for the current homeland.

const N := 93
const BLOCK := 6
const RIDGE_LIMIT := 25.
const DETAIL_LIMIT := 7.
const TILE := 31
const LEVEL := -.244
# Pool waves move by .021 m, molten rock by up to .053 m. Allow depth precision too.
const SHORE_MARGIN := .065
enum Layer { FULL, LAND, WATER }


class Raster:
	var inputs: PackedByteArray
	var shore: PackedVector2Array
	var colors: PackedColorArray
	var clusters: PackedVector4Array
	var runners: PackedVector4Array
	var next_state: int

	func bytes() -> int:
		return inputs.size() + 8 + shore.size() * 8 + (colors.size() + clusters.size() + runners.size()) * 16


class RasterCache:
	const LIMIT := 4 * 1024 * 1024
	var entries: Dictionary[String, Raster] = {}
	var hits := 0

	func bytes() -> int:
		var total := 0
		for raster: Raster in entries.values():
			total += raster.bytes()
		return total

	func store(id: String, raster: Raster) -> void:
		entries.erase(id)
		if bytes() + raster.bytes() <= LIMIT:
			entries[id] = raster


class Patch:
	var center: Vector2
	var half: Vector2
	var trail: bool
	var building: bool
	var refuge: bool

	func _init(room: Dictionary) -> void:
		center = room.rect.get_center()
		half = room.rect.size / 2
		trail = room.trail
		building = room.key in ["hall", "door", "shop", "porch", "gallery", "steps"]
		refuge = room.key == "refuge"


# Match the diagonal of each pair of terrain triangles. Beyond the central
# metre grid, two longer intervals extend the hills to the horizon.
static func _cell(distance: float, inner := 44.) -> float:
	var d := absf(distance)
	if d <= inner:
		return distance
	var t := inner + (d - inner) / 10. if d <= inner + 10. else inner + 1. + (d - inner - 10.) / 26.
	return signf(distance) * minf(t, inner + 1.999)


static func height_at(offset: Vector2, shore: PackedVector2Array) -> float:
	var p := Vector2(_cell(offset.x), _cell(offset.y, 75.)) + Vector2(46., 77.)
	var i := floori(p.x) + floori(p.y) * N
	var d := p - p.floor()
	var low := shore[i].y
	var high := shore[i + N + 1].y
	if d.x > d.y:
		return low * (1. - d.x) + shore[i + 1].y * (d.x - d.y) + high * d.y
	return low * (1. - d.y) + shore[i + N].y * (d.y - d.x) + high * d.x


static func clinker_bases(mesh: Mesh) -> PackedVector2Array:
	var bases := PackedVector2Array()
	for vertex: Vector3 in mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
		if vertex.y < -.017:
			bases.append(Vector2(vertex.x, vertex.z))
	return bases


static func clinker_height(
	offset: Vector2, shore: PackedVector2Array, bases: PackedVector2Array, size: float, yaw: float
) -> float:
	var low := INF
	var high := -INF
	var pose := Transform2D(-yaw, offset).scaled_local(Vector2.ONE * size)
	for base in bases:
		var y := height_at(pose * base, shore)
		low = minf(low, y)
		high = maxf(high, y)
		if high - low > .026 * size:
			return INF
	return low + .013 * size


static func floor_distance(p: Vector2, focus: Vector2, rows: Array) -> float:
	var local := p - focus
	if absf(local.x) > 44. or absf(local.y) > 75.:
		return INF
	var col := floori((local.x + 46.) / BLOCK)
	var row := floori((local.y + 77.) / BLOCK)
	var best := INF
	for patch: Patch in rows[row][col]:
		var gap := (p - patch.center).abs() - patch.half
		best = minf(best, maxf(gap.x, gap.y))
	return best


static func _row_blocks(focus: Vector2, row: int, patches: Array[Patch]) -> Array:
	var blocks := []
	var north := _outer(row - 77, 75)
	var south := _outer(mini(row + BLOCK, 154) - 77, 75)
	var candidates: Array[Patch] = []
	for room in patches:
		var z := room.center.y - focus.y
		if z + room.half.y >= north - RIDGE_LIMIT and z - room.half.y <= south + RIDGE_LIMIT:
			candidates.append(room)
	var distances := PackedFloat64Array()
	distances.resize(candidates.size())
	for col in range(0, N, BLOCK):
		var west := _outer(col - 46)
		var east := _outer(mini(col + BLOCK, N - 1) - 46)
		var center := focus + Vector2(west + east, north + south) * .5
		var radius := maxf(east - west, south - north) * .5
		var nearest := RIDGE_LIMIT
		for k in candidates.size():
			var room := candidates[k]
			var edges := (center - room.center).abs() - room.half
			distances[k] = maxf(edges.x, edges.y)
			nearest = minf(nearest, distances[k] + radius)
		var limit := maxf(DETAIL_LIMIT, nearest) + radius
		var nearby: Array[Patch] = []
		for k in candidates.size():
			if distances[k] <= limit:
				nearby.append(candidates[k])
		blocks.append(nearby)
	return blocks


static func _relief(id: String, p: Vector2, wave: float) -> float:
	var fold := sin(p.x * .19 + p.y * .28)
	var cross := cos(p.y * .31 - p.x * .09)
	var ridge := .61 + .19 * fold + .16 * cross
	match id:
		"alden":
			var levee := sin(p.y * .18 + .76 * fold)
			return .53 + .24 * levee + .14 * cross + .035 * wave
		"rook":
			var vent := smoothstep(.46, .88, ridge + .04 * wave)
			return .24 + .68 * vent + .08 * wave
		"mira":
			var step := ridge * 4.
			return .23 * (floorf(step) + smoothstep(.3, .74, step - floorf(step))) + .045 * wave
		"brin":
			var seam := sin(p.x * .34 - p.y * .13 + .35 * cross)
			return .23 + .48 * smoothstep(-.45, .18, seam) + .17 * fold + .055 * wave
		"kest":
			return .34 + .47 * (1. - absf(fold)) + .19 * cross + .08 * wave
		"fenn":
			var reef := smoothstep(.48, .96, ridge)
			return .27 + .74 * reef + .075 * wave
		"vara":
			var crest := 1. - absf(cross * .79 + fold * .21)
			return .25 + .71 * crest * crest + .11 * fold + .06 * wave
		"oren":
			var channel := cos(p.x * .13 + .8 * cross)
			return .26 + .36 * channel * channel + .11 * fold + .036 * wave
		"sol":
			return .24 + .38 * smoothstep(.34, .54, ridge) + .32 * smoothstep(.68, .84, ridge) + .03 * wave
	return ridge + wave * .11


static func _foothill(id: String, p: Vector2, wave: float, bank: float, scale: float, wet: bool) -> float:
	var toe := 7.5 if wet else 3.25
	if bank <= toe:
		return 0.
	var profile := _relief(id, p, wave)
	var high := smoothstep(8., RIDGE_LIMIT, bank)
	var sweep := p.x * .24 + p.y * .11 + .46 * sin(p.y * .32)
	var channel := absf(sin(sweep + .22 * wave))
	var spur := smoothstep(.13, .85, channel)
	var shoulder := smoothstep(toe, toe + 8., bank) * (1. - smoothstep(12., RIDGE_LIMIT, bank))
	var ridge := profile * (.16 + .24 * spur) * shoulder
	if wet:
		ridge *= .48
	elif id == "fenn":
		ridge *= .64
	elif id == "mira" or id == "brin":
		var step := ridge * 15.
		ridge = (floorf(step) + smoothstep(.2, .78, step - floorf(step))) / 15.
	return scale * (high * profile + ridge)


static func _round_bank(
	shore: PackedVector2Array, points: PackedVector3Array, apron: PackedInt32Array
) -> void:
	var source := shore.duplicate()
	for i in apron:
		var sides := source[i - 1].y + source[i + 1].y + source[i - N].y + source[i + N].y
		var corners := (
			source[i - N - 1].y + source[i - N + 1].y
			+ source[i + N - 1].y + source[i + N + 1].y
		)
		var height := (source[i].y * 4. + sides * 2. + corners) / 16.
		shore[i].y = height
		points[i].y = height


static func build(
	region: Node3D, id: String, chapter: Dictionary, water: bool, floor_rows: Array = []
) -> PackedVector2Array:
	var focus: Vector2 = chapter.center
	var grade := preload("res://homeland_grade.gd").new(id, focus)
	var soil := Color(region.BIOMES[id][0]).srgb_to_linear()
	var road := Color(region.BIOMES[id][1]).srgb_to_linear()
	var data := []
	data.resize(Mesh.ARRAY_MAX)
	var points := PackedVector3Array()
	var shore := PackedVector2Array()
	var apron := PackedInt32Array()
	var clusters := PackedVector4Array()
	var runners := PackedVector4Array()
	var verge := RandomNumberGenerator.new()
	verge.seed = id.hash() + 71
	var colors := PackedColorArray()
	var normals := PackedVector3Array()
	var upland: float = (
		{
			"brin": 10.1,
			"vara": 9.4,
			"kest": 9.7,
			"fenn": 13.6,
			"mira": 7.6,
			"alden": 5.4,
			"oren": 6.8,
			"sol": 4.9,
			"rook": 10.8
		}
		. get(id, 0.)
	)
	# Cull whole rows before rasterising the many small, angled trail segments.
	# Upland silhouettes extend 25 m beyond the walkable bank.
	var patches: Array[Patch] = []
	var cache: RasterCache = region._terrain_rasters
	var inputs := [focus, water, soil, road, region.rng.seed, region.rng.state]
	var deck := id in ["alden", "brin", "oren", "rook", "sol", "vara"]
	var extent := Vector2(6.1, 3.8) if id == "alden" else Vector2(3.12, 3.12)
	for room in chapter.rooms:
		room.trail = room.key.get_slice("_", 0) in ["trail", "cut", "landing"]
		patches.append(Patch.new(room))
		inputs.append(room.rect)
		inputs.append(room.key)
	var signature := var_to_bytes(inputs)
	var saved: Raster = cache.entries.get(id)
	var reuse := saved != null and saved.inputs == signature
	if reuse:
		cache.hits += 1
		shore = saved.shore.duplicate()
		colors = saved.colors
		clusters = saved.clusters
		runners = saved.runners
		region.rng.state = saved.next_state
	var columns := PackedFloat32Array()
	var spans := PackedFloat32Array()
	columns.resize(N)
	spans.resize(N)
	for col in N:
		columns[col] = _outer(col - 46)
	for col in range(1, N - 1):
		spans[col] = columns[col + 1] - columns[col - 1]
	normals.resize(N * 155)
	normals.fill(Vector3.UP)
	var blocks := []
	for j in 155:
		var z := _outer(j - 77, 75)
		if j % BLOCK == 0:
			blocks = _row_blocks(focus, j, patches)
			floor_rows.append(blocks)
		if reuse:
			for col in N:
				var height := shore[j * N + col].y
				points.append(Vector3(focus.x + columns[col], height, focus.y + z))
			continue
		for i in N:
			var nearby: Array[Patch] = blocks[floori(float(i) / BLOCK)]
			var p := focus + Vector2(columns[i], z)
			var bank := 100.0
			var margin := 10.
			var built := false
			var path := 100.0
			var wave := sin(p.x * 0.59) * cos(p.y * 0.54)
			for room in nearby:
				var offset := (p - room.center).abs()
				var edges := offset - room.half
				var distance := maxf(edges.x, edges.y)
				bank = minf(bank, distance)
				# Beyond seven metres only the distant bank affects the mesh.
				# Even the widest building clearance ends at 6.5 metres.
				if distance > DETAIL_LIMIT:
					continue
				if water and edges.x < 5. and edges.y < 5.:
					# The navigation floor is a union of boxes. A smooth minimum
					# of Euclidean corner distances closes their sawtooth notches.
					var gap := edges.max(Vector2.ZERO).length()
					var lap := maxf(0., 1.84 - absf(margin - gap))
					margin = minf(margin, gap) - lap * lap / 7.36
				if room.trail:
					path = minf(path, offset.length() * .68)
					continue
				if room.building:
					built = built or maxf(edges.x, edges.y) < 1.07
				elif room.half.x == room.half.y:
					built = built or (offset.x <= extent.x and offset.y <= extent.y)
					if room.refuge:
						built = (built or (p - room.center - Vector2(-5, 2)).length_squared() < 2.2)
				elif deck:
					# Decks and masonry sit on the route. Keep verge plants off the walking surface.
					built = built or maxf(edges.x, edges.y) < 0.49
				if room.half.x == room.half.y:
					path = minf(path, offset.length() * 0.72)
				elif room.half.x > room.half.y:
					path = minf(path, maxf(edges.x, offset.y))
				else:
					path = minf(path, maxf(edges.y, offset.x))
			var rise := grade.height(p)
			var h := rise - 0.018
			if water:
				# Keep every walkable half-grid corner level. Only the
				# surrounding apron descends into the basin.
				if bank > .71:
					if bank < 3.5 and i > 0 and i < N - 1 and j > 0 and j < 154:
						apron.append(shore.size())
					var swell := sin(p.x * .51 + p.y * .32) * cos(p.y * .39 - p.x * .21)
					var toe := .45 + .28 * swell + .14 * wave
					var width := 1.45 if id == "oren" else 1.3 if id == "alden" else 1.18
					h -= smoothstep(toe, toe + width, margin) * (.66 + rise)
			elif bank > 1.65:
				# Sea trenches, flower terraces and weathered glacial hollows
				# taper to zero before the four corners of a walkable metre.
				var drift := cos(p.x * .93 + p.y * .37) * sin(p.y * .71 - p.x * .31)
				var coast := smoothstep(1.65, 5.8, bank)
				if id == "fenn":
					h -= coast * (1.76 + .65 * drift + .42 * wave)
				elif id == "mira":
					h += coast * (.28 + sin(p.y * 1.17) * .12 + .53 * wave)
				elif id == "vara":
					h += coast * (.81 + drift * .76 + wave * .43)
				elif id == "brin":
					h += coast * floorf(1.68 + drift + wave * .84) * .59
				elif id == "kest":
					h += coast * (.92 + drift * .64 - wave * .93)
			h += _foothill(id, p - focus, wave, bank, upland, water)
			var mix := clampf(2.24 - path + wave * 0.51 + region.rng.randf_range(-0.42, 0.42), 0, 1)
			var tint := soil.lerp(road, mix)
			var value := clampf(
				(
					0.86
					+ wave * 0.34
					+ region.rng.randf_range(-0.18, 0.18)
					- clampf(bank * 0.1, 0, 0.4)
				),
				0.34,
				1.38
			)
			colors.append(Color(tint.r * value, tint.g * value, tint.b * value))
			# Shared bank height on both surfaces keeps foam and wet soil in register.
			shore.append(Vector2(mix, h))
			# Cluster rosettes and small stones along the edge of the route.
			if (
				not built
				and path >= 1.98
				and bank > -4.8
				and bank < 0.1
				and verge.randf() < 0.34 + wave * 0.2
			):
				var tuft_size := verge.randf_range(0.51, 1.08)
				var heading := verge.randf() * TAU
				var patch := p + Vector2.from_angle(heading) * .18
				clusters.append(Vector4(patch.x, patch.y, tuft_size, heading))
				if id in ["mira", "alden", "oren", "kest"] and bank < -1.4:
					# Low runners beneath the flowering stalks. Reuse the
					# batched Tuft mesh and keep the lanes clear of tall grass.
					var runner := p + Vector2.from_angle(heading + 1.74) * .38
					runners.append(Vector4(runner.x, runner.y, tuft_size * .68, heading + .83))
				if verge.randf() < 0.63:
					var tip := patch + Vector2.from_angle(heading) * 0.43
					clusters.append(Vector4(tip.x, tip.y, tuft_size * 0.72, heading + 2.4))
			points.append(Vector3(p.x, h, p.y))
	if not reuse:
		if not apron.is_empty():
			_round_bank(shore, points, apron)
		var raster := Raster.new()
		raster.inputs = signature
		raster.shore = shore.duplicate()
		raster.colors = colors
		raster.clusters = clusters
		raster.runners = runners
		raster.next_state = region.rng.state
		cache.store(id, raster)
	_place_verge(region, region.VERGE[id], clusters, focus, shore)
	_place_verge(region, "Tuft", runners, focus, shore)
	for row in range(1, 154):
		var span_z := _outer(row - 76, 75) - _outer(row - 78, 75)
		for col in range(1, N - 1):
			var k := row * N + col
			var span_x := spans[col]
			normals[k] = (
				Vector3(
					(shore[k - 1].y - shore[k + 1].y) / span_x,
					1.,
					(shore[k - N].y - shore[k + N].y) / span_z
				)
				. normalized()
			)
	data[Mesh.ARRAY_TEX_UV] = shore
	data[Mesh.ARRAY_VERTEX] = points
	data[Mesh.ARRAY_NORMAL] = normals
	data[Mesh.ARRAY_COLOR] = colors
	var lean := preload("res://graphics_profile.gd").lean_surface(region.get_viewport())
	_surface(region, data, region.materials[id], lean, Layer.LAND if water else Layer.FULL)
	if water:
		_waterside(region, id, points)
		for index in points.size():
			points[index].y = LEVEL
		data[Mesh.ARRAY_VERTEX] = points
		normals.fill(Vector3.UP)
		data[Mesh.ARRAY_NORMAL] = normals
		data[Mesh.ARRAY_COLOR] = null
		var water_surface: ShaderMaterial = (
			region.materials.Lava if id == "rook" else region.materials.Pool
		)
		if water_surface and id != "rook":
			# The region owns one pool material. All visible tiles share its bank field.
			water_surface.set_shader_parameter("estuary", region.FLOOR[id])
		_surface(region, data, water_surface, lean, Layer.WATER)

	return shore


static func _place_verge(
	region: Node3D, kind: String, plants: PackedVector4Array, focus: Vector2, shore: PackedVector2Array
) -> void:
	var ring := PackedVector2Array()
	var radius := .68 if kind == "Tuft" else .49
	for i in 12:
		ring.append(Vector2.from_angle(TAU * i / 12.) * radius)
	var samples := PackedFloat32Array()
	samples.resize(ring.size())
	for plant in plants:
		var center := Vector2(plant.x, plant.y) - focus
		var ground := height_at(center, shore)
		var size := plant.z
		for attempt in 3:
			var grade := Vector2.ZERO
			for i in ring.size():
				samples[i] = (height_at(center + ring[i] * size, shore) - ground) / size
				grade += samples[i] * ring[i]
			grade = (grade * (2. / (ring.size() * radius * radius))).limit_length(.6)
			var sink := 0.
			for i in ring.size():
				sink = maxf(sink, grade.dot(ring[i]) - samples[i])
			if sink <= .08:
				region.place(kind, plant.x, plant.y, size, plant.w, ground - size * sink, 1., grade)
				break
			size *= .68


# Large one-piece strips still touch the camera frustum at their far
# corners. Compact tiles let the GPU skip untouched ground and water.
# Every shared border copies the same bank samples, normals and colours.
static func _surface(
	region: Node3D, data: Array, material: Material, lean: bool, layer: Layer
) -> void:
	var rows: int = data[Mesh.ARRAY_VERTEX].size() / N - 1
	var stride := TILE if lean else rows
	var layouts := {}
	for row in range(0, rows, stride):
		for col in range(0, N - 1, stride):
			var size := Vector2i(mini(stride, N - 1 - col), mini(stride, rows - row))
			var tile := _tile(data, col, row, size.x, size.y) if lean else data
			if layer == Layer.FULL:
				if not layouts.has(size):
					layouts[size] = _grid(size.x, size.y)
				tile[Mesh.ARRAY_INDEX] = layouts[size]
			else:
				var indices := _exposed(size.x, size.y, tile[Mesh.ARRAY_TEX_UV], layer)
				if indices.is_empty():
					continue
				tile[Mesh.ARRAY_INDEX] = indices
			var mesh := ArrayMesh.new()
			mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, tile)
			var part := MeshInstance3D.new()
			part.mesh = mesh
			if layer == Layer.WATER:
				# Ashfall's second pass lifts the heat shimmer .58 m.
				part.extra_cull_margin = .6 if material == region.materials.Lava else .03
			part.material_override = material
			part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			region._scenery(part)


static func _tile(data: Array, col: int, row: int, w: int, h: int) -> Array:
	var tile := []
	tile.resize(Mesh.ARRAY_MAX)
	for attr in [Mesh.ARRAY_VERTEX, Mesh.ARRAY_TEX_UV, Mesh.ARRAY_COLOR, Mesh.ARRAY_NORMAL]:
		if data[attr] == null:
			continue
		var part = data[attr].slice(0, 0)
		for z in range(row, row + h + 1):
			var first := z * N + col
			part.append_array(data[attr].slice(first, first + w + 1))
		tile[attr] = part
	return tile


# The two opaque height fields use the same diagonal. If one surface is
# above the other at all three corners, it covers the entire lower triangle.
# Keep the original height samples and normals for picking and bank shading.
static func _exposed(
	w: int, h: int, shore: PackedVector2Array, layer: Layer
) -> PackedInt32Array:
	var indices := PackedInt32Array()
	indices.resize(w * h * 6)
	var count := 0
	var side := 1. if layer == Layer.LAND else -1.
	var cutoff := LEVEL * side - SHORE_MARGIN
	for z in h:
		for x in w:
			var a := z * (w + 1) + x
			var b := a + w + 1
			var both := shore[a].y * side >= cutoff or shore[b + 1].y * side >= cutoff
			if both or shore[a + 1].y * side >= cutoff:
				indices[count] = a
				indices[count + 1] = a + 1
				indices[count + 2] = b + 1
				count += 3
			if both or shore[b].y * side >= cutoff:
				indices[count] = a
				indices[count + 1] = b + 1
				indices[count + 2] = b
				count += 3
	indices.resize(count)
	return indices


static func _grid(w: int, h: int) -> PackedInt32Array:
	# Same split as height_at(). Reuse this layout for all tiles of the same size.
	var indices := PackedInt32Array()
	indices.resize(w * h * 6)
	var index := 0
	for z in h:
		for x in w:
			var a := z * (w + 1) + x
			var b := a + w + 1
			indices[index] = a
			indices[index + 1] = a + 1
			indices[index + 2] = b + 1
			indices[index + 3] = a
			indices[index + 4] = b + 1
			indices[index + 5] = b
			index += 6
	return indices


static func _outer(axis: int, inner := 44) -> float:
	if absi(axis) == inner + 2:
		return signi(axis) * (inner + 36.)
	if absi(axis) == inner + 1:
		return signi(axis) * (inner + 10.)
	return float(axis)


# Trace the actual water level across the near lattice. Roots and boulders
# follow the emergent edge regardless of local grade, river width or bends.
static func _waterside(region: Node3D, id: String, points: PackedVector3Array) -> void:
	var rng := RandomNumberGenerator.new()
	rng.seed = id.hash() + 38917
	var threshold: float = {"alden": .137, "oren": .18, "rook": .11, "sol": .132}[id]
	for j in range(2, 152):
		for i in range(2, N - 3):
			var index := j * N + i
			var a := points[index]
			for step in [1, N]:
				var b := points[index + step]
				if (a.y > LEVEL) == (b.y > LEVEL) or rng.randf() > threshold:
					continue
				var p := a.lerp(b, (LEVEL - a.y) / (b.y - a.y))
				var roll := rng.randf()
				var size := rng.randf_range(.41, .86)
				var turn := rng.randf() * TAU
				if id == "oren" and roll > .72:
					region.place("Lilies", p.x, p.z, size * .78, turn, -.221)
				elif id in ["alden", "oren"] and roll > .26:
					region.place("Reeds", p.x, p.z, size, turn, LEVEL)
				else:
					var kind := "Slate" if id == "rook" else "Stone"
					region.place(kind, p.x, p.z, size * .62, turn, -.32)
