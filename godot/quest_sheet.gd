extends Control

signal batch_selected(id: String)
signal topic_selected(id: String)
signal lead_selected(index: int)
signal inspect_gear(id: String)
signal locate_clue(site: Dictionary)
signal submitted
signal dismissed

const Equipment := preload("res://equipment.gd")
const Journal := preload("res://field_journal.gd")
const HUD := preload("res://field_hud.gd")
const TITLE := preload("res://type/Cinzel.ttf")
const INK := Color("3d2416")
const RUST := Color("803318")
const GOLD := Color("f4cb7d")
const CREAM := Color("fff2ce")
const WIDTH := 460.
const MARGIN := 34.
const BODY := WIDTH - 2 * MARGIN
const FACE := Vector2(64, 56)
const STATES := {"offer": "Quest available", "active": "In progress", "ready": "Ready to turn in", "done": "Quest complete"}

const PAGE_SIZE := 3
const MARKS := {"offer": "!", "active": "•", "ready": "?", "done": "✓"}

var batch_buttons: Array[Button] = []
var lead_buttons: Array[Button] = []
var reward_buttons: Array[Button] = []
var inspect_button: Button
var offer_label := ""
var picking := false
var reward_index := -1
var awaiting_reply := false
var clue: Dictionary = {}
var column_heading: Label
var column_top := 0.
var column_start := 0.
var progress_label: Label
var stacked_height := 0.
var _text_scale := Vector2.ZERO
var split := false
var hero_level := 1
var topic_pitch := 48
var topics: Array = []
var selected := ""
var follow_up := ""
var page := 0
var rows: Array[Button] = []
var stars: Array[Polygon2D] = []
var previous := Button.new()
var next := Button.new()
var counter := Label.new()
var selected_style := _style(RUST, Color("562111"), 7)
var other_style := _style(Color("503425"), Color("986539"), 7)
var accept := Button.new()
var back := Button.new()
var close := Button.new()
var face := TextureRect.new()
var item := TextureRect.new()
var writing := Control.new()
var grain := NoiseTexture2D.new()
var rules: Array[float] = []
var checks: Array[Vector2] = []
var prize_y := 0.
var height := 0.


static func _reward_icon(reward: Dictionary) -> Texture2D:
	var icon: String = reward.get("icon", "")
	if reward.get("slot") in Equipment.SLOT_ART:
		return HUD.RELICS.gear_icon(reward, Equipment.emblem(reward.slot))
	return HUD.RELICS.supply_icon(reward.get("id", ""), HUD.ART.get(icon, HUD.ICONS.get(icon, HUD.ART.armor)))


func _style(fill: Color, edge: Color, radius: int) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	box.bg_color = fill
	box.border_color = edge
	box.set_border_width_all(2)
	box.set_corner_radius_all(radius)
	return box


func _button(b: Button, call: Callable, fill: Color, parent: Control = self) -> void:
	parent.add_child(b)
	b.pressed.connect(call)
	b.focus_mode = Control.FOCUS_NONE
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_stylebox_override("normal", _style(fill, Color("bc894b"), 8))
	b.add_theme_stylebox_override("hover", _style(fill.lightened(.12), GOLD, 8))
	b.add_theme_stylebox_override("pressed", _style(fill.darkened(.25), GOLD, 8))
	b.add_theme_stylebox_override("disabled", _style(INK, Color("8a6340"), 8))
	b.add_theme_color_override("font_color", CREAM)
	b.add_theme_color_override("font_hover_color", Color.WHITE)
	b.add_theme_font_size_override("font_size", 18)


