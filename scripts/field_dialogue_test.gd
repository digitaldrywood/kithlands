extends SceneTree
## Exercise the actual dialogue controls without opening a player save.
const Council := preload("res://council.gd")
var panel := Council.new()
var actions := PackedStringArray()
var failed := 0


func check(ok: bool, what: String) -> void:
	if not ok:
		push_error(what)
		failed += 1


func _initialize() -> void:
	call_deferred("_run")


func check_copy(label: Label) -> void:
	if label.text:
		var needed := label.get_line_count() * label.get_line_height()
		check(label.size.y >= needed, "Clipped text: " + label.text)


func check_layout() -> void:
	check_copy(panel.clue)
	check_copy(panel.question)
	check_copy(panel.response)
	check_copy(panel.gift)
	var y := panel.question.get_rect().end.y
	check(panel.clue.get_rect().end.y <= panel.question.position.y, "overlapping paragraphs")
	if panel.response.text:
		check(y <= panel.response.position.y, "clipped response")
		y = panel.response.get_rect().end.y
	if panel.pledge_rows.visible:
		check(y <= panel.panel.custom_minimum_size.y, "missing story scroll range")
		check(panel.scroll.get_rect().end.y <= panel.pledge_rows.position.y, "story covers pledges")
		check(panel.pledge_rows.get_rect().end.y <= panel.confirm.position.y, "pledge covers confirmation")
		y = 0.
	for b in panel.replies:
		if b.visible:
			if panel.pledge_rows.visible:
				check(b.get_parent() == panel.pledge_rows, "pledge in scrolling text")
				check(b.get_rect().end.y <= panel.pledge_note.position.y, "pledge covers warning")
				if panel.card.get("approach"):
					check("XP" in b.get_child(2).text and b.get_child(3).visible, "missing plan rewards")
				else:
					check("Now" in b.get_child(2).text and "×1" in b.get_child(2).text, "unclear immediate gift")
			check(y <= b.position.y, "overlapping replies")
			check_copy(b.get_child(1))
			check_copy(b.get_child(2))
			var detail: Label = b.get_child(3)
			if detail.visible:
				check_copy(detail)
				check(detail.get_rect().end.y <= b.size.y, "preview overflows row")
				check(detail.position.y >= b.get_child(1).get_rect().end.y, "overlapping preview")
			y = b.get_rect().end.y
	if panel.gift.visible:
		check(y <= panel.gift.position.y, "overlapping reward")
		y = panel.gift.get_rect().end.y
	if not panel.pledge_rows.visible:
		check(y <= panel.panel.custom_minimum_size.y, "missing scroll range")
	var footer = panel.confirm if panel.confirm.visible else panel.farewell
	check(panel.scroll.get_rect().end.y <= footer.position.y, "overlapping action")
	check(footer.get_rect().end.y <= panel.sheet.height, "action outside frame")
	var size := root.get_visible_rect().size
	check(panel.sheet.size.y * panel.sheet.scale.y <= size.y, "panel taller than screen")
	check(panel.shade.color.a == 0 and panel.sheet.visible, "conversation blocks world")


func press(code: Key) -> void:
	var event := InputEventKey.new()
	event.keycode = code
	event.pressed = true
	panel._input(event)


func check_offer_levels() -> void:
	var sheet := panel.sheet
	var offer := {
		"name":"Old Tor", "quest":"Hoard of the lost watch", "selected":"cache",
		"clue":"Look under three lids.", "question":"Check three watch chests.",
		"topics":[
			{"id":"nettle","name":"A light in the ruins","status":"offer","level":3},
			{"id":"cache","name":"Hoard of the lost watch","status":"offer","level":5},
			{"id":"higher","name":"The last bell","status":"offer","level":8}
		],
		"errand":{"status":"offer","level":5},
		"replies":[{"id":"accept:cache","label":"Accept quest"}]
	}
	sheet.hero_level = 1
	sheet.present(offer, null, false)
	check("Try first" in sheet.rows[0].text and not sheet.rows[0].disabled, "missing easier topic")
	check("Hard" in sheet.rows[1].text and "Dangerous" in sheet.rows[2].accessibility_name, "missing offer risk")
	check(sheet.accept.text == "Accept anyway" and not sheet.accept.disabled, "hard offer blocked")
	offer.topics[0].status = "ready"
	sheet.present(offer, null, false)
	check("Try first" not in sheet.rows[0].text, "turn-in suggested as a new quest")
	sheet.hero_level = 5
	sheet.present(offer, null, false)
	check(sheet.accept.text == "Accept quest" and "Hard" not in sheet.rows[1].text, "stale risk at quest level")
	sheet.hero_level = 1
	offer.hero_id = ""
	offer.topics[0].status = "offer"
	panel.refresh({"council":offer})
	panel.show_dialogue()
	press(KEY_UP)
	check(panel.pending_topic == "nettle" and sheet.accept.disabled, "input enabled before server reply")
	panel.refresh({"council":offer, "level":2})
	check(sheet.accept.disabled, "level change unlocked pending reply")
	var other := offer.duplicate(true)
	other.selected = "nettle"
	other.errand.level = 3
	other.replies[0].id = "accept:nettle"
	panel.refresh({"council":other})
	check(not sheet.accept.disabled and not panel.pending_topic, "topic confirmation kept controls locked")
	press(KEY_DOWN)
	check(panel.pending_topic == "cache", "quick return ignored")
	panel.refresh({"council":offer})
	press(KEY_ENTER)
	check(panel.pending > 0. and not panel.pending_topic, "acceptance was not protected")
	panel.refresh({"combat":true})


