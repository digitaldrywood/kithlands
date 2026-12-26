extends TextureRect

const Pose := preload("res://pose.gd")
const Studio := preload("res://hero_stage.gd")
const GREETING := [
	Vector3(.22, .14, .92), Vector3(.43, .12, .46), Vector3(.63, .15, .76),
	Vector3(.97, .14, .58), Vector3(1.19, .16, .94), Vector3(1.39, .11, .37),
	Vector3(1.76, .17, .72), Vector3(2.03, .16, .45)
]
const RESPONSE := [Vector3(.19, .15, .67), Vector3(.42, .16, .93), Vector3(.61, .12, .4)]
var subject: Dictionary = {}
var phase := 0.
var stage: SubViewport
var head: MeshInstance3D
var eyes: MeshInstance3D
var elapsed := 0.
var next_frame := 0.
var last_pose := 0.
var answered := -1.
var interrupted := 0.
var spoken_line := ""
var syllables: Array[Vector3] = []
var started := 0.
var transition := 0.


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
	if not OS.has_feature("web"):
		stage.msaa_3d = Viewport.MSAA_4X
	elif not DisplayServer.is_touchscreen_available():
		stage.msaa_3d = Viewport.MSAA_2X
	stage.render_target_update_mode = SubViewport.UPDATE_ONCE
	add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	Studio.portrait_lights(stage, camera, Color.TRANSPARENT)
	var figure := resident.body.duplicate(0) as Node3D
	figure.show()
	stage.add_child(figure)
	preload("res://field_finish.gd").bind_expressions(figure)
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
		interrupted = subject.get("speech", 0.)
		syllables.clear()
		answered = elapsed
		subject.reply_time = 0.


func _speak(weight: float) -> void:
	var face := subject.get("eyes") as MeshInstance3D
	if is_instance_valid(face) and face.get_blend_shape_count() > 5:
		face.set_blend_shape_value(5, weight)
	if is_instance_valid(eyes) and eyes.get_blend_shape_count() > 5:
		eyes.set_blend_shape_value(5, weight)
	if weight > 0.:
		subject.speech = weight
	else:
		subject.erase("speech")


func _syllables(line: String) -> Array[Vector3]:
	var beats: Array[Vector3] = []
	var text := line.to_lower().left(150)
	var cursor := .19
	var start := true
	var open := false
	for i in text.length():
		if cursor > 4.8:
			break
		var letter := text[i]
		if letter in "aeiouy":
			if open:
				continue
			var end := i + 1 == text.length() or text[i + 1] not in "abcdefghijklmnopqrstuvwxyz"
			if letter == "e" and end and not start and i > 1 and text[i - 2] in "aeiou":
				continue
			var width := .14 if letter in "ao" else .115
			var amount := .88 if letter in "ao" else (.68 if letter in "eu" else .49)
			beats.append(Vector3(cursor, width, amount if start else amount * .8))
			cursor += width * 1.5
			open = true
			start = false
			continue
		open = false
		if letter in ".!?…":
			cursor += .32
		elif letter in ",;:—":
			cursor += .19
		elif letter in "bmp":
			cursor += .055
		elif letter == " ":
			cursor += .045
			start = true
		elif letter in "abcdefghijklmnopqrstuvwxyz":
			cursor += .018
	return beats


func say(line: String) -> void:
	if not stage or not is_processing() or line == spoken_line or line.is_empty():
		return
	spoken_line = line
	syllables = _syllables(line)
	started = elapsed
	transition = subject.get("speech", 0.)


func _phrase(t: float, reply: bool) -> float:
	var amount := interrupted * (1. - smoothstep(0., .14, t)) if reply else 0.
	var beat := t * (1. + .065 * sin(phase))
	var phrase: Array = RESPONSE if reply else GREETING
	if not syllables.is_empty():
		t = elapsed - started
		beat = t * (1. + .065 * sin(phase))
		amount = transition * (1. - smoothstep(0., .14, t))
		phrase = syllables
	for vowel: Vector3 in phrase:
		var distance := absf(beat - vowel.x)
		if distance < vowel.y:
			amount = maxf(amount, vowel.z * (1. - smoothstep(0., vowel.y, distance)))
	return amount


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
	_speak(_phrase(since if answered >= 0. else elapsed, answered >= 0.))


func clear() -> void:
	spoken_line = ""
	syllables.clear()
	started = 0.
	transition = 0.
	_speak(0.)
	subject = {}
	set_process(false)
	hide()
	texture = null
	if stage:
		stage.queue_free()
		stage = null
		head = null
		eyes = null
