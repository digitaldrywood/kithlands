extends Node3D

const Silk = preload("res://ash_silk.gd").Silk
var body := Node3D.new()
var ring := MeshInstance3D.new()
var clock := 0.
var wings: Array[MeshInstance3D] = []


func _init() -> void:
	add_child(body)
	var silk := StandardMaterial3D.new()
	silk.vertex_color_use_as_albedo = true
	silk.cull_mode = BaseMaterial3D.CULL_DISABLED
	silk.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	silk.albedo_color = Color(1.45, 1.21, .84)
	for i in 5:
		var part := MeshInstance3D.new()
		part.mesh = Silk.new("beacon").carve((i + 1) >> 1, i % 2 == 1)
		part.material_override = silk
		part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		body.add_child(part)
		if i > 0:
			wings.append(part)
	body.scale = Vector3.ONE * 1.85
	var hoop := TorusMesh.new()
	hoop.inner_radius = .97
	hoop.outer_radius = 1.
	hoop.rings = 56
	hoop.ring_segments = 5
	var glow := StandardMaterial3D.new()
	glow.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	glow.albedo_color = Color("ffd67d")
	ring.mesh = hoop
	ring.material_override = glow
	ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(ring)
	var shade := MeshInstance3D.new()
	var pool := CylinderMesh.new()
	pool.height = .012
	pool.top_radius = .97
	pool.bottom_radius = .97
	pool.radial_segments = 48
	var tint := StandardMaterial3D.new()
	tint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	tint.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	tint.albedo_color = Color("181c42a3")
	shade.mesh = pool
	shade.material_override = tint
	shade.position.y = -.019
	shade.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	ring.add_child(shade)
	visible = false


func follow(state: Dictionary, footing, delta: float) -> void:
	if state.is_empty():
		visible = false
		return
	clock += delta
	var resting: bool = state.perch != 0
	var at := Vector3(state.x, 0., state.z)
	var goal := Vector3(state.goal.x, 0., state.goal.z)
	var heading := (goal - at).normalized()
	var side := heading.cross(Vector3.UP)
	at.y = footing.height(at)
	if resting:
		at += Vector3(.73, 1.86, .51)
	else:
		at += side * (.96 + .18 * sin(clock * 2.)) + Vector3.UP * (1.87 + .15 * sin(clock * 4.))
	body.position = at if not visible or body.position.distance_squared_to(at) > 36. else body.position.lerp(at, 1. - exp(-12. * delta))
	body.rotation.y = .4 if resting else atan2(heading.x, heading.z)
	body.rotation.x = -.24 if resting else -.12
	for i in 4:
		var beat := clock * (2. if resting else 18.) - .43 * (i >> 1)
		var angle := .48 + (.14 if resting else .91) * sin(beat)
		wings[i].rotation.z = angle if i % 2 else -angle
	ring.visible = not resting and state.radius > 0.
	if ring.visible:
		goal.y = footing.height(goal) + .12
		ring.position = goal
		ring.get_child(0).visible = state.stage <= 3
		ring.scale = Vector3.ONE * float(state.radius)
	visible = true
