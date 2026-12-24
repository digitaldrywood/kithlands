extends CanvasLayer
## The book is a view onto the same clock and field notes as the simulation.
signal ordered(command: String)
const INK := Color("101c28")
const BRASS := Color("e4be79")
const MIST := Color("adcad2")
const IVORY := Color("fff3cc")
const SIZE := Vector2(630, 518)
var veil := ColorRect.new()
var paper := Control.new()
var sky: Dictionary
var book: Dictionary
var waits: Array[Button] = []
var light := Button.new()
var record := Button.new()
var note := Label.new()
var archive := ""
var page := Button.new()
var company := Button.new()
var choice_a := Button.new()
var choice_b := Button.new()
var talking := false
var craft := preload("res://guest_craft.gd").new()
var exchange := Button.new()
var pressed_craft := ""
var duty := Button.new()
var teaching := false
var gathering := ""
var dialogue := preload("res://quest_sheet.gd").new()
var speaker := preload("res://speaker_portrait.gd").new()
var direct := ""
var right_side := false
var touch := false
var last_page := []
var pending_until := 0


func _ready() -> void:
	layer = 27
	hide()
	add_child(veil)
	veil.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	veil.color = Color("03080e95")
	veil.add_child(paper)
	paper.size = SIZE
	paper.draw.connect(_draw_page)
	get_viewport().size_changed.connect(_fit)
	_fit()
	var close := Button.new()
	_button(close, "Close", 516, 18, 90)
	close.pressed.connect(hide)
	_button(duty, "Guild rounds", 240, 18, 142)
	duty.pressed.connect(_rounds)
	_button(exchange, "Exchange", 391, 18, 116)
	exchange.pressed.connect(_exchange)
	for i in 4:
		var b := Button.new()
		waits.append(b)
		_button(b, "", 24 + 147 * i, 207, 140)
		b.pressed.connect(_wait_to.bind(i))
	_button(light, "", 360, 448, 246)
	light.pressed.connect(_light)
	_button(record, "", 444, 331, 162)
	record.pressed.connect(_observe)
	_button(page, "", 444, 380, 162)
	page.pressed.connect(_next_note)
	note.position = Vector2(24, 346)
	note.size = Vector2(406, 78)
	note.add_theme_color_override("font_color", MIST)
	note.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	paper.add_child(note)
	_button(company, "", 24, 448, 310)
	company.pressed.connect(_switch_page)
	_button(choice_a, "", 24, 380, 196)
	_button(choice_b, "", 230, 380, 194)
	choice_a.button_down.connect(func(): pressed_craft = craft.command)
	choice_a.pressed.connect(_answer.bind(1))
	choice_b.pressed.connect(_answer.bind(2))
	veil.add_child(speaker)
	veil.add_child(dialogue)
	dialogue.dismissed.connect(hide)
	dialogue.submitted.connect(_visit_almanac)
	dialogue.lead_selected.connect(_respond)
	visibility_changed.connect(_end_conversation)


func converse(hit: Dictionary, x: float, tapped: bool, still: bool) -> void:
	if sky.is_empty():
		return
	direct = hit.page
	touch = tapped
	right_side = x < get_viewport().get_visible_rect().size.x * .5
	paper.hide()
	veil.color = Color("03080e28")
	speaker.present(hit.resident, still)
	open(direct)


func _end_conversation() -> void:
	if visible or not direct:
		return
	direct = ""
	last_page.clear()
	pending_until = 0
	dialogue.face.texture = null
	dialogue.hide()
	speaker.clear()
	paper.show()
	veil.color = Color("03080e95")


func _respond(index: int) -> void:
	if not direct or index >= dialogue.lead_buttons.size() or Time.get_ticks_msec() < pending_until:
		return
	speaker.acknowledge()
	pressed_craft = craft.command
	pending_until = Time.get_ticks_msec() + 900
	_answer(index + 1)


func _visit_almanac() -> void:
	if not direct or not dialogue.accept.visible:
		return
	hide()
	open("circle")
	_fit()


func _exchange_hint(id: String) -> String:
	var towns: Dictionary = book.get("traditions", {}).get("towns", {})
	for destination in towns:
		var work: Dictionary = towns[destination]
		if work.source == id:
			return "Exchange at %s   ·   %s" % [book.places[destination].name, book.watches[int(work.watch)].name]
	return ""