func _ready() -> void:
	oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	hide()
	var noise := FastNoiseLite.new()
	noise.frequency = .046
	noise.fractal_octaves = 5
	grain.width = 256
	grain.height = 384
	grain.noise = noise
	grain.changed.connect(queue_redraw)
	var mask := Panel.new()
	add_child(mask)
	mask.position = FACE - Vector2.ONE * 40
	mask.size = Vector2.ONE * 80
	mask.add_theme_stylebox_override("panel", _style(Color("425251"), INK, 40))
	mask.clip_children = CanvasItem.CLIP_CHILDREN_AND_DRAW
	mask.add_child(face)
	face.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	face.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	face.size = mask.size
	add_child(item)
	item.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	item.size = Vector2.ONE * 52
	add_child(writing)
	writing.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_button(accept, submitted.emit, RUST)
	_button(back, leave_or_locate, Color("493025"))
	_button(close, dismissed.emit, RUST)
	close.text = "×"
	close.tooltip_text = "Leave conversation  [Esc]"
	close.add_theme_font_size_override("font_size", 25)
	close.position = Vector2(WIDTH - 63, 24)
	close.size = Vector2(42, 42)
	for i in PAGE_SIZE:
		var row := Button.new()
		_button(row, _select.bind(i), RUST)
		row.alignment = HORIZONTAL_ALIGNMENT_LEFT
		row.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		row.clip_text = true
		row.add_theme_font_size_override("font_size", 16)
		row.add_theme_color_override("font_disabled_color", CREAM)
		row.position = Vector2(MARGIN - 6, 111 + i * 48)
		rows.append(row)
		var star := Polygon2D.new()
		var points := PackedVector2Array()
		for point in 10:
			points.append(Vector2.UP.rotated(point * PI / 5.0) * (9.0 if point % 2 == 0 else 4.2))
		star.polygon = points
		star.color = GOLD
		row.add_child(star)
		stars.append(star)
	_button(previous, _turn.bind(-1), INK)
	_button(next, _turn.bind(1), INK)
	previous.text = "‹"
	next.text = "›"
	previous.accessibility_name = "Previous quests"
	next.accessibility_name = "More quests"
	for arrow in [previous, next]:
		arrow.add_theme_font_size_override("font_size", 26)
		arrow.position = Vector2(WIDTH - MARGIN - 42, 111 if arrow == previous else 207)
		arrow.size = Vector2(48, 44)
	add_child(counter)
	counter.position = Vector2(WIDTH - MARGIN - 42, 155)
	counter.size = Vector2(48, 52)
	counter.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	counter.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	counter.add_theme_color_override("font_color", INK)


func leave_or_locate() -> void:
	if clue.is_empty():
		dismissed.emit()
	elif not awaiting_reply:
		locate_clue.emit(clue)


func _select(i: int) -> void:
	var index := page * PAGE_SIZE + i
	if index < topics.size() and not rows[i].disabled:
		topic_selected.emit(topics[index].id)


func cycle_topic(step: int) -> void:
	if awaiting_reply or topics.size() < 2:
		return
	var index := topics.find_custom(func(t): return t.id == selected)
	if index < page * PAGE_SIZE or index >= (page + 1) * PAGE_SIZE:
		index = page * PAGE_SIZE - 1 if step > 0 else mini(topics.size(), (page + 1) * PAGE_SIZE)
	for offset in range(1, topics.size() + 1):
		var topic: Dictionary = topics[posmod(index + step * offset, topics.size())]
		if topic.status != "done" and topic.id != selected:
			topic_selected.emit(topic.id)
			return


func _closer_offer() -> String:
	var found := topics.find_custom(func(t): return t.id == selected)
	if found < 0 or topics[found].status != "offer" or not Journal.level_warning(topics[found].level, hero_level):
		return ""
	var best := ""
	var gap := 3
	for topic in topics:
		var distance := absi(int(topic.level) - hero_level)
		if topic.status == "offer" and distance < gap:
			best = topic.id
			gap = distance
	return best


