extends RefCounted
## The server supplies each room and its openings. Exterior buttresses,
## collapsed ledges and ornament stay outside the union of walkable tiles.
const KIT := preload("res://assets/buried.glb")
const DIRECTIONS := [Vector2i.UP, Vector2i.RIGHT, Vector2i.DOWN, Vector2i.LEFT]


static func workshop(region: Node, room: Dictionary, tiles: Dictionary, bays: Dictionary) -> void:
	match room.id:
		"seal":
			preload("res://vault_door.gd").build(region, room, tiles, bays)
		"flood", "pool":
			preload("res://vault_cistern.gd").build(region, room, tiles, bays)
		"toll", "choir":
			preload("res://vault_trades.gd").build(region, room, tiles, bays)
		"dawn", "dusk":
			preload("res://vault_watches.gd").build(region, room, tiles)
		"nave":
			preload("res://vault_ropes.gd").build(region, room, tiles)
		"foyer":
			preload("res://vault_sluice.gd").build(region, room, tiles, bays)
		"loom":
			preload("res://vault_loom.gd").build(region, room, tiles, bays)


static func build(region: Node, pieces: Array) -> void:
	var templates := KIT.instantiate()
	for mesh in templates.find_children("*", "MeshInstance3D", true, false):
		region.library[str(mesh.name)] = mesh.mesh
	templates.free()
	region.orchard.fleet.furnish(region)
	var marks := branch_marks(pieces)
	var tiles := {}
	var bounds := {}
	var ledges := {}
	for room in pieces:
		var resin: bool = room.kind in ["garden", "ash"] or room.id.begins_with("amber_lane_")
		var style := "Resin" if resin else "Flood"
		var corner := Vector2i(room.x - room.w * .5, room.z - room.d * .5)
		var rect := Rect2(corner, Vector2(room.w, room.d))
		bounds[style] = bounds[style].merge(rect) if bounds.has(style) else rect
		for dx in int(room.w):
			for dz in int(room.d):
				tiles[corner + Vector2i(dx, dz)] = style
		_pave(region, room, corner, style)
		if room.kind == "passage":
			region.arcade(room)
			if marks.has(room.id):
				_mark(region, room, marks[room.id])
		else:
			region.chamber(room)
			_corners(region, rect, style)

			for step: Vector2i in [Vector2i.UP, Vector2i.RIGHT]:
				var half := (rect.size.y if step.y else rect.size.x) * .5
				var wall := Vector2i(room.x, room.z) + step * (int(half) - 1)
				var detail := style + "Niche"
				if room.kind in ["cistern", "entrance", "forge"]:
					detail = "Stopcock"
				ledges[wall] = detail
	var bays := {}
	for room in pieces:
		workshop(region, room, tiles, bays)
		if room.kind == "vault" or room.id == "hound":
			var wall := cavern(room, tiles)
			region.add_child(wall)
			region.cavern_bounds.append(wall.transform * wall.mesh.get_aabb())
	var rng := RandomNumberGenerator.new()
	rng.seed = 7182
	var talus := {}
	# Keep each outcrop below the floor or at least its own radius away.
	var exclusion := {}
	for tile: Vector2i in tiles:
		for axis: Vector2i in DIRECTIONS:
			if tiles.has(tile + axis):
				continue
			for dx in range(-3, 4):
				for dz in range(-3, 4):
					exclusion[tile + Vector2i(dx, dz)] = true
	for cell: Vector2i in tiles:
		var style: String = tiles[cell]
		for step: Vector2i in DIRECTIONS:
			if tiles.has(cell + step):
				continue
			var p := Vector2(cell + step) + Vector2(.5, .5)
			var high := step in [Vector2i.UP, Vector2i.RIGHT]
			var yaw := atan2(-step.x, -step.y)
			var wall: String = bays.get(cell + step, style + ("Wall" if high else "Coping"))
			if not wall.is_empty():
				region.place(wall, p.x, p.y, 1, yaw)
			if high and ledges.has(cell) and not bays.has(cell + step):
				region.place(ledges[cell], p.x - .5 * absf(step.y), p.y - .5 * absf(step.x), 1, yaw)
			for i in [2, 4, 8]:
				var out: Vector2i = cell + step * int(i)
				if tiles.has(out):
					break
				if talus.has(out) or rng.randf() < .61:
					continue
				talus[out] = true
				var size := (
					rng.randf_range(.63, 1.16)
					if exclusion.has(out)
					else rng.randf_range(1.12, 1.94)
				)
				var x := out.x + .5
				var z := out.y + .5
				region.place("Karst", x, z, size, rng.randf() * TAU, -2.18)
				if style == "Resin" and i == 2 and rng.randf() < .22:
					region.place("Honeycomb", x, z, .58, rng.randf() * TAU, -1.49)
	for key in bounds:
		var rect: Rect2 = bounds[key]
		if RenderingServer.get_current_rendering_method() == "gl_compatibility":
			const Contacts := preload("res://soil_contacts.gd")
			var floor_material: ShaderMaterial = region.materials.Rock.duplicate(false)
			Contacts.bind_map(floor_material, rect.get_center(), Contacts.vault_map(rect, region.batches))
			region.materials[key + "Setts"] = floor_material
			region.materials[key + "Trim"] = floor_material
			region._sky.surfaces.append(floor_material)
		var bed := rect.grow(30)
		if bounds.has("Flood") and bounds.has("Resin"):
			var divide: float = (bounds.Flood.end.x + bounds.Resin.position.x) * .5
			if key == "Flood":
				bed.size.x = divide - bed.position.x
			else:
				bed.size.x = bed.end.x - divide
				bed.position.x = divide
		_sink(region, bed, key == "Resin")


