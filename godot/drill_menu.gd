extends Control
## Temporary encounters share the adventure shortcut, but never expose a
## persistent save or a copy destination. Report the last server snapshot.
const Folio := preload("res://folio.gd")
var heading := Label.new()
var timing := Label.new()
var previous := Label.new()
var last_input := ""
var exposure := Label.new()
var _seen_foe := ""
var _seen_cast := ""
var _seen_left := 0.
var _visible_since := -1
var _shown_ms := 0
var _unfocused := false
var _window_inactive := false
var _page_hidden := false
var _visibility_callback
var _suspended := false
var _last_ms := -1
var _prior_ms := -1
var _link: Node
var _pending := ""
var _ahead := 0
var _owner := ""
var _target := ""
var _warning := ""
var _reading := ""
var _message := ""
var distance := Label.new()
var reach := Label.new()
var names: Array[Label] = []
var bars: Array[ProgressBar] = []
var health: Array[Label] = []
var resume := Button.new()
var retry := Button.new()
var options := Button.new()


func _label(label: Label, y: float, pt: int, text: String, color: String) -> void:
	add_child(label)
	label.position.y = y
	label.size.x = size.x
	label.text = text
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", pt)
	label.add_theme_color_override("font_color", Color(color))


func setup(shelf: Node) -> void:
	_link = shelf.game.link
	get_window().focus_exited.connect(_window_focus.bind(false))
	get_window().focus_entered.connect(_window_focus.bind(true))
	if OS.has_feature("web"):
		_visibility_callback = JavaScriptBridge.create_callback(_page_visibility)
		JavaScriptBridge.get_interface("document").addEventListener("visibilitychange", _visibility_callback)
		_page_visibility([])
	RenderingServer.frame_post_draw.connect(_presented.bind(shelf.game))
	_link.action_reply.connect(_reply)
	_link.disconnected.connect(_lost_reply)
	size = Vector2(468, 398)
	Folio.decorate(self)
	_label(Label.new(), 24, 15, "C O M B A T   P R A C T I C E", "efd095")
	_label(heading, 48, 32, "", "fff1d6")
	Folio.heading(heading)
	for i in 3:
		var y := 92 + 30 * i
		var hero := Label.new()
		_label(hero, y, 17, "", "fff1d6")
		hero.position.x = 32
		hero.size.x = 130
		hero.clip_text = true
		hero.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		hero.horizontal_alignment = HORIZONTAL_ALIGNMENT_LEFT
		names.append(hero)
		var bar := ProgressBar.new()
		bar.show_percentage = false
		bar.position = Vector2(171, y + 7)
		for style in ["background", "fill"]:
			var box := StyleBoxFlat.new()
			box.bg_color = Color("253849") if style == "background" else Color("63c5ac")
			box.set_corner_radius_all(4)
			bar.add_theme_stylebox_override(style, box)
		add_child(bar)
		bar.size = Vector2(158, 11)
		bars.append(bar)
		var value := Label.new()
		_label(value, y, 16, "", "b5eadc")
		value.position.x = 332
		value.size.x = 104
		value.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		health.append(value)
	_label(distance, 122, 18, "", "b5eadc")
	_label(reach, 152, 16, "", "fff1d6")
	_label(timing, 183, 16, "Use a highlighted counter during a warning.", "e2d4b9")
	_label(previous, 233, 16, "Retry restores the party and encounter.", "c1d0da")
	if get_tree().has_meta("previous_drill_input"):
		var prior: String = get_tree().get_meta("previous_drill_input")
		get_tree().remove_meta("previous_drill_input")
		previous.text = "Previous   ·   " + prior if prior else "No counter input last attempt"
	for row in [timing, previous]:
		row.add_theme_constant_override("line_spacing", -2)
		row.clip_text = true
		row.position.x = 20
		row.size.x -= 40
		row.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	_label(exposure, 278, 15, "Practice leaves saved adventures untouched.", "e2d4b9")
	if get_tree().has_meta("previous_warning_ms"):
		_prior_ms = get_tree().get_meta("previous_warning_ms")
		get_tree().remove_meta("previous_warning_ms")
	var controls := [resume, options, retry]
	for i in 3:
		var button: Button = controls[i]
		shelf._button(button, ["Resume", "Settings", "Retry fight"][i], self)
		button.position = Vector2(24 + 144 * i, 312)
		button.size = Vector2(132, 56)
		button.focus_mode = Control.FOCUS_ALL
	resume.pressed.connect(shelf._close)
	options.pressed.connect(shelf._settings)
	retry.pressed.connect(_restart)
	get_viewport().size_changed.connect(_layout)
	_layout()


