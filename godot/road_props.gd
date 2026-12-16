extends RefCounted
## Moving and restored details for the Far Roads. A journal row's server
## counter determines the lasting state even after leaving a district.
const MOVING := ["RoadMarks", "RoadBell", "RoadPress", "RoadValve"]
const ANGLE := -.38
var props: Array[Dictionary] = []
var swarm: MultiMesh
var basin: ShaderMaterial
var glass: ShaderMaterial
var smoke: MultiMeshInstance3D
var pipes: ShaderMaterial


func connect_foundry(region: Node, blocks: Array) -> void:
	for block in blocks:
		if not block.get("wild") or block.get("house") != "Foundry":
			continue
		for prop in props:
			if prop.kind == "RoadFlue":
				var works := Vector3(block.x, 0, block.z)
				var line := preload("res://soot_line.gd").new("Sootscar")
				pipes = line.build(region, prop.pivot, ANGLE, works)
				region.scatter.append(line.verge)
				return


func window(region: Node, item: Array) -> void:
	var rack := preload("res://lantern_window.gd").new("Candlefen")
	var window_mesh := rack.mount(region, Vector3(item[1], item[5], item[2]), item[4])
	window_mesh.scale *= float(item[3])
	glass = rack.glass
	_lantern(window_mesh, Vector3(0, 1.62, .34), Color("ffae48"))


func mount(region: Node, site: Dictionary) -> void:
	var kind: String = site.prop
	var pivot := Vector3(site.x, 0, site.z - 1.74)
	if kind == "RoadAntlers":
		var stones: MeshInstance3D = region.prop(kind, pivot.x, pivot.z)
		stones.rotation.y = ANGLE
		stones.mesh = preload("res://antler_stones.gd").new("Hind’s Rest").carve()
		preload("res://hart_petals.gd").new().mount(region, pivot, ANGLE)
	elif kind == "RoadSeed":
		var stump: MeshInstance3D = region.prop(kind, pivot.x, pivot.z)
		smoke = preload("res://orphan_oak.gd").new("Orphan Oak").stump(stump)
	elif kind == "RoadFont":
		var font: MeshInstance3D = region.prop(kind, pivot.x, pivot.z)
		font.rotation.y = ANGLE
		basin = ShaderMaterial.new()
		basin.shader = preload("res://shell_font.gdshader")
		font.material_override = basin
	else:
		region.place(kind, pivot.x, pivot.z, 1, ANGLE)
	var detail: MeshInstance3D = region.prop(kind + "Act", pivot.x, pivot.z)
	detail.rotation.y = ANGLE
	var address := str(site.id).split("_")
	props.append(
		{
			"part": detail,
			"kind": kind,
			"pivot": pivot,
			"route": address[0],
			"index": int(address[1]) + 2,
			"finished": false,
			"amount": 0.0,
			"since": 0.0,
			"known": false
		}
	)
	detail.visible = kind in MOVING
	match kind:
		"RoadMarks":
			detail.position.y = .48
		"RoadBell":
			detail.position.y = 2.46
		"RoadPress":
			detail.position.y = .841
		"RoadValve":
			detail.position = pivot + Vector3(0, 1.176, .706).rotated(Vector3.UP, ANGLE)
		"RoadLens":
			detail.position.y = 1.847
			var silver := preload("res://wild_carving.gd").new("Silver backing")
			silver.beam(Vector3(0, 0, -.12), Vector3(0, 0, .07), .72, "456684", .719, 48)
			detail.mesh = silver.finish()
			detail.material_override = region.materials.Craft
			props.back().chart = _chart(detail, true)
		"RoadFont":
			var lantern := ShaderMaterial.new()
			lantern.shader = basin.shader
			lantern.set_shader_parameter("raft", true)
			detail.material_override = lantern
			detail.position.y = .561
			_lantern(detail, Vector3(0, .399, .07), Color("ffad36"))
		"RoadSeed":
			detail.mesh = preload("res://orphan_oak.gd").new("Hartwood").sprout()
			detail.material_override = region.materials.get("Plant", region.materials.Craft)
		"RoadAntlers":
			detail.mesh = preload("res://antler_stones.gd").new("Queen").wing()
			detail.material_override = region.materials.Craft
			detail.position.z += .81
		"RoadKeel":
			preload("res://cricket_wreck.gd").new("Cricket").mount(region, pivot, ANGLE)
			_lantern(detail, Vector3(-.41, .83, .198), Color("ffb34d"))
		"RoadHearth":
			preload("res://soot_furnace.gd").new().mount(region, detail)
			_lantern(detail, Vector3(.62, .62, .92), Color("ff6412"))
		"RoadStair":
			preload("res://blue_stair.gd").new().mount(region, pivot, ANGLE, detail)
			props.back().chart = _chart(detail, false)
			_lantern(detail, Vector3(0, 1.48, -.68), Color("2a9aff"))
		"RoadHive":
			_honeybees(detail)


func sync(quests: Array) -> void:
	for quest in quests:
		if not quest.id in ["brine", "rowan", "clinker", "rime"]:
			continue
		var progress := int(quest.get("steps_done", 0))
		for prop in props:
			if prop.route != quest.id:
				continue
			var finished: bool = progress >= prop.index
			if pipes and prop.kind == "RoadHearth" and (not prop.known or finished != prop.finished):
				pipes.set_shader_parameter("heated", finished)
			if prop.kind == "RoadSeed":
				smoke.visible = not finished
			if glass and prop.kind == "RoadBell" and (not prop.known or finished != prop.finished):
				glass.set_shader_parameter("returned", finished)
			if prop.has("chart") and (not prop.known or finished != prop.finished):
				prop.revealed = finished and not prop.known
				prop.chart.set_shader_parameter("reveal", float(prop.revealed))
			if not prop.known:
				prop.amount = float(finished)
			if finished and not prop.finished:
				prop.since = Time.get_ticks_msec() * .001 if prop.known else -30.
			if prop.kind == "RoadFont" and not finished and prop.finished:
				basin.set_shader_parameter("wick", Vector3.ZERO)
			prop.finished = finished
			prop.known = true
			prop.part.visible = finished or prop.kind in MOVING