static func cavern(room: Dictionary, tiles: Dictionary) -> MeshInstance3D:
	var stone := SurfaceTool.new()
	stone.begin(Mesh.PRIMITIVE_TRIANGLES)
	stone.set_smooth_group(-1)
	var rng := RandomNumberGenerator.new()
	rng.seed = hash(room.id)
	var center := Vector2i(room.x, room.z)
	var levels := [-2.2, .6, 2.6, 3.2, 4.5, 5.1, 7.7, 11.]
	for axis: Vector2i in DIRECTIONS:
		var across := Vector2i(-axis.y, axis.x)
		var half := int((room.d if axis.y else room.w) * .5)
		var span := int((room.w if axis.y else room.d) * .5)
		var previous := PackedVector3Array()
		for i in range(-span - 3, span + 4):
			var column := PackedVector3Array()
			var depth := rng.randf_range(-.55, .55)
			var corner := absi(i) == span + 3
			var shift := 0. if corner else rng.randf_range(-.15, .15)
			for level in levels.size():
				var lip := -.42 if level in [2, 4] else .18
				var offset := depth + lip + rng.randf_range(-.36, .36)
				var radius := half + 3. + (0. if corner else offset)
				var along := float(i) + signf(i) * maxf(0., absf(i) - 2.) * (radius / (half + 3.) - 1.)
				var pos := Vector2(axis) * radius + Vector2(across) * along
				var y := float(levels[level]) + shift
				column.append(Vector3(pos.x, y, pos.y))
			var cell := Vector2(center) + Vector2(axis) * (half + .5) + Vector2(across) * (i - .5)
			if previous and not tiles.has(Vector2i(cell.floor())):
				for row in range(1, levels.size()):
					var quad := [previous[row-1], previous[row], column[row], column[row-1]]
					for index in [0, 1, 2, 0, 2, 3]:
						var p: Vector3 = quad[index]
						stone.set_uv(Vector2(i - 1 if index < 2 else i, p.y))
						stone.set_uv2(Vector2(axis) * (half + 3.))
						stone.add_vertex(p)
			previous = column
	stone.generate_normals()
	var surface := ShaderMaterial.new()
	surface.shader = preload("res://cavern_face.gdshader")
	surface.set_shader_parameter("resin", room.id == "hound")
	surface.set_shader_parameter("geology", preload("res://surfaces/geology.png"))
	var rock := MeshInstance3D.new()
	rock.mesh = stone.commit()
	rock.material_override = surface
	rock.position = Vector3(room.x, 0., room.z)
	rock.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rock.visibility_range_end = 48.
	return rock


