extends HTTPRequest
## One request in flight. One-shot inputs are consumed once, never replayed on timeout.
signal snapshot(data: Dictionary)
signal disconnected
signal movement_sent
signal action_reply(id: String, data: Dictionary)
const POLL_INTERVAL := .095
const AWAIT_TARGET := "engage:"
const SECTIONS := ["inventory", "recipes", "roster", "loot", "quests", "professions", "contracts", "enemies"]
var endpoint := ""
var initialized := false
var survey_revision := 0
var intent := {}
var pending_profile := {}
var _sending_profile := false
var fitting := ""
var read_story := ""
var roadmap := ""
var axis := Vector2.ZERO
var _sent_axis := Vector2.ZERO
var sent_movement: bool:
	get:
		return not _sent_axis.is_zero_approx()
var delay := 0.0
var in_flight := false
var sending_mount := false
var sent_action := ""
var _sent_target := ""
var _sent_formation := ""
var _party_queue: Array[Dictionary] = []

var menu_open := false
var battle_open: Callable
var _first_frame := true
var _resume_button: Button
var _failures := 0
var arrived := false
var _warming := false
var _resuming := false
var orders: Array[String] = []
var headers := PackedStringArray(["Content-Type: application/json"])
var _section_version := "5"
var _tags := PackedStringArray()
var _tables := {}
var _browser_step: JavaScriptObject


func changing_mount() -> bool:
	return (in_flight and sending_mount) or orders.any(func(id): return id.begins_with("mount:"))


func _ready() -> void:
	# First-use GLES shaders can stall an Android frame past the local server's
	# header deadline. Keep the request moving while rendering catches up.
	use_threads = OS.has_feature("android") or OS.has_feature("macos")
	timeout = 12.0
	if OS.has_feature("web"):
		# The browser already decompresses Fetch responses before Godot reads them.
		accept_gzip = false
		var browser = JavaScriptBridge.get_interface("window")
		endpoint = str(browser.location.origin) + "/step"
		if browser.kithlandsStep:
			_browser_step = JavaScriptBridge.create_callback(_receive_step)
	else:
		headers.append("X-Field-Compression: gzip")
		var port := OS.get_environment("FIELD_PORT")
		endpoint = "http://127.0.0.1:%s/step" % ("18772" if port.is_empty() else port)
	endpoint += "?slot=%d&pages=1" % get_tree().get_meta("company_slot", 1)
	if get_tree().has_meta("retry_drill"):
		get_tree().remove_meta("retry_drill")
		intent.action = "retry-drill"
	request_completed.connect(receive)


# WebGL can block the main thread long enough to time out a request
# during shader compilation. Wait for the scene and the first camera
# update to draw. Leave the pack loader and menu in charge of their own
# pause states, and keep any pending inputs queued.
func warm_scene() -> void:
	if not OS.has_feature("web") or _warming:
		return
	_warming = true
	await RenderingServer.frame_post_draw
	await RenderingServer.frame_post_draw
	_warming = false


func _hold_battle() -> void:
	var layer := CanvasLayer.new()
	layer.layer = 7
	add_child(layer)
	var button := Button.new()
	_resume_button = button
	layer.add_child(button)
	button.text = "Resume battle\nClick here or move to continue"
	button.focus_mode = Control.FOCUS_NONE
	button.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	button.add_theme_font_size_override("font_size", 17)
	button.add_theme_color_override("font_color", Color("f6eacf"))
	button.add_theme_color_override("font_hover_color", Color("ffdc95"))
	for mode in ["normal", "hover", "pressed"]:
		var style := StyleBoxFlat.new()
		style.bg_color = Color("101f30") if mode == "normal" else Color("253849")
		style.border_color = Color("f3ce87")
		style.set_corner_radius_all(6)
		style.set_border_width_all(2)
		button.add_theme_stylebox_override(mode, style)
	button.anchor_left = .5
	button.anchor_right = .5
	button.anchor_top = .67
	button.anchor_bottom = .67
	button.offset_left = -158
	button.offset_right = 158
	button.offset_top = -34
	button.offset_bottom = 34
	button.pressed.connect(_resume_battle)
	button.hide()


func _battle_focused() -> bool:
	return get_window().has_focus()


func _resume_battle() -> void:
	if not _resume_button or menu_open or not _battle_focused() or (battle_open.is_valid() and not battle_open.call()):
		return
	_resume_button.get_parent().queue_free()
	_resume_button = null
	intent.resume_menu = true
	delay = 0.