func _turn(step: int) -> void:
	var pages := ceili(float(topics.size()) / PAGE_SIZE)
	page = clampi(page + step, 0, maxi(0, pages - 1))
	var closer := _closer_offer()
	next.position.y = 111 + 2 * topic_pitch
	counter.position.y = 107 + topic_pitch
	for arrow in [previous, next]:
		arrow.size.y = topic_pitch - 4
	var paging := pages > 1
	counter.visible = paging
	counter.text = "%d/%d" % [page + 1, pages]
	previous.visible = paging
	next.visible = paging
	previous.disabled = page == 0
	next.disabled = page + 1 >= pages
	for i in PAGE_SIZE:
		var row := rows[i]
		var index := page * PAGE_SIZE + i
		row.visible = topics.size() > 1 and index < topics.size()
		if not row.visible:
			continue
		var topic: Dictionary = topics[index]
		var current: bool = topic.id == selected
		var style := selected_style if current else other_style
		row.position.y = 111 + i * topic_pitch
		row.size = Vector2(BODY + 12 - (56 if paging else 0), topic_pitch - 4)
		var warning := Journal.level_warning(topic.level, hero_level) if topic.status == "offer" else ""
		var hint := "Try first" if topic.id == closer else Journal.level_risk(topic.level, hero_level) if warning else ""
		var guide := Journal.party_guide(topic)
		var route := guide.trim_suffix(" advised")
		var party_start := bool(topic.get("party_start", false))
		stars[i].visible = party_start
		stars[i].position = Vector2(17, row.size.y / 2)
		var mark: String = "    " if party_start else MARKS.get(topic.status, "•")
		var heading := "  %s   Lv %d" % [mark, topic.level]
		var prefix := hint if hint else route
		var text := "%s  ·  %s  ·  %s" % [heading, prefix, topic.name]
		var font := row.get_theme_font("font")
		if prefix.is_empty() or (not hint and font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, 16).x > row.size.x - 12):
			text = "%s  ·  %s" % [heading, topic.name]
		row.text = text
		var note: String = warning if warning else STATES.get(topic.status, "")
		if guide:
			note = guide + "   ·   " + note
		if party_start:
			note = "Recommended for your party   ·   " + note
		elif hint:
			note = hint + "   ·   " + note
		row.tooltip_text = "Lv %d   ·   %s   ·   %s" % [topic.level, topic.name, note]
		row.accessibility_name = row.tooltip_text
		row.add_theme_stylebox_override("normal", style)
		row.add_theme_stylebox_override("disabled", style)
		var color := GOLD if topic.status == "ready" else CREAM
		if topic.status == "offer":
			color = Journal.level_color(topic.level, hero_level)
		row.add_theme_color_override("font_color", color)
		row.add_theme_color_override("font_disabled_color", color if current else CREAM.darkened(.35))
		row.disabled = current or topic.status == "done" or awaiting_reply


func set_pending(value: bool) -> void:
	awaiting_reply = value
	for button in batch_buttons:
		button.disabled = value or button.get_meta("current_fit", false)
	if inspect_button:
		inspect_button.disabled = value
	accept.disabled = value or (picking and reward_index < 0)
	for button in lead_buttons:
		button.disabled = value
	for button in reward_buttons:
		button.disabled = value or not picking
	_turn(0)


func pick_reward(index: int) -> void:
	if not picking or index < 0 or index >= reward_buttons.size() or reward_buttons[index].disabled:
		return
	reward_index = index
	for i in reward_buttons.size():
		var button := reward_buttons[i]
		var style := _style(Color("20554b"), GOLD, 7) if i == index else other_style
		button.add_theme_stylebox_override("normal", style)
		button.add_theme_stylebox_override("hover", style if i == index else selected_style)
		button.get_child(0).text = "✓" if i == index else str(i + 1)
	accept.disabled = false
	accept.text = "Claim reward %d" % (index + 1) if clue.is_empty() else "Finish without clue"


func _reward_text(button: Button, text: String, x: float, y: float, width: float, pt: int, tint: Color) -> float:
	var label := Label.new()
	button.add_child(label)
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.add_theme_color_override("font_color", tint)
	label.add_theme_font_size_override("font_size", pt)
	label.text = text
	label.position = Vector2(x, y)
	label.size = Vector2(width, 0)
	return y + label.get_minimum_size().y


func local_offer(action: String) -> String:
	if action.begins_with("track:"):
		var target := action.trim_prefix("track:")
		if topics.any(func(t): return t.id == target and t.status == "offer"):
			return target
	return ""


func _leads(replies: Array, y: float, pending: bool, heading := "Track a lead", first_index := 0) -> float:
	if heading:
		y = _section(heading, y + 6)
	for i in replies.size():
		var reply: Dictionary = replies[i]
		var button := Button.new()
		_button(button, lead_selected.emit.bind(first_index + i), INK, writing)
		button.disabled = pending
		button.position = Vector2(MARGIN - 5, y)
		var preview: String = reply.get("preview", "")
		var caption: String = reply.label
		if reply.get("id", "").begins_with("track:"):
			caption = ("Ask about " if local_offer(reply.id) else "Track ") + caption
		button.accessibility_name = (caption + " " + preview).strip_edges()
		lead_buttons.append(button)
		_reward_text(button, str(first_index + i + 1), 12, 12, 26, 18, GOLD)
		var bottom := _reward_text(button, caption, 42, 4, BODY - 46, 17, CREAM)
		if preview:
			bottom = _reward_text(button, preview, 42, bottom, BODY - 46, 15, GOLD)
		else:
			var padding := maxf(0., (43. - bottom) * 0.5)
			button.get_child(-1).position.y += padding
			bottom = maxf(43., bottom)
		button.size = Vector2(BODY + 10, bottom + 5)
		y += button.size.y + 4
	return y


