extends CanvasLayer
## A resident can offer a question whenever the party revisits their home.
## The server owns attempts, the remaining replies and any reward.
signal ordered(id: String)

const HUD := preload("res://field_hud.gd")
const PAPER := Color("fff2ce")
const GOLD := Color("f4cb7d")
const MIST := Color("efcaa0")
const INK := Color("3d2416")
const RUST := Color("803318")
var shade := ColorRect.new()
var scroll := ScrollContainer.new()
var panel := Control.new()
var pledge_rows := Control.new()
var pledge_note := Label.new()
var sheet := preload("res://quest_sheet.gd").new()
var host := preload("res://speaker_portrait.gd").new()
var location := Label.new()
var clue := Label.new()
var question := Label.new()
var response := Label.new()
var gift := Label.new()
var follow_up := Label.new()
var farewell := Button.new()
const JOBS := ["side", "utility", "shift", "toll", "nursery", "apiary", "roost", "conch", "testimony", "ink", "work_order", "reedway", "assay", "flue", "swarm", "quorum", "lift", "choir", "hearing", "wage", "grovewalk", "plumb", "survey_cut"]
var lever_view := {}
var watch_action := Button.new()
var reminder := Button.new()
var confirm := Button.new()
var selected := ""
var cursor := -1
var normal := _style(Color("503425"), Color("986539"))
var hover := _style(Color("72452c"), GOLD)
var equipped := _style(Color("18473f"), GOLD)
var inactive := _style(INK, Color("3c4851"))
var chosen := _style(RUST, GOLD)
var replies: Array[Button] = []
var speaker: Dictionary = {}
var right_page := false
var card: Dictionary = {}
var hero: Dictionary = {}
var pending := 0.0
var pending_topic := ""
var touch := DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")


func _style(fill: Color, border: Color) -> StyleBoxFlat:
	var style := StyleBoxFlat.new()
	style.bg_color = fill
	style.set_corner_radius_all(6)
	style.set_border_width_all(1)
	style.border_color = border
	return style


func _label(l: Label, pt: int, tint: Color, lines: int = 1) -> void:
	panel.add_child(l)
	l.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	l.add_theme_font_size_override("font_size", pt)
	l.add_theme_color_override("font_color", tint)
	l.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	l.max_lines_visible = lines
	l.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	l.mouse_filter = Control.MOUSE_FILTER_IGNORE


func _button(button: Button, caption: String, call: Callable) -> void:
	panel.add_child(button)
	button.text = caption
	button.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	button.focus_mode = Control.FOCUS_NONE
	button.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	button.add_theme_color_override("font_color", PAPER)
	button.add_theme_color_override("font_hover_color", GOLD)
	button.add_theme_font_size_override("font_size", 19)
	button.add_theme_stylebox_override("normal", _style(Color("503425"), Color("986539")))
	button.add_theme_stylebox_override("hover", hover)
	button.add_theme_stylebox_override("pressed", _style(Color("163e41"), GOLD))
	button.add_theme_stylebox_override("disabled", inactive)
	button.pressed.connect(call)


func _ready() -> void:
	layer = 26
	hide()
	set_process(false)
	add_child(shade)
	shade.color = Color.TRANSPARENT
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.mouse_force_pass_scroll_events = false
	shade.add_child(sheet)
	sheet.dismissed.connect(handle_escape)
	sheet.submitted.connect(_submit_sheet)
	sheet.lead_selected.connect(_choose)
	sheet.topic_selected.connect(_select_topic)
	sheet.batch_selected.connect(_submit)
	sheet.add_child(scroll)
	sheet.add_child(pledge_rows)
	_label(pledge_note, 16, RUST)
	pledge_note.reparent(pledge_rows)
	pledge_note.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	pledge_note.text = "Confirmed choices are permanent."
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.add_child(panel)
	shade.add_child(host)
	_label(location, 21, RUST)
	location.add_theme_font_override("font", sheet.TITLE)
	_label(clue, 18, INK)
	_label(question, 18, RUST)
	_label(response, 17, INK)
	_label(gift, 17, RUST)
	_label(follow_up, 17, INK)
	sheet._button(farewell, handle_escape, Color("493025"))
	sheet._button(watch_action, _choose.bind(0), RUST)
	sheet._button(reminder, _ask_reminder, RUST)
	reminder.text = "Where was I?  [R]"
	sheet._button(confirm, _commit, RUST)
	confirm.add_theme_stylebox_override("disabled", normal)
	confirm.add_theme_color_override("font_disabled_color", MIST)
	confirm.add_theme_font_size_override("font_size", 16)
	get_viewport().size_changed.connect(_layout)