func frame_age(data: Dictionary, previous: float, dt: float) -> float:
	if _resume_button or menu_open or intent.has("resume_menu") or intent.has("resume_drill") or _resuming:
		return 0.
	if _warming or not initialized or not is_processing():
		return previous
	return minf(previous + dt, data.get("step_limit", INF))


func _process(dt: float) -> void:
	delay -= dt
	if _warming or menu_open or in_flight:
		return
	if _resume_button:
		_resume_button.visible = not battle_open.is_valid() or battle_open.call()
		if not _battle_focused():
			return
		if not _resume_button.visible and intent.is_empty() and orders.is_empty() and pending_profile.is_empty() and not (read_story or roadmap or fitting):
			return
		if _resume_button.visible:
			if axis.is_zero_approx() and not intent.has("go") and orders.is_empty():
				return
			_resume_battle()
	if delay > 0.:
		if not initialized or delay > POLL_INTERVAL:
			return
		var moving := not axis.is_zero_approx()
		var urgent := intent.has("target") or intent.has("formation") or intent.has("order")
		if not urgent and moving == sent_movement and axis.distance_squared_to(_sent_axis) < .09:
			return
	_send(axis)
	if not axis.is_zero_approx():
		movement_sent.emit()


# Freeze polling separately from the scene loader. Send just the pending
# inputs, in order, with no held movement. A timeout leaves the menu in its
# failure state and never resubmits an ambiguous pickup or skill.
func prepare_save() -> bool:
	menu_open = true
	var failures := _failures
	while in_flight:
		await get_tree().process_frame
	var inputs := 0 if intent.is_empty() else 1
	if pending_profile:
		inputs = 2 if intent.has("order") else 1
	var actions := orders.size()
	if actions and orders.front() == AWAIT_TARGET:
		actions += 1
	var count := maxi(actions, inputs + _party_queue.size())
	for i in count:
		if _failures != failures or not is_processing():
			return false
		if intent.is_empty() and orders.is_empty() and pending_profile.is_empty():
			break
		_send(Vector2.ZERO)
		while in_flight:
			await get_tree().process_frame
	return _failures == failures and intent.is_empty() and orders.is_empty() and pending_profile.is_empty()


func queue_tactic(command: Dictionary) -> void:
	if intent.has("order") or intent.has("formation"):
		_party_queue.append(command)
	else:
		intent.merge(command)


func cycle_formation(current: String) -> void:
	var shape: String = _sent_formation if in_flight and _sent_formation else current
	shape = intent.get("formation", shape)
	for command in _party_queue:
		shape = command.get("formation", shape)
	queue_tactic({"formation": preload("res://formation_diagrams.gd").NEXT[shape]})


func select_leader(slot: int, hero: String) -> void:
	intent.leader = slot
	for command in [intent] + _party_queue:
		if command.get("order", {}).get("mode") == "party_profiles":
			command.order.hero = hero
	delay = 0.


func select_target(id: String) -> void:
	var keep := "engage:" + id.trim_prefix("scout:")
	for i in range(orders.size() - 1, -1, -1):
		if orders[i].begins_with("engage:") and orders[i] != keep:
			orders.remove_at(i)
	intent.target = id


func target_pending() -> bool:
	if intent.has("target"):
		return intent.target != "clear"
	if in_flight and (sent_action.begins_with("engage:") or _sent_target not in ["", "clear"]):
		return true
	return orders.any(func(action: String): return action.begins_with("engage:"))


func _pending_target() -> String:
	return intent.get("target", _sent_target if in_flight else "")


func pending_scout() -> String:
	var target := _pending_target()
	return target.trim_prefix("scout:") if target.begins_with("scout:") else ""


func _take_intent() -> Dictionary:
	var payload := intent.duplicate()
	if _resume_button:
		payload.resume_menu = true
	_sent_target = payload.get("target", "")
	_sent_formation = payload.get("formation", "")
	intent.clear()
	if pending_profile:
		_sending_profile = true
		if payload.has("order"):
			intent.order = payload.order
		payload.order = pending_profile
	if intent.is_empty() and not _party_queue.is_empty():
		intent.merge(_party_queue.pop_front())
	if not orders.is_empty() and orders.front() != AWAIT_TARGET:
		payload.action = orders.pop_front()
	return payload