static func branch_marks(pieces: Array) -> Dictionary:
	var marks := {}
	for end in pieces:
		if end.id not in ["dawn", "dusk", "toll", "choir"]:
			continue
		for lane in pieces:
			if lane.kind != "passage" or lane.x != end.x or lane.z * end.z <= 0.:
				continue
			if absf(lane.z) < absf(end.z):
				marks[lane.id] = end.id if end.kind == "shrine" else "coffer"
	return marks


static func _mark(region: Node, room: Dictionary, mark: String) -> void:
	var direction := signf(room.z)
	var start := Vector3(room.x, 0., room.z - direction * room.d * .5)
	var ink := ShaderMaterial.new()
	ink.shader = preload("res://bell_inlay.gdshader")
	ink.set_shader_parameter("symbol", ["dawn", "dusk", "coffer"].find(mark))
	ink.set_shader_parameter("grain", region.materials.Rock.get_shader_parameter("grain"))
	for arch in [false, true]:
		var seal := MeshInstance3D.new()
		var disk := QuadMesh.new()
		disk.size = Vector2.ONE * (1.18 if arch else 2.46)
		seal.mesh = disk
		seal.material_override = ink
		seal.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		seal.visibility_range_end = 32.
		seal.rotation.y = PI if direction > 0. else 0.
		if arch:
			seal.position = start + Vector3(0., 3.48, -.17 * direction)
		else:
			seal.rotation.x = -PI * .5
			seal.position = start + Vector3(0., .018, -1.52 * direction)
		region.add_child(seal)


static func _corners(region: Node, rect: Rect2, style: String) -> void:
	var center := rect.get_center()
	for dx in [-1., 1.]:
		var x := center.x + float(dx) * (rect.size.x * .5 + .5)
		region.place(style + "Cap", x, rect.end.y + .5, 1, 0)
		if style == "Resin":
			region.place(style + "Cap", x, rect.position.y - .5, 1, 0)
			region.place("Taproot", center.x + float(dx) * 4.25, rect.position.y - .5, 1, 0)
			region.place("Taproot", rect.end.x + .5, center.y + float(dx) * 4.25, 1, -PI * .5)


static func _pave(region: Node, room: Dictionary, corner: Vector2i, style: String) -> void:
	for dx in range(0, int(room.w), 2):
		for dz in range(0, int(room.d), 2):
			var x := corner.x + dx + 1
			var z := corner.y + dz + 1
			var edge_x: bool = dx == 0 or dx + 2 == room.w
			var edge_z: bool = dz == 0 or dz + 2 == room.d
			var angle := (
				(PI * .5 if edge_z else 0.)
				if edge_x != edge_z
				else posmod(x * 7 + z * 3, 5) * PI * .5
			)
			region.place(style + ("Trim" if edge_x != edge_z else "Setts"), x, z, 1, angle)


static func _sink(region: Node, rect: Rect2, resin: bool) -> void:
	var bed := MeshInstance3D.new()
	var surface := PlaneMesh.new()
	# Match the outer borders midway between dungeons with no overlap.
	surface.size = rect.size
	var pool := ShaderMaterial.new()
	pool.shader = preload("res://buried.gdshader")
	pool.set_shader_parameter("resin", resin)
	pool.set_shader_parameter("swell", preload("res://surfaces/swell.png"))
	pool.set_shader_parameter("geology", preload("res://surfaces/geology.png"))
	surface.material = pool
	bed.mesh = surface
	var center := rect.get_center()
	bed.position = Vector3(center.x, -1.85, center.y)
	bed.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	region.add_child(bed)