func refresh(data: Dictionary) -> void:
	if data.get("combat", false) or not data.get("council"):
		card = {}
		handle_escape()
		return
	lever_view = data.get("plumb", {})
	var update: Dictionary = data.council
	if not update.get("replies") is Array:
		update = update.duplicate()
		update.replies = []
	var level := int(data.get("level", 1))
	if card == update and sheet.hero_level == level:
		_lever()
		return
	var pump_ack: bool = (
		pending > 0 and not update.replies.is_empty()
		and card.get("replies") == update.replies
		and str(update.replies[0].id).begins_with("toll:toll_pier_coal_leat_feed:")
		and card.get("question") != update.get("question")
	)
	if pump_ack or (pending_topic and update.get("selected", "") == pending_topic):
		pending_topic = ""
		pending = 0.
		set_process(false)
	sheet.hero_level = level
	if card.get("hero_id", "") != update.hero_id:
		card = {}
		handle_escape()
	selected = ""
	cursor = -1
	if visible and update.get("solved", false) and not card.get("solved", false):
		host.acknowledge()
	card = update
	hero = {}
	for h in data.get("roster", []) if data.get("roster") else []:
		if h.id == card.hero_id:
			hero = h
			break
	if visible:
		_present()


func separate_speaker(visitor: Vector3, across: Vector3, visitors: Array[Rect2] = []) -> void:
	if visible and not speaker.has("sidestep"):
		load("res://region_residents.gd").separate_speaker(speaker, visitor, across, visitors)


func show_dialogue(target := "", residents: Array = [], still := false) -> void:
	if card.is_empty() or visible:
		return
	if target:
		for resident in residents:
			if resident.get("talk_site", resident.get("guide")) == target:
				speaker = resident
				speaker.speaking = true
				host.present(resident, still)
				break
			if resident.get("portrait_site") == target:
				host.present({"body": resident.body, "phase": resident.phase}, still)
				break
	right_page = false
	show()
	_present()
	if still and is_instance_valid(speaker.get("eyes")):
		var eyes: MeshInstance3D = speaker.eyes
		var camera := get_viewport().get_camera_3d()
		var face := eyes.to_global(eyes.get_aabb().get_center())
		if camera and not camera.is_position_behind(face) and camera.unproject_position(face).x < sheet.get_global_rect().end.x + 32.:
			right_page = true
			_layout()


func _lever() -> void:
	if watch_action.visible and card.replies[0].id.get_slice(":", 2) == "plumb_lever":
		watch_action.text = preload("res://splitstone.gd").cue(lever_view)


