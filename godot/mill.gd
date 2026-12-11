extends Node3D

enum Phase { TRAIL, WAIT, TURN, PLAYBACK, END, ERROR }
const Pose = preload("res://pose.gd")
const API = "http://127.0.0.1:18767"
var weather := preload("res://atmosphere.gd").new()
var looks := Button.new()
var phase := Phase.TRAIL
var hero: Node3D
var bat: Node3D
var wheel: Node3D
var clock := 0.0
var destination := -4.0
var zoom := 0.0
var swing := 0.0
var dive := 0.0
var impact := 0.0
var flash := OmniLight3D.new()
var heading := Label.new()
var status := Label.new()
var action := Button.new()
var damage := Label.new()
var proof := OS.get_environment("MILL_PROOF")
@onready var camera: Camera3D = $Camera
@onready var request: HTTPRequest = $Request


func model(file: String) -> Node3D:
	var actor: Node3D = load("res://assets/" + file + ".glb").instantiate()
	add_child(actor)
	return actor


func ground_shadow(actor: Node3D, size: Vector2) -> void:
	var shadow := MeshInstance3D.new()
	actor.add_child(shadow)
	shadow.position.y = 0.024
	shadow.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	shadow.mesh = PlaneMesh.new()
	shadow.mesh.size = size
	var mat := ShaderMaterial.new()
	mat.shader = preload("res://contact.gdshader")
	shadow.material_override = mat


func _ready() -> void:
	var valley := model("mill")
	add_child(weather)
	weather.setup(valley, camera)
	wheel = valley.find_child("MillWheel", true, false)
	hero = model("hero")
	bat = model("bat")
	hero.position.x = destination
	ground_shadow(hero, Vector2(0.96, 1.35))
	ground_shadow(bat, Vector2(1.12, 0.79))
	hero.rotation.y = PI / 2 + 0.35
	bat.position.x = 3
	bat.rotation.y = -PI / 2 + 0.42
	camera.fov = 36
	add_child(flash)
	flash.light_energy = 0
	flash.omni_range = 2.6
	build_hud()
	request.request_completed.connect(receive)
	if proof:
		demonstrate()


func plate(color: Color) -> StyleBoxFlat:
	var style := StyleBoxFlat.new()
	style.bg_color = color
	style.border_color = Color("cfa566")
	style.set_border_width_all(1)
	style.set_corner_radius_all(6)
	style.content_margin_left = 20
	style.content_margin_right = 20
	style.content_margin_top = 12
	style.content_margin_bottom = 12
	return style


func build_hud() -> void:
	$HUD.add_child(looks)
	looks.set_anchors_preset(Control.PRESET_TOP_RIGHT)
	looks.offset_left = -266
	looks.offset_right = -26
	looks.offset_top = 22
	looks.offset_bottom = 70
	looks.focus_mode = Control.FOCUS_NONE
	for key in ["normal", "hover", "pressed"]:
		looks.add_theme_stylebox_override(key, plate(Color("111619c0")))
	looks.pressed.connect(func(): choose_look(weather.current + 1))
	choose_look(0)
	var panel := PanelContainer.new()
	$HUD.add_child(panel)
	panel.position = Vector2(24, 22)
	panel.mouse_filter = Control.MOUSE_FILTER_IGNORE
	panel.add_theme_stylebox_override("panel", plate(Color("101c22ed")))
	var box := VBoxContainer.new()
	panel.add_child(box)
	box.add_child(heading)
	box.add_child(status)
	heading.text = "THE OLD MILL    /    CADOTT"
	heading.add_theme_color_override("font_color", Color("f6ce88"))
	heading.add_theme_font_size_override("font_size", 16)
	status.add_theme_font_size_override("font_size", 20)
	status.text = "Cross the bridge"
	$HUD.add_child(action)
	action.custom_minimum_size = Vector2(246, 60)
	action.set_anchors_preset(Control.PRESET_BOTTOM_RIGHT)
	action.offset_left = -272
	action.offset_top = -86
	action.offset_right = -26
	action.offset_bottom = -26
	action.add_theme_font_size_override("font_size", 22)
	for state in ["normal", "hover", "pressed", "disabled"]:
		action.add_theme_stylebox_override(
			state, plate(Color("175458") if state == "hover" else Color("102a31f5"))
		)
	action.text = "Walk to the mill   ›"
	action.pressed.connect(advance)
	action.focus_mode = Control.FOCUS_NONE
	$HUD.add_child(damage)
	damage.add_theme_font_size_override("font_size", 38)
	damage.add_theme_constant_override("outline_size", 6)
	damage.mouse_filter = Control.MOUSE_FILTER_IGNORE


func choose_look(index: int) -> void:
	weather.set_look(index)
	looks.text = weather.LOOKS[weather.current] + "    ›"


func _unhandled_input(event: InputEvent) -> void:
	if event is InputEventKey and event.pressed and event.keycode in [KEY_1, KEY_2, KEY_3]:
		choose_look(event.keycode - KEY_1)
	elif event is InputEventKey and event.pressed and event.keycode == KEY_H and not event.echo:
		$HUD.visible = not $HUD.visible
	elif event.is_action_pressed("ui_accept"):
		advance()
	elif (
		phase == Phase.TRAIL
		and event is InputEventMouseButton
		and event.pressed
		and event.button_index == MOUSE_BUTTON_LEFT
	):
		var point = Plane(Vector3.UP, 0).intersects_ray(
			camera.project_ray_origin(event.position), camera.project_ray_normal(event.position)
		)
		if point != null:
			destination = clampf(point.x, -5, 2)


func advance() -> void:
	match phase:
		Phase.TRAIL:
			destination = 2
		Phase.TURN:
			send(false)
		Phase.ERROR:
			send(true)
		Phase.END:
			get_tree().reload_current_scene()