func _layout() -> void:
	var screen := get_viewport_rect().size
	scale = Vector2.ONE * minf(2.35 if screen.y > screen.x else 1., minf(screen.x / 494., screen.y / 414.))
	position = (screen - size * scale) * .5


func _exit_tree() -> void:
	if _visibility_callback != null:
		JavaScriptBridge.get_interface("document").removeEventListener("visibilitychange", _visibility_callback)
		_visibility_callback = null


func _window_focus(active: bool) -> void:
	_window_inactive = not active
	if _window_inactive:
		_stop_exposure(Time.get_ticks_msec())


func _page_visibility(_args: Array) -> void:
	_page_hidden = JavaScriptBridge.get_interface("document").hidden
	if _page_hidden:
		_stop_exposure(Time.get_ticks_msec())


func _notification(what: int) -> void:
	match what:
		NOTIFICATION_APPLICATION_FOCUS_OUT, NOTIFICATION_APPLICATION_FOCUS_IN:
			_unfocused = what == NOTIFICATION_APPLICATION_FOCUS_OUT
		NOTIFICATION_APPLICATION_PAUSED, NOTIFICATION_APPLICATION_RESUMED:
			_suspended = what == NOTIFICATION_APPLICATION_PAUSED
		_:
			return
	if _unfocused or _suspended:
		_stop_exposure(Time.get_ticks_msec())


func _stop_exposure(now: int) -> void:
	if _visible_since >= 0:
		_shown_ms += now - _visible_since
		_visible_since = -1


func _presented(game: Node) -> void:
	var hud = game.hud
	var visible_now: bool = (
		not _link.menu_open and not game.curtain.visible and not hud.bag_open
		and hud.sheet.is_visible_in_tree() and hud.target.is_visible_in_tree()
		and hud.foe.get("remaining", 0.) > hud.age
	)
	_observe(hud.foe, visible_now, Time.get_ticks_msec())


func _observe(foe: Dictionary, shown: bool, now: int) -> void:
	var target: String = foe.get("id", "")
	var cast: String = foe.get("cast", "")
	var left: float = foe.get("remaining", 0.)
	if target != _seen_foe or cast != _seen_cast or left > _seen_left:
		_visible_since = -1
		_shown_ms = 0
		_seen_foe = target
		_seen_cast = cast
	_seen_left = left
	if shown and cast and not (_unfocused or _suspended or _window_inactive or _page_hidden):
		if _visible_since < 0:
			_visible_since = now
	else:
		_stop_exposure(now)


func _measure(foe: Dictionary, now: int) -> void:
	_last_ms = -1
	exposure.text = "No matching warning on screen"
	if (
		_visible_since < 0 or foe.get("id", "") != _seen_foe
		or foe.get("cast", "") != _seen_cast or foe.get("remaining", 0.) > _seen_left
	):
		return
	_last_ms = _shown_ms + now - _visible_since
	exposure.text = "Warning before input   ·   %.2f s" % (_last_ms * .001)
	if _prior_ms >= 0:
		exposure.text += "   ·   Previous %.2f s" % (_prior_ms * .001)


