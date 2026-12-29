extends Node3D

const Carving = preload("res://wild_carving.gd")
const Pose = preload("res://pose.gd")
const WATER := preload("res://frontier.gd").WATER_LEVEL
var hatch := MeshInstance3D.new()
var spar := MeshInstance3D.new()
var rope := MeshInstance3D.new()
var targets: Array[MeshInstance3D] = []
var survivor: Dictionary
var clock := 0.


func build(land) -> void:
	var wood := Carving.new("castaway hatch")
	for i in 7:
		var x := .32 * (i - 3)
		wood.slab(Vector3(x, 0., .025 * sin(i * 5.)), Vector3(.307, .18, 2.46), ["9f6244", "915336", "ad744c"][i % 3])
	for z in [-.95, .95]:
		wood.slab(Vector3(0., .12, z), Vector3(2.31, .115, .18), "563b30")
		for x in [-.96, -.32, .32, .96]:
			wood.beam(Vector3(x, .17, z), Vector3(x, .21, z), .051, "b3a486")
	for x in [-1.05, 1.05]:
		wood.beam(Vector3(x, -.08, -1.26), Vector3(x, -.08, 1.26), .21, "684032")
		for z in [-.79, .79]:
			wood.beam(Vector3(x, -.08, z), Vector3(x, -.08, z + .12), .231, "dbc398")
	wood.beam(Vector3(0., .09, -.91), Vector3(0., .44, -.91), .112, "56342a")
	wood.beam(Vector3(0., .25, -.91), Vector3(0., .37, -.91), .145, "ecd495")
	hatch.mesh = wood.finish()
	hatch.material_override = land.materials.Craft
	add_child(hatch)
	var mast := Carving.new("broken mast")
	mast.beam(Vector3(0., -.84, 0.), Vector3(.43, 2.03, .15), .33, "543329", .21)
	for i in 3:
		var mark := Vector3(.27, 1.01 + i * .25, .1)
		mast.beam(mark, mark + Vector3(.035, .21, .01), .318, "b94023" if i % 2 else "ffe0a0")
	for i in 5:
		var top := Vector3(.43 + .14 * sin(i * 2.), 1.95, .15 + .13 * cos(i * 2.))
		mast.beam(top, top + Vector3(.07, .24 + .27 * sin(i * .91), .04), .075, "c49260", .007)
	spar.mesh = mast.finish()
	spar.material_override = land.materials.Craft
	add_child(spar)
	var cable := Carving.new("rescue line")
	cable.beam(Vector3.ZERO, Vector3.BACK, .041, "f2c676")
	rope.mesh = cable.finish()
	rope.material_override = land.materials.Craft
	add_child(rope)
	survivor = land.residents.resident("alden", Vector3.ZERO, 1, "Weaver", false)
	survivor.prop.hide()
	survivor.rig.reparent(hatch, false)
	survivor.rig.position = Vector3(0., .1, .22)
	survivor.rig.rotation.y = PI
	for i in 2:
		var ring := MeshInstance3D.new()
		var hoop := TorusMesh.new()
		hoop.inner_radius = .966
		hoop.outer_radius = 1.
		hoop.rings = 48
		hoop.ring_segments = 5
		var glow := StandardMaterial3D.new()
		glow.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		glow.albedo_color = Color("ffcf76")
		ring.mesh = hoop
		ring.material_override = glow
		ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(ring)
		targets.append(ring)
	visible = false


func follow(state: Dictionary, footing, delta: float) -> void:
	if state.is_empty() or Vector2(state.player.x - state.x, state.player.z - state.z).length_squared() > 3600.:
		visible = false
		return
	clock += delta
	var next := Vector3(state.x, WATER + .11, state.z)
	var swell := 1. - smoothstep(.78, 1., float(state.progress)) if state.stage >= 2 else 1.
	next.y += .045 * sin(clock * 2.) * swell
	next.y = maxf(next.y, footing.height(next) + .07)
	hatch.position = next if not visible or hatch.position.distance_squared_to(next) > 25. else hatch.position.lerp(next, 1. - exp(-11. * delta))
	hatch.rotation = Vector3(.027 * sin(clock * 2.), 0., .052 * sin(clock * 1.7)) * swell
	spar.position = Vector3(state.spar.x, WATER, state.spar.z)
	Pose.pose(survivor.rig, clock, false, 0., false)
	var arm := survivor.body.get_node("GloveR") as Node3D
	arm.rotation.x = -2.47 + .18 * sin(clock * 4.) if state.stage == 1 else -.27
	arm.rotation.z = .31 * sin(clock * 5.) if state.stage == 1 else 0.
	var loose: bool = state.get("loose", false)
	var end: Dictionary = state.goal if loose else state.player
	var player := Vector3(end.x, 0., end.z)
	player.y = footing.height(player) + (.12 if loose else .91)
	var start := hatch.transform * Vector3(0., .31, -.91)
	var span := player - start
	rope.visible = state.stage <= 2 and span.length_squared() > .1
	if rope.visible:
		var facing := Basis.looking_at(-span, Vector3.RIGHT if absf(span.normalized().y) > .98 else Vector3.UP)
		facing.z = span
		rope.transform = Transform3D(facing, start)
	for i in 2:
		var ring := targets[i]
		ring.visible = state.radius > 0. and (i == 0 or state.has("second"))
		if ring.visible:
			var goal: Dictionary = state.goal if i == 0 else state.second
			var p := Vector3(goal.x, 0., goal.z)
			p.y = footing.height(p) + .12
			ring.position = p
			ring.scale = Vector3.ONE * float(state.radius)
	visible = true