func _present() -> void:
	var spoken: String = card.get("clue", "")
	if not card.has("errand") and card.get("solved", false) and card.get("response", ""):
		spoken = card.response
	host.say(spoken if spoken else card.get("question", ""))
	var face: Texture2D = host.texture if host.visible else HUD.SCROLL
	scroll.visible = not card.has("errand")
	watch_action.visible = scroll.visible and card.replies.size() == 1 and card.replies[0].id.get_slice(":", 0) in JOBS and card.replies[0].label.length() <= 22
	if watch_action.visible:
		watch_action.text = card.replies[0].label
		_lever()
	reminder.visible = scroll.visible and card.has("reminder")
	reminder.disabled = pending > 0
	var supplies: bool = card.get("preparation", false) and card.replies.size() > 1
	pledge_rows.visible = scroll.visible and not card.replies.is_empty() and (
		supplies or card.replies[0].id.begins_with("pledge:") or card.get("approach", false)
	)
	pledge_note.text = "Confirm to lock your choice for this run." if card.get("approach") else "Confirmed choices are permanent."
	if not scroll.visible:
		confirm.hide()
		farewell.hide()
		sheet.present(card, face, pending > 0)
		_layout()
		return
	var quest: String = card.get("quest", "")
	var listener: String = hero.get("name", "")
	var role := "Answered as " if card.solved else "Reply as "
	if card.get("approach"):
		role = "Plan for "
	if card.solved and card.replies:
		role = "Training "
	var subtitle := role + listener if listener else "Conversation"
	if str(card.get("dismiss", "")).begins_with("aid:") and card.replies.is_empty():
		subtitle = hero.get("homeland", "Visiting")
	if card.get("dismiss") == "contract:stay":
		subtitle = "Contract in progress"
	if str(card.get("dismiss", "")).begins_with("project:"):
		subtitle = "Town project · " + card.place
	if card.get("pilots"):
		subtitle = "Choose a pilot"
	sheet.begin(card, face, pending > 0, "Field notes" if card.get("brush") else subtitle)
	location.text = quest if quest else str(card.get("place", hero.get("homeland", "")))
	clue.add_theme_font_size_override("font_size", 18)
	clue.text = card.clue
	question.text = "" if supplies else card.question
	response.text = card.response
	response.add_theme_color_override("font_color", Color("31553d") if card.solved else INK)
	follow_up.text = card.get("follow_up", "")
	gift.text = card.reward
	if gift.text and not card.get("approach"):
		gift.text = ("Received   " if card.solved else "Reward   ") + gift.text
	confirm.visible = not card.replies.is_empty() and (card.get("pilots") or _path(card.replies[0].id))
	if _answering_vow():
		response.text = "A wrong answer means a repair and a smaller reward."
	elif confirm.visible and not _skipping_pledge() and not card.get("approach") and not card.get("pilots"):
		response.text = "Confirmed choices are permanent."
		if card.response:
			response.text = card.response + "\n" + response.text
	scroll.scroll_vertical = 0
	while replies.size() < card.replies.size():
		var b := Button.new()
		_button(b, "", _choose.bind(replies.size()))
		for color in [GOLD, PAPER, Color("ffdc8e"), MIST]:
			var line := Label.new()
			_label(line, 16 if color == MIST else 17, color, -1)
			line.reparent(b)
		replies.append(b)
	for i in replies.size():
		var b := replies[i]
		b.visible = not watch_action.visible and i < card.replies.size()
		if b.visible:
			var owner_panel := pledge_rows if pledge_rows.visible else panel
			if b.get_parent() != owner_panel:
				b.reparent(owner_panel, false)
			var active: bool = card.replies[i].get("active", false)
			b.disabled = pending > 0 or active
			b.add_theme_stylebox_override("disabled", equipped if active else inactive)
			b.mouse_default_cursor_shape = Control.CURSOR_ARROW if active else Control.CURSOR_POINTING_HAND
			var choice: String = card.replies[i].label
			if active:
				choice += "   ·   Active"
			var preview: String = card.replies[i].get("preview", "")
			b.get_child(3).text = "" if pledge_rows.visible and not card.get("approach") else preview
			b.accessibility_name = choice + (". " + preview if preview else "")
			b.get_child(0).text = str(i + 1)
			# Permanent routes pair the answer and its named reward in the server label.
			var cut := choice.rfind("·") if confirm.visible else -1
			b.get_child(1).text = choice.left(cut).strip_edges() if cut >= 0 else choice
			b.get_child(2).text = choice.substr(cut + 1).strip_edges() if cut >= 0 else ""
			if card.get("approach") and card.replies[i].get("payout"):
				var payout: String = card.replies[i].payout
				b.get_child(2).text = payout
				b.accessibility_name = choice + ". " + payout + ". " + preview
			elif pledge_rows.visible and not card.get("approach") and cut >= 0:
				b.get_child(2).text = "Now  ·  " + b.get_child(2).text + " ×1"
	_mark_choice()
	var dismiss_in_list := false
	for reply in card.replies:
		if reply.id == card.get("dismiss") or (reply.id.begins_with("toll:") and reply.id.ends_with(":leave")):
			dismiss_in_list = true
			break
	farewell.visible = not confirm.visible and not dismiss_in_list and card.get("dismiss") != "contract:stay"
	var offered: bool = quest and card.replies and card.replies[0].id.ends_with(":accept")
	farewell.text = "Step away" if card.get("brush") else ("Not now" if offered else "Farewell")
	farewell.add_theme_stylebox_override("normal", normal if card.replies else chosen)
	_layout()