func _rewards(data: Dictionary, y: float, pending: bool) -> float:
	picking = data.status == "ready"
	y = _write("Choose one" if picking else "Choose one at turn-in", y + 7, 17, RUST) + 4
	for i in data.choices.size():
		var reward: Dictionary = data.choices[i]
		var button := Button.new()
		_button(button, pick_reward.bind(i), INK, writing)
		button.position = Vector2(MARGIN - 5, y)
		button.accessibility_name = "%s  %s  %s" % [reward.name, reward.summary, reward.comparison]
		button.add_theme_stylebox_override("normal", other_style)
		button.add_theme_stylebox_override("hover", selected_style)
		button.add_theme_stylebox_override("disabled", other_style)
		button.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND if picking else Control.CURSOR_ARROW
		reward_buttons.append(button)
		_reward_text(button, str(i + 1) if picking else "", 9, 0, 24, 18, GOLD)
		var art := TextureRect.new()
		art.mouse_filter = Control.MOUSE_FILTER_IGNORE
		art.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		art.texture = _reward_icon(reward)
		art.size = Vector2.ONE * 46
		button.add_child(art)
		var x := 86. if picking else 66.
		var w := BODY - x
		var bottom := _reward_text(button, reward.name, x, 5, w, 17, CREAM)
		bottom = _reward_text(button, reward.summary, x, bottom, w, 15, GOLD)
		bottom = _reward_text(button, reward.comparison, x, bottom, w, 15, Color("c4ebe4"))
		if reward.get("next_hunt"):
			var route := "Next hunt · " + str(reward.next_hunt)
			button.accessibility_name += "  " + route
			bottom = _reward_text(button, route, x, bottom, w, 15, Color("c4ebe4"))
		button.size = Vector2(BODY + 10, maxf(65, bottom + 6))
		art.position = Vector2(x - 55, (button.size.y - 46) * .5)
		button.get_child(0).position.y = (button.size.y - 24) * .5
		y += button.size.y + 5
	set_pending(pending)
	return y


func _write(message: String, y: float, pt: int, ink := INK, x := MARGIN, width := BODY, title := false) -> float:
	if message.is_empty():
		return y
	var label := Label.new()
	writing.add_child(label)
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.add_theme_color_override("font_color", ink)
	label.add_theme_font_size_override("font_size", pt)
	if title:
		label.add_theme_font_override("font", TITLE)
	label.text = message
	label.position = Vector2(x, y)
	label.size = Vector2(width, 0)
	return y + label.get_minimum_size().y


func _section(caption: String, y: float) -> float:
	rules.append(y)
	return _write(caption, y + 9, 20, RUST, MARGIN, BODY, true) + 6


func begin(card: Dictionary, portrait: Texture2D, pending: bool, subtitle: String, tint := GOLD) -> void:
	for child in writing.get_children():
		child.free()
	inspect_button = null
	batch_buttons.clear()
	lead_buttons.clear()
	reward_buttons.clear()
	column_heading = null
	progress_label = null
	split = false
	close.position = Vector2(WIDTH - 63, 24)
	close.size = Vector2(42, 42)
	offer_label = ""
	reward_index = -1
	picking = false
	rules.clear()
	checks.clear()
	face.texture = portrait if portrait else HUD.SCROLL
	topics = card.topics if card.get("topics") else []
	selected = card.get("selected", "")
	clue = {}
	var index := topics.find_custom(func(t): return t.id == selected)
	page = floori(float(maxi(0, index)) / PAGE_SIZE)
	set_pending(pending)
	item.hide()
	accept.hide()
	back.hide()
	var font_size := 23
	while font_size > 14 and TITLE.get_string_size(card.name, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size).x > 263:
		font_size -= 1
	_write(card.name, 22, font_size, CREAM, 124, 263, true)
	var subtitle_size := 16
	var body_font := get_theme_font("font", "Label")
	while subtitle_size > 14 and body_font.get_string_size(subtitle, HORIZONTAL_ALIGNMENT_LEFT, -1, subtitle_size).x > 268:
		subtitle_size -= 1
	_write(subtitle, 58, subtitle_size, tint, 124, 270)
	show()
	queue_redraw()