func send(start: bool) -> void:
	phase = Phase.WAIT
	action.disabled = true
	action.text = "Waiting…"
	var err := request.request(
		API + ("/start" if start else "/attack"),
		[],
		HTTPClient.METHOD_GET if start else HTTPClient.METHOD_POST
	)
	if err != OK:
		unavailable()


func unavailable() -> void:
	phase = Phase.ERROR
	status.text = "Start the local Go preview to battle"
	action.disabled = false
	action.text = "Retry encounter"


func receive(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	if result != HTTPRequest.RESULT_SUCCESS or code != 200:
		unavailable()
		return
	var data = JSON.parse_string(body.get_string_from_utf8())
	if not data is Dictionary or not data.has("hero_hp"):
		unavailable()
		return
	phase = Phase.PLAYBACK
	if data.hero_acted or data.enemy_acted:
		action.text = "Resolving turn…"
		for enemy in [data.enemy_first, not data.enemy_first]:
			var acted: bool = data.enemy_acted if enemy else data.hero_acted
			if acted:
				await strike(enemy, data.taken if enemy else data.dealt)
	heading.text = "THE OLD MILL    /    ENCOUNTER"
	status.text = (
		"%s  %d/%d     •     %s  %d/%d"
		% [
			data.hero_name,
			data.hero_hp,
			data.hero_max,
			data.enemy_name,
			data.enemy_hp,
			data.enemy_max
		]
	)
	action.disabled = false
	phase = Phase.TURN
	action.text = "Attack"
	if data.get("result", "") != "":
		phase = Phase.END
		bat.visible = data.result != "won"
		heading.text = "VICTORY" if not bat.visible else "DEFEAT"
		action.text = "Play again"


func strike(enemy: bool, amount: int) -> void:
	var target := hero if enemy else bat
	var motion := create_tween()
	var prop := "dive" if enemy else "swing"
	motion.tween_property(self, prop, 1.0, 0.26).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_IN)
	await motion.finished
	if amount:
		impact = 1
		flash.position = target.position + Vector3(0, 1.2, 0.55)
		flash.light_color = Color("ff8551") if enemy else Color("73caff")
		flash.light_energy = 6
	damage.text = "−%d" % amount if amount else "Miss"
	damage.position = camera.unproject_position(target.position + Vector3.UP * 1.8)
	damage.modulate = Color("ff926e") if enemy else Color("ffe298")
	var recoil := create_tween().set_parallel()
	recoil.tween_property(self, "impact", 0.0, 0.2)
	recoil.tween_property(flash, "light_energy", 0.0, 0.16)
	recoil.tween_property(self, prop, 0.0, 0.32)
	recoil.tween_property(damage, "position:y", damage.position.y - 54, 0.5)
	recoil.tween_property(damage, "modulate:a", 0.0, 0.5)
	await recoil.finished


func _process(delta: float) -> void:
	clock += delta
	if wheel:
		wheel.rotate_x(delta * 0.48)
	var walking := false
	if phase == Phase.TRAIL:
		var axis := (
			Input.get_axis("ui_left", "ui_right")
			+ float(Input.is_key_pressed(KEY_D))
			- float(Input.is_key_pressed(KEY_A))
		)
		if axis:
			destination = clampf(hero.position.x + axis * delta * 3, -5, 2)
		var diff := destination - hero.position.x
		walking = absf(diff) > 0.001
		if walking:
			hero.rotation.y = signf(diff) * PI / 2
		hero.position.x = move_toward(hero.position.x, destination, 3 * delta)
		if hero.position.x >= 1.1:
			hero.position.x = 1.1
			send(true)
	else:
		hero.position.x = 1.1 + swing * 0.99
		bat.position.x = 3 - dive * 1.22
	Pose.pose(hero, clock, walking, swing, false)
	Pose.pose(bat, clock, false, dive, true)
	zoom = move_toward(zoom, 0 if phase == Phase.TRAIL else 1, delta * 1.4)
	var blend := smoothstep(0, 1, zoom)
	var focus := Vector3(hero.position.x * 0.45 + 0.65, 0.61, -0.86).lerp(
		Vector3(2, 0.95, 0), blend
	)
	camera.position = focus + Vector3(-4.9, 7.4, 11.85).lerp(Vector3(-0.94, 2.72, 5.65), blend)
	camera.position += Vector3(0.07 * sin(clock * 65) * impact, 0, -0.46 * (swing + dive))
	camera.look_at(focus)


func capture(label: String) -> void:
	await RenderingServer.frame_post_draw
	get_viewport().get_texture().get_image().save_png(proof + "-" + label + ".png")


func demonstrate() -> void:
	await get_tree().create_timer(1.2).timeout
	await capture("trail")
	$HUD.visible = false
	for i in [0, 1, 2]:
		choose_look(i)
		await get_tree().create_timer(1.6).timeout
		await capture("look%d" % i)
	choose_look(0)
	$HUD.visible = true
	action.pressed.emit()
	await get_tree().create_timer(1.25).timeout
	await capture("walk")
	await get_tree().create_timer(2.2).timeout
	await capture("battle")
	var turns := 0
	while phase == Phase.TURN and turns < 30:
		action.pressed.emit()
		await get_tree().create_timer(0.39).timeout
		if turns == 0:
			await capture("strike")
		while phase in [Phase.WAIT, Phase.PLAYBACK]:
			await get_tree().process_frame
		turns += 1
		await get_tree().create_timer(0.7).timeout
	print("Mill preview: ", heading.text, " ", status.text, " turns=", turns)
	await capture("end")
	await get_tree().create_timer(1.3).timeout
	get_tree().quit(0 if phase == Phase.END else 1)