func _place(c: Control, x: float, y: float, w: float, h: float) -> void:
	c.position = Vector2(x, y)
	c.size = Vector2(w, h)


# Fit the authored copy before scaling the panel. Longer clues, answers and
# corrections can use extra lines without covering the next interaction.
func _fit(label: Label, x: float, y: float, width: float) -> float:
	label.max_lines_visible = -1
	label.clip_text = true
	var font := label.get_theme_font("font")
	var pt := label.get_theme_font_size("font_size")
	var height := font.get_multiline_string_size(
		label.text, HORIZONTAL_ALIGNMENT_LEFT, width - 2, pt
	).y
	var lines := ceili(height / font.get_height(pt))
	height += 4 + maxi(0, lines - 1) * label.get_theme_constant("line_spacing")
	_place(label, x, y, width, height)
	return height


func _place_page(view: Vector2) -> void:
	sheet.layout(view, touch)
	if view.x <= view.y and is_instance_valid(speaker.get("eyes")):
		var readable := maxf(1., view.y * (.725 if card.has("errand") and sheet.topic_pitch > 48 else .68) / sheet.size.y)
		if sheet.scale.y > readable:
			sheet.scale = Vector2.ONE * readable
			sheet.position.x = roundf((view.x - sheet.size.x * readable) * .5)
		sheet.position.y = roundf(view.y * .975 - sheet.size.y * sheet.scale.y)
	var width := sheet.size.x * sheet.scale.x
	if right_page and view.x > view.y and view.x - width >= view.y * .68:
		sheet.position.x = roundf(view.x - width - sheet.position.x)