func check_lead_sheet() -> void:
	var receipt := {
		"hero_id":"", "name":"Miner Linn", "quest":"A sharper edge", "clue":"The cable is loose.",
		"question":"The cart rolls free.", "replies":[{"id":"track:letter","label":"Track lead"}],
		"errand":{"status":"done","count":1,"goal":1,"gold":30,"xp":20,"work":"Level 1 · A bell beneath the river\nSpeak to Warden Elin · 28 m east"}
	}
	var sheet := panel.sheet
	sheet.present(receipt, null, false)
	for view in [Vector2(1280, 720), Vector2(820, 1180), Vector2(1087, 843)]:
		sheet.layout(view, true)
		check(sheet.column_heading.text == "Next lead" and not sheet.progress_label, "lead shows old progress")
		check(sheet.accept.text == "Track lead" and sheet.accept.visible, "missing lead action")
		check(sheet.position.y >= 0. and sheet.position.y + sheet.height * sheet.scale.y <= view.y + 1., "lead taller than view")
	receipt.topics = [{"id":"letter","name":"A bell beneath the river","status":"offer","level":1}]
	sheet.present(receipt, null, false)
	check(sheet.follow_up == "letter" and sheet.accept.text == "Ask about it", "local offer should open dialogue")
	receipt.errand.work = ""
	receipt.replies[0].label = receipt.topics[0].name
	receipt.replies.append({"id":"track:crossing","label":"Follow the river"})
	for key in [KEY_NONE, KEY_1, KEY_2]:
		var dialogue := Council.new()
		root.add_child(dialogue)
		var sent := []
		dialogue.ordered.connect(func(action): sent.append(action))
		dialogue.refresh({"council":receipt})
		dialogue.show_dialogue()
		var leads := dialogue.sheet.lead_buttons
		check(leads[0].accessibility_name.begins_with("Ask about "), "local lead should invite discussion")
		if key == KEY_NONE:
			leads[0].pressed.emit()
		else:
			var event := InputEventKey.new()
			event.keycode = key
			event.pressed = true
			dialogue._input(event)
		leads[1].pressed.emit()
		check(sent == ["reply:track:crossing" if key == KEY_2 else "reply:topic:letter"], "misdirected or repeated next lead")
		dialogue.free()
	receipt.replies.clear()
	sheet.present(receipt, null, false)
	check(sheet.column_heading.text == "Objectives" and sheet.progress_label != null and not sheet.accept.visible, "regular receipt inherited lead")
	sheet.hide()


func _speaker_framing() -> void:
	var people := preload("res://region_residents.gd").new()
	root.add_child(people)
	var host := panel.host
	for id in ["alden", "fenn", "rook", "mira", "vara", "brin", "kest", "oren", "sol"]:
		people._person(id, Vector3.ZERO, 1, "Trader")
		var entry: Dictionary = people.locals.back()
		var head: Node3D = entry.eyes.get_parent()
		var neutral := head.global_basis.transposed() * head.global_basis
		var scale_before := head.scale
		entry.speaking = true
		for tick in 360:
			entry.listener = Vector3(1.5 * sin(tick * .09), 2.7, 1.2)
			people._greet(entry, Vector3(1, 0, 1), tick / 60., 1. / 60.)
			check(neutral.is_equal_approx(head.global_basis.transposed() * head.global_basis), "%s face stretched while tracking a rider" % id)
		host.present(entry, false)
		check(host.head.scale.is_equal_approx(scale_before), "%s portrait inherited world scaling" % id)
		var camera := host.stage.get_camera_3d()
		var bounds := host.eyes.mesh.get_aabb()
		var width := bounds.size.x / camera.size
		check(width >= .28, "%s face fills only %.1f%% of the dialogue circle" % [id, width * 100.])
		var radius := 0.
		for tick in 100:
			host.elapsed = tick * .05
			if tick == 32:
				host.acknowledge()
			host._pose()
			for corner in 8:
				var point := host.eyes.to_global(bounds.get_endpoint(corner)) - camera.position
				radius = maxf(radius, Vector2(point.x, point.y).length() / camera.size)
		check(radius < .43, "%s expression reaches dialogue rim at %.3f" % [id, radius])
		host.clear()
		people.unload(id)
	people.queue_free()


func _blocked_sidestep() -> void:
	var people := preload("res://region_residents.gd").new()
	root.add_child(people)
	people.populate("kest", [{"id":"host","kind":"story","prop":"npc","model":"Courier","x":2.,"z":0.}], [])
	var host: Dictionary = people.locals[0]
	var actor: Node3D = host.rig
	actor.rotation.y = 0.
	var origin := actor.position
	var destination := origin + Vector3.RIGHT * 1.55
	var listener := origin + Vector3.BACK * 2.
	var blocked: Array[Rect2] = [people.visitor_bounds(origin), people.visitor_bounds(destination)]
	var clear: Array[Rect2] = []
	for hz: int in [30, 60, 120]:
		var dt := 1. / hz
		for phase: float in [.23, .49, .76]:
			host.speaking = true
			people.separate_speaker(host, origin, Vector3.RIGHT)
			var halt := roundi((1. + phase) * .38 * hz)
			var previous := {}
			var peak := 0.
			var parked := origin
			for frame in hz * 4:
				if frame == halt:
					parked = actor.position
				var waiting := frame >= halt and frame < halt + hz
				people._greet(host, listener, dt * frame, dt, blocked if waiting else clear)
				if waiting:
					check(actor.position.is_equal_approx(parked), "Blocked host kept moving")
				for key in ["heel_l", "heel_r"]:
					var marker: Vector4 = host.contact.ink.get_shader_parameter(key)
					var sole: Vector3 = host.contact.to_global(Vector3(marker.x, marker.z, marker.y))
					peak = maxf(peak, sole.distance_to(previous.get(key, sole)) * hz)
					previous[key] = sole
					if frame == halt + hz - 1:
						check(absf(marker.z) < .01, "Blocked speaker kept a foot raised")
			var label := "Blocked speaker %d Hz phase %.2f heel speed %.4f m/s" % [hz, phase, peak]
			print(label)
			check(peak < 4., label)
			check(actor.position.is_equal_approx(destination), "Blocked host did not resume")
			host.erase("speaking")
			for frame in hz * 3:
				people._greet(host, listener, dt * frame, dt)
			check(actor.position.is_equal_approx(origin) and not host.has("sidestep"), "Host did not return")
	people.free()


