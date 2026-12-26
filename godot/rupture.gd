extends MeshInstance3D

const POUNCE := preload("res://pounce.gdshader")
const ROCKFALL := preload("res://rockfall.gdshader")
const STONES := 46
static var _rubble: ArrayMesh
const ACID := preload("res://acid_surge.gdshader")
const CURRENT := preload("res://undertow.gdshader")
const WAVES := {"flood": 0, "drain": 1, "undertow": 2, "undertow_echo": 3}
const LEVY := preload("res://levy.gdshader")
const LEVIES := {"levy_seal": 0, "levy_interest": 1, "levy_debt": 2}
const TOLL := preload("res://toll.gd")
const BRIAR := preload("res://briar.gd")
const SURFACE := preload("res://rupture.gdshader")
const RECKONING := preload("res://reckoning.gdshader")
const SIGILS := {"choir": 0, "forge": 1, "keel": 2}
const FLECKS := 88
static var sheet: PlaneMesh
static var _breaker: ArrayMesh


static func _plane() -> PlaneMesh:
	if not sheet:
		sheet = PlaneMesh.new()
		sheet.subdivide_width = 159
		# Four rows for the ground wave, ten for the breaking crest.
		sheet.subdivide_depth = 13
	return sheet


# Use one indexed surface for the wave and its airborne fragments.
# UV2.x distinguishes a fragment from the sheet, UV2.y seeds its flight.
static func breaker() -> ArrayMesh:
	if _breaker:
		return _breaker
	var arrays := _plane().get_mesh_arrays()
	var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var uv: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV]
	var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
	var tags := PackedVector2Array()
	tags.resize(vertices.size())
	for i in FLECKS:
		var start := vertices.size()
		for corner in 4:
			var p := Vector2(corner & 1, corner >> 1)
			vertices.append(Vector3(p.x, 0., p.y))
			uv.append(p)
			tags.append(Vector2(1., (i + .5) / FLECKS))
		for j in [0, 1, 2, 1, 3, 2]:
			indices.append(start + j)
	# The unshaded material constructs its normals from the deformed surface.
	var buffers := []
	buffers.resize(Mesh.ARRAY_MAX)
	buffers[Mesh.ARRAY_VERTEX] = vertices
	buffers[Mesh.ARRAY_TEX_UV] = uv
	buffers[Mesh.ARRAY_TEX_UV2] = tags
	buffers[Mesh.ARRAY_INDEX] = indices
	_breaker = ArrayMesh.new()
	_breaker.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, buffers)
	return _breaker


static func rubble() -> ArrayMesh:
	if _rubble:
		return _rubble
	var arrays := _plane().get_mesh_arrays()
	var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var uv: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV]
	var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
	var tags := PackedVector2Array()
	tags.resize(vertices.size())
	var shard := PackedVector3Array([
		Vector3(-1., 0., -.63), Vector3(.73, -.12, -.77), Vector3(.9, .13, .51),
		Vector3(-.6, 0., .76), Vector3(.23, .86, -.2), Vector3(-.21, -.64, .16)
	])
	for i in STONES:
		var start := vertices.size()
		vertices.append_array(shard)
		for point in shard:
			uv.append(Vector2.ZERO)
			tags.append(Vector2(1., (i + .5) / STONES))
		for j in 4:
			var a := start + j
			var b := start + (j + 1) % 4
			indices.append_array(PackedInt32Array([a, b, start + 4, b, a, start + 5]))
	var buffers := []
	buffers.resize(Mesh.ARRAY_MAX)
	buffers[Mesh.ARRAY_VERTEX] = vertices
	buffers[Mesh.ARRAY_TEX_UV] = uv
	buffers[Mesh.ARRAY_TEX_UV2] = tags
	buffers[Mesh.ARRAY_INDEX] = indices
	_rubble = ArrayMesh.new()
	_rubble.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, buffers)
	return _rubble


func release(hit: Dictionary, ground, reduced: bool, enemies: Array = []) -> Tween:
	position = Vector3(hit.x, 0, hit.z)
	if ground.has_method("cast_lift"):
		position.y = ground.cast_lift(position, hit.radius)
	scale = Vector3(hit.radius, 1, hit.radius)
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	extra_cull_margin = 3.
	var paint := ShaderMaterial.new()
	# The next warning can begin while this release is fading.
	paint.render_priority = -1
	if hit.label in ["dive", "howl", "rigging_echo"]:
		mesh = breaker()
		paint.shader = POUNCE
		paint.set_shader_parameter("wolf", hit.label == "howl")
		paint.set_shader_parameter("resounding", hit.label == "rigging_echo")
	elif hit.label in ["rockfall", "vent_pulse", "lantern", "bolt", "scatter"]:
		mesh = rubble()
		paint.shader = ROCKFALL
		paint.set_shader_parameter("volley", 2 if hit.label == "scatter" else (1 if hit.label == "bolt" else 0))
		paint.set_shader_parameter("crust", hit.label == "vent_pulse")
		paint.set_shader_parameter("lantern", hit.label == "lantern")
	elif hit.label == "acid":
		mesh = breaker()
		paint.shader = ACID
	elif WAVES.has(hit.label):
		mesh = breaker()
		paint.shader = CURRENT
		paint.set_shader_parameter("current", WAVES[hit.label])
	elif LEVIES.has(hit.label):
		mesh = breaker()
		paint.shader = LEVY
		paint.set_shader_parameter("levy", LEVIES[hit.label])
	elif TOLL.TYPES.has(hit.label):
		mesh = TOLL.bell()
		paint.shader = TOLL.PROGRAM
		paint.set_shader_parameter("peal", TOLL.TYPES[hit.label])
	elif BRIAR.TYPES.has(hit.label):
		mesh = BRIAR.swarm() if hit.label == "briar_swarm" else BRIAR.collar()
		paint.shader = BRIAR.PROGRAM
		paint.set_shader_parameter("season", BRIAR.TYPES[hit.label])
	elif SIGILS.has(hit.label):
		mesh = rubble()
		paint.shader = RECKONING
		paint.set_shader_parameter("sigil", SIGILS[hit.label])
	else:
		mesh = breaker()
		paint.shader = SURFACE
		paint.set_shader_parameter("sea", hit.label == "surge")
	if paint.shader in [BRIAR.PROGRAM, RECKONING]:
		for foe in enemies:
			if foe.id == hit.get("actor", "") and foe.get("follow_up", false) and foe.remaining > 0.:
				paint.set_shader_parameter("next_impact", Vector3(foe.aoe_x, foe.aoe_z, foe.radius))
				break
	if paint.shader in [BRIAR.PROGRAM, TOLL.PROGRAM, ROCKFALL, POUNCE, LEVY, RECKONING] and ground.has_method("cast_bounds"):
		paint.set_shader_parameter("bounds", ground.cast_bounds(position))
	paint.set_shader_parameter("reduced", reduced)
	var bank: RefCounted = ground.grade(position)
	if bank:
		paint.set_shader_parameter("shelf", bank.parameters())
	material_override = paint
	var fade := create_tween()
	fade.tween_method(func(t: float): paint.set_shader_parameter("age", t), 0., 1., .62)
	fade.tween_callback(queue_free)
	return fade