func follow(point: Vector3) -> void:
	var t := Time.get_ticks_msec() * .001
	for prop in props:
		var part: MeshInstance3D = prop.part
		if not part.visible or point.distance_squared_to(prop.pivot) > 961:
			continue
		var seconds: float = t - prop.since
		var opening := smoothstep(0., 1.31, seconds)
		var fraction: float = maxf(prop.amount, opening) if prop.finished else 0.
		prop.amount = fraction
		if prop.has("chart") and not prop.revealed:
			prop.chart.set_shader_parameter("reveal", smoothstep(0., 2.87, seconds))
			prop.revealed = seconds >= 2.87
		match prop.kind:
			"RoadMarks":
				part.position.y = .48 + 1.12 * fraction
			"RoadFont":
				part.position = (
					prop.pivot
					+ Vector3(
						.39 * sin(t * .62), .559 + .024 * sin(t * 2.1), .22 + .166 * cos(t * .73)
					)
				)
				part.rotation.y = ANGLE + .37 * sin(t * .67)
				var drift: Vector3 = part.position - prop.pivot
				basin.set_shader_parameter("wick", Vector3(drift.x, drift.z, fraction))
			"RoadBell":
				part.rotation.z = (
					.047 * sin(t) + fraction * .532 * sin(seconds * 6.) * exp(-.46 * seconds)
				)
			"RoadAntlers":
				part.position.x = prop.pivot.x - .33 + .12 * sin(t * 1.76)
				part.position.y = .68 + .17 * sin(t * 1.76)
				part.rotation.z = .32 * sin(t * 4.6)
			"RoadPress":
				part.position.y = .841 + .586 * fraction
				part.rotation.y = ANGLE + TAU * fraction
			"RoadHive", "RoadSeed":
				part.scale = Vector3.ONE * maxf(.03, fraction)
				if prop.kind == "RoadHive":
					_pollinate(t)
			"RoadValve":
				part.rotation.z = -TAU * 1.42 * fraction
			"RoadFork":
				part.scale.x = 1. + .123 * sin(t * 6.5)
			"RoadLens":
				part.rotation.x = .177 * sin(t * .708)


func _chart(holder: MeshInstance3D, lens: bool) -> ShaderMaterial:
	var chart := MeshInstance3D.new()
	chart.name = "StarChart"
	var plate := QuadMesh.new()
	plate.size = Vector2.ONE * (1.56 if lens else 2.46)
	chart.mesh = plate
	chart.position = Vector3(0, 0, .078) if lens else Vector3(0, 2.69, -2.33)
	chart.rotation.x = 0. if lens else -.37
	var stars := ShaderMaterial.new()
	stars.shader = preload("res://choir_chart.gdshader")
	stars.set_shader_parameter("lens", lens)
	chart.material_override = stars
	chart.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	chart.visibility_range_end = 35.
	holder.add_child(chart)
	return stars


func _lantern(holder: Node3D, at: Vector3, tint: Color) -> void:
	var glow := OmniLight3D.new()
	glow.position = at
	glow.light_energy = .83
	glow.light_color = tint
	glow.omni_range = 2.9
	glow.omni_attenuation = .85
	glow.distance_fade_enabled = true
	glow.distance_fade_begin = 15.
	glow.distance_fade_length = 5.
	holder.add_child(glow)


# The returned blue bees share one mesh and one draw call. Each body and
# pair of wings follows a separate loop between the honeycomb and the leaves.
func _honeybees(holder: Node3D) -> void:
	var hive := MultiMeshInstance3D.new()
	hive.visibility_range_end = 19.
	hive.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var shape := SphereMesh.new()
	shape.rings = 3
	shape.radial_segments = 7
	var wax := StandardMaterial3D.new()
	wax.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	wax.vertex_color_use_as_albedo = true
	shape.material = wax
	swarm = MultiMesh.new()
	swarm.transform_format = MultiMesh.TRANSFORM_3D
	swarm.use_colors = true
	swarm.mesh = shape
	swarm.instance_count = 21
	for i in swarm.instance_count:
		swarm.set_instance_color(i, Color("ffc454") if i % 3 == 0 else Color("69d5ff"))
	hive.multimesh = swarm
	holder.add_child(hive)
	_pollinate(0.)


func _pollinate(t: float) -> void:
	for i in 7:
		var a := t * (1.34 + i * .076) + i * 2.399
		var radius := .86 + .43 * cos(a)
		var bee := Vector3(
			radius * sin(a * 2.), .91 + .54 * sin(a * 3.0), .75 + .57 * sin(a) * sin(a)
		)
		var yaw := Basis(Vector3.UP, a * 2.)
		swarm.set_instance_transform(
			i * 3, Transform3D(yaw.scaled_local(Vector3(.072, .08, .138)), bee)
		)
		for side in 2:
			var sign_x := side * 2 - 1
			var wings := yaw * Basis(Vector3.FORWARD, sign_x * (.43 + .68 * sin(a * 29.)))
			var wing := bee + wings * Vector3(.059 * sign_x, .039, 0)
			swarm.set_instance_transform(
				i * 3 + 1 + side, Transform3D(wings.scaled_local(Vector3(.104, .019, .055)), wing)
			)