func _lock_speakers(card: Dictionary) -> void:
	var people := preload("res://region_residents.gd").new()
	root.add_child(people)
	var lock := preload("res://ninth_lock.gd")
	lock.staff(people, {"id":"amber_lock_dock", "x":246., "z":-150.})
	lock.staff(people, {"id":"amber_lock_records", "x":202., "z":-150.})
	var captain: Dictionary = people.locals.front()
	var clerk: Dictionary = people.locals.back()
	for still in [false, true]:
		panel.refresh({"council":card})
		panel.show_dialogue("amber_lock_lift", people.locals, still)
		check(panel.host.visible and panel.host.head.mesh == captain.body.get_node("Cowl").mesh, "missing Senn at the lift")
		check(panel.host.is_processing() != still, "remote portrait ignored motion preference")
		if not still:
			panel.host._process(.2)
			panel.host.acknowledge()
		check(panel.speaker.is_empty() and not captain.has("speaking") and not captain.has("speech") and not captain.has("reply_time"), "remote portrait disturbed dock resident")
		panel.handle_escape()
		for resident in [captain, clerk]:
			var site := "amber_lock_dock" if resident == captain else "amber_lock_records"
			panel.refresh({"council":card})
			panel.show_dialogue(site, people.locals, still)
			check(resident.get("talk_site") == site and resident.get("speaking", false), "missing speaker at " + site)
			check(panel.host.visible and panel.host.head.mesh == resident.body.get_node("Cowl").mesh, "wrong portrait at " + site)
			panel.handle_escape()
			check(not resident.has("speaking") and not panel.host.stage, "unreleased portrait at " + site)
	people.free()


