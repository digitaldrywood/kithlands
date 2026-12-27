extends SceneTree
## Use the same isolated init frame as field_terrain_test.gd.
const Finish := preload("res://field_finish.gd")
const REGION := preload("res://region.gd")
const BRIDGE := preload("res://bridge_lights.gd")
var failed := false


class StudyRegion extends REGION:
	var intrusions := 0
	var reed_count := 0
	var bank_reeds := 0
	var stone_hits := 0
	var street_bulbs := PackedVector3Array()
	var nests: Array[Transform3D] = []
	var emitters := PackedVector3Array()

	func flush() -> void:
		if _building_land:
			street_bulbs.clear()
			nests.clear()
			emitters.clear()
			var decks: Array[Transform3D] = []
			var reeds: Array[Transform3D] = []
			var rocks: Array[AABB] = []
			for key in batches:
				if (_active_land == "fenn" and key[0] == "Scallop") or (_active_land == "brin" and key[0] == "Azurite"):
					var tip := Vector3(0., .413, .25) if key[0] == "Scallop" else Vector3(.0075, 1.5784, .1577)
					for pose: Transform3D in batches[key]:
						emitters.append(pose * tip)
				if key[0] == "Roost":
					nests.append_array(batches[key])
				if key[0] == "StreetLamp":
					for pose: Transform3D in batches[key]:
						if is_equal_approx(pose.basis.y.length(), .91):
							street_bulbs.append(pose * (Vector3.UP * MARKET.bulb_height(_active_land)))
				if key[0] == "Reeds":
					reeds.append_array(batches[key])
				elif key[0] in ["Stone", "Slate"]:
					var base: AABB = library[key[0]].get_aabb()
					for pose: Transform3D in batches[key]:
						rocks.append(pose * base)
				elif key[0].get_slice("@", 0) == TRADES.SPANS[_active_land]:
					for pose: Transform3D in batches[key]:
						decks.append(pose.affine_inverse())
			reed_count = reeds.size()
			intrusions = 0
			bank_reeds = 0
			stone_hits = 0
			for reed in reeds:
				if is_equal_approx(reed.basis.x.length(), .71):
					bank_reeds += 1
				var bounds: AABB = reed * library.Reeds.get_aabb()
				for rock in rocks:
					if bounds.intersects(rock):
						stone_hits += 1
						break
				for deck in decks:
					var local := deck * reed
					if absf(local.origin.x) > 5. or absf(local.origin.z) > 4.:
						continue
					for vertex: Vector3 in library.Reeds.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
						var point := local * vertex
						if point.y > .07 and absf(point.x) < 2.9 and absf(point.z) < 1.5:
							intrusions += 1
							break
		super.flush()


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _check_slate(region: StudyRegion) -> void:
	var stone: Mesh = region.library.Slate
	var arrays := stone.surface_get_arrays(0)
	var points: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
	var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
	var welded := {}
	for i in points.size():
		_check(normals[i].is_normalized(), "Invalid slate normal")
		if points[i] in welded:
			_check(normals[i].dot(normals[welded[points[i]]]) > .97, "Hard slate seam")
			_check(colors[i] == colors[welded[points[i]]], "Split slate pigment")
		welded[points[i]] = i
	_check(welded.size() < points.size(), "Missing slate joins")
	var groups := 0
	for batch in region._landscape_root.find_children("*", "MultiMeshInstance3D", true, false):
		if batch.multimesh and batch.multimesh.mesh == stone:
			groups += 1
			_check(batch.material_override.get_shader_parameter("boulder") == true, "Sliced slate")
	_check(groups > 0, "Missing Brin boulders")


func _check_bridge_cutaway(region: StudyRegion, id: String) -> void:
	var span: String = REGION.TRADES.SPANS[id]
	var meshes := [region.library[span]]
	for key: String in region.land_keys:
		if key.begins_with(span + "@"):
			meshes.append(region.library[key])
	var segments := 0
	for batch in region._landscape_root.find_children("*", "MultiMeshInstance3D", true, false):
		var instances: MultiMesh = batch.multimesh
		if not instances or instances.mesh not in meshes:
			continue
		var material: ShaderMaterial = batch.material_override
		_check(material.get_shader_parameter("bridge_span") == true, id + " unprotected deck")
		_check(material.has_meta("exterior"), id + " sheltered bridge")
		segments += instances.instance_count
	print(id, " reeds ", region.reed_count, " crossing deck ", region.intrusions, " along span ", region.bank_reeds, " crossing rock ", region.stone_hits)
	if REGION.TRADES.EDGES[id] == "Reeds":
		_check(region.bank_reeds > 0, id + " missing reeds along the bridge")
		_check(region.stone_hits == 0, id + " reeds protrude through rock")
	_check(region.intrusions == 0, id + " reeds protrude through bridge")
	_check(segments > 0, id + " missing bridge segments")


func _check_opening_trace(region: REGION, id: String, frame: Dictionary) -> void:
	if id not in ["rook", "fenn"]:
		_check(region._trace_light == null, id + " inherited clue light")
		return
	var light := region._trace_light
	var plume := region._trace_plume
	var bounds: AABB = region.story_bounds["origin_" + id + "_0"]
	_check(bounds.grow(.03).has_point(light.position - Vector3.UP * .19), id + " light misses clue")
	var paint := plume.material_override as ShaderMaterial
	_check(paint.get_shader_parameter("draught") == (id == "fenn"), id + " incorrect plume")
	region.still_apparatus = true
	for stage in [1, 0, 1, 12, 0]:
		region.refresh(frame.merged({"origin_step": stage}, true))
		_check(plume.visible == (stage == 0), id + " wrong trace state")
		_check(is_equal_approx(light.light_energy, 2.4 if stage == 0 else .35), id + " wrong light energy")
		_check(paint.get_shader_parameter("still"), id + " moving trace")
	region.still_apparatus = false
	region.refresh(frame.merged({"origin_step": 1}, true))
	var fade := region._trace_fade
	region.refresh(frame.merged({"origin_step": 1}, true))
	_check(fade != null and region._trace_fade == fade, id + " restarted trace fade")
	region.refresh(frame.merged({"origin_step": 0}, true))
	_check(not fade.is_running() and plume.visible and not paint.get_shader_parameter("still"), id + " stale fade")


func _check_dials(region: Node3D, id: String) -> void:
	var dials: MultiMeshInstance3D = region._trial_dials
	if id not in ["alden", "fenn"]:
		_check(dials == null, id + " retained another homeland's dials")
		return
	_check(dials != null, id + " missing dials")
	if not dials:
		return
	var hands := dials.multimesh
	_check(hands.instance_count == 4 and hands.mesh == region.library[id + "Pointer"], id + " pointer mesh")
	var trials: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_trials.json"))
	var trial: Dictionary = trials[id][0]
	for board: String in [trial.start, trial.goal]:
		region._set_dials(board)
		_check(dials.visible and region._gear_board == board, id + " missing pointer update")
		for i in 4:
			var pose := REGION.dial_pose(i, int(board[i]))
			if DisplayServer.get_name() != "headless":
				_check(hands.get_instance_transform(i).is_equal_approx(pose), id + " mounted pointer " + str(i))
			var direction: Vector3 = [Vector3.UP, Vector3.RIGHT, Vector3.DOWN, Vector3.LEFT][int(board[i])]
			_check(pose.basis.y.is_equal_approx(direction), id + " pointer direction " + str(i))
			_check(pose.origin.is_equal_approx(Vector3([-.28, .28][i % 2], .28 if i < 2 else -.28, .06)), id + " pointer offset " + str(i))


func _check_tables(region: Node3D, id: String) -> void:
	var displays := {}
	var checked := []
	for name: String in region.library:
		if name.begins_with(id + "Trace"):
			displays[region.library[name]] = name
	for batch in region._landscape_root.find_children("*", "MultiMeshInstance3D", true, false):
		var mesh: Mesh = batch.multimesh.mesh
		if not displays.has(mesh):
			continue
		var corners := {}
		for vertex: Vector3 in mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
			if vertex.abs().distance_to(Vector3(.68, .7145, .4105)) < .004:
				corners[Vector2(signf(vertex.x), signf(vertex.z))] = true
		var table := corners.size() == 4
		var surface: ShaderMaterial = batch.material_override
		var masked: bool = surface.get_shader_parameter("tabletop") == true
		_check(masked == table, displays[mesh] + " table visibility")
		_check(surface.get_shader_parameter("crafted") == true, displays[mesh] + " lost evidence finish")
		if table:
			checked.append(displays[mesh])
	for name: String in REGION.TABLES:
		if name.begins_with(id + "Trace"):
			_check(name in checked, name + " missing table mesh")


func _check_lane(lane: MeshInstance3D, grade: RefCounted, rooms: Array) -> void:
	_check(lane.mesh.get_surface_count() == 1, "Split orchard lane")
	var data := lane.mesh.surface_get_arrays(0)
	const Kiln := preload("res://caldera_plaza.gd")
	for room in rooms:
		if room.key not in ["room_2", "refuge"]:
			continue
		var radius := Kiln.EDGE * (Kiln.NURSERY_SCALE if room.key == "refuge" else 1.)
		var inner := INF
		for vertex: Vector3 in data[Mesh.ARRAY_VERTEX]:
			inner = minf(inner, room.rect.get_center().distance_to(Vector2(vertex.x, vertex.z)))
		_check(absf(inner - radius) < .2, "Lane misses " + room.key + " rim")
	var finishes := {}
	var facets := [0, 0, 0, 0]
	for color: Color in data[Mesh.ARRAY_COLOR]:
		if color.a < .22:
			facets[roundi(color.a * 16.)] += 1
		else:
			finishes[roundi(color.a * 4.)] = true
	for chapter in range(1, 4):
		_check(facets[chapter] >= 6, "Missing coal for chapter %d" % chapter)
	_check(finishes.has_all([1, 2, 3, 4]), "Missing bronze, iron, clay or stone")
	for vertex: Vector3 in data[Mesh.ARRAY_VERTEX]:
		var y: float = grade.height(Vector2(vertex.x, vertex.z))
		if absf(vertex.y - y) > .02:
			_check(false, "Orchard lane detached from grade")
			break