func _layout(view := get_viewport().get_visible_rect().size) -> void:
	if not visible or card.is_empty():
		return
	if not scroll.visible:
		_place_page(view)
		return
	var width := sheet.BODY - 6
	var compact: bool = confirm.visible or (card.get("approach", false) and not card.replies.is_empty())
	var gap := 6. if compact or card.replies.size() >= 3 else 10.
	if pledge_rows.visible and cursor >= 0:
		gap = 3.
	var y := gap
	for line in [location, clue, question, response]:
		line.visible = not line.text.is_empty()
		if line.visible:
			y += _fit(line, 0, y, width) + gap
	if pledge_rows.visible and gift.visible:
		y += _fit(gift, 0, y, width) + gap
	var story_height := y
	if pledge_rows.visible:
		y = 0.
	var singing: bool = card.replies.size() == 4 and card.replies[0].id.begins_with("toll:toll_pier_thrush_") and card.replies[0].id.contains(":note:")
	var row_height := 0.
	for index in replies.size():
		var b := replies[index]
		if not b.visible:
			continue
		var note := singing and index < 3
		var cell := (width - 12.) / 3. if note else float(width)
		var bottom := 8.
		for i in range(1, 4):
			var label: Label = b.get_child(i)
			label.visible = not label.text.is_empty()
			if label.visible:
				bottom += _fit(label, 38, bottom, cell - 50)
		_place(b.get_child(0), 12, 8, 24, 28)
		_place(b, (cell + 6.) * index if note else 0., y, cell, maxf(48, bottom + 8))
		row_height = maxf(row_height, b.size.y)
		if not note or index == 2:
			y += row_height + 8.
			row_height = 0.
	var fit := sheet.page_fit(view, touch)
	if pledge_rows.visible:
		pledge_note.visible = confirm.visible
		if pledge_note.visible:
			y += _fit(pledge_note, 0, y, width)
		var height := maxf(332. + y, minf(732., fit.y / minf(1., fit.x)))
		if not confirm.visible:
			height = maxf(332. + y, minf(196. + y + story_height, 780.))
		if gift.visible:
			height = maxf(height, 196. + y + story_height)
		var body_height := height - 196. - y
		panel.custom_minimum_size = Vector2(width, story_height)
		_place(scroll, sheet.MARGIN, 102, width + 20, body_height)
		_place(pledge_rows, sheet.MARGIN, 106 + body_height, width, y)
		sheet.height = height
		sheet.size = Vector2(sheet.WIDTH, height)
		_place(confirm if confirm.visible else farewell, 22, height - 72, sheet.WIDTH - 44, 50)
		_place_page(view)
		sheet.queue_redraw()
		return
	gift.visible = not gift.text.is_empty()
	if gift.visible:
		y += _fit(gift, 0, y + 4, width) + 12
	follow_up.visible = not follow_up.text.is_empty()
	if follow_up.visible:
		y += _fit(follow_up, 0, y + 4, width) + 12
	panel.custom_minimum_size = Vector2(width, y)
	var minimum_scale := minf(fit.x, .92) if compact else fit.x
	if not compact and card.replies.size() >= 3:
		minimum_scale = minf(minimum_scale, .94)
	elif not compact and card.replies.size() == 2:
		minimum_scale = minf(minimum_scale, 1.08)
	if singing or card.get("brush") or str(card.get("dismiss", "")).get_slice(":", 0) in ["resident", "project"]:
		minimum_scale = minf(fit.x, 1.)
	var chrome_height := 196 if confirm.visible or farewell.visible or watch_action.visible else 132
	var body := minf(y, maxf(136, fit.y / minimum_scale - chrome_height))
	_place(scroll, sheet.MARGIN, 102, width + 20, body)
	sheet.height = body + chrome_height
	sheet.size = Vector2(sheet.WIDTH, sheet.height)
	if watch_action.visible and not farewell.visible:
		_place(watch_action, 22, sheet.height - 72, sheet.WIDTH - 44, 50)
	elif watch_action.visible:
		_place(watch_action, 22, sheet.height - 72, sheet.WIDTH - 202, 50)
		_place(farewell, sheet.WIDTH - 170, sheet.height - 72, 148, 50)
	elif reminder.visible:
		_place(reminder, 22, sheet.height - 72, 246, 50)
		_place(farewell, 278, sheet.height - 72, sheet.WIDTH - 300, 50)
	else:
		_place(confirm if confirm.visible else farewell, 22, sheet.height - 72, sheet.WIDTH - 44, 50)
	_place_page(view)
	sheet.queue_redraw()


func _answering_vow() -> bool:
	return not card.replies.is_empty() and card.replies[0].id.begins_with("vow:")


func _skipping_pledge() -> bool:
	return str(card.get("dismiss", "")).begins_with("unpledged:")


static func _path(id: String) -> bool:
	return id.begins_with("unpledged:") or id.begins_with("vow:") or id.begins_with("approach:") or id.begins_with("pledge:") or (id.begins_with("aid:") and not id.begins_with("aid:claim:") and not id.begins_with("aid:resume:"))