func _conversation() -> void:
	var local: Dictionary = book.circles[gathering]
	var place: String = book.places[gathering].name
	var names := " & ".join(local.hosts)
	var title: String = local.title
	var detail := ""
	var replies: Array[String] = []
	var rest := false
	if teaching:
		var guide: Dictionary = sky.instructor
		names = guide.name
		title = guide.trade + "   ·   " + guide.stop
		detail = _lesson_hint(guide)
	elif craft.town:
		title = book.traditions.towns[gathering].title
		detail = craft.timing
	else:
		var mark := int(sky.get("mementos", {}).get(gathering, 0))
		if mark < 0:
			detail = "%s   ·   %d gold received" % [local.choices[-mark - 1].token, book.reward]
			var exchange_hint := _exchange_hint(gathering)
			if exchange_hint:
				detail += "\n" + exchange_hint
		elif mark == 0 and choice_a.visible:
			var watch: Dictionary = book.watches[int(local.end)]
			detail = "Return at %s (%02d:00) for %d gold." % [watch.name, watch.hour, book.reward]
		elif not choice_a.visible:
			detail = "Local time   ·   " + _time(sky.minute)
			rest = mark > 0 and sky.get("shelter", false) and sky.watch != local.end
	for button in [choice_a, choice_b]:
		if button.visible:
			replies.append(button.text)
	var content := [names, place, title, note.text, detail, replies, rest]
	if content == last_page:
		return
	last_page = content
	pending_until = 0
	speaker.say(note.text)
	dialogue.conversation(names, place, speaker.texture, title, note.text, detail, replies, rest)
	_fit()


func _lesson_hint(guide: Dictionary) -> String:
	if guide.result > 0:
		var prize: String = guide.trade + " practice" if guide.result == 1 else guide.prize
		return prize + " earned. Rest for another watch."
	if not guide.can:
		if not guide.active:
			return "Meet the guide or return to the arrival square when safe."
		if guide.distance <= 2 and not guide.arrived:
			return "Wait here for " + guide.name + " to arrive."
		return preload("res://quest_route.gd").bearing(Vector2(guide.dx, guide.dz)) + "   ·   Meet the guide and reopen Guild rounds."
	return "" if guide.active else guide.trade + " practice or " + guide.prize


func _exchange() -> void:
	teaching = false
	talking = false
	archive = sky.place
	craft.town = sky.place if not craft.town else ""
	_update()


func _rounds() -> void:
	craft.town = ""
	teaching = not teaching
	talking = false
	_update()


func _lesson() -> void:
	var guide: Dictionary = sky.instructor
	page.hide()
	record.hide()
	note.position.y = 308.
	note.size = Vector2(582, 66)
	note.text = guide.tip
	choice_a.visible = guide.can
	choice_b.visible = guide.can and guide.active
	choice_a.text = ("+%d %s XP" % [guide.training, guide.trade] if guide.active else "Join round")
	choice_b.text = "Take " + guide.prize
	paper.queue_redraw()


func _switch_page() -> void:
	craft.town = ""
	teaching = false
	talking = not talking
	archive = sky.place
	gathering = sky.place
	_update()


func _answer(index: int) -> void:
	if craft.town:
		if index == 1 and craft.command and pressed_craft == craft.command:
			ordered.emit("sky:" + craft.command)
			pressed_craft = ""
		return
	if teaching:
		var guide: Dictionary = sky.instructor
		if not guide.can:
			return
		var verb := "train" if index == 1 else "supply"
		if not guide.active:
			verb = "join"
		ordered.emit("sky:round:%s:%d:%s" % [sky.place, guide.watch, verb])
		hide()
		return
	var mark := int(sky.get("mementos", {}).get(gathering, 0))
	ordered.emit("sky:circle:" + gathering + ":" + ("return" if mark > 0 else str(index)))