func _check_sill(sill: MeshInstance3D, footing: RefCounted) -> void:
	var data := sill.mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = data[Mesh.ARRAY_NORMAL]
	var edge := -INF
	var width := 0.
	var ribs := {}
	var braces := {}
	var studs := {}
	for i in vertices.size():
		var point := vertices[i]
		if point.y > 4.6:
			var radius := Vector2(point.x, point.z).length()
			var angle := atan2(point.z, point.x) / TAU
			_check(radius < .86 and point.y < 5.62, "Loose kiln trim")
			if absf(point.y - 4.712) < .001 and radius > .728:
				studs[posmod(roundi(angle * 8.), 8)] = true
				_check(normals[i].dot(Vector3(point.x, 0., point.z)) > 0., "Inverted kiln stud")
			if point.y > 5.56 and point.y < 5.59:
				ribs[posmod(roundi(angle * 12.), 12)] = true
			elif point.y > 4.95 and point.y < 5.08:
				_check(radius > .46, "Vent blocked at flame height")
				braces[posmod(roundi(angle * 8.), 8)] = true
		var forward := point.z * sill.basis.z.length()
		if forward > 2.94:
			var world := sill.transform * point
			edge = maxf(edge, world.y - footing.height(world))
		if point.z < 2.25 and normals[i].y > .95 and point.y > .035:
			width = maxf(width, absf(point.x))
		_check(point.z < 1.8 or point.z > 2.25 or point.y < .055, "Brick intersects grate")
	_check(ribs.size() == 12 and braces.size() == 8 and studs.size() == 8 and sill.mesh.get_surface_count() == 1, "Incomplete kiln vent")
	_check(width > .9 and width < 1., "Kiln opening unsupported")
	_check(edge > .005 and edge < .035, "Kiln edge misses floor by " + str(edge))
	_check(sill.mesh.get_aabb().position.y * sill.basis.y.length() < -.45, "Shallow kiln footing")


func _check_beacon(mesh: Mesh, kind: String) -> void:
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var clinic := kind == "Dispensary"
	var center := 6.806 if clinic else 5.44
	var radius := .208 if clinic else .31
	var height := .488 if clinic else .55
	var pigment := Vector3(128, 242, 237) if clinic else Vector3(129, 238, 220)
	for channel in 3:
		pigment[channel] = pow(pigment[channel] / 255., 2.2)
	var corners := {}
	for i in vertices.size():
		var v := vertices[i]
		var tint := Vector3(colors[i].r, colors[i].g, colors[i].b)
		var error := (tint - pigment).abs()
		if v.y <= 4.85 or Vector2(v.x, v.z).length() >= .32:
			continue
		var authored := error[error.max_axis_index()] < .006
		if clinic:
			var selected := v.y > 6.30 and tint.y > .65 and tint.z > .65
			_check(selected == authored, "Dispensary beacon selection crossed a roof pigment")
		if not authored:
			continue
		var rise := absf(v.y - center)
		var span := Vector2(v.x, v.z).length()
		_check((rise < .005 and absf(span - radius) < .005) or (absf(rise - height) < .005 and span < .005), kind + " unexpected beacon vertex")
		corners[Vector3i((v * 100.).round())] = true
	_check(corners.size() == 8, kind + " beacon needs two tips and six girdle vertices")


func _check_footing(mesh: Mesh, kind: String) -> void:
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var normals: PackedVector3Array = data[Mesh.ARRAY_NORMAL]
	var clinic := kind == "Dispensary"
	var radius := 2.328 if clinic else 2.55
	var top := 2.34 if clinic else .67
	var sides := 16 if clinic else 14
	var pigment := Vector3(38, 86, 108) if clinic else Vector3(52, 60, 77)
	for channel in 3:
		pigment[channel] = pow(pigment[channel] / 255., 2.2)
	var edges := {}
	for i in vertices.size():
		var v := vertices[i]
		if absf(normals[i].y) > .05 or absf(Vector2(v.x, v.z).length() - radius) > .004:
			continue
		if v.y > top + .004:
			continue
		var tint := Vector3(colors[i].r, colors[i].g, colors[i].b)
		var error := (tint - pigment).abs()
		if error[error.max_axis_index()] >= .006:
			continue
		edges[Vector3i(roundi(v.x * 100.), int(v.y > 0.), roundi(v.z * 100.))] = true
	_check(edges.size() == sides * 2, kind + " footing pigments or geometry changed")


func _check_kiln_torch(mesh: Mesh) -> void:
	_check(mesh.get_surface_count() == 1, "Split kiln torch batch")
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
	_check(indices.size() <= 3000 * 3, "Kiln basket exceeds triangle budget")
	var tips := {}
	var heat := false
	var ash := false
	for i in vertices.size():
		var p := vertices[i]
		var radius := Vector2(p.x, p.z).length()
		_check(radius < .48 and p.y >= -.001 and p.y < 1.89, "Basket outside torch footprint")
		if p.y > 1.83 and radius > .31:
			tips[posmod(roundi(atan2(p.z, p.x) * 10. / TAU), 10)] = true
		if p.y > 1.61 and radius < .37:
			heat = heat or colors[i].r > .4
			ash = ash or colors[i].r < .2
	_check(tips.size() == 10 and heat and ash, "Missing basket guard, ember or ash")


func _check_coal_pan(mesh: Mesh) -> void:
	_check(mesh.get_surface_count() == 1, "Split coal pan batch")
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var feet := {}
	var hot := {}
	var crust := {}
	for i in vertices.size():
		var p := vertices[i]
		var radius := Vector2(p.x, p.z).length()
		_check(radius < .57 and p.y < .59, "Coal outside the pan footprint or above the flame")
		var sector := roundi(atan2(p.z, p.x) * 6. / TAU) % 6
		if p.y < 0.:
			feet[posmod(sector, 6)] = true
		if p.y > .44 and radius < .49:
			var ring := clampi(floori(radius * 6.), 0, 2)
			if colors[i].r > .4:
				hot[ring] = true
			if colors[i].r < .2:
				crust[ring] = true
	_check(feet.size() == 6, "Missing kiln stand feet")
	_check(hot.size() == 3 and crust.size() == 3, "Missing heat seams or ash across the pan")


func _check_furnace(mesh: Mesh) -> void:
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var heat: Array[Vector3] = []
	for rgb in [Vector3(248, 133, 50), Vector3(255, 180, 73), Vector3(236, 112, 43), Vector3(243, 140, 55)]:
		heat.append(Vector3(pow(rgb.x / 255., 2.2), pow(rgb.y / 255., 2.2), pow(rgb.z / 255., 2.2)))
	var gate := false
	var lantern := false
	var vents := {}
	var arch := {}
	var keystone := false
	for i in vertices.size():
		var p := vertices[i]
		if p.z > 2.17 and p.z < 2.25 and p.y > 1.13:
			var offset := Vector2(p.x, p.y - 1.13)
			if offset.length() > 1. and offset.length() < 1.12:
				arch[floori(offset.angle() * 8. / PI)] = true
				if absf(p.x) < .16 and p.y > 2.19:
					keystone = true
		var c := colors[i]
		var pigment := Vector3(c.r, c.g, c.b)
		if not heat.any(func(color):
			var delta: Vector3 = (pigment - color).abs()
			return delta[delta.max_axis_index()] < .006
		):
			continue
		if p.y > 4.6:
			lantern = true
			_check(Vector2(p.x, p.z).length() < .37, "Fire outside chimney")
		elif p.z > 2.1:
			gate = true
			_check(absf(p.z - 2.178) < .006 and absf(p.x) < .79 and p.y < 1.92, "Fire outside grate")
		else:
			var point := Vector2(p.x, p.z)
			_check(absf(point.length() - 1.96) < .025 and p.y < 1.54, "Fire outside inspection arch %s %s" % [p, c])
			vents[floori(wrapf(atan2(p.x, p.z), 0., TAU) * 12. / TAU)] = true
	for sector in 8:
		_check(arch.has(sector), "Gap in the kiln arch at sector " + str(sector))
	_check(keystone, "Missing kiln keystone")
	_check(gate and lantern and vents.size() == 10, "Missing kiln grate, chimney or inspection arches %s %s %s" % [gate, lantern, vents])


func _check_fanlight(mesh: Mesh, kind: String) -> void:
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var amber := Vector3(1., pow(180. / 255., 2.2), pow(73. / 255., 2.2))
	var rim := {}
	for i in vertices.size():
		var tint := Vector3(colors[i].r, colors[i].g, colors[i].b)
		var error := (tint - amber).abs()
		if error[error.max_axis_index()] >= .006:
			continue
		var v := vertices[i]
		var offset := Vector2(v.x, v.y - 1.543)
		_check(absf(v.z - 2.591) < .005 and offset.y >= -.005, kind + " amber outside fanlight")
		_check(absf(offset.length() - .632) < .005, kind + " fanlight radius changed")
		rim[roundi(absf(offset.angle()) * 12. / PI)] = true
	_check(rim.size() == 13, kind + " missing amber fanlight sectors")


