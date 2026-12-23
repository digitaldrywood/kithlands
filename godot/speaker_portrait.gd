extends TextureRect

const Pose := preload("res://pose.gd")
const Studio := preload("res://hero_stage.gd")
var stage: SubViewport
var head: MeshInstance3D
var eyes: MeshInstance3D
var elapsed := 0.
var next_frame := 0.
var last_pose := 0.
var answered := -1.
var subject: Dictionary = {}
var phase := 0.


func _ready() -> void:
	expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	set_process(false)
	hide()


func present(resident: Dictionary, still: bool) -> void:
	clear()
	stage = SubViewport.new()
	stage.own_world_3d = true
	stage.transparent_bg = true
	stage.size = Vector2i(336, 288)
	stage.render_target_update_mode = SubViewport.UPDATE_ONCE
	add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	Studio.portrait_lights(stage, camera, Color.TRANSPARENT)
	var figure := resident.body.duplicate(0) as Node3D
	figure.show()
	stage.add_child(figure)
	figure.rotation = Vector3(0., .38, 0.)
	for side in ["L", "R"]:
		figure.get_node("Glove" + side).rotation = Vector3.ZERO
		figure.get_node("Glove" + side + "/Wrist" + side).rotation = Vector3.ZERO
	head = figure.get_node("Cowl")
	if resident.has("head_pose"):
		head.scale = resident.head_scale
		head.rotation = resident.head_pose
	eyes = head.get_node("Expression")
	subject = resident
	phase = resident.phase
	answered = -1.
	elapsed = 0.
	next_frame = 0.
	last_pose = 0.
	_pose()
	var expression := eyes.mesh.get_aabb()
	camera.size = maxf(.45, maxf(expression.size.x * 2., expression.size.y * 2.2))
	camera.position = eyes.to_global(expression.get_center()) + Vector3(0., -.01, 3.)
	texture = stage.get_texture()
	show()
	set_process(not still)


func _process(delta: float) -> void:
	elapsed += delta
	if elapsed < next_frame:
		return
	next_frame = elapsed + .05
	_pose()
	stage.render_target_update_mode = SubViewport.UPDATE_ONCE


func acknowledge() -> void:
	if stage and is_processing():
		answered = elapsed
		subject.reply_time = 0.


func _pose() -> void:
	var beat := fmod(elapsed + .44, 3.6 + phase * .18)
	var blink := Pose.blink(beat, elapsed - last_pose)
	last_pose = elapsed
	var glance := smoothstep(.9, 1.23, beat) * (1. - smoothstep(1.6, 1.9, beat))
	var nod := .11 * smoothstep(.18, .42, elapsed) * (1. - smoothstep(.43, .8, elapsed))
	var since := elapsed - answered
	var pitch := Pose.reply_nod(since, phase) if answered >= 0. else 0.
	var reply := clampf(pitch / .165, 0., 1.)
	var focus := smoothstep(.15, .49, elapsed) * (1. - smoothstep(1.6, 2., elapsed))
	if answered >= 0.:
		nod = lerpf(nod, pitch, smoothstep(0., .16, since))
		focus *= 1. - smoothstep(0., .36, since)
		glance *= 1. - reply
	var gaze := lerpf(-.32, .5, glance) * (1. - blink)
	head.rotation = Vector3(
		nod + .024 * sin(2.1 * elapsed + phase),
		-.17 + .11 * glance - .05 * reply,
		.032 * sin(1.6 * elapsed) + .043 * focus
	)
	eyes.set_blend_shape_value(0, blink)
	eyes.set_blend_shape_value(1, .46 * focus)
	eyes.set_blend_shape_value(2, maxf(0., -gaze))
	eyes.set_blend_shape_value(3, maxf(0., gaze))
	Pose.reply_expression(eyes, since if answered >= 0. else 0., phase)


func clear() -> void:
	subject = {}
	set_process(false)
	hide()
	texture = null
	if stage:
		stage.queue_free()
		stage = null
		head = null
		eyes = null