func _neighbors() -> void:
	var data: Dictionary = book.circles[gathering]
	var tokens: Dictionary = sky.get("mementos", {})
	var mark := int(tokens.get(gathering, 0))
	var here: bool = sky.get("gather", false) and gathering == sky.place
	var due: bool = sky.watch == (data.begin if mark == 0 else data.end)
	var ready: bool = here and due and mark >= 0
	var watch: Dictionary = book.watches[int(data.begin if mark == 0 else data.end)]
	var place: Dictionary = book.places[gathering]
	var meeting := "%s · %s" % [place.name, place.get("meeting", "camp")]
	var when := "%s (%02d:00)" % [watch.name, watch.hour]
	record.hide()
	page.visible = true
	page.position.y = 380.
	page.disabled = tokens.size() <= int(tokens.has(sky.place))
	page.text = "Other stories   ›" if gathering == sky.place else "Next story   ›"
	choice_b.visible = ready and mark == 0
	choice_a.visible = ready
	choice_a.text = data.choices[0].label if mark == 0 else "Receive   +%dg" % book.reward
	choice_b.text = data.choices[1].label
	note.position.y = 308.
	note.size = Vector2(582, 66)
	if mark < 0:
		note.text = data.choices[-mark - 1].reply
	elif not here:
		var promise := "You chose “%s”. " % data.choices[mark - 1].label if mark > 0 else ""
		note.text = promise + "%s\nMeet at %s when safe." % [meeting, when]
	elif mark > 0:
		note.text = (
			data.choices[mark - 1].reply
			if due
			else (
				"You chose “%s”. Return at %s.\n%s"
				% [data.choices[mark - 1].label, when, meeting]
			)
		)
	else:
		note.text = (
			data.ask
			if due
			else "%s and %s have a question for you at %s." % [data.hosts[0], data.hosts[1], when]
		)
	paper.queue_redraw()


func _fit() -> void:
	var screen := get_viewport().get_visible_rect().size
	if direct and dialogue.visible:
		dialogue.layout(screen, touch)
		if right_side and screen.x >= screen.y:
			dialogue.position.x = screen.x - dialogue.position.x - dialogue.size.x * dialogue.scale.x
		return
	var limit := 1.85 if screen.y > screen.x * 1.18 else 1.
	paper.scale = (
		Vector2.ONE * minf(limit, minf((screen.x - 16) / SIZE.x, (screen.y - 16) / SIZE.y))
	)
	paper.position = ((screen - SIZE * paper.scale) * .5).round()


func _button(b: Button, label: String, x: int, y: int, width: int) -> void:
	paper.add_child(b)
	b.text = label
	b.position = Vector2(x, y)
	b.size = Vector2(width, 42)
	b.add_theme_color_override("font_color", IVORY)
	b.add_theme_color_override("font_disabled_color", Color("8398a5"))
	for state in ["normal", "pressed", "hover", "disabled", "focus"]:
		var style := StyleBoxFlat.new()
		style.bg_color = (
			Color("273746")
			if state == "normal"
			else Color("192634") if state == "disabled" else Color("405260")
		)
		style.border_color = BRASS if state in ["hover", "pressed", "focus"] else Color("556672")
		style.set_border_width_all(1)
		style.set_corner_radius_all(4)
		if state == "focus":
			style.draw_center = false
		b.add_theme_stylebox_override(state, style)


func _input(event: InputEvent) -> void:
	if (visible and direct and event is InputEventKey and event.pressed
			and not event.is_command_or_control_pressed() and event.keycode in [KEY_1, KEY_2]):
		if not event.echo:
			_respond(event.keycode - KEY_1)
		get_viewport().set_input_as_handled()
		return
	if (
		visible
		and event is InputEventKey
		and event.pressed
		and event.keycode in [KEY_ESCAPE, KEY_L]
	):
		hide()
		get_viewport().set_input_as_handled()


func _wait_to(i: int) -> void:
	ordered.emit("sky:" + str(book.watches[i].name).to_lower())
	hide()


func _light() -> void:
	var modes := ["auto", "sun", "rain", "moon"]
	var next: int = (modes.find(sky.look) + 1) % 4
	if not sky.look:
		next = 1
	ordered.emit("sky:look:" + modes[next])
	hide()


func _observe() -> void:
	ordered.emit("sky:observe:" + archive)


func _next_note() -> void:
	if craft.town:
		craft.next(self)
		_update()
		return
	if talking:
		var visited: Array = sky.get("mementos", {}).keys()
		visited.erase(sky.place)
		visited.push_front(sky.place)
		gathering = visited[(visited.find(gathering) + 1) % visited.size()]
		_update()
		return
	var seen: Array = sky.seen.duplicate() if sky.seen else []
	seen.erase(sky.place)
	seen.push_front(sky.place)
	archive = seen[(seen.find(archive) + 1) % seen.size()]
	_update()