func conversation(speaker: String, place: String, portrait: Texture2D, title: String, message: String, detail: String, replies: Array[String], rest := false) -> void:
	begin({"name": speaker}, portrait, false, place)
	var y := _write(title, 116, 24, INK, MARGIN, BODY, true) + 10
	y = _write(message, y, 19) + 17
	if detail:
		y = _write(detail, y, 17, RUST) + 16
	if replies:
		rules.append(y)
		y += 14
		for i in replies.size():
			var button := Button.new()
			_button(button, lead_selected.emit.bind(i), RUST if i == 0 else INK, writing)
			button.position = Vector2(MARGIN, y)
			button.size = Vector2(BODY, 48)
			button.text = "%d    %s" % [i + 1, replies[i]]
			button.accessibility_name = replies[i]
			lead_buttons.append(button)
			y += 55
	back.text = "Farewell"
	if rest:
		accept.text = "Rest options"
		accept.position = Vector2(28, y + 20)
		accept.size = Vector2(216, 48)
		accept.disabled = false
		accept.show()
	back.position = Vector2(264 if rest else 146, y + 20)
	back.size = Vector2(168, 48)
	back.show()
	height = y + 90
	stacked_height = height
	size = Vector2(WIDTH, height)


func _batch_group(id: String) -> String:
	var verb := id.get_slice(":", 0)
	return verb if verb in ["fit", "wear_reward"] else "bulk"


func _batch_row(actions: Array, top: int, pending: bool) -> int:
	var width := (BODY + 12 - (actions.size() - 1) * 8) / actions.size()
	var pitch := topic_pitch
	for i in actions.size():
		var action: Dictionary = actions[i]
		var button := Button.new()
		_button(button, batch_selected.emit.bind(action.id), RUST, writing)
		var selected_fit: bool = action.get("active", false)
		button.text = action.label
		var fitting := _batch_group(action.id) == "fit"
		if fitting:
			pitch = maxi(60, topic_pitch)
			button.text += "\n" + str(action.preview)
			button.add_theme_color_override("font_disabled_color", GOLD if selected_fit else CREAM.darkened(.35))
			button.set_meta("current_fit", selected_fit)
			button.tooltip_text = button.text
			button.clip_text = true
		button.disabled = pending or selected_fit
		button.position = Vector2(MARGIN - 6 + i * (width + 8), top)
		var font_size := 16 if fitting else 17
		if fitting:
			var font := button.get_theme_font("font")
			while font_size > 12 and font.get_string_size(action.preview, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size).x > width - 10:
				font_size -= 1
		button.add_theme_font_size_override("font_size", font_size)
		button.size = Vector2(width, pitch - 4)
		batch_buttons.append(button)
	return top + pitch + 4