func _mark_choice() -> void:
	if pledge_rows.visible:
		scroll.scroll_vertical = 0
		gift.visible = card.get("approach", false) and not card.replies[0].get("payout") and not gift.text.is_empty()
		follow_up.hide()
		clue.add_theme_font_size_override("font_size", 16 if cursor >= 0 else 18)
		if card.get("approach"):
			location.text = card.place
			clue.text = card.clue
			question.text = card.question.trim_prefix(pledge_note.text).strip_edges()
			response.text = "" if card.replies[0].get("payout") else card.response
			if cursor >= 0 and card.replies[cursor].get("task"):
				location.text = replies[cursor].get_child(1).text
				clue.text = card.replies[cursor].task
		elif cursor >= 0 and card.replies[cursor].get("preview"):
			var details: String = card.replies[cursor].preview
			location.text = details.get_slice("\n", 0)
			clue.text = details.trim_prefix(location.text).strip_edges()
			question.text = ""
			response.text = ""
		elif confirm.visible:
			location.text = card.get("place", hero.get("homeland", ""))
			clue.text = card.clue
			question.text = card.question
			response.text = card.response
		_layout()
	confirm.disabled = selected.is_empty() or pending > 0
	confirm.text = "Choose trial or combat" if card.get("approach") else "Select a path above"
	if pledge_rows.visible:
		confirm.text = "Select a plan to review it" if card.get("approach") else "Select a pledge to compare rewards"
	elif _skipping_pledge():
		confirm.text = "Select an answer above"
	elif _answering_vow():
		confirm.text = "Choose an answer above"
	elif card.get("pilots"):
		confirm.text = "Select a pilot above"
	for i in card.replies.size():
		var picked: bool = i == cursor
		var button := replies[i]
		button.get_child(0).text = "›" if picked else str(i + 1)
		button.add_theme_stylebox_override("normal", chosen if picked else normal)
		button.add_theme_stylebox_override("hover", chosen if picked else hover)
		if picked:
			if not pledge_rows.visible:
				scroll.ensure_control_visible(button)
			confirm.text = "Confirm path %d" % (i + 1)
			var prize: String = button.get_child(2).text
			if _skipping_pledge():
				confirm.text = "Keep my options open" if selected == card.dismiss else "Confirm skipping both pledges"
			elif _answering_vow():
				confirm.text = "Confirm answer %d" % (i + 1)
			elif card.get("pilots"):
				confirm.text = "Send " + card.replies[i].label
			elif card.get("approach"):
				confirm.text = "Confirm " + card.replies[i].label.get_slice("·", 1).strip_edges().to_lower()
			elif pledge_rows.visible:
				confirm.text = "Confirm path %d    ·    %s" % [i + 1, prize.get_slice("·", 1).strip_edges()]
			elif prize:
				confirm.text += "    ·    " + prize
			if not touch:
				confirm.text += "    [Enter]"
			var font := confirm.get_theme_font("font")
			var pt := 16
			while pt > 13 and font.get_string_size(confirm.text, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > sheet.WIDTH - 62:
				pt -= 1
			confirm.add_theme_font_size_override("font_size", pt)


func _commit() -> void:
	if not visible or not confirm.visible or pending > 0 or selected.is_empty():
		return
	for reply in card.replies:
		if reply.id == selected:
			_submit(selected)
			return


func _submit_sheet() -> void:
	if sheet.accept.visible and not sheet.accept.disabled:
		if card.get("errand", {}).get("next_story"):
			var action := "track:opening:" + str(card.hero_id)
			handle_escape()
			ordered.emit(action)
		elif sheet.follow_up:
			_select_topic(sheet.follow_up)
		else:
			_choose(sheet.reward_index if sheet.picking else 0)


func _choose(i: int) -> void:
	if not visible or pending > 0 or card.is_empty() or i < 0 or i >= card.replies.size():
		return
	if card.replies[i].get("active", false):
		return
	var id: String = card.replies[i].id
	if sheet.visible and card.get("errand", {}).get("status", "") == "done":
		var offer := sheet.local_offer(id)
		if offer:
			_select_topic(offer)
			return
	if _skipping_pledge() and id == card.dismiss:
		handle_escape()
		return
	if card.get("pilots") or _path(id):
		cursor = -1 if pledge_rows.visible and selected == id else i
		selected = "" if cursor < 0 else id
		_mark_choice()
		return
	_submit(id)


func _select_topic(id: String) -> void:
	if not visible or not sheet.visible or pending > 0 or id == card.get("selected", ""):
		return
	for topic in card.get("topics", []):
		if topic.id == id and topic.status != "done":
			_submit("topic:" + id)
			return


func _ask_reminder() -> void:
	if visible and pending <= 0 and card.has("reminder"):
		_submit(card.reminder)


func _submit(id: String) -> void:
	reminder.disabled = true
	pending_topic = id.trim_prefix("topic:") if id.begins_with("topic:") else ""
	pending = 0.48
	sheet.set_pending(true)
	confirm.disabled = true
	set_process(true)
	for button in replies:
		button.disabled = true
	ordered.emit(id if id.begins_with("lesson:") else "reply:" + id)


func _process(delta: float) -> void:
	pending -= delta
	if pending <= 0:
		pending_topic = ""
		set_process(false)
		sheet.set_pending(false)
		reminder.disabled = false
		if not scroll.visible:
			return
		for i in card.get("replies", []).size():
			replies[i].disabled = card.replies[i].get("active", false)
		_mark_choice()


func _input(event: InputEvent) -> void:
	if not visible or not event is InputEventKey or not event.pressed:
		return
	get_viewport().set_input_as_handled()
	if event.echo:
		return
	if event.keycode == KEY_ESCAPE:
		handle_escape()
		return
	if pending > 0:
		return
	if event.keycode == KEY_R and reminder.visible:
		_ask_reminder()
		return
	if not scroll.visible:
		if event.keycode == KEY_M and not sheet.clue.is_empty():
			sheet.leave_or_locate()
		elif event.keycode in [KEY_TAB, KEY_UP, KEY_DOWN]:
			var back: bool = event.keycode == KEY_UP or (event.keycode == KEY_TAB and event.shift_pressed)
			sheet.cycle_topic(-1 if back else 1)
		elif event.keycode in [KEY_PAGEUP, KEY_PAGEDOWN]:
			sheet._turn(-1 if event.keycode == KEY_PAGEUP else 1)
		elif event.keycode == KEY_2 and card.get("replies") is Array and card.replies.size() == 2 and card.replies[1].id.begins_with("kit:"):
			_choose(1)
		elif not sheet.lead_buttons.is_empty() and event.keycode >= KEY_1 and event.keycode < KEY_1 + sheet.lead_buttons.size():
			_choose(event.keycode - KEY_1)
		elif sheet.picking and event.keycode in [KEY_1, KEY_2, KEY_3]:
			sheet.pick_reward(event.keycode - KEY_1)
		elif event.keycode in [KEY_ENTER, KEY_KP_ENTER] or (event.keycode == KEY_1 and card.errand.status != "offer"):
			if sheet.accept.visible:
				_submit_sheet()
			elif not sheet.lead_buttons.is_empty() and card.replies[0].id.begins_with("homecoming:"):
				_choose(0)
			elif event.keycode != KEY_1:
				handle_escape()
		return
	var count: int = card.replies.size()
	if count and event.keycode in [KEY_UP, KEY_DOWN]:
		var step := 1 if event.keycode == KEY_DOWN else -1
		for attempt in count:
			cursor = posmod(cursor + step, count) if cursor >= 0 else (0 if step > 0 else count - 1)
			if not card.replies[cursor].get("active", false):
				break
		if confirm.visible:
			selected = card.replies[cursor].id
		_mark_choice()
	elif event.keycode in [KEY_ENTER, KEY_KP_ENTER]:
		if confirm.visible:
			_commit()
		elif watch_action.visible or (count == 1 and scroll.visible and card.replies[0].id.get_slice(":", 0) in JOBS and not card.replies[0].get("active", false)):
			_choose(0)
		elif cursor >= 0:
			_choose(cursor)
		elif farewell.visible and (not count or card.get("quest")):
			handle_escape()
	elif event.keycode >= KEY_1 and event.keycode <= KEY_9:
		_choose(event.keycode - KEY_1)


func handle_escape() -> void:
	selected = ""
	cursor = -1
	if visible:
		if pending <= 0 and card.get("dismiss"):
			ordered.emit("reply:" + card.dismiss)
		elif pending <= 0 and card.get("replies") and card.replies[0].id.begins_with("aid:"):
			ordered.emit("reply:aid:" + card.hero_id + ":decline")
		elif sheet.visible and pending <= 0 and card.get("replies"):
			for reply in card.replies:
				if reply.id.ends_with(":decline"):
					ordered.emit("reply:" + reply.id)
					break
		sheet.face.texture = null
		speaker.erase("speaking")
		speaker.erase("listener")
		speaker = {}
		host.clear()
		hide()
		set_process(false)
		pending_topic = ""
		pending = 0