func _run() -> void:
	root.add_child(panel)
	_speaker_framing()
	_blocked_sidestep()
	check_offer_levels()
	check_lead_sheet()
	panel.ordered.connect(func(id): actions.append(id))
	var card := {
		"dismiss":"pledge:kest:decline", "hero_id":"kest", "name":"Scout Yara", "place":"The High Pines",
		"clue":"A broken branch points north. A second trail turns toward the village. ".repeat(3),
		"question":"How will the lost patrol find the way back?",
		"response":"", "reward":"Rare material + local quest", "solved":false,
		"replies":[
			{"id":"pledge:kest:0","preview":"Follow the winding trail through the old forest. ".repeat(3), "label":"Hang white ribbons above the trail  ·  Sunfibre"},
			{"id":"pledge:kest:1","label":"Leave a scent trail for the hounds  ·  Dewheart"}
		]
	}
	var compact := card.duplicate(true)
	compact.clue = "Three identical packs turned up along the north trail. One belongs to the missing scout."
	compact.question = "How should we mark the trail for a safe return to the village?"
	compact.replies[0].preview = "White ribbons · Follow the trees"
	compact.replies[1].preview = "After the guardian  ·  Scent marks\nFollow the hounds\nFirst try  ·  Leaf compost ×2  ·  Farming practice +4\nAfter repair  ·  Leaf compost ×1  ·  Farming practice +2\nFirst contract · Ash rake +0.4s warning\nAll dodge · +11 mana each once\nBond · Lv 3 · Ash in the schoolyard\nRescue allies  ·  Orchard pupils (Witness)"
	var pilots: Dictionary = card.duplicate(true)
	pilots.erase("dismiss")
	pilots.pilots = true
	pilots.replies = [
		{"id":"lock:0:alden", "label":"Alden", "preview":"Cistern crew · Care\n2 guards · +1 aid · Flax ×2"},
		{"id":"lock:0:rook", "label":"Rook", "preview":"Orchard pupils · Witness\n3 guards · +0 aid · Timber ×1"}
	]
	panel.refresh({"council":pilots})
	panel.show_dialogue()
	press(KEY_ENTER)
	press(KEY_1)
	check(actions.is_empty() and "Send Alden" in panel.confirm.text, "preview pilot before dispatch")
	panel.handle_escape()
	panel.show_dialogue()
	press(KEY_ENTER)
	check(actions.is_empty() and panel.confirm.disabled, "cancel pilot without committing")
	panel.replies[0].pressed.emit()
	press(KEY_2)
	check(actions.is_empty() and "Send Rook" in panel.confirm.text, "switch pilot before dispatch")
	press(KEY_ENTER)
	press(KEY_ENTER)
	check(actions == PackedStringArray(["reply:lock:0:rook"]), "dispatch selected pilot once")
	panel.handle_escape()
	actions.clear()
	var training := {
		"dismiss":"resident:alden:decline", "hero_id":"alden", "name":"Ferryman Ivo",
		"place":"Kingfisher Weir", "clue":"One knot for every family. Tonight your knot held.",
		"question":"Mill Warden training • Choose one technique. Return here to change it.",
		"response":"Choose a technique below.", "solved":true, "reward":"Amber sunrise of the Kingfisher",
		"replies":[
			{"id":"lesson:alden:warden:0", "label":"Hold the ford   ·   Block 1 more while guarded"},
			{"id":"lesson:alden:warden:1", "label":"Broad arc   ·   +2 primary strike damage"},
		],
	}
	var previous_size := root.size
	var previous_touch := panel.touch
	for size in [Vector2i(1280, 720), Vector2i(1024, 768), Vector2i(840, 1080)]:
		root.size = size
		for touch in [false, true]:
			panel.touch = touch
			panel.refresh({"council":training})
			panel.show_dialogue()
			await process_frame
			check_layout()
			check(panel.gift.get_rect().end.y <= panel.scroll.size.y + 1., "hidden training reward at %s touch %s" % [size, touch])
			check(panel.replies[1].size.y * panel.sheet.scale.y >= 44., "small training choice at %s" % size)
			panel.refresh({"council":compact})
			panel.show_dialogue()
			await process_frame
			check_layout()
			check(panel.panel.custom_minimum_size.y <= panel.scroll.size.y + 1., "short paths scroll at %s touch %s" % [size, touch])
			var pixels: float = size.y / root.get_visible_rect().size.y * panel.sheet.scale.y
			check(panel.sheet.scale.x >= .92, "path text too small")
			if touch:
				check(panel.confirm.size.y * pixels >= 44., "small touch target at %s" % size)
			var previous := panel.replies[1].get_global_rect()
			press(KEY_2)
			check(panel.location.text + "\n" + panel.clue.text == compact.replies[1].preview, "Show second path details")
			check(panel.panel.custom_minimum_size.y <= panel.scroll.size.y + 1., "long path scrolls at %s touch %s" % [size, touch])
			check(panel.clue.get_rect().end.y <= panel.scroll.size.y, "Final consequence clipped")
			check(panel.pledge_note.visible and not panel.confirm.disabled, "Confirm only after reviewing a pledge")
			press(KEY_1)
			check(panel.location.text == compact.replies[0].preview, "Show first path details")
			check(previous == panel.replies[1].get_global_rect(), "Path changed position")
			press(KEY_1)
			check(panel.clue.text == compact.clue and panel.confirm.disabled, "Reread the question")
			panel.handle_escape()
			check(actions == PackedStringArray(["reply:pledge:kest:decline"]), "close pledge without committing")
			actions.clear()
	panel.touch = previous_touch
	root.size = previous_size
	panel.refresh({"council":card})
	panel.show_dialogue()
	await process_frame
	check_layout()
	check(panel.confirm.disabled, "wait for selection")
	press(KEY_ENTER)
	check(actions.is_empty() and panel.selected.is_empty(), "Enter requires a path")
	press(KEY_UP)
	check(panel.cursor == 1 and panel.selected == "pledge:kest:1", "wrap up")
	press(KEY_DOWN)
	check(panel.cursor == 0 and panel.selected == "pledge:kest:0", "wrap down")
	check(actions.is_empty() and "Sunfibre" in panel.confirm.text, "change selection")
	panel.handle_escape()
	check(actions == PackedStringArray(["reply:pledge:kest:decline"]), "dismiss preview once")
	actions.clear()
	panel.show_dialogue()
	panel._commit()
	check(actions.is_empty() and panel.selected.is_empty(), "leave without choosing")
	press(KEY_UP)
	press(KEY_KP_ENTER)
	press(KEY_DOWN)
	press(KEY_ENTER)
	check(panel.cursor == 1, "held selection during pending request")
	check(actions == PackedStringArray(["reply:pledge:kest:1"]), "confirm once")
	panel.handle_escape()
	card = card.duplicate(true)
	check(panel._path("aid:kest:1") and not panel._path("aid:claim:kest"), "only route choices require confirmation")
	card.erase("dismiss")
	card.replies = [{"id":"aid:kest:1", "label":"Find the boat · Timber"}]
	panel.refresh({"council":card})
	panel.show_dialogue()
	panel._choose(0)
	panel.refresh({"combat":true})
	panel._commit()
	check(actions.size() == 1 and not panel.visible, "combat cancels review")
	panel.refresh({"council":card})
	panel.show_dialogue()
	panel._choose(0)
	press(KEY_ESCAPE)
	panel.handle_escape()
	check(actions.size() == 2 and actions[-1] == "reply:aid:kest:decline", "dismiss guide once")
	var plan := compact.duplicate(true)
	plan.approach = true
	plan.dismiss = "approach:kest:decline"
	plan.reward = ""
	plan.replies = [
		{"id":"approach:kest:aid", "label":"Free the hounds  ·  Trial", "preview":"One fewer wave in local contracts", "task":"Open the corral gate.", "payout":"Trial   13 XP • +5 mastery unaided"},
		{"id":"approach:kest:watch", "label":"Defend the trail  ·  Combat", "preview":"Fern ×1 per local contract", "task":"Guard the trail.", "payout":"Combat   13 XP + 6 rested • loot"},
	]
	plan.question = "Confirm to lock your choice for this run. Close to decide later."
	panel.refresh({"council":plan})
	panel.show_dialogue()
	await process_frame
	check_layout()
	press(KEY_ENTER)
	press(KEY_2)
	check(actions.size() == 2 and "Confirm combat" in panel.confirm.text, "combat requires confirmation")
	check(panel.clue.text == plan.replies[1].task and panel.response.text == "", "combat preview")
	for size in [Vector2(940, 540), Vector2(390, 844), Vector2(844, 390), Vector2(1280, 720)]:
		panel._layout(size)
		check_layout()
		check(panel.scroll.size.y >= 135., "no space for instructions")
		check(panel.confirm.get_global_rect().end.y <= size.y, "offscreen confirmation")
	panel._choose(1)
	check(panel.clue.text == plan.clue and panel.confirm.disabled, "restore the plan question")
	press(KEY_ESCAPE)
	check(actions.size() == 3 and actions[-1] == "reply:approach:kest:decline", "leave plan undecided")
	panel.show_dialogue()
	press(KEY_2)
	press(KEY_1)
	check(actions.size() == 3 and "Confirm trial" in panel.confirm.text, "switch plans before committing")
	press(KEY_ENTER)
	press(KEY_ENTER)
	check(actions.size() == 4 and actions[-1] == "reply:approach:kest:aid", "commit guardian plan once")
	panel.handle_escape()
	card.replies = [{"id":"kest-0", "label":"The bird has seen her prey"}]
	panel.refresh({"council":card})
	panel.show_dialogue()
	panel._choose(0)
	check(actions[-1] == "reply:kest-0", "ordinary reply stays direct")
	panel.handle_escape()
	card = card.duplicate(true)
	card.solved = true
	card.response = "Try the practice yard beyond the tower."
	card.replies = [{"id":"lesson:kest:abc:1", "label":"Train the falcon"}]
	panel.refresh({"council":card})
	panel.show_dialogue()
	press(KEY_ENTER)
	check(panel.visible and panel.cursor == -1, "Enter does not dismiss offered lessons")
	press(KEY_DOWN)
	press(KEY_ENTER)
	check(actions[-1] == "lesson:kest:abc:1", "lesson stays direct")
	card = card.duplicate(true)
	card.replies = null
	card.follow_up = "Next  ·  Recover the key\nAfter the guardian  ·  The signal\nLight the beacon"
	card.reward = "Brass token"
	card.response = "The route is safe. ".repeat(8)
	panel.refresh({"council":card})
	await process_frame
	check_layout()
	check(panel.farewell.visible and not panel.confirm.visible and panel.card.replies.is_empty(), "resolved state")
	check(panel.follow_up.visible and panel.follow_up.text == card.follow_up, "Show the pledge handoff")
	check(panel.follow_up.position.y >= panel.gift.get_rect().end.y, "Keep next action below the gift")
	panel._process(.6)
	press(KEY_KP_ENTER)
	check(not panel.visible, "keypad farewell")
	var cart := card.duplicate(true)
	cart.solved = false
	cart.erase("dismiss")
	cart.replies = [{"id":"toll:toll_pier_slip_cart:leave", "label":"Leave"}]
	for count in [1, 2]:
		panel.refresh({"council":cart.duplicate(true)})
		panel.show_dialogue()
		check(not panel.farewell.visible, "one exit at the cart")
		panel._choose(count - 1)
		check(actions[-1] == "reply:toll:toll_pier_slip_cart:leave", "the cart exit works")
		panel.handle_escape()
		cart.replies.push_front({"id":"toll:toll_pier_slip_cart:order", "label":"Order supplies"})
	card.erase("follow_up")
	var report := card.duplicate(true)
	report.solved = false
	report.dismiss = "vow:kest:decline"
	report.replies = [{"id":"vow:kest:0", "label":"Left"}, {"id":"vow:kest:1", "label":"Right"}]
	actions.clear()
	panel.refresh({"council":report})
	panel.show_dialogue()
	await process_frame
	check(panel.confirm.disabled and "smaller reward" in panel.response.text, "Explain stakes before answering")
	panel._choose(0)
	press(KEY_2)
	check(actions.is_empty() and "Confirm answer 2" in panel.confirm.text, "Revise a report before sending")
	panel.handle_escape()
	check(actions == PackedStringArray(["reply:vow:kest:decline"]), "Leave without reporting")
	panel.show_dialogue()
	press(KEY_ENTER)
	press(KEY_1)
	press(KEY_ENTER)
	press(KEY_ENTER)
	check(actions == PackedStringArray(["reply:vow:kest:decline", "reply:vow:kest:0"]), "Submit one reviewed answer")
	panel.handle_escape()
	var people := preload("res://region_residents.gd").new()
	root.add_child(people)
	people.populate("kest", [{"id":"host","kind":"story","prop":"npc","model":"Courier","x":2.,"z":0.}], [])
	people.townsfolk("Trader", Vector3.RIGHT, "neighbor")
	for frame in 60:
		people._receive(people.locals[0], Vector3(4., 0., 0.), frame / 60., 1. / 60.)
	check(people.locals[0].has("legs"), "host did not turn toward visitor")
	var original: Node3D = people.locals[0].body.get_node("Cowl")
	var field_pose := original.transform
	card = card.duplicate(true)
	card.erase("quest")
	card.clue = "A watch fire burns beside the bridge."
	card.response = "Pledges are optional."
	card.solved = false
	card.replies = [{"id":"detour:kest:accept", "label":"Accept quest"}]
	_lock_speakers(card)
	panel.refresh({"council":card})
	for still in [false, true]:
		people.locals[0].eyes.set_blend_shape_value(1, .9)
		panel.show_dialogue("host", people.locals, still)
		await process_frame
		check_layout()
		check(panel.farewell.text == "Farewell", "leave a conversation")
		check(people.locals[0].get("speaking", false) and not people.locals.back().get("speaking", false), "only the selected host should pause")
		check(panel.host.visible and panel.host.is_processing() != still, "resident motion preference")
		check(panel.host.head != original and panel.host.head.mesh == original.mesh, "resident geometry")
		check(panel.sheet.face.texture == panel.host.texture, "live speaker portrait")
		check(panel.host.eyes.get_blend_shape_value(1) < .2, "portrait inherited work focus")
		check(people.locals[0].eyes.get_blend_shape_value(1) > .89, "portrait changed field focus")
		if not still:
			check(panel.host.spoken_line == card.clue, "host missed opening clue")
			panel.host._process(.28)
			var changed := card.duplicate(true)
			changed.selected = "bridge"
			changed.clue = "Wait, can you see the smoke?"
			panel.refresh({"council":changed})
			check(panel.host.spoken_line == changed.clue and panel.host.started == panel.host.elapsed, "topic change left old speech playing")
			var start: float = panel.host.started
			panel.host._process(.15)
			panel.refresh({"council":changed,"level":3})
			check(panel.host.started == start, "same dialogue restarted speech")
			panel.host.elapsed = 3.6 + panel.host.phase * .18 - .345
			panel.host._pose()
			check(panel.host.eyes.get_blend_shape_value(0) > .99, "missing blink")
			for i in [2, 3]:
				check(panel.host.eyes.get_blend_shape_value(i) < .01, "glance during blink")
			panel.host.elapsed = 1.
			panel.host._pose()
			check(panel.host.eyes.get_blend_shape_value(1) > .4, "listening focus")
		var initial: Transform3D = panel.host.head.transform
		var answer := card.duplicate(true)
		answer.solved = true
		answer.response = "Good, they saw us."
		answer.replies = []
		panel.refresh({"council":answer})
		check(panel.host.spoken_line == ("" if still else answer.response), "host missed reply or ignored reduced motion")
		if still:
			check(panel.host.answered < 0. and panel.host.head.transform == initial, "still portrait reacted")
		else:
			panel.host._process(.25)
			check(panel.host.head.rotation.x > .13, "missing reply nod")
			panel.host._process(.55)
			check(absf(panel.host.head.rotation.x) < .04, "reply nod did not settle")
			check(panel.host.eyes.get_blend_shape_value(1) < .01, "reply focus did not settle")
		panel.speaker.listener = Vector3(4., 2., 0.)
		var view: WeakRef = weakref(panel.host.stage)
		panel.handle_escape()
		await process_frame
		check(not view.get_ref() and not panel.host.texture, "resident viewport released")
		check(not people.locals[0].get("speaking", false), "resident still waiting after farewell")
		check(not people.locals[0].has("listener"), "resident tracking after farewell")
		check(original.transform == field_pose, "resident pose unchanged")
		panel.refresh({"council":card})
	card = card.duplicate(true)
	card.quest = "The wind census"
	card.replies = [{"id":"detour:kest:claim", "label":"Complete quest"}]
	panel.refresh({"council":card})
	panel.show_dialogue("other", people.locals)
	check(panel.farewell.text == "Farewell", "leave active quest")
	check(not panel.host.visible and not panel.host.stage, "missing host uses plain banner")
	panel.refresh({"combat":true})
	check(not panel.visible, "combat dismisses conversation")
	panel.refresh({"council":card})
	panel.show_dialogue("host", people.locals)
	check(people.locals[0].get("speaking", false), "missing speaker before combat")
	var host_rig: Node3D = panel.speaker.rig
	var initial_host := host_rig.global_position
	panel.separate_speaker(initial_host + Vector3.RIGHT, Vector3.RIGHT)
	check(host_rig.global_position == initial_host, "moved a separate speaker")
	people.speaker_clearance({["Coral", 0]: [Transform3D(Basis.IDENTITY, initial_host + Vector3.RIGHT * 1.55)]}, {"Coral": BoxMesh.new()})
	var host: Dictionary = people.locals[0]
	panel.handle_escape()
	var crowd: Array[Rect2] = [people.visitor_bounds(initial_host), people.visitor_bounds(initial_host + Vector3.LEFT * 1.55)]
	for frame in 140:
		people._greet(host, initial_host, frame / 60., 1. / 60., crowd)
	check(host_rig.global_position.distance_to(initial_host) > 1.4, "hidden host before dialogue")
	check(absf(host_rig.global_position.z - initial_host.z) > .5, "host ignored crowd or coral")
	var apart := host_rig.global_position
	panel.refresh({"council":card})
	panel.show_dialogue("host", people.locals)
	panel.separate_speaker(initial_host, Vector3.FORWARD)
	check(host_rig.global_position == apart, "host shifted again for conversation")
	panel.handle_escape()
	for frame in 140:
		people._greet(host, initial_host + Vector3.RIGHT * 3., 3. + frame / 60., 1. / 60.)
	check(host_rig.global_position.is_equal_approx(initial_host), "host did not return after greeting")
	panel.refresh({"council":card})
	panel.show_dialogue("host", people.locals)
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup("bay"), "missing mounted visitor")
	mount.position = initial_host + Vector3(-.78, 0., -1.)
	mount.advance(1. / 60., Vector3.ZERO)
	for hz: int in [30, 60, 120]:
		var dt := 1. / hz
		for interrupted in [false, true]:
			panel.separate_speaker(initial_host, Vector3.RIGHT)
			check(host_rig.global_position == initial_host, "speaker teleported on greeting")
			var last := initial_host
			var peak := 0.
			var slip := 0.
			var lifts := Vector2.ZERO
			var previous := {}
			for frame in int(hz * (.35 if interrupted else 2.)):
				people._receive(host, initial_host, frame * dt, dt)
				people._ground(host, initial_host)
				var support := INF
				for i in 2:
					var marker: Vector4 = host.contact.ink.get_shader_parameter("heel_l" if i == 0 else "heel_r")
					var at: Vector3 = host.contact.to_global(Vector3(marker.x, 0., marker.y))
					lifts[i] = maxf(lifts[i], marker.z)
					if absf(marker.z) < .012:
						support = minf(support, at.distance_to(previous.get(i, at)) * hz)
					previous[i] = at
				if last != host_rig.global_position:
					slip = maxf(slip, support)
				panel.separate_speaker(initial_host, Vector3.FORWARD)
				peak = maxf(peak, last.distance_to(host_rig.global_position) * hz)
				last = host_rig.global_position
			check(last.x < initial_host.x and is_equal_approx(last.z, initial_host.z), "speaker crossed coral or changed sides")
			if interrupted:
				panel.refresh({"combat":true})
			else:
				check(last.distance_to(initial_host) > 1.4, "host hidden inside visitor")
				print("Speaker %d Hz speed %.3f slip %.3f lift %s" % [hz, peak, slip, lifts])
				check(slip < .12 and minf(lifts.x, lifts.y) > .025, "speaker foot contact")
				panel.handle_escape()
			check(host_rig.global_position == last, "speaker teleported on dismissal")
			var visitors: Array[Rect2] = [people.visitor_bounds(initial_host)]
			var nearest := last.distance_to(initial_host)
			for frame in hz * 2:
				people._greet(host, initial_host, 2. + frame * dt, dt, visitors)
				peak = maxf(peak, last.distance_to(host_rig.global_position) * hz)
				last = host_rig.global_position
				nearest = minf(nearest, last.distance_to(initial_host))
			check(nearest > (.30 if interrupted else 1.4), "speaker walked into visitor")
			check(last.distance_to(initial_host) > 1.4 and last.distance_to(initial_host) < 1.6, "speaker waiting out of reach")
			var waiting := last
			if not interrupted:
				panel.refresh({"council":card})
				panel.show_dialogue("host", people.locals)
				panel.separate_speaker(initial_host, Vector3.FORWARD)
				check(panel.visible and host.has("speaking"), "waiting speaker unavailable")
				for frame in hz:
					people._greet(host, initial_host, 4. + frame * dt, dt, visitors)
				check(host_rig.global_position.is_equal_approx(waiting), "speaker moved on renewed conversation")
				panel.handle_escape()
			var away := initial_host + Vector3.RIGHT * 2.
			visitors.assign([people.visitor_bounds(away), people.visitor_bounds(initial_host + Vector3.LEFT * .78)])
			for frame in hz:
				people._greet(host, away, 5. + frame * dt, dt, visitors)
			check(host_rig.global_position.is_equal_approx(waiting), "speaker passed through companion")
			visitors.assign([people.visitor_bounds(away), people.visitor_bounds(mount.position)])
			mount.append_footprint(visitors)
			for frame in hz:
				people._greet(host, away, 6. + frame * dt, dt, visitors)
			check(host_rig.global_position.is_equal_approx(waiting), "speaker passed through mount")
			visitors.assign([people.visitor_bounds(away)])
			for frame in roundi(.76 * hz):
				people._greet(host, away, 7. + frame * dt, dt, visitors)
				peak = maxf(peak, last.distance_to(host_rig.global_position) * hz)
				last = host_rig.global_position
			var between := last
			check(between.distance_to(waiting) > .7 and between.distance_to(initial_host) > .7, "speaker did not start returning")
			visitors.assign([people.visitor_bounds(initial_host), people.visitor_bounds(waiting)])
			for frame in hz:
				people._greet(host, initial_host, 8. + frame * dt, dt, visitors)
			check(host_rig.global_position.is_equal_approx(between), "trapped speaker backed into companion")
			visitors.assign([people.visitor_bounds(away)])
			for frame in hz * 2:
				people._greet(host, away, 9. + frame * dt, dt, visitors)
				peak = maxf(peak, last.distance_to(host_rig.global_position) * hz)
				last = host_rig.global_position
			check(peak < 2.6, "speaker speed %.2f at %d Hz" % [peak, hz])
			check(last.is_equal_approx(initial_host) and not host.has("sidestep"), "speaker displaced after dismissal")
			panel.refresh({"council":card})
			panel.show_dialogue("host", people.locals)
	mount.free()
	host.obstacles = [Rect2(-5., -5., 10., 10.)]
	panel.separate_speaker(initial_host, Vector3.RIGHT)
	for frame in 100:
		people._receive(host, initial_host, frame / 60., 1. / 60.)
	check(host_rig.global_position == initial_host, "speaker stepped into a blocked lane")
	host.obstacles = []
	var visitor: Node3D = load("res://assets/hero.glb").instantiate()
	root.add_child(visitor)
	var bones := preload("res://field_skeleton.gd").new()
	visitor.add_child(bones)
	bones.setup(visitor)
	visitor.position = Vector3(4., 0., 0.)
	var standing := bones.face_position()
	visitor.position.y += 1.25
	panel.speaker.listener = bones.face_position()
	check(is_equal_approx(panel.speaker.listener.y - standing.y, 1.25), "listener missed saddle height")
	for frame in 60:
		people._receive(panel.speaker, Vector3(0., 0., 2.), 1. + frame / 60., 1. / 60.)
	check(original.global_basis.z.normalized().y > .25, "speaker missed raised visitor")
	var trader: Dictionary = people.locals.back()
	var merchant_head: Node3D = trader.body.get_node("Cowl")
	var customer: Vector3 = trader.rig.position + Vector3.BACK * 2.
	visitor.position = customer + Vector3.UP * 1.25
	people.visitor_face = bones.face_position()
	trader.greeted = 2.
	for frame in 60:
		people._receive(trader, customer, 2. + frame / 60., 1. / 60.)
	check(merchant_head.global_basis.z.normalized().y > .32, "trader greeted the saddle instead of the rider")
	for frame in 120:
		people._receive(trader, customer, 3. + frame / 60., 1. / 60.)
	check(merchant_head.global_basis.z.normalized().y > .32, "trader lost raised visitor at the counter")
	visitor.position = customer - Vector3.UP * .58
	people.visitor_face = bones.face_position()
	var previous_pitch := merchant_head.rotation.x
	for frame in 60:
		people._receive(trader, customer, 5. + frame / 60., 1. / 60.)
		check(absf(angle_difference(previous_pitch, merchant_head.rotation.x)) < .09, "trader snapped during dismount")
		previous_pitch = merchant_head.rotation.x
	check(merchant_head.global_basis.z.normalized().y < -.1, "trader missed shorter visitor")
	people.visitor_face += Vector3.BACK * 6.
	for frame in 60:
		people._receive(trader, customer + Vector3.BACK * 6., 6. + frame / 60., 1. / 60.)
	check(not trader.has("inclination") and not trader.has("listener") and not trader.has("glance"), "trader kept tracking after departure")
	visitor.free()
	panel.refresh({"combat":true})
	check(not people.locals[0].get("speaking", false), "combat left resident waiting")
	check(not people.locals[0].has("listener"), "resident tracking during combat")
	var curtain := preload("res://story_curtain.gd").new()
	root.add_child(curtain)
	var camp := {"roster":[{"id":"alden", "name":"Rowan", "title":"Warden"}]}
	var start := camp.duplicate(true)
	start.story = {"id":"alden", "name":"The First Watch", "description":"At the mill.", "objective":"Meet Elin"}
	curtain.refresh(camp)
	curtain.refresh(start)
	check(curtain.visible, "chapter introduction")
	var wheel := InputEventMouseButton.new()
	wheel.pressed = true
	wheel.button_index = MOUSE_BUTTON_WHEEL_DOWN
	curtain._input(wheel)
	check(curtain.visible, "scroll skipped introduction")
	curtain.refresh(camp)
	check(not curtain.visible, "return to camp dismisses introduction")
	var pending := start.duplicate(true)
	pending.story.choice_site = "mill"
	pending.story.choice_name = "Lock tender Ada"
	pending.guidance = "@story"
	pending.quest_hosts = {"mill": "pledge"}
	var locations := []
	curtain.locate_choice.connect(func(id): locations.append(id))
	curtain.refresh(pending)
	check(curtain.locate.visible and curtain.decision.text.contains("Lock tender Ada"), "pledge on return")
	check(curtain.duration > curtain.LENGTH and curtain.objective.text == "Meet Elin", "preserve next task")
	curtain.refresh({"story":pending.story, "combat":true})
	curtain.locate.pressed.emit()
	check(not curtain.visible and not locations, "combat cancels pending location")
	curtain.refresh(camp)
	pending.quest_hosts.mill = "approach"
	curtain.refresh(pending)
	check(curtain.decision.text.contains("Trial or combat"), "guardian on return")
	curtain.refresh(start)
	curtain.locate.pressed.emit()
	check(not curtain.visible and not locations, "dismiss expired choice")
	curtain.refresh(camp)
	curtain.refresh(pending)
	curtain.locate.pressed.emit()
	check(not curtain.visible and locations == ["mill"], "map the pending decision")
	curtain.refresh(camp)
	pending.guidance = "detour_alden"
	curtain.refresh(pending)
	check(not curtain.locate.visible and curtain.duration == curtain.LENGTH, "detour kept separate")
	curtain.refresh(camp)
	start.contract_id = "alden"
	curtain.refresh(start)
	check(curtain.visible, "contract introduction")
	for code in [KEY_J, KEY_R, KEY_B, KEY_C, KEY_I, KEY_K, KEY_M, KEY_T, KEY_SLASH, KEY_QUESTION, KEY_1, KEY_F, KEY_ESCAPE]:
		curtain.refresh(camp)
		curtain.refresh(start)
		var press := InputEventKey.new()
		press.keycode = code
		press.pressed = true
		root.push_input(press)
		check(not curtain.visible, "dismiss introduction with " + press.as_text())
		check(root.is_input_handled() == (code in [KEY_1, KEY_F, KEY_ESCAPE]), "route " + press.as_text())
	curtain.refresh(camp)
	curtain.refresh(start)
	var guide_key := InputEventKey.new()
	guide_key.keycode = KEY_SLASH
	guide_key.shift_pressed = true
	guide_key.pressed = true
	root.push_input(guide_key)
	check(not curtain.visible and not root.is_input_handled(), "Pass Shift and slash to the field guide")
	curtain.refresh(camp)
	curtain.refresh(start)
	var quick_order := InputEventKey.new()
	quick_order.keycode = KEY_B
	quick_order.pressed = true
	quick_order.shift_pressed = true
	root.push_input(quick_order)
	check(root.is_input_handled() and not curtain.visible, "do not issue a boss order on dismissal")
	curtain.refresh(camp)
	check(not curtain.visible, "return to camp keeps controls available")
	curtain.queue_free()
	people.queue_free()
	panel.queue_free()
	await process_frame
	print("Dialogue failures: ", failed)
	quit(1 if failed else 0)
