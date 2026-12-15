extends TextureRect

const Studio := preload("res://hero_stage.gd")
var stage: SubViewport
var head: MeshInstance3D
var eyes: MeshInstance3D
var elapsed := 0.
var next_frame := 0.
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
	stage.add_child(figure)
	figure.rotation = Vector3(0., .38, 0.)
	for side in ["L", "R"]:
		figure.get_node("Glove" + side).rotation = Vector3.ZERO
		figure.get_node("Glove" + side + "/Wrist" + side).rotation = Vector3.ZERO
	head = figure.get_node("Cowl")
	eyes = head.get_node("Expression")
	phase = resident.phase
	elapsed = 0.
	next_frame = 0.
	_pose()
	var kind: String = "hero" if resident.origin in ["", "alden"] else resident.origin
	camera.size = Studio.portrait_span(kind) * .91
	camera.position = Studio.inspection_center(head, kind) + Vector3(0., -.065, 3.)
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


func _pose() -> void:
	var beat := fmod(elapsed + .44, 3.6 + phase * .18)
	var blink := smoothstep(.0, .09, beat) * (1. - smoothstep(.1, .23, beat))
	var glance := smoothstep(.9, 1.23, beat) * (1. - smoothstep(1.6, 1.9, beat))
	var nod := smoothstep(.18, .42, elapsed) * (1. - smoothstep(.43, .8, elapsed))
	head.rotation = Vector3(.11 * nod + .024 * sin(2.1 * elapsed + phase), -.17 + .11 * glance, .032 * sin(1.6 * elapsed))
	eyes.set_blend_shape_value(0, blink)
	eyes.set_blend_shape_value(2, .32 * (1. - glance))
	eyes.set_blend_shape_value(3, .5 * glance)


func clear() -> void:
	set_process(false)
	hide()
	texture = null
	if stage:
		stage.queue_free()
		stage = null
		head = null
		eyes = null