func _check_reef_lanterns(mesh: Mesh, kind: String) -> void:
	var data := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
	var aqua := Vector3(128., 242., 237.)
	for channel in 3:
		aqua[channel] = pow(aqua[channel] / 255., 2.2)
	var rims := {}
	var flask := {}
	var wings := {}
	for i in vertices.size():
		var v := vertices[i]
		if v.z > 2.8:
			_check(absf(v.x) > .7 or v.y > 2.2, kind + " obstructs entrance")
			if absf(v.x) > 1.34 and v.y > 1.9:
				wings[signf(v.x)] = true
			var glass := Vector3(colors[i].r, colors[i].g, colors[i].b)
			if v.z > 3.24 and glass.distance_to(aqua) < .012:
				flask[roundi(v.y * 100.)] = true
		var offset := Vector3(absf(v.x) - .998, v.y - 1.685, v.z - 2.39)
		var radial := Vector2(offset.x, offset.z)
		if absf(offset.y) > .22 or radial.length() > .2:
			continue
		var tint := Vector3(colors[i].r, colors[i].g, colors[i].b)
		var error := (tint - aqua).abs()
		if error[error.max_axis_index()] >= .006:
			continue
		var radius := .19 if offset.y > 0. else .158
		_check(absf(absf(offset.y) - .21) < .005, kind + " lantern glass height changed")
		_check(absf(radial.length() - radius) < .005, kind + " lantern glass taper changed")
		var rim := Vector2i(int(v.x > 0.), int(offset.y > 0.))
		if not rims.has(rim):
			rims[rim] = {}
		rims[rim][Vector2i((radial * 100.).round())] = true
	if kind == "Dispensary":
		_check(wings.size() == 2 and flask.size() == 3, "Missing shell edges or medicine flask")
	else:
		_check(flask.is_empty(), "Clinic sign on a glasshouse")
	_check(rims.size() == 4, kind + " expected two aqua lanterns")
	for rim in rims:
		_check(rims[rim].size() == 6, kind + " expected six-sided lantern glass")


func _check_landing(region: Node3D) -> void:
	var notes: Array[float] = []
	region.landing_chime.connect(func(_at: Vector2, tone: float): notes.append(tone))
	var lamp: OmniLight3D = region._signal_lamp.second
	var done := [{"id": "night_ferry", "done": true}]
	var ready := [{"id": "night_ferry", "ready": true}]
	region._refresh_landing(done)
	_check(lamp.visible and notes.is_empty(), "Replayed signal after reload")
	region._refresh_landing([{"id": "night_ferry"}, {"id": "passage_roosts", "done": true}])
	_check(not lamp.visible, "Boat passage lit the watch signal")
	region._refresh_landing(ready)
	region._refresh_landing(ready)
	_check(lamp.visible and notes.size() == 1, "Missing or repeated first bell")
	await create_timer(.7).timeout
	region._refresh_landing(done)
	_check(lamp.visible and notes.size() == 2 and notes[0] < notes[1], "Expected two ascending bells")


func _check_ferries(region: Node3D) -> void:
	_check(region._ferries.size() == 2, "Missing ferry")
	for ferry in region._ferries.values():
		ferry.set_open(false, true)
		var repaired: Mesh = ferry._boat.mesh
		_check(ferry._rigged and not ferry._glow.visible, "Patched ferry has no roof or lit too soon")
		ferry.set_open(false, true)
		_check(repaired == ferry._boat.mesh, "Unchanged ferry rebuilt")
		ferry.set_open(true, true)
		_check(repaired != ferry._boat.mesh and ferry._glow.visible, "No boarding light or roof repair")
		ferry.set_open(false)
		_check(not ferry._rigged and not ferry._glow.visible, "Ferry retained another company's repair")


func _hand_in(pen, rows: Array, id: String) -> void:
	var previous: Array[Transform3D] = []
	for sheep in pen._flock:
		var rig: Skeleton3D = sheep._rig
		previous.append(sheep.transform * rig.get_bone_pose(1))
	rows.append({"id": id, "done": true})
	pen.refresh(rows)
	for i in previous.size():
		var sheep: Node3D = pen._flock[i]
		var rig: Skeleton3D = sheep._rig
		var pose := sheep.transform * rig.get_bone_pose(1)
		_check(previous[i].is_equal_approx(pose), "%s snapped sheep %d" % [id, i])


func _check_pasture(region: Node3D) -> void:
	var pen = region._pasture
	var here: Vector3 = pen.position
	var rows := []
	pen.refresh([{"id": "waterline", "ready": true, "done": false}])
	pen.approach(Vector3.ZERO, region.materials.Craft)
	_check(not pen.is_processing() and pen._flock.is_empty(), "Distant flock was built")
	pen.approach(here, region.materials.Craft)
	_check(pen._flock.size() == 2 and not pen._water.visible, "Spring restored before hand-in")
	var start: Vector3 = pen._flock[1].position
	pen._process(1.4)
	_hand_in(pen, rows, "waterline")
	pen._process(.7)
	var middle: Vector3 = pen._flock[1].position
	pen.refresh(rows)
	pen._process(3.)
	_check(start.x < middle.x and middle.x < pen._flock[1].position.x, "Lamb missed the channel")
	_check(pen._water.visible and not pen._wool.visible, "Missing spring")
	_hand_in(pen, rows, "drovers")
	var returning: Vector3 = pen._flock[2].position
	_check(pen._flock.size() == 4 and not pen._wool.visible, "Wrong returning flock")
	for tick in 240:
		pen._process(1. / 60.)
		for sheep in pen._flock:
			var rig: Skeleton3D = sheep._rig
			var low := INF
			for i in 4:
				low = minf(low, rig.get_bone_pose_position(5 + 3 * i).y)
			_check(absf(low - .067) < .001, "Sheep lost hoof support")
	var drinking: Vector3 = pen._flock[2].position
	_check(returning.x - drinking.x > 1., "Returning ewe never walked to the channel")
	_hand_in(pen, rows, "levy")
	_check(pen._wool.visible and pen._water.visible, "Missing toll-free bales")
	pen.refresh([])
	_check(not pen._flock[2].visible and not pen._wool.visible and not pen._water.visible, "Farm carried over")
	pen.refresh(rows)
	_check(pen._flock[2].position.is_equal_approx(drinking), "Replayed the walk on a completed farm")
	pen.refresh([])
	pen.approach(Vector3.ZERO, region.materials.Craft)
	_check(not pen.visible and not pen.is_processing(), "Distant sheep still active")


func _check_net(region: REGION, net: String, hz: int) -> void:
	var pose: Dictionary = region.work_site({"id": net}).haul_pose
	var previous := 0.
	var dt := 1. / hz
	var label := "%s at %d Hz" % [net, hz]
	for tick in range(hz * 14 / 10):
		if tick % (hz / 10) == 0:
			region._lift_net({"gathering": net, "duration": 1.5, "remaining": 1.5 - tick * dt})
			_check(pose.pull == previous, label + " stepped at a snapshot")
		region.advance_net(dt)
		_check(pose.pull >= previous and pose.pull - previous < 1.6 * dt, label + " jerked upward")
		_check(pose.knot.is_equal_approx(region._net_ropes.to_global(Vector3(0., .15, .264))), label + " hand detached")
		_check(is_equal_approx(region._net_catch.position.y, .45 * pose.pull), label + " catch detached")
		previous = pose.pull
	_check(previous > .9, label + " failed to approach the rack")
	region._lift_net({"origin_step": 6})
	_check(pose.pull == previous, label + " snapped on cancellation")
	for tick in hz:
		region.advance_net(dt)
		_check(absf(pose.pull - previous) < 6. * dt and region._net_catch.visible, label + " lost the catch")
		previous = pose.pull
	_check(pose.pull == 0., label + " did not settle")


func _check_post(id: String, shop: Node3D, camera: Camera3D) -> void:
	var previous := camera.global_transform
	var board: AABB = shop.awning.transform * shop.post_sign.transform * shop.post_sign.get_aabb()
	_check(board.position.x > -4. and board.end.x < -2., id + " post sign blocks door")
	_check(board.position.z < 4. and board.end.z > 4.9, id + " post bracket misses lintel")
	var box: AABB = shop.mailbox.transform * shop.mailbox.get_aabb()
	_check(box.position.y >= 2.483 and box.end.y < 3.12, id + " postbox height")
	_check(box.position.x >= -1.16 and box.end.x < -.313, id + " postbox overlaps shelf post")
	var floor := AABB(Vector3(-3., 0., -2.5), Vector3(6., 3.2, 5.))
	_check(not floor.intersects(shop.mailbox.get_parent().transform * box), id + " postbox above walkway")
	var porch := shop.to_global(Vector3(0., 0., 7.5))
	for interior in [false, true]:
		var target: MeshInstance3D = shop.mailbox if interior else shop.post_sign
		_check(target.mesh.get_surface_count() == 1 and target.mesh.surface_get_array_index_len(0) <= 1500, id + " mail batch")
		camera.global_position = shop.to_global(Vector3(0., 4., 7.))
		shop.follow(shop.global_position if interior else porch)
		camera.look_at(target.global_position)
		var mouse := camera.unproject_position(target.global_position)
		_check(shop.pick_post(camera, mouse, false) == "shop_" + id, id + " post click")
		_check(shop.pick_post(camera, mouse, true) == "shop_" + id, id + " post touch")
		_check(shop.pick_post(camera, Vector2.ZERO, true) == "", id + " mail steals ground taps")
		_check(shop.post_sign.is_visible_in_tree() != interior, id + " post cutaway")
	shop.follow(porch)
	camera.global_transform = previous


