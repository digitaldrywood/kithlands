extends Node3D

enum Mode { FREE, APPROACH, WAIT, PLAY, OFFLINE }
const Pose = preload("res://pose.gd")
const API = "http://127.0.0.1:18767"
const BATTLE = [Vector3(1.65, 0, 0), Vector3(0.69, 0, -0.58), Vector3(-0.39, 0, 0.58)]
const DEN = Vector3(3.55, 0, 0)
var feedback := preload("res://feedback.gd").new()
var weather := preload("res://atmosphere.gd").new()
var mode := Mode.WAIT
var state: Dictionary = {}
var party: Array[Node3D] = []
var bat: Node3D
var wheel: Node3D
var crop: Node3D
var herbs: Node3D
var pending := ""
var clock := 0.0
var anchor := Vector3(-5, 0, 0)
var destination := anchor
var facing := 1.0
var leader := 0
var column := false
var zoom := 0.0
var strikes := [0.0, 0.0, 0.0, 0.0]
var flash := OmniLight3D.new()
var aura := OmniLight3D.new()
var proof := OS.get_environment("MILL_PROOF")
@onready var camera: Camera3D = $Camera
@onready var request: HTTPRequest = $Request
@onready var hud := $HUD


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
	add_child(feedback)
	add_child(weather)
	weather.setup(valley, camera)
	wheel = valley.find_child("MillWheel", true, false)
	model("camp").position = Vector3(-6, 0, -1.65)
	var bed := model("plot")
	bed.position = Vector3(-4, 0, -1.65)
	crop = model("crop")
	crop.position = bed.position
	herbs = model("herbs")
	herbs.position = Vector3(-3.4, 0, 1.55)
	var lamp := OmniLight3D.new()
	add_child(lamp)
	lamp.position = Vector3(-6.48, 1.35, -1.17)
	lamp.light_color = Color("ff983a")
	lamp.light_energy = 1.5
	lamp.omni_range = 2.5
	for file in ["hero", "dps", "healer"]:
		var actor := model(file)
		actor.position = anchor
		actor.visible = false
		party.append(actor)
		ground_shadow(actor, Vector2(0.96, 1.35))
	party[0].add_child(aura)
	aura.position = Vector3(0, 1.25, 0.38)
	aura.omni_range = 1.1
	aura.light_energy = 0
	bat = model("bat")
	bat.position = DEN
	bat.rotation.y = -PI / 2 + 0.4
	ground_shadow(bat, Vector2(1.12, 0.79))
	camera.fov = 36
	add_child(flash)
	flash.light_energy = 0
	flash.omni_range = 2.6
	hud.ordered.connect(order)
	hud.select_member.connect(select_leader)
	hud.formation.connect(toggle_formation)
	hud.cycle_light.connect(func(): choose_look(weather.current + 1))
	choose_look(0)
	request.request_completed.connect(receive)
	send("")
	if proof:
		var demo := preload("res://demo.gd").new()
		add_child(demo)
		demo.start(self, proof)


func choose_look(index: int) -> void:
	weather.set_look(index)
	hud.looks.text = weather.LOOKS[weather.current] + "    ›"


func select_leader(index: int) -> void:
	if mode == Mode.FREE and not state.enemy:
		leader = index
		hud.refresh(state, leader, column)


func toggle_formation() -> void:
	if mode == Mode.FREE and not state.enemy:
		column = not column
		hud.refresh(state, leader, column)


func _unhandled_input(event: InputEvent) -> void:
	if event is InputEventKey and event.pressed and not event.echo:
		match event.keycode:
			KEY_1, KEY_2, KEY_3:
				choose_look(event.keycode - KEY_1)
			KEY_M:
				feedback.muted = not feedback.muted
				feedback.cue(494)
			KEY_H:
				hud.visible = not hud.visible
			KEY_F:
				toggle_formation()
			KEY_TAB:
				if not state.is_empty():
					select_leader((leader + 1) % state.party.size())
			KEY_SPACE, KEY_ENTER:
				if mode == Mode.OFFLINE:
					send("")
				elif mode == Mode.FREE and not state.actions.is_empty():
					order(state.actions[0].id)
	if mode != Mode.FREE or state.enemy:
		return
	if event is InputEventMouseButton and event.pressed and event.button_index == MOUSE_BUTTON_LEFT:
		var point = Plane(Vector3.UP, 0).intersects_ray(
			camera.project_ray_origin(event.position), camera.project_ray_normal(event.position)
		)
		if point != null:
			if (
				bat.visible
				and (
					event.position.distance_to(
						camera.unproject_position(DEN + Vector3.UP * bat.scale.y)
					)
					< 55
				)
			):
				order("fight")
				return
			for option in state.actions:
				var object: Vector3
				match option.id:
					"plant", "harvest":
						object = crop.position
					"gather":
						object = herbs.position
					"craft", "recruit", "rest":
						object = Vector3(-6, 0.9, -1.65)
					_:
						continue
				if event.position.distance_to(camera.unproject_position(object)) < 57:
					order(option.id)
					return
			destination = trail(point)