func _send(direction: Vector2) -> void:
	var payload := _take_intent()
	if fitting:
		payload.fitting = fitting
	if read_story:
		payload.read_story = read_story
	if roadmap:
		payload.roadmap = roadmap
	sent_action = payload.get("action", "")
	sending_mount = sent_action.begins_with("mount:")
	_resuming = payload.get("resume_menu", false) or payload.get("resume_drill", false)
	payload.init = not initialized
	if initialized and survey_revision:
		payload.survey_rev = survey_revision
	_sent_axis = direction
	payload.dx = direction.x
	payload.dz = direction.y
	in_flight = true
	delay = POLL_INTERVAL if orders.is_empty() else 0.0
	if (OS.has_feature("macos") or OS.has_feature("web")) and not direction.is_zero_approx():
		delay = minf(delay, .064)
	var version := _section_version
	if initialized and not _tags.is_empty():
		version += "/" + "/".join(_tags)
	if _browser_step:
		var browser = JavaScriptBridge.get_interface("window")
		browser.kithlandsStep(endpoint, JSON.stringify(payload), version, timeout * 1000., _browser_step)
		return
	var request_headers := headers.duplicate()
	request_headers.append("X-Field-Sections: " + version)
	var err := request(endpoint, request_headers, HTTPClient.METHOD_POST, JSON.stringify(payload))
	if err != OK:
		retry(error_string(err))


func _receive_step(args: Array) -> void:
	var code := int(args[0])
	_decode.call_deferred(RESULT_SUCCESS if code else RESULT_CONNECTION_ERROR, code, args[1])