func _check_storefront(id: String, cloth: MeshInstance3D) -> void:
	var emblem := cloth.get_node_or_null("TradeSign") as MeshInstance3D
	_check(emblem != null, id + " missing trade sign")
	if not emblem:
		return
	_check((emblem.material_override is ShaderMaterial) == (id == "fenn"), id + " luminous reef inlay")
	var linen: float = cloth.material_override.get_shader_parameter("linen_weight")
	var repeats: float = cloth.material_override.get_shader_parameter("repeat_count")
	_check(linen > 0. and linen <= 1. and repeats >= 1. and repeats <= 3., id + " invalid cloth parameters")
	var board := cloth.transform * emblem.transform * emblem.get_aabb()
	_check(board.position.x > 2. and board.end.x < 4., id + " sign blocks door")
	_check(board.position.z < 4. and board.end.z > 4.9, id + " sign bracket misses lintel")
	_check(board.position.y > 1.4 and board.end.y < 2.65, id + " sign height")
	_check(emblem.mesh.get_surface_count() == 1 and emblem.mesh.surface_get_array_index_len(0) <= 1500, id + " sign batch")
	var box := cloth.transform * cloth.get_aabb()
	_check(box.size.x >= 7.99 and box.position.y > 2.35 and box.end.y < 3.2, id + " canopy clearance")
	_check(box.position.z < 3.95 and box.end.z > 4.83, id + " canopy extent")
	_check(cloth.mesh.get_surface_count() == 1 and cloth.mesh.surface_get_array_index_len(0) <= 7200, id + " canopy batch")
	var points: PackedVector3Array = cloth.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]
	_check(points[3].y < (points[0].y + points[6].y) * .5 - .08, id + " cloth lacks sag")
	_check(points[49].y < points[9].y - .08, id + " cloth lacks shaped hem")


func _check_shingles(id: String, roof: MeshInstance3D, original: Node, shapes: Dictionary) -> void:
	var base: ArrayMesh = original.get_node(str(roof.name)).mesh
	var offset := base.surface_get_array_len(0)
	var indices: int = roof.mesh.surface_get_array_index_len(0)
	_check(roof.mesh.get_surface_count() == 1, id + " split shingle batch")
	_check(indices > base.surface_get_array_index_len(0) and indices <= 6000 * 3, id + " shingle budget")
	_check(roof.transform.is_equal_approx(Transform3D.IDENTITY), id + " shingle frame")
	var data := roof.mesh.surface_get_arrays(0)
	var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX].slice(offset)
	if points.is_empty():
		_check(false, id + " missing shingles")
		return
	var bounds := AABB(points[0], Vector3.ZERO)
	var peak: float = {"Copper": 4.77, "Jade": 4.4, "Ash": 5.42}[roof.name]
	for point in points:
		bounds = bounds.expand(point)
	_check(bounds.size.x > 9.3 and bounds.size.z > 8.3 and bounds.position.y > 3., id + " shingle extent")
	_check(absf(points[0].y - peak) < .08 and bounds.end.y < peak + .21, id + " ridge alignment")
	var profile := PackedVector2Array()
	for i in range(0, 32, 8):
		var across: Vector3 = points[i + 2] - points[i + 1]
		profile.append(Vector2(across.x, across.y))
	_check(not shapes.has(profile), id + " repeated edge profile")
	shapes[profile] = id