func record_input(id: String, hud: Node) -> void:
	for skill in hud.skills:
		if skill.id != id:
			continue
		var defensive: bool = id in ["guard", "interrupt"] and hud.info.get("combat", false) and not hud.foe.is_empty()
		if not skill.get("counter", false) and not defensive:
			continue
		if _pending == id and _target == hud.foe.get("id", ""):
			return
		var remaining := maxf(0., float(hud.foe.get("remaining", 0.)) - float(hud.age))
		var clock := preload("res://field_action_bar.gd").countdown(remaining)
		var duration := float(hud.foe.get("duration", 0.))
		_warning = hud.foe.get("cast", "") if float(hud.foe.get("remaining", 0.)) > 0. else ""
		_reading = "%s   ·   %s s left" % [skill.name, clock] if _warning else skill.name
		if duration > 0. and _warning:
			var elapsed := floorf(maxf(0., duration - remaining) * 10. + .00001) / 10.
			_reading = "%s   ·   %.1f s in   ·   %s s left" % [skill.name, elapsed, clock]
		_owner = str(int(skill.owner))
		_target = hud.foe.get("id", "")
		_message = hud.info.get("message", "")
		_ahead = _link.orders.count(id) + int(_link.sent_action == id)
		_measure(hud.foe, Time.get_ticks_msec())
		if not _warning:
			_warning = "No warning"
		_pending = id
		if _link.orders_full():
			_result("Queue full")
		else:
			last_input = _warning + "\n" + _reading
			timing.text = "Latest   ·   " + _warning + "   ·   Pending\n" + _reading
			timing.add_theme_color_override("font_color", Color("efd095"))
		return


func _result(outcome: String, confirmed := false) -> void:
	_pending = ""
	last_input = _warning + "   ·   " + outcome + "\n" + _reading
	timing.text = "Latest   ·   " + last_input
	timing.add_theme_color_override("font_color", Color("89ead5" if confirmed else "ffbf8a"))


func _lost_reply() -> void:
	if _pending:
		_result("Connection lost")


func _reply(id: String, frame: Dictionary) -> void:
	if id != _pending or not _pending:
		return
	if _ahead:
		_ahead -= 1
		return
	var reply: Dictionary = frame.get("drill_counter", {})
	if not reply.is_empty():
		if reply.target != _target:
			_result("Target changed")
		elif reply.result == "unavailable":
			_result("Unavailable")
		elif reply.cast and reply.cast != _warning:
			_result("Cast changed")
		elif not reply.cast and _warning != "No warning":
			_result("Cast ended")
		else:
			match reply.result:
				"late": _result("Too late")
				"early": _result("Too early")
				"stopped": _result("Interrupted", true)
				"covered": _result("Guard in time", true)
				"hit": _result("Hit only")
				"shield": _result("Shield raised")
				_: _result("Unconfirmed")
		return
	for event in frame.events if frame.get("events") else []:
		if event.kind != id or event.actor != _owner:
			continue
		if id == "interrupt":
			if event.target != _target:
				continue
			if event.get("stopped_cast", "") == _warning:
				_result("Interrupted", true)
			else:
				_result("Hit only")
		elif id == "guard":
			_result("Shield raised", true)
		else:
			_result("Activated", true)
		return
	var late: bool = frame.get("message", "") == "Too late to counter." and _message != "Too late to counter."
	_result("Too late" if late else "Unconfirmed")


func refresh(frame: Dictionary) -> void:
	heading.text = "Attempt %d" % frame.drill_attempt
	var focus: Dictionary = frame.get("focus", {})
	var solo: bool = frame.party.size() == 1 and not focus.is_empty()
	distance.visible = solo
	reach.visible = solo
	if solo:
		var sight := "Clear sight" if focus.clear else "View blocked"
		distance.text = "%.1f m apart  ·  %s" % [focus.distance, sight]
		var shot := float(focus.get("shot_reach", 0))
		var enemy := "%.1f m" % shot if shot > 0 else "Melee"
		reach.text = "Your reach  %.1f m     ·     Enemy reach  %s" % [focus.reach, enemy]
	for i in 3:
		var present: bool = i < frame.party.size()
		for part in [names[i], bars[i], health[i]]:
			part.visible = present
		if present:
			var hero: Dictionary = frame.party[i]
			names[i].text = hero.name
			bars[i].max_value = hero.max_hp
			bars[i].value = hero.hp
			health[i].text = "%d / %d" % [hero.hp, hero.max_hp]


func _restart() -> void:
	retry.disabled = true
	get_tree().set_meta("previous_drill_input", last_input)
	get_tree().set_meta("previous_warning_ms", _last_ms)
	get_tree().set_meta("retry_drill", true)
	get_tree().reload_current_scene()