func receive(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	_decode(result, code, body.get_string_from_utf8())


func _decode(result: int, code: int, body: String) -> void:
	in_flight = false
	if result != RESULT_SUCCESS or code != 200:
		retry("transport %d, HTTP %d" % [result, code])
		return
	var data = JSON.parse_string(body)
	if not data is Dictionary or (not data.get("creating", false) and not data.get("party", [])):
		retry("invalid party frame")
		return
	if not _complete(data):
		retry("invalid section cache")
		return
	if _sent_target and not intent.has("target"):
		var waiting := orders.find(AWAIT_TARGET)
		if waiting >= 0:
			var id: String = data.get("target", "")
			if id and data.get("enemies") and data.enemies.any(func(foe): return foe.id == id and foe.hp > 0):
				orders[waiting] = "engage:" + id
			else:
				orders.remove_at(waiting)
	if _sending_profile:
		pending_profile = {}
		_sending_profile = false
	if _first_frame:
		_first_frame = false
		if data.get("combat", false) and not data.get("creating", false) and not data.get("drill_attempt", 0):
			_hold_battle()
	initialized = true
	_resuming = false
	if sent_action:
		var action := sent_action
		sent_action = ""
		action_reply.emit(action, data)
	snapshot.emit(data)


# A snapshot can still be waiting on a verified landscape or company pack.
# Only the view that accepted it can hand off the browser loading screen.
func reveal() -> void:
	if OS.has_feature("web") and not arrived:
		arrived = true
		await RenderingServer.frame_post_draw
		var browser = JavaScriptBridge.get_interface("window")
		if browser.kithlandsReady:
			browser.kithlandsReady()


# Freeze the decoded tree once so the next snapshot can borrow it directly.
func _freeze(value: Variant) -> void:
	if value == null:
		return
	for child in value.values() if value is Dictionary else value:
		if child is Array or child is Dictionary:
			_freeze(child)
	value.make_read_only()


func _complete(data: Dictionary) -> bool:
	var tags = data.get("section_tags")
	var combat_roster: bool = tags is Array and tags.size() == SECTIONS.size() and data.get("combat", false)
	if data.has("enemy_slots") != (combat_roster and data.has("enemies")):
		return false
	if data.has("enemy_updates") != (combat_roster and not data.has("enemies")):
		return false
	if tags == null:
		if data.has("enemy_positions"):
			return false
		if data.get("party"):
			_section_version = "3"
		_tags.clear()
		_tables.clear()
		return true
	if not tags is Array or tags.size() not in [3, 4, 7, SECTIONS.size()]:
		return false
	if combat_roster and _section_version != "5":
		return false
	if data.has("enemy_positions") and (tags.size() != SECTIONS.size() or data.has("enemies")):
		return false
	if data.has("enemy_positions") and combat_roster != _tables.has("enemy_slots"):
		return false
	if not combat_roster:
		_tables.erase("enemy_slots")
	for i in range(tags.size(), SECTIONS.size()):
		_tables.erase(SECTIONS[i])
	for i in tags.size():
		var key: String = SECTIONS[i]
		var tag = tags[i]
		if not tag is String or tag.length() != 32 or not tag.is_valid_hex_number():
			return false
		var immutable := key != "inventory" and key != "enemies"
		if data.has(key):
			if data[key] != null and not data[key] is Array:
				return false
			if key == "enemies" and not _valid_roster(data):
				return false
			if immutable or data[key] == null:
				_freeze(data[key])
				_tables[key] = data[key]
			else:
				_tables[key] = data[key].duplicate(true)
				if key == "enemies":
					for enemy in _tables[key]:
						enemy.make_read_only()
		elif i < _tags.size() and _tags[i] == tag and _tables.has(key):
			var cached = _tables[key]
			data[key] = cached if immutable or cached == null else cached.duplicate(key != "enemies")
			if key == "enemies" and not _restore_patrol(data):
				return false
		else:
			return false
	_tags = PackedStringArray(tags)
	data.erase("section_tags")
	return true


func _valid_roster(data: Dictionary) -> bool:
	if not data.enemies is Array or data.enemies.is_empty():
		return false
	for enemy in data.enemies:
		if not enemy is Dictionary or not enemy.has_all(["id", "x", "z"]):
			return false
	if not data.has("enemy_slots"):
		return true
	var slots = data.enemy_slots
	if not slots is Array:
		return false
	var previous := -1
	for slot in slots:
		if not slot is float or not is_finite(slot) or slot <= previous or slot >= data.enemies.size() or slot != int(slot):
			return false
		previous = int(slot)
	_tables.enemy_slots = PackedInt32Array(slots)
	data.erase("enemy_slots")
	return true


func _restore_patrol(data: Dictionary) -> bool:
	var positions = data.get("enemy_positions")
	if not positions is Array or not data.enemies is Array or positions.size() != 2 * data.enemies.size():
		return false
	for i in data.enemies.size():
		var x = positions[2 * i]
		var z = positions[2 * i + 1]
		if not x is float or not z is float or not is_finite(x) or not is_finite(z):
			return false
		var original: Dictionary = data.enemies[i]
		if original.x != x or original.z != z:
			var moved := original.duplicate()
			moved.x = x
			moved.z = z
			data.enemies[i] = moved
	if data.has("enemy_updates"):
		var rows = data.enemy_updates
		if not rows is Array or not _tables.has("enemy_slots") or rows.size() != _tables.enemy_slots.size():
			return false
		for i in rows.size():
			var slot: int = _tables.enemy_slots[i]
			var enemy = data.enemies[slot]
			var row = rows[i]
			if not row is Dictionary or not row.has_all(["hp", "status", "respawn"]):
				return false
			if row.get("id") != enemy.id or row.get("x") != enemy.x or row.get("z") != enemy.z:
				return false
			data.enemies[slot] = row
		data.erase("enemy_updates")
	data.erase("enemy_positions")
	return true


func retry(reason := "") -> void:
	_failures += 1
	if reason and (initialized or not arrived):
		push_warning("Expedition connection reset • " + reason)
	_tags.clear()
	_tables.clear()
	in_flight = false
	initialized = false
	sent_action = ""
	orders.clear()
	_party_queue.clear()
	pending_profile = {}
	_sending_profile = false
	intent.clear()
	delay = 1.25
	disconnected.emit()


# Only the newest pending destination should reach the server. Taking an
# item from an open pile is independent of moving to another one.
static func _is_navigation(id: String) -> bool:
	return id.begins_with("use:") or id.begins_with("engage:") or id.begins_with("approach-loot:")


func orders_full() -> bool:
	return orders.size() >= 3


func enqueue(id: String) -> void:
	if id.begins_with("engage:"):
		var pending := _pending_target()
		if pending == "clear":
			return
		if pending == "next" or pending.begins_with("attacker:"):
			id = AWAIT_TARGET
		elif pending:
			id = "engage:" + pending.trim_prefix("scout:")
	if _is_navigation(id):
		cancel_navigation()
		intent.erase("go")
	if not orders_full():
		orders.append(id)
	delay = 0


func talk_to_resident(place: String) -> void:
	cancel_navigation()
	intent.erase("go")
	intent.talk_place = place
	delay = 0.


func inspect_loot(id: String) -> void:
	cancel_navigation()
	intent.erase("go")
	intent.inspect_loot = id
	delay = 0.


func stop_loot(id: String) -> void:
	orders.erase("approach-loot:" + id)
	intent.stop_loot = id
	delay = 0.


func cancel_navigation() -> void:
	intent.erase("inspect_loot")
	intent.erase("talk_place")
	for i in range(orders.size() - 1, -1, -1):
		if _is_navigation(orders[i]):
			orders.remove_at(i)


func navigate(pos: Vector2) -> void:
	cancel_navigation()
	intent.merge({"go": true, "x": pos.x, "z": pos.y}, true)
	delay = 0.0