func open(section := "") -> void:
	if sky.is_empty():
		return
	archive = sky.place
	gathering = sky.place
	teaching = sky.get("instructor", {}).get("active", false)
	var mark := int(sky.get("mementos", {}).get(sky.place, 0))
	var circle: Dictionary = book.circles[sky.place]
	var due: bool = mark >= 0 and sky.watch == (circle.begin if mark == 0 else circle.end)
	craft.town = (
		sky.place if not teaching and not due and sky.get("work", {}).get("command", "") else ""
	)
	talking = not teaching and not craft.town and sky.get("gather", false) and mark >= 0
	if section:
		teaching = section == "mentor" and sky.has("instructor")
		talking = section == "circle" and sky.get("gather", false)
		craft.town = sky.place if section == "exchange" and sky.get("work", {}).get("command") else ""
	_update()
	show()


func refresh(report: Dictionary, almanac: Dictionary) -> void:
	if report == sky:
		return
	if direct and (sky.place != report.place or (teaching and not report.has("instructor"))):
		hide()
	if sky.get("place", "") != report.place:
		craft.town = ""
		teaching = false
		archive = report.place
		gathering = report.place
	sky = report
	book = almanac
	if visible:
		_update()


func _update() -> void:
	if direct:
		if craft.town:
			craft.refresh(self)
		elif teaching:
			_lesson()
		else:
			_neighbors()
		_conversation()
		return
	for i in 4:
		var w: Dictionary = book.watches[i]
		waits[i].text = "%s  %02d:00" % [w.name, w.hour]
		waits[i].disabled = not sky.shelter or sky.minute == w.hour * 60
	light.text = (
		"Light   ·   "
		+ str(
			{"sun": "Sunlight", "moon": "Moonlight", "rain": "Overcast"}.get(sky.look, "Automatic")
		)
		+ "    ›"
	)
	company.text = (
		"Field notes"
		if talking
		else "Local stories   ·   %d / %d" % [sky.get("mementos", {}).size(), book.circles.size()]
	)
	exchange.visible = book.has("traditions")
	exchange.text = (
		"Field notes"
		if craft.town
		else ("Exchange  •" if sky.get("work", {}).get("command", "") else "Exchange")
	)
	duty.visible = sky.has("instructor")
	duty.text = "Field notes" if teaching else "Guild rounds"
	page.show()
	if craft.town:
		craft.refresh(self)
		return
	if teaching and duty.visible:
		_lesson()
		return
	if talking:
		_neighbors()
		return
	choice_a.hide()
	choice_b.hide()
	record.show()
	note.position.y = 346.
	note.size = Vector2(406, 78)
	var h: Dictionary = book.places[archive]
	var seen: Array = sky.seen if sky.seen else []
	var logged := archive in seen
	record.disabled = logged or not sky.present or archive != sky.place
	record.text = "Recorded" if logged else "Record  +%dg" % book.reward
	page.disabled = seen.size() <= int(sky.place in seen)
	page.text = "Next note   ›" if archive == sky.place else "Next page   ›"
	note.text = h.note if logged else h.hint
	paper.queue_redraw()


func _text(x: int, y: int, value: String, color: Color = MIST, px := 16) -> void:
	paper.draw_string(
		ThemeDB.fallback_font, Vector2(x, y), value, HORIZONTAL_ALIGNMENT_LEFT, -1, px, color
	)


func _time(minute: int) -> String:
	return "%02d:%02d" % [floori(minute / 60.), minute % 60]