func _lamp_frames(out: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(960, 540)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.position = Vector3(0., 1.5, 5.)
	camera.look_at(Vector3.UP * 1.05)
	camera.fov = 36.
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color("182034")
	camera.environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	camera.environment.ambient_light_color = Color("8b97b7")
	camera.environment.ambient_light_energy = .38
	for pearl in [false, true]:
		var residents := preload("res://region_residents.gd").new()
		stage.add_child(residents)
		residents._person("fenn" if pearl else "rook", Vector3(1., 0., 0.), 0, "Trader")
		var steed := preload("res://field_mount.gd").new()
		stage.add_child(steed)
		steed.position.x = -.86
		steed.rotation.y = .79
		_check(steed.setup("nightfin" if pearl else "bay"), "Missing mount")
		var lamps := BRIDGE.new()
		stage.add_child(lamps)
		lamps.configure([Transform3D(Basis.IDENTITY, Vector3(0., 1.8, 1.65))], pearl)
		for enabled in [false, true]:
			lamps.follow(Vector3.ZERO, not enabled, 1.)
			await RenderingServer.frame_post_draw
			var path := out.path_join("lamp-%d-%d.png" % [int(pearl), int(enabled)])
			_check(stage.get_texture().get_image().save_png(path) == OK, path)
		residents.free()
		steed.free()
		lamps.free()
	stage.free()


func _check_bearing(room, sky, id: String) -> void:
	room.follow(room.global_position)
	for section in room._walls:
		var wall: MeshInstance3D = room._walls[section]
		_check(wall.material_override.get_shader_parameter("indoor_finish") == true, id + " exposed " + section)
		_check(wall.material_override.get_shader_parameter("wet") == 0., id + " wet inside " + section)
	room.follow(room.to_global(Vector3.BACK * 10.))
	for section in room._walls:
		_check(room._walls[section].material_override == room._outer_wall, id + " facade not restored " + section)
	var support: MeshInstance3D = room.get_node(id + "Relics")
	var lumber: PackedVector3Array = support.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]
	for side in [-1., 1.]:
		var footing := false
		var upright := false
		for vertex in lumber:
			if absf(vertex.x - side * 1.62) < .19 and absf(vertex.z + 3.85) < .32:
				footing = footing or vertex.y < .05
				upright = upright or vertex.y >= 2.87
		_check(footing and upright, id + " missing freestanding bearing post")
	var axle: MeshInstance3D = room._axle
	var finish: ShaderMaterial = axle.material_override
	_check(not sky.surfaces.has(finish) and not finish.get_shader_parameter("wet"), id + " exposed machinery")
	_check(finish.get_shader_parameter("oak") and finish.get_shader_parameter("grain"), id + " missing detail")
	var data := axle.mesh.surface_get_arrays(0)
	var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var uv: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
	var materials := {}
	for mark in uv:
		materials[roundi(mark.x)] = true
	_check(uv.size() == points.size() and materials.has(1) and materials.size() >= 2, id + " missing finishes")
	var bounds := AABB(axle.position, Vector3.ZERO)
	room.inside = true
	room._running = true
	room._rate = 1.
	for i in 64:
		room._phase = TAU * i / 32.
		room._process(0.)
		if id == "brin":
			var top: float = (axle.transform * axle.get_aabb()).end.y
			_check(top >= 3.29 and top <= 3.92 and axle.position.y < 3.29, "Lift piston separated from its sleeve")
		for vertex in points:
			bounds = bounds.expand(axle.transform * vertex)
	_check(bounds.position.z > -3.93 and bounds.position.y > 1.66, id + " axle clearance " + str(bounds))
	print("Gallery ", id, " finishes ", materials.keys(), " bounds ", bounds)
	room._phase = 0.
	room._running = false
	room._rate = 0.
	room._process(0.)
	room.inside = false


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if "--lamps" in args and OS.get_environment("STUDIO_OUT"):
		await _lamp_frames(OS.get_environment("STUDIO_OUT"))
		quit(int(failed))
		return
	if args.is_empty():
		push_error("Pass an expedition init frame")
		quit(1)
		return
	var frame: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var world: Dictionary = frame.world
	var sky := preload("res://atmosphere.gd").new()
	var weather := preload("res://ground_weather.gd").new()
	var daylight := preload("res://daylight.gd").new()
	var region := StudyRegion.new()
	var camera := Camera3D.new()
	var studio := SubViewport.new()
	studio.size = Vector2i(1280, 720)
	studio.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(studio)
	for part in [sky, weather, region, camera, daylight]:
		studio.add_child(part)
	camera.current = true
	_check(camera.get_viewport().get_visible_rect().size == Vector2(studio.size), "Invalid exterior viewport")
	sky.setup(region, camera, true)
	region.setup(world, sky)
	region.residents.configure(world)
	_check_ferries(region)
	await _check_landing(region)
	_check_pasture(region)
	await _check_layers(studio, region.footing, frame.roster)
	var materials := region.materials
	for kind in ["Rock", "Wood", "Deck", "Flag2", "Paving"]:
		var exposed: ShaderMaterial = materials["Exterior" + kind]
		var base: ShaderMaterial = materials[kind]
		_check(exposed != base and exposed.has_meta("exterior"), "Missing surface for " + kind)
		_check(
			exposed.get_shader_parameter("oak") == base.get_shader_parameter("oak"),
			"Duplicated texture"
		)
		_check(not base.has_meta("exterior"), "Protected surface exposed for " + kind)
		_check(not exposed.get_shader_parameter("bridge_span"), "Bridge cutaway on " + kind)
	var glass: ShaderMaterial = materials.Conservatory
	_check(glass.get_shader_parameter("conservatory") == true, "Missing conservatory finish")
	_check(glass.has_meta("exterior") and glass.get_shader_parameter("natural_rock"), "Missing stone foundation")
	_check(glass.get_shader_parameter("cleft") == materials.Rock.get_shader_parameter("cleft"), "Duplicated foundation texture")
	_check(not materials.ExteriorRock.get_shader_parameter("conservatory"), "Glass on unrelated walls")
	var kiln: ShaderMaterial = materials.KilnPaving
	var nursery: ShaderMaterial = materials.NurseryPaving
	var brick: ShaderMaterial = materials.Firebrick
	_check(brick.get_shader_parameter("vent_radius") == 0., "Orchard path has a furnace")
	_check(brick.get_shader_parameter("scatter") == kiln.get_shader_parameter("scatter"), "Duplicate ash on paths")
	const Court := preload("res://caldera_plaza.gd")
	_check(is_equal_approx(kiln.get_shader_parameter("vent_radius"), Court.VENT_RADIUS), "kiln grate alignment")
	_check(is_equal_approx(nursery.get_shader_parameter("vent_radius"), Court.VENT_RADIUS * Court.NURSERY_SCALE), "nursery grate alignment")
	_check(nursery.get_shader_parameter("scatter") == kiln.get_shader_parameter("scatter"), "duplicated ash texture")
	_check(kiln.get_shader_parameter("kiln") == true, "kiln finishes missing")
	_check(kiln.get_shader_parameter("course") == Vector2.ZERO, "rectangular grout on wheel")
	_check(kiln.get_shader_parameter("lithic") == materials.Paving.get_shader_parameter("lithic"), "duplicated stone map")
	_check(not materials.ExteriorPaving.get_shader_parameter("kiln"), "finish leaked to paving")
	var packet := {"day": 1, "minute": 732, "change": 840, "look": ""}
	var original := preload("res://assets/artisan.glb").instantiate()
	var shapes := {}
	var vents_by_origin := {}
	for id in ["alden", "mira", "kest", "oren", "sol", "brin", "rook", "fenn", "vara"]:
		var center: Vector2 = region.prologues[id].center
		region._stream_homeland(Vector3(center.x, 0, center.y))
		_check_village_lights(region, id)
		if id in ["fenn", "brin"]:
			var rig := region.bridge_lights
			_check(rig != null and not region.emitters.is_empty(), id + " missing glow")
			_check(rig.deposits.size() == region.emitters.size(), id + " wrong light count")
			for index in rig.deposits:
				_check(rig.sources[index] in region.emitters, id + " detached light")
			if id == "brin":
				_check_lamps(rig)
			print(id, " actor light sources ", rig.deposits.size())
		if id == "brin":
			_check_slate(region)
		_check_bridge_cutaway(region, id)
		_check_tables(region, id)
		_check_opening_trace(region, id, frame)
		_check(region.has_fieldwork_motion("origin_" + id + "_6"), id + " missing fieldwork motion")
		_check(not region.has_fieldwork_motion("mint") and not region.has_fieldwork_motion(""), id + " lost gathering cue")
		if id not in ["alden", "fenn"]:
			var sample_site: String = "origin_" + id + "_6"
			_check(region._field_sample_site == sample_site, id + " missing sample")
			var target: Dictionary = region.work_site({"id": sample_site})
			_check(target.get("field_action", "") == {"mira":"listen", "oren":"reap", "kest":"trace"}.get(id, "extract") and region.story_bounds[sample_site].has_point(target.work_spot), id + " unreachable sample")
			_check(not region.work_site({"id": "mint"}).has("field_action"), id + " tool on unrelated site")
			for stage in [6, 7, 10, 6]:
				region.refresh(frame.merged({"origin_step": stage}, true))
				_check(region._field_sample.visible == (stage == 6), id + " sample visibility at " + str(stage))
		else:
			_check(region._field_sample == null, id + " retained sample")
		if id in ["alden", "fenn"]:
			var net: String = "origin_" + id + "_6"
			_check(region._net_site == net, id + " net site")
			if id == "alden":
				var bounds: AABB = region.story_bounds[net]
				_check(bounds.end.z < -32., "trout rack on walking surface")
				_check(is_equal_approx(bounds.position.y, REGION.LAND.LEVEL), "underwater net hitbox")
			region._lift_net({"origin_step": 6})
			region.advance_net(1.)
			for hz in [30, 60, 120]:
				_check_net(region, net, hz)
			region._lift_net({"gathering": net, "duration": 1.5, "remaining": .75})
			region.advance_net(1.)
			_check(is_equal_approx(region._net_ropes.scale.y, .73) and region._net_catch.visible, id + " partial lift")
			var site := {"id": net}
			var active: Dictionary = region.work_site(site)
			_check(active.work_spot.is_equal_approx(region._net_ropes.to_global(Vector3(0., .15, .264))), id + " lower knot")
			_check(is_equal_approx(active.haul_pose.pull, .5) and not site.has("haul_pose"), id + " hand draw")
			_check(not region.work_site({"id": "mint"}).has("haul_pose"), id + " unrelated harvest")
			region._lift_net({"origin_step": 6})
			region.advance_net(1.)
			_check(region._net_ropes.position.y == 0. and region._net_catch.position.y == 0., id + " cancelled lift")
			region._lift_net({"origin_step": 7})
			_check(not region._net_catch.visible, id + " retained catch after handoff")
			region.advance_net(1.)
			_check(not region._net_catch.visible and region._net_ropes.position.y > .8, id + " emptied net")
			region.still_apparatus = true
			region._lift_net({"origin_step": 6})
			_check(region._net_ropes.position.y == 0. and region._net_catch.visible, id + " reduced motion")
			region.still_apparatus = false
		else:
			_check(region._net_ropes == null, id + " retained fishing net")
		_check_dials(region, id)
		_check((region.refuge_school != null) == (id == "fenn"), id + " resident clearance lifecycle")
		var posts = region._outposts
		var warm: bool = id in ["alden", "rook", "kest"]
		_check(not posts.lights.is_empty(), id + " missing lamps")
		for lamp in posts.lights:
			if id == "rook":
				_check(lamp.mesh == region.library.KilnTorch and lamp.material_override == posts.kiln_bowl, "Wrong orchard worksite basket")
			else:
				_check((lamp.material_override == posts.bowl) == warm, id + " wrong lamp base")
			_check(lamp.get_child_count() == 2 and lamp.get_child(0).mesh == (posts.flame if warm else posts.wisp), id + " missing fire")
			_check(lamp.get_child(0).cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF, id + " solid flame shadow")
			var glow := lamp.get_child(1) as OmniLight3D
			_check(glow and glow.distance_fade_enabled and is_equal_approx(glow.position.y, 1.96) and (glow.light_color.r > glow.light_color.b) == warm, id + " misplaced quest light")
		var flame: ShaderMaterial = posts.fire if warm else posts.wisp.material
		posts.refresh({"complete": true}, true)
		_check(flame.get_shader_parameter("still") and posts.lights[0].visible, id + " still fire")
		posts.refresh({"lit": 1}, false)
		for i in posts.lights.size():
			_check(posts.lights[i].visible == (i == 1), id + " incorrect worksite light")
		posts.refresh({}, false)
		_check(not flame.get_shader_parameter("still") and not posts.lights[0].visible, id + " stale fire")
		if id == "fenn":
			var school := region.refuge_school
			region.residents.follow(school.faces[0].global_position, false, [])
			school.follow()
			var tracked := 0
			for subject in school.subjects:
				if subject.w > 0.:
					tracked += 1
			print("Refuge school watching ", tracked, " faces of ", school.faces.size())
			_check(tracked >= 3, "Fish ignored residents")
			school.faces[0].hide()
			school.follow()
			_check(school.subjects[0] == Vector4.ZERO, "Fish avoided hidden face")
			school.faces[0].show()
		_check(materials.LitSpan.get_shader_parameter("wagon_span") == (id == "rook"), id + " wagon wear")
		_check(materials.LitSpan.get_shader_parameter("scatter") == kiln.get_shader_parameter("scatter"), id + " ash atlas")
		var lane := region._landscape_root.get_node("Crosscuts") as MeshInstance3D
		_check(lane.material_override == (brick if id == "rook" else materials.Rock), id + " path finish")
		if id == "rook":
			_check_lane(lane, region.footing.grade(Vector3(center.x, 0., center.y)), region.prologues[id].rooms)
			for step: int in [0, 1, 2, 3, 10, 0]:
				if step == 0:
					frame.erase("origin_step")
				else:
					frame.origin_step = step
				region.refresh(frame)
				_check(brick.get_shader_parameter("orchard_coals") == clampi(step, 1, 3), "Wrong coal count after step %d" % step)
		var map = materials.LitSpan.get_shader_parameter("canopy_or_bed")
		if id in ["fenn", "rook"]:
			_check(map == materials[id].get_shader_parameter("canopy_or_bed"), id + " span map")
			_check(materials.LitSpan.get_shader_parameter("ground_spill") == true, id + " spill")
			_check(map != materials.ExteriorRock.get_shader_parameter("canopy_or_bed"), id + " walls")
			var active: Node3D = region._landscape_root
			var prints := active.get_node_or_null("CinderlingTracks") as MeshInstance3D
			_check((prints != null) == (id == "rook"), id + " ash print placement")
			if prints:
				var trail := prints.mesh.surface_get_arrays(0)
				var feet := 0
				for vertex in trail[Mesh.ARRAY_VERTEX].size():
					var point: Vector3 = trail[Mesh.ARRAY_VERTEX][vertex]
					var distance := Vector2(point.x, point.z + .66).length()
					if absf(distance - .34) < .001:
						_check(trail[Mesh.ARRAY_NORMAL][vertex].y > .99 and trail[Mesh.ARRAY_COLOR][vertex].a > .8, "Jar contact must face up and meet the foot")
						feet += 1
				_check(feet > 40, "Missing contact under the ember jar")
				var bounds := prints.mesh.get_aabb()
				_check(bounds.size.z > 17. and bounds.size.x < 5., "ash trail missed crossing")
				for point: Vector3 in prints.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
					if point.z < 5. and point.y < .029:
						_check(false, "ash under the nursery paving")
						break
				_check(prints.mesh.get_surface_count() == 1, "split ash prints")
			var sills: Array[Transform3D] = []
			var wheels := 0
			var nurseries := 0
			for surface in active.find_children("*", "MeshInstance3D", true, false):
				if surface.material_override == materials.LitSpan:
					sills.append(surface.transform)
					_check_sill(surface, region.footing)
				if surface.material_override in [kiln, nursery]:
					wheels += 1
					nurseries += int(surface.material_override == nursery)
					_check(surface.mesh.get_surface_count() == 1, "split kiln batch")
			_check((not sills.is_empty()) == (id == "rook"), id + " incorrect sill placement")
			_check(wheels == (2 if id == "rook" else 0), id + " misplaced kiln")
			_check(nurseries == (1 if id == "rook" else 0), id + " misplaced nursery paving")
			var lights := active.get_node_or_null("BridgeLights") as MultiMeshInstance3D
			_check(lights != null and lights.multimesh.instance_count > 0, id + " lamps")
			_check(region.bridge_lights == lights, id + " detached lamps")
			_check_lamps(region.bridge_lights)
			if id == "rook":
				var rig = region.bridge_lights
				_check(sills.size() == rig.door_normals.size(), "Missing kiln sill")
				for index in rig.door_normals:
					for i in sills.size():
						var pose := sills[i]
						var bulb := pose * Vector3(0., .96, 2.26)
						if bulb.distance_to(rig.sources[index]) < .001:
							_check(pose.basis.z.normalized().dot(rig.door_normals[index]) > .999, "Reversed sill")
							sills.remove_at(i)
							break
				_check(sills.is_empty(), "Orphan kiln sill")
			var crossing := false
			var braziers := 0
			var pans := 0
			var kilns := 0
			var basalt := 0
			var vents := 0
			var kelp := 0
			var glazed := {}
			for mesh in active.find_children("*", "MultiMeshInstance3D", true, false):
				if id == "rook" and mesh.multimesh.mesh in [region.library.get("KilnTorch"), region.library.get("Coal")]:
					var pan: bool = mesh.multimesh.mesh == region.library.get("Coal")
					var anchor := Vector3.UP * (.49 if pan else 1.68)
					if pan:
						if pans == 0:
							_check_coal_pan(mesh.multimesh.mesh)
						pans += mesh.multimesh.instance_count
					else:
						if braziers == 0:
							_check_kiln_torch(mesh.multimesh.mesh)
						braziers += mesh.multimesh.instance_count
					_check(mesh.material_override == (posts.coal_pan if pan else posts.kiln_bowl) and mesh.get_child_count() == 1, "Missing orchard coal bowls")
					var flames := mesh.get_child(0) as MultiMeshInstance3D
					_check(flames.multimesh.mesh == posts.flame and flames.multimesh.instance_count == mesh.multimesh.instance_count, "Orchard flame batch mismatch")
					_check(flames.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF, "Solid orchard flame shadow")
					var sample := Transform3D(Basis(Vector3.UP, 1.2).scaled(Vector3.ONE * .82), Vector3(-391., 1.3, -5.))
					_check(posts.flame_pose(sample, pan).origin.is_equal_approx(sample * anchor), "Raised or rotated bowl lost its flame")
					if DisplayServer.get_name() == "headless":
						continue
					for i in mesh.multimesh.instance_count:
						var base: Transform3D = mesh.multimesh.get_instance_transform(i)
						var plume := flames.multimesh.get_instance_transform(i)
						_check(plume.origin.is_equal_approx(base * anchor), "Detached orchard flame")
				if mesh.multimesh.mesh == region.library.get("Kiln"):
					_check(mesh.material_override == materials.Furnace, "Kiln lacks furnace finish")
					_check(mesh.multimesh.mesh.get_surface_count() == 1, "Split kiln batch")
					_check(materials.Furnace.get_shader_parameter("furnace") == true, "Cold kiln")
					if kilns == 0:
						_check_furnace(mesh.multimesh.mesh)
					kilns += mesh.multimesh.instance_count
				if mesh.material_override == glass:
					var model: Mesh = mesh.multimesh.mesh
					_check(model.get_surface_count() == 1, "Split glass batch")
					for kind in ["Glasshouse", "Dispensary"]:
						if model == region.library.get(kind):
							if not glazed.has(kind):
								_check_footing(model, kind)
								_check_beacon(model, kind)
								_check_fanlight(model, kind)
								_check_reef_lanterns(model, kind)
							glazed[kind] = true
					_check(model in [region.library.get("Glasshouse"), region.library.get("Dispensary")], "Unexpected glazed mesh")
				if mesh.material_override == materials.LitSpan:
					crossing = true
				if mesh.material_override == materials.Caldera:
					vents += mesh.multimesh.instance_count
				if mesh.material_override == materials.HotBasalt:
					basalt += mesh.multimesh.instance_count
				if mesh.material_override == materials.Kelp:
					kelp += mesh.multimesh.instance_count
			if id == "rook":
				_check(pans == braziers and pans >= kilns and pans > 0, "Missing orchard braziers")
				_check(kilns == region.bridge_lights.door_normals.size(), "Missing kiln source")
			_check(glazed.size() == (2 if id == "fenn" else 0), id + " incorrect glass structures")
			_check((vents > 0) == (id == "rook"), id + " misplaced lava vents")
			_check((basalt > 0) == (id == "rook"), id + " misplaced lava reflection")
			if id == "fenn":
				_check(kelp > 0, "Reef clearance removed the kelp beds")
			_check(crossing, id + " span material missing")
		elif id == "vara":
			_check(region.bridge_lights == null, "Lamps retained after departure")
			_check(map == null, "Glasshouse map retained after departure")
		packet.place = id
		var front: String = {"fenn": "Swell", "rook": "Ash", "vara": "Snow"}.get(id, "Storm")
		weather.observe(sky.surfaces, id, front, packet)
		var expected := Vector4.ZERO if id == "fenn" else weather._current
		_check(kiln.get_shader_parameter("deposits") == expected, id + " kiln weather")
		var timber_light: Vector2 = materials.SpanWood.get_shader_parameter("floor_lift")
		if id == "alden":
			_check(timber_light.x < timber_light.y and timber_light.y < 0., "Missing river bridge correction")
		else:
			_check(timber_light == Vector2.ZERO, id + " retained river bridge correction")
		for rock in [materials.Boulder, materials.Boulder.next_pass]:
			_check(rock.get_shader_parameter("deposits") == expected, id + " outcrop weather")
			_check(rock.get_shader_parameter("frosted_outcrop") == (id == "vara"), id + " outcrop frost")
			var correction: Vector2 = rock.get_shader_parameter("floor_lift")
			_check((correction.y < 0.) == (id in ["alden", "kest", "sol"]), id + " stale rock lighting")
		_check(nursery.get_shader_parameter("deposits") == expected, id + " nursery weather")
		_check_bearing(region._heritage, sky, id)
		var previous_camera := camera.global_transform
		var room = region._heritage
		camera.global_position = room.to_global(Vector3(3.82, 4.3, -9.78))
		room.follow(room.global_position)
		_check(
			not room._walls.Gallery.visible
			and room._axle.is_visible_in_tree()
			and room.get_node(id + "Relics").is_visible_in_tree(),
			id + " lost supports during cutaway"
		)
		camera.global_position = room.to_global(Vector3(0., 3., 0.))
		room.refresh({"read": "legacy_" + id + "_3", "complete": false, "name": id, "mode": "dials", "values": [0, 1, 2], "hint": id}, false)
		room.follow(room.global_position)
		_check(room._hint.is_visible_in_tree(), id + " missing puzzle hint")
		for i in 3:
			var console: Dictionary = region.prologues[id].consoles[i]
			var handle: Vector3 = region._heritage._nodes[i].global_position
			handle.y = 0.
			_check(handle.distance_to(console.work_spot) < .002, id + " misplaced console target")
			camera.look_at(handle + Vector3.UP)
			var hit := camera.unproject_position(handle + Vector3.UP * .5)
			var label_bounds := preload("res://field_sign.gd").caption_bounds(camera, room._labels[i])
			var caption := camera.unproject_position(room._labels[i].global_position)
			var edge := label_bounds.get_center() + Vector2.UP * label_bounds.size.y * .42
			_check(hit.is_finite() and caption.is_finite() and edge.is_finite(), console.id + " invalid projected hit points")
			_check(room.pick(camera, hit, [console.id], false) == console.id, id + " missed pedestal")
			_check(room.pick(camera, caption, [console.id], true) == console.id, id + " missed caption")
			_check(room.pick(camera, hit, [], false) == "", id + " inactive pedestal")
			_check(room.pick(camera, edge, [console.id], true) == console.id, id + " missed label edge")
			const HUD_LAYER := preload("res://field_sign.gd").HUD_LAYER
			camera.set_cull_mask_value(HUD_LAYER, false)
			_check(room.pick(camera, edge, [console.id], true) == "", id + " culled caption picked")
			room.follow(room.global_position)
			_check(not room._hint.visible and not room._labels[i].visible, id + " puzzle HUD still visible")
			_check(room.pick(camera, hit, [console.id], true) == console.id, id + " hidden HUD blocked pedestal")
			camera.set_cull_mask_value(HUD_LAYER, true)
			room.follow(room.global_position)
			_check(room._hint.visible and room._labels[i].visible, id + " puzzle HUD failed to return")
		if "--inlays" in args:
			sky.set_look(0)
			var folder := OS.get_environment("STUDIO_OUT")
			_check(not folder.is_empty(), "Set STUDIO_OUT for gallery views")
			if folder:
				camera.global_position = room.to_global(Vector3(0., 4.25, 3.74))
				camera.look_at(room.to_global(Vector3(0., 0., -.36)))
				camera.set_cull_mask_value(preload("res://field_sign.gd").HUD_LAYER, false)
				room.follow(room.global_position)
				for frame_index in 3:
					await RenderingServer.frame_post_draw
				var image := studio.get_texture().get_image()
				_check(image.save_png(folder.path_join(id + ".png")) == OK, id + " gallery capture")
				camera.set_cull_mask_value(preload("res://field_sign.gd").HUD_LAYER, true)
		camera.global_transform = previous_camera
		room.follow(room.to_global(Vector3.BACK * 10.))
		var sheltered: Array[MeshInstance3D] = [
			region._hall.get_node("Floor"), region._hall.get_node(id + "Carpet"),
			region._workshop.get_node("Planks"), region._heritage.get_node(id + "Deck"),
			region._heritage.get_node(id + "Relics"),
		]
		var station: String = region.prologues[id].bench.kind
		sheltered.append(region._workshop.find_child(station, true, false))
		sheltered.append(region._workshop.find_child(id + "Trade", true, false))
		sky.set_look(0)
		for item in sheltered:
			_check(item.material_override.get_shader_parameter("wet") == 0., id + " wet preset " + str(item.name))
		_check(materials.ExteriorPaving.get_shader_parameter("wet") == 1., id + " dry paving")
		daylight.render(sky, id, [], Vector3.ZERO, {"minute": 720, "weather": "Storm", "look": ""}, true)
		for item in sheltered:
			_check(item.material_override.get_shader_parameter("wet") == 0., id + " wet in storm " + str(item.name))
		_check(materials.ExteriorWood.get_shader_parameter("wet") == (.13 if id == "fenn" else 1.), id + " roof weather")
		for house in [region._hall, region._workshop, region._heritage]:
			var roof: MeshInstance3D = house._roof if house == region._heritage else house.roof
			var walls: Dictionary = house._walls if house == region._heritage else house.walls
			var tiles := roof.get_node_or_null("Tilework") as MeshInstance3D
			var tiled: bool = house == region._workshop and id in ["fenn", "rook"]
			_check(is_instance_valid(tiles) == tiled, id + " workshop tile placement")
			var vent := roof.get_node_or_null(id + "Vent") as MeshInstance3D
			if house == region._workshop:
				_check_storefront(id, house.awning)
				_check_post(id, house, camera)
				_check(vent != null and vent.material_override == materials.ExteriorRock, id + " missing exposed workshop fixture")
				if vent:
					var vent_box: AABB = roof.transform * vent.transform * vent.get_aabb()
					_check(vent_box.position.y > 3. and vent_box.position.y < 3.95 and vent_box.end.y > 5.4 and vent_box.end.y < 6.6, id + " fixture height " + str(vent_box))
					_check(vent_box.has_point(Vector3(2.99, 4.5, -.611)), id + " fixture missed flashing")
					_check(vent.mesh.get_surface_count() == 1, id + " split fixture batch")
					var triangles: int = vent.mesh.surface_get_array_index_len(0) / 3
					_check(triangles > 0 and triangles <= 3000, id + " fixture triangles " + str(triangles))
					_check(not vents_by_origin.has(vent_box.size), id + " repeated fixture profile")
					vents_by_origin[vent_box.size] = id
					print("Workshop ", id, " triangles ", triangles, " extent ", vent_box)
			if house == region._workshop and not tiled:
				_check_shingles(id, roof, original, shapes)
			if tiles:
				_check(tiles.material_override == materials.ExteriorRock, id + " tile exposure")
				_check(tiles.mesh.get_surface_count() == 1, id + " split roof batch")
				var box := tiles.get_aabb()
				_check(box.size.x > 9.3 and box.size.z > 8.3 and box.position.y > 3., id + " tile extent")
				_check(tiles.mesh.surface_get_array_index_len(0) <= 6000 * 3, id + " tile budget")
				_check((roof.transform * tiles.transform).is_equal_approx(Transform3D.IDENTITY), id + " tile alignment")
			var normals: Dictionary = house.CUT
			for side in normals:
				var player: Vector3 = house.to_global(normals[side] * 10.)
				camera.global_position = house.to_global(Vector3.UP * 2.)
				house.follow(player)
				_check(not house.inside and not roof.visible, id + " camera entered " + side)
				if vent:
					_check(not house.awning.get_node("TradeSign").is_visible_in_tree(), id + " sign visible inside")
					_check(not vent.is_visible_in_tree(), id + " detached vent")
				if tiles:
					_check(not tiles.is_visible_in_tree(), id + " detached roof tiles")
				for other in walls:
					_check(walls[other].visible == (other != side), id + " cutaway " + side)
				camera.global_position = house.to_global(Vector3.UP * 9.)
				house.follow(player)
				_check(roof.visible and walls[side].visible, id + " did not restore " + side)
				if vent:
					_check(house.awning.get_node("TradeSign").is_visible_in_tree(), id + " sign stayed hidden")
					_check(vent.is_visible_in_tree(), id + " fixture stayed hidden")
			var extent := Vector2(5.37, 4.37) if house == region._heritage else Vector2(4.13, 3.73)
			for side in normals:
				var outward: Vector3 = normals[side]
				var visitor: Vector3 = house.to_global(outward * 8.25)
				camera.global_position = house.to_global(Vector3.UP * 9.2 - outward * 3.4)
				house.follow(visitor)
				_check(not house.inside and not roof.visible, id + " elevated roof blocked " + side)
				_check(not walls[side].visible, id + " elevated wall blocked " + side)
				camera.global_position = house.to_global(Vector3.UP * 9.2 + outward * 3.4)
				house.follow(visitor)
				_check(roof.visible and walls[side].visible, id + " elevated roof did not restore " + side)
			if id == "fenn" and house == region._workshop:
				var vials: Vector3 = house.to_global(Vector3(-3., 0., 9.5))
				camera.global_position = vials + Vector3(-4.4, 8.77, 11.2)
				house.follow(vials)
				_check(not roof.visible, "Distillery roof returned at the vials")
			for sign_x in [-1., 1.]:
				for sign_z in [-1., 1.]:
					var corner := Vector3(sign_x * (extent.x + .78), 3.76, sign_z * (extent.y - 2.25))
					var visitor := Vector3(sign_x * (extent.x - 1.83), 0., sign_z * (extent.y + 4.62))
					camera.global_position = house.to_global(corner)
					house.follow(house.to_global(visitor))
					_check(not house.inside and not roof.visible, id + " grazing corner blocked")
					for side in walls:
						var far_side: bool = normals[side].dot(Vector3(sign_x, 0., sign_z)) < 0.
						_check(walls[side].visible == far_side, id + " grazing wall " + side)
					camera.global_position = house.to_global(corner + Vector3(sign_x * .8, 0., 0.))
					house.follow(house.to_global(visitor))
					_check(not roof.visible, id + " corner flicker")
					camera.global_position = house.to_global(corner + Vector3(sign_x * 4., 0., 0.))
					house.follow(house.to_global(visitor))
					_check(roof.visible, id + " corner not restored")
					camera.global_position = house.to_global(corner)
					house.follow(house.to_global(Vector3(sign_x * 10., 0., 0.)))
					_check(roof.visible, id + " exterior opened behind camera")
			_check(roof.material_override.has_meta("exterior"), id + " missing roof exposure")
			_check(
				roof.material_override.get_shader_parameter("deposits") == expected,
				id + " roof state"
			)
			if house != region._heritage:
				var door: MeshInstance3D = house.walls.Door
				_check(door.material_override.get_shader_parameter("entrance") == true, id + " door")
				var portals := 0
				for arch in roof.get_children():
					if arch is MeshInstance3D and arch.material_override:
						var finish: ShaderMaterial = arch.material_override
						if finish.get_shader_parameter("entrance") == true:
							_check(finish.has_meta("exterior"), id + " sheltered arch")
							portals += 1
				_check(portals == 1, id + " entrance relief")
			for item in house.find_children("*", "MeshInstance3D", true, false):
				if item == roof or roof.is_ancestor_of(item) or not item.material_override:
					continue
				_check(
					not item.material_override.has_meta("exterior"),
					id + " exposed " + str(item.name)
				)
		for surface in weather._exteriors:
			_check(
				surface.get_shader_parameter("deposits") == expected,
				id + " spill between districts"
			)
		_check(id == "fenn" or expected != Vector4.ZERO, id + " front had no effect")
	original.free()
	_check(vents_by_origin.size() == 9, "Missing regional workshop fixtures")
	_check(shapes.size() == 7, "Missing a regional shingle profile")
	packet.look = "sun"
	weather.observe(sky.surfaces, "vara", "Fair", packet)
	_check(materials.ExteriorRock.get_shader_parameter("deposits") == Vector4.ZERO, "Sun override")
	for rock in [materials.Boulder, materials.Boulder.next_pass]:
		_check(rock.get_shader_parameter("frosted_outcrop") == true, "Vara lost permanent frost in fair weather")
		_check(rock.get_shader_parameter("deposits") == Vector4.ZERO, "Vara retained fresh snow in fair weather")
	packet.look = ""
	weather.observe(sky.surfaces, "vara", "Snow", packet)
	weather._process(1.)
	_check(materials.ExteriorRock.get_shader_parameter("deposits").y == 1., "Restore snow")
	region._stream_homeland(Vector3.ZERO)
	weather.observe(sky.surfaces, "vault", "", packet)
	for rock in [materials.Boulder, materials.Boulder.next_pass]:
		_check(rock.get_shader_parameter("frosted_outcrop") == false, "Permanent frost left Vara")
		_check(rock.get_shader_parameter("deposits") == Vector4.ZERO, "Outcrop snow carried into vault")
	_check(
		materials.ExteriorRock.get_shader_parameter("deposits") == Vector4.ZERO, "Carry into vault"
	)
	if not failed:
		print("27 roofs checked, interiors protected, district transitions and previews passed")
	quit(int(failed))