func present(card: Dictionary, portrait: Texture2D, pending: bool) -> void:
	var small := get_viewport_rect().size.y > get_viewport_rect().size.x and HUD.screen_width(get_window()) <= 540
	topic_pitch = 68 if small else 48
	var data: Dictionary = card.errand
	var level := int(data.get("level", 1))
	var warning := Journal.level_warning(level, hero_level) if data.status == "offer" else ""
	var subtitle := "Level %d   ·   %s" % [level, warning if warning else STATES.get(data.status, "")]
	var guide := Journal.party_guide(data)
	if guide:
		var state := Journal.level_risk(level, hero_level) if warning else ("Offer" if data.status == "offer" else "Active")
		subtitle = "Lv %d · %s · %s" % [level, guide, state]
	begin(card, portrait, pending, subtitle, Journal.level_color(level, hero_level) if warning else GOLD)
	back.show()
	var start := 116 if topics.size() <= 1 else 116 + mini(topics.size(), PAGE_SIZE) * topic_pitch
	if data.get("regroup"):
		var rest: Dictionary = data.regroup
		var bunk := Button.new()
		_button(bunk, locate_clue.emit.bind(rest.site), RUST, writing)
		bunk.text = "%s\nShow %s on map" % [rest.notice, rest.site.name]
		bunk.add_theme_font_size_override("font_size", 16)
		bunk.disabled = pending
		bunk.position = Vector2(MARGIN - 6, start)
		bunk.size = Vector2(BODY + 12, maxi(56, topic_pitch))
		batch_buttons.append(bunk)
		start += int(bunk.size.y) + 6
	var batch: Array = card.get("batch", [])
	for group in ["fit", "wear_reward", "bulk"]:
		var actions := batch.filter(func(a): return _batch_group(a.id) == group)
		if not actions.is_empty():
			start = _batch_row(actions, start, pending)
			if group == "fit":
				for action: Dictionary in actions:
					if action.get("task", "") != "":
						start = ceili(_write(action.task, start, 17, RUST)) + 4
						break
	var y := _write(card.quest, start, 26, INK, MARGIN, BODY, true) + 8
	y = _write(card.clue, y, 18) + 15
	var punches: bool = data.status == "active" and card.get("replies") is Array and not card.replies.is_empty() and card.replies.all(func(a): return a.id.begins_with("punch:"))
	var homecoming: bool = card.get("replies") is Array and card.replies.size() > 1 and card.replies[0].id.begins_with("homecoming:")
	var practice: bool = data.status == "active" and card.get("replies") is Array and card.replies.size() > 1 and card.replies[0].id.begins_with("practice:")
	var branching: bool = data.status == "done" and card.get("replies") is Array and card.replies.size() > 1 and card.replies.all(func(a): return a.id.begins_with("track:"))
	var lead: bool = data.status == "done" and data.get("work", "") != "" and card.get("replies") is Array and card.replies.size() == 1 and (card.replies[0].id.begins_with("track:") or card.replies[0].id.begins_with("topic:"))
	var story: String = data.get("next_story", "")
	if story:
		y = _section("Next story", y)
		y = _write(story, y, 18, INK) + 6
	else:
		if not branching:
			if lead and card.question and card.question != card.clue:
				y = _write(card.question, y, 17, RUST) + 10
			y = _section("Choose how to finish" if homecoming else ("Next lead" if lead else "Objectives"), y)
			if not data.get("choices"):
				column_heading = writing.get_child(-1)
				column_top = rules.back()
				column_start = y
		if not branching and not lead and data.status != "offer" and data.get("goal", 0) > 0:
			_write("%d / %d" % [data.count, data.goal], y - 33, 18, RUST, WIDTH - 122, 96)
			if column_heading:
				progress_label = writing.get_child(-1)
		if homecoming:
			y = _leads(card.replies, y, pending, "")
		elif not branching and not lead and card.question:
			var review: bool = card.get("replies") is Array and not card.replies.is_empty() and card.replies[0].id.contains(":review:")
			if review:
				y = _write("Also needed for another quest", y, 18, RUST) + 4
			y = _write(card.question, y, 17) + 6
		if card.get("replies") is Array and card.replies.size() == 2 and card.replies[1].id.begins_with("kit:"):
			y = _leads([card.replies[1]], y, pending, "", 1)
		if practice:
			y = _leads(card.replies, y, pending, "")
		for i in data.get("steps", []).size():
			var done: bool = (int(data.lit) & (1 << i)) != 0
			checks.append(Vector2(y + 12, float(done)))
			y = _write(data.steps[i], y, 17, Color("31553d") if done else INK, MARGIN + 30, BODY - 30) + 4
		for detail in ["work", "cargo"]:
			if data.get(detail):
				y = _write(data[detail], y + 4, 17, INK if lead else RUST) + 4
	if punches:
		y = _leads(card.replies, y, pending, "Cut the ring")
	y = _section("Rewards collected" if data.status == "done" else "Rewards", y + 8)
	prize_y = y
	if data.get("choices"):
		column_start = y
		column_heading = writing.get_child(-1)
		column_top = rules.back()
	item.visible = not str(data.get("item", "")).is_empty() and data.get("quantity", 0) > 0
	var rewards := PackedStringArray()
	if data.get("gold", 0) > 0:
		rewards.append("%d gold" % data.gold)
	if data.get("xp", 0) > 0:
		rewards.append("%d company XP" % data.xp if data.get("training") else "%d XP" % data.xp)
	var prize := "     ·     ".join(rewards)
	if item.visible:
		item.position = Vector2(MARGIN + 2, y + 2)
		item.texture = _reward_icon(data)
		item.tooltip_text = data.get("description", "")
		var title: String = data.item
		if data.quantity > 1:
			title += "  × %d" % data.quantity
		y = _write(title, y, 18, INK, MARGIN + 70, BODY - 70)
		y = _write(prize, y + 3, 17, RUST, MARGIN + 70, BODY - 70)
		y = maxf(y, prize_y + 56)
	else:
		y = _write(prize, y, 18, INK)
	if data.get("training"):
		y = _write("Training   " + data.training, y + 6, 17, Color("31553d"))
	if data.get("bonus"):
		var bonus: String = data.bonus.replace(" · Requires Lv ", "\nRequires Lv ")
		y = _write(bonus, y + 6, 17, Color("31553d"))
	if data.get("received"):
		y = _write(data.received, y + 6, 18, Color("31553d"))
	if data.status == "done" and data.get("gear_id"):
		inspect_button = Button.new()
		_button(inspect_button, inspect_gear.emit.bind(data.gear_id), INK, writing)
		inspect_button.text = "Inspect gear   ·   " + data.gear_bag
		inspect_button.add_theme_font_size_override("font_size", 16)
		inspect_button.disabled = pending
		inspect_button.position = Vector2(MARGIN, y + 8)
		inspect_button.size = Vector2(BODY, 48)
		y += 56
	if data.get("choices"):
		y = _rewards(data, y, pending)
	var crafting: bool = data.status == "active" and card.get("replies") is Array and card.replies.any(func(a): return a.id.begins_with("crafter:"))
	if branching or crafting:
		y = _leads(card.replies, y, pending, "Fill the order" if crafting else "Next leads")
	y += 12 if branching or crafting else 26
	accept.visible = not punches and not practice and not homecoming and not branching and not crafting and card.get("replies") is Array and not card.replies.is_empty() and not card.replies[0].id.ends_with(":decline")
	follow_up = ""
	if story:
		accept.visible = true
		accept.text = "Track story"
	elif accept.visible:
		accept.text = "Select a reward" if picking else card.replies[0].label
		if data.status == "done" and card.replies.size() == 1:
			follow_up = local_offer(card.replies[0].id)
			if follow_up:
				accept.text = "Ask about it"
	if accept.visible:
		accept.position = Vector2(22, y)
		accept.size = Vector2(246, 50)
	clue = data.get("optional_loot", {})
	if data.status == "offer" and accept.visible:
		if warning and card.replies[0].id.begins_with("accept:"):
			accept.text = "Accept anyway"
		offer_label = accept.text
	back.text = "Not now" if data.status == "offer" else "Farewell"
	if not clue.is_empty():
		back.text = "Map clue [M]"
	back.position = Vector2(280 if accept.visible else 146, y)
	back.size = Vector2(158 if accept.visible else 168, 50)
	if small:
		if topics.size() > 1:
			y = maxf(y, 774.)
			back.position.y = y
			accept.position.y = y
		back.size.y = 64
		accept.size.y = 64
		close.size = Vector2(64, 64)
		close.position = Vector2(WIDTH - 76, 18)
	height = y + back.size.y + 22
	stacked_height = height
	size = Vector2(WIDTH, height)
	show()
	queue_redraw()