func _draw_page() -> void:
	if sky.is_empty():
		return
	var watch: Dictionary = book.watches[int(sky.watch)]
	var top := Color(["414e6b", "20506d", "6d4756", "101b37"][int(sky.watch)])
	var base := Color(["efb084", "86b2bf", "ec9362", "3c5275"][int(sky.watch)])
	paper.draw_rect(Rect2(Vector2.ZERO, SIZE), INK)
	for i in 110:
		paper.draw_rect(Rect2(1, i + 1, 628, 1), top.lerp(base, i / 110.))
	var disk := Vector2(420, 66 - 22 * sin((sky.minute - 300) * PI / 900.))
	paper.draw_circle(disk, 36, Color("ffef9930"), true, -1, true)
	paper.draw_circle(disk, 23, IVORY, true, -1, true)
	if sky.watch == 3:
		paper.draw_circle(disk + Vector2(10, -6), 20, top.lerp(base, .55), true, -1, true)
	for layer_i in 3:
		var ridge := PackedVector2Array([Vector2(1, 111)])
		for i in 158:
			var y := (
				80
				+ layer_i * 11
				+ 9 * sin(.14 * i + layer_i * 3.3)
				+ 5 * cos(.27 * i)
				+ 2 * sin(i * 1.31)
			)
			ridge.append(Vector2(1 + i * 4, minf(y, 110.)))
		ridge.append(Vector2(629, 111))
		paper.draw_colored_polygon(ridge, top.lerp(INK, .35 + layer_i * .32))
	for i in 303:
		paper.draw_rect(Rect2(i + 1, 1, 1, 110), Color(INK, 1. - smoothstep(198., 304., float(i))))
	paper.draw_rect(Rect2(Vector2.ZERO, SIZE), Color("aa8c59"), false, 2)
	for y in [266, 434]:
		paper.draw_line(Vector2(24, y), Vector2(606, y), Color("415260"))
	_text(24, 34, "A L M A N A C     /     DAY %d" % sky.day, BRASS, 14)
	_text(24, 72, _time(sky.minute) + "   " + watch.name, IVORY, 29)
	_text(24, 137, book.places[sky.place].name + "   ·   " + sky.weather, IVORY, 18)
	_text(390, 137, "%s   at %s" % [sky.next, _time(sky.change)], BRASS)
	var hosts: Dictionary = book.circles[sky.place]
	var activity: String = hosts.hours[int(sky.watch)].line
	if sky.place in sky.get("openings", []):
		var today: Dictionary = book.traditions.towns[sky.place]
		if sky.watch == today.watch:
			activity = "%s and %s present “%s”." % [hosts.hosts[0], hosts.hosts[1], today.title]
	_text(24, 162, activity)
	_text(
		24,
		192,
		"Rest until" if sky.shelter else "Rest at camp, a cot or your arrival square when safe.",
		BRASS
	)
	_text(355, 505, "Lighting only changes the view.", MIST, 14)
	if craft.town:
		craft.draw(self)
		return
	if teaching and duty.visible:
		var guide: Dictionary = sky.instructor
		_text(24, 294, guide.name + "   ·   " + guide.stop, IVORY, 19)
		_text(469, 294, "%s    %d / 4" % [book.watches[int(guide.watch)].name, guide.count], BRASS)
		_text(243 if guide.can and not guide.active else 24, 405, _lesson_hint(guide), BRASS)
		return
	if talking:
		var c: Dictionary = book.circles[gathering]
		var mark := int(sky.get("mementos", {}).get(gathering, 0))
		_text(24, 294, c.title, IVORY, 20)
		_text(440, 294, c.hosts[0] + " & " + c.hosts[1], BRASS)
		if mark < 0:
			var a: Dictionary = c.choices[-mark - 1]
			paper.draw_circle(Vector2(37, 399), 10, Color(a.tint), true, -1, true)
			var hint := _exchange_hint(gathering)
			if not hint:
				hint = book.places[gathering].name
			_text(56, 405, a.token + "   ·   " + hint, IVORY, 14)
		elif not choice_a.visible:
			var here: bool = gathering == sky.place and sky.get("gather", false)
			var hint := "Rest until the next meeting." if here else "Travel to the meeting place."
			_text(24, 405, hint + "   ·   %dg reward" % book.reward, MIST, 15)
		return
	_text(
		24,
		292,
		"FIELD NOTES     %d / %d" % [sky.seen.size() if sky.seen else 0, book.places.size()],
		BRASS,
		14
	)
	var h: Dictionary = book.places[archive]
	_text(24, 328, "%s   ·   %s" % [h.animal, book.watches[int(h.watch)].name], IVORY, 21)
	_text(444, 299, h.name, MIST, 14)

	_text(24, 505, "Rest leaves crops and cooldowns alone.", MIST, 15)