func _check_layers(studio: SubViewport, ground: RefCounted, roster: Array) -> void:
	const LAYER := preload("res://bridge_lights.gd").ACTOR_LAYER
	var fill := BRIDGE.portrait_light()
	_check(fill.light_cull_mask == 1 << (LAYER - 1), "Portrait light spills onto terrain")
	_check(not fill.visible and fill.light_volumetric_fog_energy == 0., "Portrait light follows camera into fog")
	var compatibility := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	for bounce in [0., 1.48, 2.12]:
		for close in [1., .5, .1, 0.]:
			BRIDGE.expose_portrait(fill, close, bounce)
			var base := maxf(bounce, close * 1.38)
			_check(is_equal_approx(fill.light_energy * fill.light_specular, base * .25), "Portrait highlights changed")
			if compatibility and close > .1:
				_check(fill.light_energy > base and fill.light_energy <= base * 1.801, "Missing or excessive portrait fill")
			else:
				_check(is_equal_approx(fill.light_energy, base), "Changed wide or native lighting")
	var subjects := [{"id": "enemy", "kind": "goblin"}]
	_check(roster.size() == 9, "Missing playable lighting rigs")
	for founder in roster:
		for path in founder.classes:
			subjects.append({"id": "hero", "hero_id": founder.id, "path": path})
	for info in subjects:
		var actor := preload("res://field_actor.gd").new()
		actor.ground = ground
		studio.add_child(actor)
		info.merge({"x": 0., "z": 0.})
		actor.spawn(info, info.has("kind"))
		if info.has("path"):
			actor.attire.refresh([], info.path.role, info.path.title, info.path)
		var meshes := actor.rig.find_children("*", "MeshInstance3D", true, false)
		_check(not meshes.is_empty(), "Missing actor")
		var drawing := DisplayServer.get_name() != "headless"
		if drawing and meshes.any(func(piece): return piece is Finish.OpenGLMorph):
			await RenderingServer.frame_post_draw
		for piece in meshes:
			if piece is Finish.OpenGLMorph:
				var part: MeshInstance3D = piece.part
				_check(part == piece.get_parent(), "Detached expression")
				_check(RenderingServer.frame_pre_draw.is_connected(piece.update_shape), "Expression missing pre-draw update")
				if drawing and part.is_visible_in_tree() and part.get_blend_shape_count() > 0:
					_check(piece.is_visible_in_tree() and piece.mesh != null, "Missing posed " + str(part.name))
					_check(piece.layers == part.layers, "Wrong portrait layers on posed " + str(part.name))
			elif piece.get_parent() is Finish.OpenGLMorph:
				_check(piece == piece.get_parent().wrist and not piece.visible, "Unexpected visible wrist helper")
			elif info.get("hero_id") == "fenn" and piece.name == "Tail":
				_check(piece.layers == 0, "Duplicate swimmer tail under portrait light")
			else:
				_check((piece.layers & fill.light_cull_mask) != 0, "Unlit mesh " + str(piece.name))
		for marker in [actor.shadow, actor.ring, actor.badge]:
			_check(not marker.get_layer_mask_value(LAYER), "Marker receives lamp light")
		actor.free()
	fill.free()
	const Mount := preload("res://field_mount.gd")
	for model in Mount.GAITS:
		var steed := Mount.new()
		studio.add_child(steed)
		_check(steed.setup(model), model + " missing mount")
		var patches := 0
		for piece in steed.find_children("*", "MeshInstance3D", true, false):
			var patch: bool = piece.material_override == steed._shade
			patches += int(patch)
			_check(piece.get_layer_mask_value(LAYER) != patch, model + " light on " + str(piece.name))
		_check(patches == 1, model + " missing hoof shade")
		steed.free()
	var residents := preload("res://region_residents.gd").new()
	studio.add_child(residents)
	for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
		residents._person(id, Vector3.ZERO, 0, "Trader")
		var person: Dictionary = residents.locals.back()
		for piece in person.rig.find_children("*", "MeshInstance3D", true, false):
			var lit: bool = piece != person.contact and piece.get_layer_mask_value(1)
			_check(piece.get_layer_mask_value(LAYER) == lit, id + " resident light on " + str(piece.name))
		if id == "fenn":
			_check(person.body.get_node("Tail").layers == 0, "Duplicate tail under lamps")
	residents.free()