static func page_fit(view: Vector2, touch: bool) -> Vector2:
	if view.y > view.x:
		return Vector2(view.x * .91 / WIDTH, view.y * .94)
	var inset := minf(22, view.x * .025)
	return Vector2(minf((view.x - 2 * inset) / WIDTH, 1.4 if touch else 1.), view.y - 24)


func _columns(wide: bool, split_height: float) -> void:
	if split == wide:
		return
	split = wide
	height = split_height if split else stacked_height
	size = Vector2(WIDTH * (2 if split else 1), height)
	close.position = Vector2(size.x - 85, 16) if split else Vector2(WIDTH - 63, 24)
	close.size = Vector2.ONE * (66 if split else 42)
	var offset := Vector2(WIDTH, 116 - column_start) * (1 if split else -1)
	prize_y += offset.y
	for i in range(column_heading.get_index() + 1, writing.get_child_count()):
		writing.get_child(i).position += offset
	column_heading.position = Vector2(WIDTH + MARGIN, 36) if split else Vector2(MARGIN, column_top + 9)
	column_heading.add_theme_color_override("font_color", GOLD if split else RUST)
	if progress_label:
		progress_label.position = Vector2(2 * WIDTH - 193, 40) if split else Vector2(WIDTH - 122, column_start - 33)
		progress_label.add_theme_color_override("font_color", GOLD if split else RUST)
	if item.visible:
		item.position += offset
	for button in [accept, back]:
		button.size.y = 66 if split else 50
		button.position.y = height - (77 if split else 72)
		button.position.x += offset.x
	queue_redraw()