func trail(p: Vector3) -> Vector3:
	return Vector3(clampf(p.x, -7.7, 6.8), 0, clampf(p.z, -0.73, 0.73))


func order(id: String) -> void:
	if mode == Mode.OFFLINE and id.is_empty():
		send("")
		return
	if mode != Mode.FREE:
		return
	for option in state.actions:
		if option.id != id:
			continue
		if state.enemy:
			send(id)
		else:
			mode = Mode.APPROACH
			pending = id
			destination = Vector3(option.x, 0, option.z)
			hud.lock("On the move    ·    " + option.label)
		return


func send(id: String) -> void:
	mode = Mode.WAIT
	hud.lock("Checking the trail…" if id.is_empty() else "Resolving…")
	var err := (
		request.request(API + "/state")
		if id.is_empty()
		else request.request(
			API + "/act",
			["Content-Type: application/json"],
			HTTPClient.METHOD_POST,
			JSON.stringify({"action": id})
		)
	)
	if err != OK:
		offline()


func offline() -> void:
	mode = Mode.OFFLINE
	hud.offline()


func receive(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	if code == 409:
		send("")
		return
	if result != HTTPRequest.RESULT_SUCCESS or code != 200:
		offline()
		return
	var data = JSON.parse_string(body.get_string_from_utf8())
	if not data is Dictionary or not data.has("party"):
		offline()
		return
	mode = Mode.PLAY
	if data.events:
		hud.lock("Party turn")
		for event in data.events:
			await strike(int(event.actor), int(event.target), int(event.amount))
	var entering: bool = data.enemy != null and (state.is_empty() or state.enemy == null)
	var won: bool = not state.is_empty() and data.wins > state.wins
	var gained: bool = (
		not state.is_empty()
		and (data.gear_rank > state.gear_rank or data.party.size() > state.party.size())
	)
	if won:
		var fall := create_tween()
		fall.tween_property(bat, "scale", Vector3.ONE * 0.01, 0.24)
		await fall.finished
		bat.hide()
	if won or gained:
		feedback.fanfare()
	elif not state.is_empty() and not state.enemy:
		feedback.cue(392, 320)
	if not state.is_empty() and state.enemy and not data.enemy and not won:
		destination = Vector3(-6, 0, -0.45)
	state = data
	if entering:
		bat.show()
		facing = 1
		anchor = BATTLE[0]
		destination = anchor
	for i in party.size():
		var actor := party[i]
		if i < data.party.size() and not actor.visible:
			actor.position = slot(i)
		actor.visible = i < data.party.size()
	crop.visible = data.planted or data.ripe
	crop.scale = Vector3.ONE if data.ripe else Vector3(0.7, 0.38, 0.7)
	herbs.visible = data.herbs
	bat.scale = Vector3.ONE * (1.48 if data.boss else 1.0)
	aura.light_color = Color("ffb64a") if data.gear_rank >= 3 else Color("61bdff")
	aura.light_energy = minf(0.18 * data.gear_rank, 0.9)
	if entering:
		await get_tree().create_timer(0.72).timeout
	hud.refresh(state, leader, column)
	mode = Mode.FREE


func strike(source: int, target: int, amount: int) -> void:
	var victim := bat if target == 3 else party[target]
	var color := Color("ff9967") if source == 3 else Color("ffe29c")
	if amount < 0:
		color = Color("7dffb1")
	elif source == 1:
		color = Color("ff9c45")
	var caster := bat if source == 3 else party[source]
	var cast := source in [1, 2] or amount < 0
	if cast:
		feedback.spell(
			caster.position + Vector3(0, 1.3, 0.23), victim.position + Vector3(0, 1.23, 0.12), color
		)
		feedback.cue(520, 1050 if amount < 0 else -1180)
	var motion := create_tween()
	(
		motion
		. tween_method(func(t: float): strikes[source] = t, 0.0, 1.0, 0.25 if cast else 0.18)
		. set_trans(Tween.TRANS_QUAD)
		. set_ease(Tween.EASE_IN)
	)
	await motion.finished
	if not cast:
		feedback.cue(155 if amount else 90, -320)
	flash.position = victim.position + Vector3(0, 1.25, 0.55)
	flash.light_color = color
	flash.light_energy = 4.5 if amount else 0.0
	if target < 3:
		hud.bars[target].value -= amount
	var damage: Label = hud.damage
	damage.text = "%+d" % -amount if amount else "Miss"
	damage.position = camera.unproject_position(victim.position + Vector3.UP * 1.95)
	damage.modulate = color
	var recoil := create_tween().set_parallel()
	recoil.tween_method(func(t: float): strikes[source] = t, 1.0, 0.0, 0.24)
	recoil.tween_property(flash, "light_energy", 0.0, 0.2)
	recoil.tween_property(damage, "position:y", damage.position.y - 42, 0.34)
	recoil.tween_property(damage, "modulate:a", 0.0, 0.34)
	await recoil.finished


func slot(i: int) -> Vector3:
	if state.enemy:
		return BATTLE[i]
	if i == leader:
		return anchor
	var rank: int = (i - leader + state.party.size()) % state.party.size()
	var offset := (
		Vector3(-facing * 1.14 * rank, 0, 0)
		if column
		else Vector3(-facing * 1.04, 0, 0.61 if rank == 1 else -0.61)
	)
	if column and (anchor.x + offset.x < -7.85 or anchor.x + offset.x > 6.95):
		offset.x *= -1
	elif not column:
		offset.z -= anchor.z * 0.92
		if anchor.x + offset.x < -7.85 or anchor.x + offset.x > 6.95:
			offset.x *= -1
	return trail(anchor + offset)


func _process(delta: float) -> void:
	clock += delta
	weather.turn_wheel(wheel, delta)
	var combat := not state.is_empty() and state.enemy != null
	if mode == Mode.FREE and not combat:
		var axis := Input.get_vector("ui_left", "ui_right", "ui_up", "ui_down")
		axis += Vector2(
			float(Input.is_key_pressed(KEY_D)) - float(Input.is_key_pressed(KEY_A)),
			float(Input.is_key_pressed(KEY_S)) - float(Input.is_key_pressed(KEY_W))
		)
		if axis.length_squared() > 0:
			destination = trail(anchor + Vector3(axis.x, 0, axis.y).normalized() * delta * 3.65)
	if absf(destination.x - anchor.x) > 0.001:
		facing = signf(destination.x - anchor.x)
	anchor = anchor.move_toward(destination, 3.65 * delta)
	for i in party.size():
		var actor := party[i]
		if not actor.visible:
			continue
		var point := slot(i)
		var moving := actor.position.distance_to(point) > 0.005
		if not combat:
			if moving:
				actor.rotation.y = lerp_angle(
					actor.rotation.y,
					actor.position.direction_to(point).signed_angle_to(Vector3.BACK, Vector3.DOWN),
					minf(1, delta * 18)
				)
			else:
				actor.rotation.y = lerp_angle(actor.rotation.y, facing * 1.88, minf(1, delta * 6))
		else:
			actor.rotation.y = PI / 2 - point.z * 0.39
		actor.position = actor.position.move_toward(point, delta * 5.8)
		if combat and strikes[i] > 0:
			actor.position.x = point.x + strikes[i] * (0.97 if i == 0 else 0.24)
		Pose.pose(actor, clock + i * 0.32, moving and not combat, strikes[i], false)
		actor.rotation.z = 1.25 if state.party[i].hp <= 0 else 0.0
	if anchor.x < -2:
		bat.show()
	bat.position = DEN - Vector3.RIGHT * strikes[3] * 1.24
	Pose.pose(bat, clock, false, strikes[3], true)
	if mode == Mode.APPROACH and anchor.is_equal_approx(destination):
		send(pending)
	zoom = move_toward(zoom, 1 if combat else 0, delta * 1.6)
	var blend := smoothstep(0, 1, zoom)
	var focus := Vector3(clampf(anchor.x * 0.74 + 0.45, -4.4, 3.8), 0.56, -0.66).lerp(
		Vector3(1.86, 0.88, 0), blend
	)
	camera.position = focus + Vector3(-4.4, 8.25, 11.65).lerp(Vector3(-0.55, 3.46, 7.8), blend)
	camera.look_at(focus)