func _check_village_lights(region: StudyRegion, id: String) -> void:
	var land := region._landscape_root
	var market: MeshInstance3D = land.get_node(id + "Market")
	var max_offset := 0.
	var compatibility := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	var lamps := land.find_children("*", "SpotLight3D" if compatibility else "OmniLight3D", false, false)
	if compatibility:
		_check(lamps.size() == 4, id + " street light budget")
		for hood: SpotLight3D in lamps:
			_check((-hood.global_basis.z).is_equal_approx(Vector3.DOWN), id + " lamp direction")
			_check(hood.spot_angle >= 70. and not hood.shadow_enabled, id + " narrow street beam")
	for bulb in region.street_bulbs:
		var gap := INF
		for lamp: Light3D in lamps:
			if lamp.position.is_equal_approx(bulb):
				_check(bool(lamp.light_cull_mask & region.SHELL_LAMP_MASK) == (id != "fenn"), id + " shell light mask")
			gap = minf(gap, lamp.position.distance_to(bulb))
		max_offset = maxf(max_offset, gap)
	var fixtures := market.find_children("*", "OmniLight3D", false, false)
	print(id, " market fixtures ", fixtures.size(), " posts ", region.street_bulbs.size(), " max offset ", max_offset)
	_check(region.street_bulbs.size() == 4 and max_offset < .001, id + " unlit street post")
	var expected := {"fenn": 1, "oren": 2, "rook": 1, "sol": 1, "vara": 1, "kest": 1}
	_check(fixtures.size() == expected.get(id, 0), id + " market light count")
	var data := market.mesh.surface_get_arrays(0)
	var tags: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
	_check(region._village_lamps.size() == fixtures.size() + region.street_bulbs.size(), id + " stale lamps")
	for house in [region._hall, region._workshop, region._heritage]:
		house.follow(house.global_position)
		_check(region.indoors(), id + " indoor light check outside")
		region._shade_village(.05)
		for light in region._village_lamps:
			_check(light.visible and light.light_energy < region._village_lamps[light], id + " missing fade")
		region._shade_village(.2)
		for light in region._village_lamps:
			_check(not light.visible and light.light_energy == 0., id + " indoor street spill")
		house.follow(house.to_global(Vector3.RIGHT * 12.))
		region._shade_village(.2)
		for light in region._village_lamps:
			_check(light.visible and light.light_energy == region._village_lamps[light], id + " dark after exit")
	for lamp: OmniLight3D in fixtures:
		if id == "kest":
			var closest := INF
			var top := -INF
			for pose in region.nests:
				if pose.origin.distance_to(lamp.global_position) > 3.:
					continue
				for point: Vector3 in region.library.Roost.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
					top = maxf(top, (pose * point).y)
					closest = minf(closest, (pose * point).distance_to(lamp.global_position))
			print("Roost clearance ", lamp.global_position.y - top, " nearest surface ", closest)
			_check(lamp.global_position.y - top > .28 and closest < lamp.omni_range * .45, "Kest lantern misses nest")
		var gap := INF
		for index in tags.size():
			if tags[index].x == preload("res://settlement_architecture.gd").Finish.LAMP:
				gap = minf(gap, lamp.position.distance_to(data[Mesh.ARRAY_VERTEX][index]))
		_check(gap < .31, id + " detached market light")
		_check(lamp.light_energy > 0. and lamp.omni_range <= 4. and not lamp.shadow_enabled, id + " unsafe lamp range")
		_check(lamp.distance_fade_enabled and lamp.distance_fade_begin + lamp.distance_fade_length <= market.visibility_range_end, id + " light survives market")