func layout(view: Vector2, touch: bool) -> void:
	if offer_label:
		var shortcut := offer_label + "  [Enter]"
		var font := accept.get_theme_font("font")
		var width := font.get_string_size(shortcut, HORIZONTAL_ALIGNMENT_LEFT, -1, accept.get_theme_font_size("font_size")).x
		accept.text = offer_label if touch or width > 222 else shortcut
		if clue.is_empty():
			back.text = "Not now" if touch else "Not now  [Esc]"
	var fit := page_fit(view, touch)
	if column_heading:
		var split_height := maxf(column_top + 98, stacked_height - column_start + 116)
		var two_columns := minf(minf(fit.x, (view.x - 44) / (2 * WIDTH)), fit.y / split_height)
		var single := minf(fit.x, fit.y / stacked_height)
		_columns((touch or not reward_buttons.is_empty()) and view.x > view.y and two_columns > single * 1.16, split_height)
		if split:
			fit.x = two_columns
	scale = Vector2.ONE * minf(fit.x, fit.y / height)
	var left := (view.x - size.x * scale.x) * .5 if view.y > view.x else minf(22, view.x * .025)
	position = Vector2(left, (view.y - height * scale.y) * .5).round()
	var effective_scale := get_screen_transform().get_scale()
	if not _text_scale.is_equal_approx(effective_scale):
		_text_scale = effective_scale
		for label: Label in find_children("*", "Label", true, false):
			label.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
			label.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
			label.queue_redraw()
	for control in get_children():
		if control is Button or control == counter:
			control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
			control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED


func _draw() -> void:
	if height <= 0:
		return
	var edge := _style(Color("391f15"), Color("281711"), 15)
	edge.shadow_size = 12
	edge.shadow_color = Color("1a0c07a0")
	draw_style_box(edge, Rect2(Vector2.ZERO, size))
	draw_style_box(_style(Color("512f1c"), GOLD, 12), Rect2(Vector2.ONE * 4, size - Vector2.ONE * 8))
	draw_style_box(_style(Color("33221b"), Color("9c6636"), 8), Rect2(Vector2.ONE * 9, size - Vector2.ONE * 18))
	var paper := Rect2(14, 98, size.x - 28, height - 186)
	draw_rect(paper, Color("f7e3b4"))
	draw_texture_rect(grain, paper, false, Color("89552f38"))
	for i in 14:
		draw_rect(paper.grow(-i), Color("713515", .16 * (1. - i / 14.)), false, 1.)
	if split:
		draw_line(Vector2(WIDTH, 98), Vector2(WIDTH, height - 88), Color("926237"), 2)
	for y in rules:
		if split and y == column_top:
			continue
		var shift := Vector2(WIDTH, 116 - column_start) if split and y > column_top else Vector2.ZERO
		draw_line(Vector2(MARGIN, y) + shift, Vector2(WIDTH - MARGIN, y) + shift, Color("926237"), 1)
		var c := Vector2(WIDTH * .5, y) + shift
		draw_colored_polygon([c + Vector2(-11, 0), c + Vector2(0, -4), c + Vector2(11, 0), c + Vector2(0, 4)], RUST)
	for point in checks:
		var p := Vector2(MARGIN + 10, point.x)
		if split and point.x > column_top:
			p += Vector2(WIDTH, 116 - column_start)
		draw_rect(Rect2(p - Vector2.ONE * 8, Vector2.ONE * 16), Color("80552e"), false, 1.5)
		if point.y:
			draw_polyline([p + Vector2(-6, -1), p + Vector2(-1, 5), p + Vector2(10, -8)], Color("275537"), 3, true)
	if item.visible:
		draw_style_box(_style(INK, Color("ac7231"), 7), Rect2(item.position - Vector2.ONE * 4, Vector2.ONE * 60))
	draw_circle(FACE, 48, INK, true, -1, true)
	draw_circle(FACE, 45, GOLD, false, 3, true)
	draw_circle(FACE, 41, Color("bc894b"), false, 2, true)
	for x in [12., size.x - 12.]:
		for y in [12., 97., height - 88., height - 12.]:
			var pin := Vector2(x, y)
			draw_circle(pin, 6, INK, true, -1, true)
			draw_circle(pin, 4, GOLD, true, -1, true)
			draw_circle(pin + Vector2.ONE, 2.5, Color("aa6933"), true, -1, true)