func _check_lamps(rig: BRIDGE) -> void:
	_check(rig.sources.size() == rig.multimesh.instance_count + rig.door_normals.size() + rig.deposits.size(), "Lamp source mismatch")
	_check(not rig.door_normals.is_empty() or rig.deposits.size() == rig.sources.size(), "Missing entrance lights")
	for index in rig.door_normals:
		var origin := rig.sources[index] - Vector3.UP * .9
		var front: Vector3 = rig.door_normals[index]
		rig.follow(origin, true, .1)
		rig.follow(origin + front, false, .25)
		_check(index in rig._assigned, "Dark entrance")
		rig.follow(origin - front, false, .25)
		_check(index not in rig._assigned, "Through-wall light")
	_check(rig.lamps.size() == mini(3, rig.sources.size()), "Light budget")
	for source in rig.sources:
		var at: Vector3 = source - Vector3.UP * .9
		for tick in 24:
			rig.follow(at, false, 1. / 60.)
		var seen := []
		for lamp in rig.lamps:
			_check(not lamp.shadow_enabled and lamp.light_cull_mask == 1 << 18, "Lamp scope")
			if lamp.visible:
				_check(lamp.position in rig.sources and lamp.position not in seen, "Lamp drift")
				var index := rig.sources.find(lamp.position)
				_check(is_equal_approx(lamp.omni_range, rig.deposits.get(index, BRIDGE.REACH)), "Stale lamp radius")
				seen.append(lamp.position)
		_check(source in seen, "Nearest post missing")
		rig.follow(at, true, .016)
		for lamp in rig.lamps:
			_check(not lamp.visible and lamp.light_energy == 0., "Indoor spill")
		rig.follow(at, false, .016)
		var first := rig.lamps.front() as OmniLight3D
		var start := first.light_energy
		rig.follow(at, false, .016)
		_check(start > 0. and first.light_energy > start, "Lamp failed to fade in")
	for tick in 12:
		rig.follow(Vector3.ONE * 1000., false, .016)
	for lamp in rig.lamps:
		_check(not lamp.visible and lamp.light_energy == 0., "Distant spill")
