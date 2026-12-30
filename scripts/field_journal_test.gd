extends SceneTree
## Test selection without network requests or player profiles.
const Journal := preload("res://field_journal.gd")
const Equipment := preload("res://equipment.gd")


class JournalBook extends "res://satchel_theme.gd":
	var state := {}
	var route_id := ""


class Tracker:
	signal journal
	signal show_map
	signal locate_choice(id: String)
	var steps := {"visible":false}

	func _button(button: Button, callback: Callable) -> void:
		button.pressed.connect(callback)
	signal ordered(id: String)

	var info := {"leader": 0, "party": [{"x": 1, "z": 2}], "combat": false}
	var tracked := {"id": "one", "action": "use:inn", "done": false}
	var sites := {"inn": {"x": -2, "z": 6}}
	var collapsed := false
	var options := []
	var touch := false

	func _place(button: Button, _x, _y, _w, _h, _tip) -> void:
		button.show()


class Page:
	signal formation_requested(shape: String)
	signal locate_service(id: String)
	signal ordered(action: String)
	signal locate_clue(site: Dictionary)
	var items := {}
	var selection := ""
	var search_areas := {}
	var route_id := ""
	var state := {}
	var action := ""
	var alternate := ""
	var alternate_label := ""
	var chapter := ""
	var enabled := true
	var page := "quests"
	var trade := ""
	var comparing_reward := false
	var closed := false

	func handle_escape() -> void:
		closed = true

	func _story() -> Dictionary:
		return state.get("story", {})

	func _quest_prize(piece: Dictionary) -> String:
		return piece.name

	func show_trade(name: String) -> void:
		trade = name

	func _hero(id: String) -> Dictionary:
		for hero in state.get("roster", []):
			if hero.id == id:
				return hero
		return {"name": id.capitalize()}

	func _array(key: String) -> Array:
		return state.get(key, [])

	func _chapter(id: String, _label: String) -> void:
		chapter = id

	func _alternate(id: String, label: String) -> void:
		alternate = id
		alternate_label = label

	func _action(id: String, _label: String, available := true) -> void:
		action = id
		enabled = available


func _check_practice() -> void:
	var book := Page.new()
	book.state = {"party": [{"hero_id": "alden"}, {"hero_id": "rook"}], "leader": 0, "professions": [{"name": "Blacksmithing", "learned": false}]}
	var receipt := Journal.rewards([{"name": "Cistern", "practice_trade": "Blacksmithing", "student": "alden"}])
	var lines := PackedStringArray()
	Journal.describe(book, receipt, lines)
	var link := "practice:alden:Blacksmithing"
	assert("\n".join(lines).contains(link))
	Journal.direct_crew(link, book)
	assert(book.trade == "Blacksmithing")
	book.trade = ""
	book.state.leader = 1
	lines.clear()
	Journal.describe(book, receipt, lines)
	assert(not "\n".join(lines).contains(link) and "\n".join(lines).contains("Alden"))
	Journal.direct_crew(link, book)
	assert(book.trade.is_empty())


func _check_receipts() -> void:
	var book := Page.new()
	var receipt := Journal.rewards([{"name": "Sluice", "loot": "Mail", "gear_id": "gear-2"}, {"name": "Legacy", "loot": "Mail"}])
	var lines := PackedStringArray()
	book.state.inventory = [{"id": "gear-1", "name": "Mail", "slot": "chest"}, {"id": "gear-2", "name": "Mail", "slot": "chest"}]
	Journal.describe(book, receipt, lines)
	var text := "\n".join(lines)
	assert(text.count("Inspect gear") == 1 and text.contains("url=reward:gear-2"))
	var piece: Dictionary = book.state.inventory[1]
	piece.role = "Tank"
	var brin := {"id": "brin", "role": "Tank", "name": "Brin", "active": false}
	book.state.roster = [brin]
	receipt.receipts[0].gear_hero_id = "brin"
	lines.clear()
	Journal.describe(book, receipt, lines)
	assert("Inspect at camp" in "\n".join(lines) and "url=reward:" not in "\n".join(lines))
	var completed := {"id": "watch", "name": "Watch", "done": true, "ready": false, "reward": "Mail", "action": "", "description": "Safe", "gear_id": "gear-2", "gear_hero_id": "brin"}
	book.state.quests = [completed]
	lines.clear()
	Journal.describe(book, completed, lines)
	assert("Inspect at camp" in "\n".join(lines) and "url=reward:" not in "\n".join(lines))
	book.state.can_swap = true
	lines.clear()
	Journal.describe(book, completed, lines)
	assert("For Brin" in "\n".join(lines) and "url=reward:gear-2" in "\n".join(lines))
	assert(Equipment.reward_recipient(piece, [], {"brin": brin}, book.state.quests) == "brin")
	lines.clear()
	Journal.describe(book, receipt, lines)
	assert("For Brin" in "\n".join(lines) and "url=reward:gear-2" in "\n".join(lines))
	assert(Equipment.reward_recipient(piece, receipt.receipts, {"brin": brin}) == "brin")
	assert(Equipment.reward_recipient(piece, receipt.receipts, {}) == "")
	brin.role = "DPS"
	assert(Equipment.reward_recipient(piece, receipt.receipts, {"brin": brin}) == "")
	brin.role = "Tank"
	piece.pack_id = "alden"
	assert(Equipment.reward_recipient(piece, receipt.receipts, {"brin": brin}) == "alden")
	piece.owner_id = "kest"
	assert(Equipment.reward_recipient(piece, receipt.receipts, {"brin": brin}) == "kest")
	book.state.inventory.pop_back()
	lines.clear()
	Journal.describe(book, receipt, lines)
	text = "\n".join(lines)
	assert(text.count("Mail") == 2 and not text.contains("Inspect gear"))
	lines.clear()
	Journal.describe(book, completed, lines)
	assert(not "Inspect gear" in "\n".join(lines))


func _check_openings() -> void:
	var hud := Tracker.new()
	var steps := preload("res://first_steps.gd").new()
	steps._ready()
	hud.info.first_steps = true
	hud.tracked.offer = true
	hud.info.story = hud.tracked
	hud.sites.inn = {"prop": "flower", "name": "Flattened bracken", "x": 5, "z": 4}
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.advanced and "Flattened bracken" in steps.title.text and "clue" in steps.text.text)
	hud.options = [{"id": "inn"}]
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.advanced and "Press F" in steps.text.text and "inspect" in steps.text.text)
	hud.options.push_front({"id": "shop"})
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.advanced and "Press F" not in steps.text.text)
	hud.options.pop_front()
	hud.touch = true
	hud.sites.inn = {"prop": "npc", "name": "Warden Elin", "x": 5, "z": 4}
	steps.refresh(hud, Vector2.ZERO)
	assert("Warden Elin" in steps.title.text and steps.text.text.begins_with("Tap") and "offer" in steps.text.text)
	hud.options.clear()
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.advanced and "stick" in steps.text.text and steps.destination_offset == Vector3(4, 0, 2))
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_origins.json"))
	for story in origins.stories:
		var site: Dictionary = hud.sites.inn
		site.name = story.opening.speaker
		site.prop = story.steps[0][0]
		site.landmark = story.opening.landmark
		for mode in range(4):
			steps.movement_mode = mode % 3
			hud.touch = mode == 3
			for nearby in [false, true]:
				hud.options = [{"id": "inn"}] if nearby else []
				steps.refresh(hud, Vector2.ZERO)
				assert(steps.advanced == nearby)
				if not nearby or site.prop != "npc":
					assert(site.landmark in steps.text.text)
				assert(("Press F" in steps.text.text) == (nearby and not hud.touch))
				for line in steps.text.text.split("\n"):
					assert(steps.text.get_theme_font("font").get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, 16).x <= steps.text.size.x, line)
	hud.options.clear()
	hud.touch = true
	steps.movement_mode = 0
	hud.info.first_steps = false
	hud.info.can_swap = true
	hud.info.recruit_guide = true
	hud.info.recruit_pick = "rook"
	var pick := {"id":"rook", "name":"Rook", "role":"DPS", "available":false}
	hud.info.roster = [pick]
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.visible and steps.help.text == "View Rook" and "DPS" in steps.title.text and "solo story" in steps.text.text)
	hud.info.party = [{"hero_id":"alden", "role":"Tank", "name":"Alden"}]
	hud.info.recent = [{"gear_hero_id":"alden", "gear_id":"ring"}]
	hud.info.inventory = [{"role":"Tank", "id":"ring", "pack_id":"alden"}]
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.gear.visible and steps.gear_id == "ring" and steps.help.text == "Recruit" and steps.recruit_id.is_empty())
	assert(steps.gear.get_rect().end.x <= steps.help.position.x and steps.help.get_rect().end.x <= steps.skip.position.x)
	hud.info.roster.append({"id":"mira", "name":"Mira", "role":"Healer", "available":false})
	hud.info.recruit_options = [{"hero":"rook", "role":"DPS"}, {"hero":"mira", "role":"Healer"}]
	for touch in [false, true]:
		hud.touch = touch
		steps.refresh(hud, Vector2.ZERO)
		assert(steps.quest_solo and steps.skip.text == "Quest solo" and steps.help.text == "Roster")
		assert(steps.gear.get_rect().end.x <= steps.help.position.x and steps.help.get_rect().end.x <= steps.skip.position.x)
		assert(steps.skip.get_rect().end.x <= steps.size.x)
	hud.info.erase("recruit_options")
	hud.info.inventory[0].owner_id = "alden"
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.quest_solo and steps.skip.text == "Skip")
	assert(not steps.gear.visible and steps.help.text == "View Rook" and steps.help.position.x == 11)
	pick.checkpoint = {"progress":"3 / 10"}
	steps.refresh(hud, Vector2.ZERO)
	assert("Resume" in steps.text.text)
	pick.available = true
	steps.refresh(hud, Vector2.ZERO)
	assert("Join party" in steps.text.text)
	pick.classes = [{"id":"guard", "role":"Tank", "title":"Test guard"}]
	hud.info.recruit_class = "guard"
	steps.refresh(hud, Vector2.ZERO)
	assert("Tank" in steps.title.text and "Test guard" in steps.text.text)
	hud.info.party = [{"role":"Healer"}, {"role":"DPS"}]
	steps.refresh(hud, Vector2.ZERO)
	assert("Last slot" in steps.title.text and "Tank" in steps.title.text and "Test guard" in steps.text.text and not steps.gear.visible)
	hud.info.recruit_guide = false
	hud.info.new_recruit = "brin"
	hud.info.roster = [{"id":"brin", "name":"Brin", "active":false, "available":true, "role":"Tank"}]
	hud.info.party = [{"role":"Tank", "name":"Alden"}]
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.visible and steps.recruit_id == "brin" and "reserve" in steps.title.text and "Alden" in steps.text.text)
	hud.info.recent = [{"gear_hero_id": "brin", "gear_id": "gear-2"}]
	hud.info.inventory = [{"role": "Tank", "id": "gear-2"}]
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.gear.visible and steps.gear_id == "gear-2" and steps.help.text == "Roster")
	assert(steps.gear.get_rect().end.x <= steps.help.position.x and steps.help.get_rect().end.x <= steps.skip.position.x)
	var recruit: Dictionary = hud.info.roster[0]
	recruit.open_class = "hunter"
	recruit.classes = [{"id":"hunter", "role":"DPS"}]
	recruit.join_preview = {"leader":"alden"}
	var reviews := []
	steps.review_join.connect(func(id): reviews.append(id))
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.join_review.visible and not steps.text.visible and steps.gear.visible)
	assert("Keep Alden as Tank" in steps.join_review.text and "Review Brin as DPS" in steps.join_review.text)
	assert(steps.join_review.get_rect().end.y <= steps.gear.position.y)
	steps.join_review.pressed.emit()
	assert(reviews == ["brin"])
	recruit.erase("join_preview")
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.join_review.visible and steps.text.visible)
	steps.join_review.pressed.emit()
	assert(reviews == ["brin"])
	hud.info.inventory.clear()
	hud.info.roster[0].active = true
	steps.refresh(hud, Vector2.ZERO)
	assert("joined" in steps.title.text and steps.help.text == "View in roster")
	assert(not steps.orders.visible)
	hud.touch = false
	hud.info.leader = 0
	var plan := {"moves": ["guard"], "cooldowns": "ready", "heal": 55}
	var tactic := {"switch":"auto", "active":"normal", "normal":plan}
	hud.info.party.append({"hero_id":"brin", "name":"Brin", "role":"Tank", "tactic":tactic})
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.orders.visible and not steps.text.visible and "Guard 55%" in steps.orders.text)
	var leads := []
	steps.review_bond.connect(func(id): leads.append(id))
	recruit.visit_open = true
	hud.info.story = {"id":""}
	hud.info.quests = [
		{"companion":"alden", "done":false},
		{"companion":"brin", "done":true},
		{"companion":"brin", "done":false, "id":"bond_brin_0", "offer":true, "level":4, "objective":"Speak to Miner Linn"}
	]
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.bond_review.visible and "Lv 4" in steps.bond_review.text and "Miner Linn" in steps.bond_review.text)
	assert(steps.bond_review.get_rect().end.y < steps.orders.position.y)
	steps.bond_review.pressed.emit()
	var previews := []
	steps.preview_quest.connect(func(id): previews.append(id))
	hud.info.party.append({"hero_id":"mira", "name":"Mira", "role":"Healer"})
	hud.info.pinned = "letter"
	var old_track := hud.tracked
	hud.tracked = {"id":"letter", "level":1, "alternate_quest":{"id":"ferry"}}
	hud.info.quests.push_front({"id":"ferry", "offer":true, "recommended":true, "level":3, "name":"Two bells at the landing"})
	steps.refresh(hud, Vector2.ZERO)
	assert(steps.bond_review.visible and "Lv 3 party quest" in steps.bond_review.text and "Two bells" in steps.bond_review.text)
	assert(steps.bond_review.get_rect().end.y < steps.orders.position.y)
	steps.bond_review.pressed.emit()
	assert(previews == ["ferry"] and leads == ["bond_brin_0"] and hud.info.pinned == "letter")
	hud.info.quests[0].offer = false
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.party_quest_id and steps.bond_id == "bond_brin_0")
	hud.info.party.pop_back()
	hud.tracked = old_track
	hud.info.quests.pop_front()
	hud.info.erase("pinned")
	hud.info.story.id = "solo"
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.bond_review.visible)
	hud.info.erase("story")
	hud.info.quests.clear()
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.bond_review.visible and steps.title.visible and steps.size.y == 136)
	steps.bond_review.pressed.emit()
	assert(leads == ["bond_brin_0"])
	var controls := []
	steps.select_member.connect(func(index): controls.append(index))
	assert(steps.handoff.visible and "F2" in steps.handoff.text and "Brin" in steps.handoff.text)
	steps.handoff.pressed.emit()
	assert(controls == [1])
	var selected := []
	steps.review_orders.connect(func(id): selected.append(id))
	steps.orders.pressed.emit()
	assert(selected == ["brin"])
	plan.cooldowns = "boss"
	steps.refresh(hud, Vector2.ZERO)
	assert("Boss only" in steps.orders.text)
	plan.evade = true
	steps.refresh(hud, Vector2.ZERO)
	assert("Auto · Dodge on" in steps.orders.text and "Boss only" in steps.orders.tooltip_text)
	hud.info.party[1].post = Vector2.ZERO
	steps.refresh(hud, Vector2.ZERO)
	assert("Dodge paused" in steps.orders.text and "Boss only" in steps.orders.accessibility_name)
	hud.info.party[1].erase("post")
	plan.evade = false
	steps.refresh(hud, Vector2.ZERO)
	assert("Dodge off" in steps.orders.text)
	hud.info.party[0].hero_id = "alden"
	steps.refresh(hud, Vector2.ZERO)
	hud.info.leader = 1
	hud.touch = true
	steps.refresh(hud, Vector2.ZERO)
	assert("You lead" in steps.orders.text and "Auto" not in steps.orders.text)
	assert(steps.orders.tooltip_text.is_empty() and steps.orders.accessibility_name.is_empty())
	assert("Alden" in steps.handoff.text and "F1" not in steps.handoff.text)
	steps.handoff.pressed.emit()
	assert(controls == [1, 0])
	hud.info.party[0].hp = 0
	hud.info.party[1].tactic = {"active":"preset", "label":"Manual"}
	steps.refresh(hud, Vector2.ZERO)
	assert("On handoff · Manual" in steps.orders.text)
	hud.info.can_swap = false
	steps.refresh(hud, Vector2.ZERO)
	assert(not steps.visible and steps.recruit_id == "")
	steps.free()


func _check_tracking() -> void:
	var patrol := PackedStringArray()
	var sites := "Lv 1 · Mill bridge 0/1\nLv 2 · East road bend 1/1"
	Journal._objective({"done": false, "ready": false, "objective": "Mill Bat", "patrol_progress": sites, "reward": "16 XP", "description": "Night watch"}, patrol)
	assert(patrol[1] == sites and patrol[2].contains("Night watch") and patrol[3].ends_with("16 XP"))
	var offer := {"id": "supper", "offer": true, "ready": false, "done": false, "objective": "Talk to Tess", "description": "Three bowls", "reward": "4 XP", "prize": {"name": "Token"}, "action": "", "label": "Tess"}
	var reader := Page.new()
	var story := PackedStringArray()
	var alternatives := PackedStringArray()
	offer.alternate_quest = {"id": "crossing", "label": "Lv 3 party quest"}
	Journal.describe(reader, offer, alternatives)
	assert("chapter:crossing" in alternatives[1] and "View Lv 3 party quest" in alternatives[1])
	offer.erase("alternate_quest")
	Journal.describe(reader, offer, story)
	assert(story[0].contains("compare_reward:supper") and story[1].contains("Talk to Tess"))
	assert(story[2].contains("Three bowls") and story[3].ends_with("4 XP") and not story.has("Token"))
	reader.comparing_reward = true
	var comparison := PackedStringArray()
	Journal.describe(reader, offer, comparison)
	assert(comparison[0].contains("Quest details") and comparison[1].ends_with("4 XP") and comparison[2] == "Token")
	var finish := {"done": false, "ready": true, "turn_in": "Elin", "description": "A new shift", "reward": "16 XP", "label": "Go to Vale ferry", "action": "use:ferry"}
	var quay := PackedStringArray()
	Journal._objective({"done": false, "ready": true, "turn_in": "Kit", "turn_in_place": "Bread quay", "description": "Delivered", "reward": "24 XP", "label": "Return to Kit", "action": "use:quay"}, quay)
	assert(quay[0].ends_with("Kit   ·   Bread quay") and quay[1].ends_with("24 XP"))
	var remote := PackedStringArray()
	Journal._objective(finish, remote)
	assert(remote[0].ends_with("Elin") and remote[1].ends_with("Vale ferry") and remote[2].ends_with("16 XP"))
	var rescue := PackedStringArray()
	Journal._objective(finish.merged({"turn_in_effect": "Dusk warning"}), rescue, "Shield")
	assert(rescue[2].ends_with("Dusk warning") and rescue[3].ends_with("16 XP"))
	for route in [["use:warden", "Go to Elin"], ["quest:watch", "Claim from Elin"], ["use:warden", "Return to Elin"]]:
		finish.action = route[0]
		finish.label = route[1]
		var local := PackedStringArray()
		Journal._objective(finish, local)
		assert(local.size() == 3 and local[0].ends_with("Elin") and local[1].ends_with("16 XP"))
	var preview := PackedStringArray()
	Journal._objective(finish, preview, "Gloves")
	assert(preview[-2] == "Gloves")
	var paid := PackedStringArray()
	Journal._objective({"done": true, "reward": "16 XP · 12 gold · Gloves", "description": "Dusk"}, paid, "Unclaimed item")
	assert(paid.size() == 2 and paid[0].contains("Earned") and paid[0].ends_with("Gloves") and paid[1] == "Dusk")
	var legacy := PackedStringArray()
	Journal._objective({"done": true, "reward": "", "description": "Night"}, legacy)
	assert(legacy == PackedStringArray(["Night"]))
	var accepted := Page.new()
	var booking := PackedStringArray()
	var booked := {
		"id": "confluence", "expedition": true, "available": true, "active": false,
		"done": false, "action": "frontier:go", "label": "Depart for Crownwater",
		"objective": "Read the call", "description": "", "reward": "", "checkpoint": "",
		"cancel": "frontier:cancel:rescue"
	}
	accepted.state = {"pinned": "cache"}
	Journal.describe(accepted, booked, booking)
	assert(accepted.chapter == "pin:confluence")
	var away := Page.new()
	booked.action = "use:camp"
	away.state = {"frontier": booked, "guidance": "@frontier", "pinned": "confluence"}
	Journal.describe(away, booked, PackedStringArray())
	assert(away.action == "show_map" and away.chapter == "pin:auto")
	assert(away.alternate == "frontier:cancel:rescue")
	assert(booking[0].contains("Accepted") and not "".join(booking).contains("Read the call"))
	var voyage_offer := Page.new()
	var invitation := PackedStringArray()
	Journal.describe(voyage_offer, {
		"id": "confluence", "expedition": true, "available": true, "active": false,
		"done": false, "offer": true, "action": "frontier:accept:voyage", "label": "Accept quest",
		"objective": "Open the Rescue tab", "description": "", "reward": "", "checkpoint": ""
	}, invitation)
	assert(voyage_offer.action == "frontier:accept:voyage" and "".join(invitation).contains("Accept now"))
	assert(not "".join(invitation).contains("Open the Rescue tab"))
	assert(accepted.action == "frontier:go" and accepted.alternate == "frontier:cancel:rescue")
	var opening := {"progress": "0 / 10", "objective": "Find the ember jar", "offer": true, "completion_reward": "10 gold\nRare [amber] ring"}
	assert(Journal.tracker_line(opening) == opening.objective)
	assert(Journal.story_progress(opening) == "Quest available")
	opening.offer = false
	opening.progress = "2 / 10"
	opening.objective = "Light every petal on the bloom"
	assert(Journal.story_progress(opening) == "2/10 steps complete")
	assert(Journal.story_progress({"progress":"Evidence 1 / 2", "completion_reward":"Seal"}) == "Evidence 1/2")
	assert(Journal.story_progress({"progress":"Second chance", "completion_reward":"Seal"}) == "Second chance")
	assert(Journal.tracker_line(opening) == opening.objective)
	var clue := "The pump coughs up a living blight."
	var report := {"description": clue + " Mastered the pump.", "objective": "Defeat the blight", "notes": [{"text": clue}]}
	var receipt := "The pump • +3 mastery • " + clue
	assert(Journal.story_notice(report, receipt + "  •  Defeat the blight") == "The pump • +3 mastery   ·   Defeat the blight")
	assert(Journal.story_notice(report, receipt) == "The pump • +3 mastery")
	var victory := "Guardian defeated • +13 XP • Loot the body"
	var follow: String = "  •  " + report.objective
	assert(Journal.story_notice(report, victory + "  •  " + clue + follow) == victory + "   ·   " + report.objective)
	assert(Journal.story_notice(report, "+13 XP • " + clue + follow) == "+13 XP   ·   " + report.objective)
	assert(Journal.story_notice(report, "+13 XP • " + clue) == "+13 XP")
	assert(Journal.story_notice(report, "Bag full") == "Bag full")
	assert(Journal.story_notice(report, receipt + "  •  Patrol returning") == receipt + "  •  Patrol returning")
	var chapter := PackedStringArray()
	Journal.story_task(opening, chapter)
	assert(chapter.size() == 2 and chapter[0].contains(opening.objective))
	assert(chapter[1].contains("10 gold\nRare [lb]amber] ring"))
	assert(Journal.tracker_line({"progress": "Find the keeper", "objective": "Find Fen at Saffron Quay"}) == "Find Fen at Saffron Quay")
	assert(Journal.tracker_line({"progress": "0 / 3 intakes", "objective": "Gather Silver"}) == "0/3    Gather Silver")
	assert(Journal.tracker_line({"progress": "0 / 3", "subtask": true, "objective": "Cut wheat 1/3"}) == "Cut wheat 1/3")
	assert(Journal.tracker_line({"progress": "2 / 2", "ready": true, "label": "Return to Lio"}) == "2/2    Return to Lio")
	assert(Journal.tracker_line({"progress": "Set the locks", "objective": ""}) == "Set the locks")
	var route := preload("res://quest_route.gd").new()
	var hud := Tracker.new()
	var events := []
	hud.show_map.connect(func(): events.append("map"))
	hud.ordered.connect(func(id): events.append(id))
	route.refresh(hud, 10)
	assert(route.caption == "SW  ·  5 m   ·   Show on map")
	assert(route.direction() == Vector2.ZERO)
	route.show_direction = true
	assert(route.direction().is_equal_approx(Vector2(-.6, .8)))
	route.view_bearing = PI / 2
	assert(route.direction().is_equal_approx(Vector2(-.8, -.6)))
	hud.tracked = {"id": "one", "next_site": "inn", "search_nearby": true}
	hud.sites.inn.name = "Kingfisher Camp"
	route.refresh(hud, 10)
	assert(route.order == "map:inn" and route.caption == "Map  ·  Kingfisher Camp")
	assert(route.direction() == Vector2.ZERO)
	hud.tracked = {"id": "one", "action": "use:inn", "done": false}
	hud.sites.inn.erase("name")
	hud.sites.inn.kind = "herbs"
	route.refresh(hud, 10)
	assert(route.direction() == Vector2.ZERO)
	hud.sites.inn.erase("kind")
	hud.info.fellow = {"paused": true, "visit": "inn", "guide": {"x": 13, "z": 2}}
	route.refresh(hud, 10)
	assert(route.caption == "E  ·  12 m   ·   Show on map" and route.order == "map:inn")
	hud.info.fellow.visit = "dock"
	route.refresh(hud, 10)
	assert(route.caption == "SW  ·  5 m   ·   Show on map")
	hud.info.erase("fellow")
	assert(route.bearing(Vector2.UP) == "N  ·  1 m")
	assert(route.bearing(Vector2.RIGHT) == "E  ·  1 m")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["map"])
	hud.sites.inn.merge({"name": "Kit", "kind": "detour"})
	hud.info.detour = {"speaker":"Kit", "host":"inn"}
	hud.info.nearby = [{"id":"inn", "label":"Talk to Kit"}]
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events == ["map"])
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["map", "use:inn"])
	assert(route.direction() == Vector2.ZERO)
	assert(route.caption == "Talk to Kit  ›")
	hud.tracked.objective = "Talk to Kit"
	route.refresh(hud, 10)
	assert(route.caption == "Start conversation  ›" and route.order == "use:inn")
	var original := hud.tracked
	hud.tracked = {"id": "detour_fenn", "local": true, "objective": "Dive raft", "action": "use:detour_fenn_0", "offer": true, "progress": "0 / 4"}
	assert(Journal.tracker_line(hud.tracked, hud.info) == "Dive raft")
	hud.info.detour = {"speaker": "Inne", "host": "detour_fenn_0"}
	hud.sites.detour_fenn_0 = {"name": "Dive raft", "kind": "detour", "x": 1, "z": 2}
	hud.info.nearby = [{"id": "detour_fenn_0", "label": "Talk to Inne"}]
	route.refresh(hud, 10)
	assert(Journal.tracker_line(hud.tracked, hud.info) == "Talk to Inne")
	assert(route.caption == "Review quest  ›" and route.order == "use:detour_fenn_0")
	hud.tracked.offer = false
	assert(Journal.tracker_line(hud.tracked, hud.info) == "0/4    Dive raft")
	hud.tracked.merge({"ready": true, "label": "Return to Inne", "turn_in": "Inne"})
	route.refresh(hud, 10)
	assert(Journal.tracker_line(hud.tracked, hud.info) == "Return to Inne")
	assert(route.caption == "Review reward  ›" and route.order == "use:detour_fenn_0")
	hud.tracked = original
	hud.info.nearby = [{"id":"inn", "label":"Talk to Kit"}]
	hud.tracked.erase("objective")
	hud.info.detour = {}
	hud.info.quest_hosts = {"inn": "offer"}
	hud.sites.inn.merge({"kind": "story", "prop": "treasure", "name": "Ember jar"}, true)
	route.refresh(hud, 10)
	assert(route.caption == "Inspect  ›" and route.order == "use:inn")
	hud.info.quest_hosts = {}
	hud.info.nearby = [{"id":"inn", "label":"Resume trial · Move 2", "trial":true}]
	route.refresh(hud, 10)
	assert(route.caption == "Resume trial · Move 2  ›" and route.order == "use:inn")
	route.pressed_order = route.order
	hud.info.nearby = []
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events == ["map", "use:inn"] and route.caption.ends_with("Show on map"))
	route.pressed_order = route.order
	hud.sites.inn.kind = "dial"
	hud.info.nearby = [{"id":"inn", "label":"Read Yew carving"}]
	route.refresh(hud, 10)
	assert(route.caption == "Read Yew carving  ›" and route.order == "use:inn")
	hud.info.lights = 7
	hud.tracked.objective = "Sample Yew"
	hud.info.nearby[0].label = hud.tracked.objective
	route.refresh(hud, 10)
	assert(route.caption == "Interact here  ›" and route.order == "use:inn")
	hud.tracked.lessons = [{"id":"lesson:elm_key"}]
	hud.tracked.objective = "Read Yew carving"
	hud.info.nearby[0].label = hud.tracked.objective
	route.refresh(hud, 10)
	assert(route.caption == "Learn carving  ›" and route.order == "use:inn")
	hud.tracked.erase("lessons")
	hud.info.erase("lights")
	hud.tracked.erase("objective")
	route.pressed_order = route.order
	hud.info.nearby = []
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events == ["map", "use:inn"] and route.order == "map:inn")
	route.pressed_order = route.order
	hud.sites.inn.kind = "wild"
	hud.info.nearby = [{"id":"inn", "label":"Return to Vale", "travel":true}]
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events == ["map", "use:inn"] and route.caption == "Travel now  ›")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["map", "use:inn", "use:inn"])
	hud.info.nearby = []
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events.size() == 3 and route.order == "map:inn")
	hud.sites.inn.kind = "story"
	hud.info.nearby = [{"id":"inn", "label":"Talk to Kit"}]
	hud.tracked.action = "quest:accept:one"
	route.refresh(hud, 10)
	route.pressed_order = route.order
	route.follow(hud)
	assert(events.back() == "talk:one")
	hud.tracked.action = ""
	hud.info.detour = {"host":"one_0", "stations":["one_1", "one_2", "one_3"]}
	route.refresh(hud, 10)
	assert(route.caption == "Map explored stations")
	hud.info.detour.map_clue = "North shore"
	route.refresh(hud, 10)
	assert(route.caption == "Map  ·  North shore" and route.order == "map:one")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events.back() == "map")
	var puzzle := Page.new()
	puzzle.state = {"detour":hud.info.detour, "quests":[hud.tracked]}
	Journal.objective_action(puzzle, hud.tracked)
	assert(puzzle.action == "show_map")
	assert(not Journal.has_stations(puzzle.state, {"id":"two"}))
	hud.tracked.action = "use:inn"
	hud.locate_choice.connect(func(id): events.append("locate:" + id))
	hud.tracked.choice_site = "inn"
	hud.tracked.choice_name = "Elin"
	hud.info.quest_hosts = {"inn":"pledge"}
	hud.info.nearby = []
	route.context_button(hud, 64)
	assert(route.secondary_label == "Optional pledge   ·   Map")
	assert(route.secondary_detail == "Elin   ·   SW  ·  5 m")
	route.secondary.button_down.emit()
	route.secondary.pressed.emit()
	assert(events.back() == "locate:inn")
	route.secondary.button_down.emit()
	hud.info.nearby = [{"id":"inn"}]
	route.context_button(hud, 64)
	route.secondary.pressed.emit()
	assert(events.back() == "locate:inn")
	hud.info.quest_hosts.inn = "approach"
	route.context_button(hud, 64)
	assert(route.secondary_label == "Trial or combat   ·   Review")
	route.secondary.button_down.emit()
	route.secondary.pressed.emit()
	assert(events.back() == "use:inn")
	hud.tracked.erase("choice_site")
	hud.tracked.erase("choice_name")
	hud.tracked.reminder_site = "inn"
	hud.options = [{"id":"inn"}]
	hud.sites.inn.name = "Blower Pip"
	route.context_button(hud, 64)
	assert(route.secondary_label == "Talk to Blower Pip" and route.secondary_detail == "Story help")
	hud.tracked.instructor = "use:inn"
	route.context_button(hud, 64)
	assert(route.secondary_detail.contains("Class trainer"))
	hud.tracked.lesson = "Tidal pulse"
	route.context_button(hud, 64)
	assert(route.secondary_detail.contains("Tidal pulse"))
	hud.tracked.erase("instructor")
	hud.tracked.erase("lesson")
	route.secondary.button_down.emit()
	route.secondary.pressed.emit()
	assert(events.back() == "use:inn")
	hud.tracked.erase("reminder_site")
	hud.options.clear()
	var previews := []
	route.preview_quest.connect(func(id): previews.append(id))
	hud.tracked.level = 1
	hud.tracked.alternate_quest = {"id":"landing", "label":"Lv 3 party quest"}
	hud.info.quests = [{"id":"landing", "level":3, "recommended":true, "offer":true}]
	route.context_button(hud, 64)
	assert(route.secondary.visible and route.secondary_label == "View Lv 3 party quest")
	route.secondary.button_down.emit()
	route.secondary.pressed.emit()
	assert(previews == ["landing"] and events.back() == "use:inn")
	route.secondary.button_down.emit()
	hud.info.quests[0].offer = false
	route.secondary.pressed.emit()
	assert(previews == ["landing"])
	route.context_button(hud, 64)
	assert(not route.secondary.visible)
	hud.info.quests[0].offer = true
	hud.tracked.level = 4
	route.context_button(hud, 64)
	assert(not route.secondary.visible)
	hud.tracked.erase("alternate_quest")
	hud.tracked.erase("level")
	hud.info.erase("quests")
	route.context_button(hud, 64)
	assert(not route.secondary.visible)
	hud.info.recipe_plan = {"name":"Stonecut edge"}
	hud.tracked.optional_loot = {"id":"drop-9", "x":-2, "z":6, "name":"Ledger", "bonus":5}
	route.context_button(hud, 64)
	assert(route.secondary.visible and route.secondary_label == "Optional  ·  Ledger  +5g")
	assert(route.secondary_detail == "SW  ·  5 m   ·   Show on map")
	route.secondary.button_down.emit()
	route.secondary.pressed.emit()
	assert(events.back() == "locate:drop-9")
	var event_count := events.size()
	route.secondary.button_down.emit()
	var journal := Page.new()
	journal.selection = "quests/one"
	journal.items[journal.selection] = hud.tracked
	var locations := []
	journal.locate_clue.connect(func(site): locations.append(site.id))
	Journal.direct_crew("clue:one:drop-9", journal)
	Journal.direct_crew("clue:other:drop-9", journal)
	Journal.direct_crew("clue:one:drop-1", journal)
	assert(locations == ["drop-9"])
	var handoff := PackedStringArray(["Pinned"])
	Journal._objective({
		"id": "one", "done": false, "ready": true, "optional_loot": hud.tracked.optional_loot,
		"turn_in": "Elin", "label": "Discuss reward", "action": "talk:warden",
		"description": "Search the ford.", "reward": "8 gold",
	}, handoff)
	assert(handoff.size() == 3 and handoff[0] == "Pinned")
	assert("clue:one:drop-9" in handoff[1] and "Elin" in handoff[1] and "8 gold" in handoff[1])
	assert("Search the ford." in handoff[2])
	hud.tracked.erase("optional_loot")
	Journal.direct_crew("clue:one:drop-9", journal)
	assert(locations == ["drop-9"])
	hud.info.erase("recipe_plan")
	route.secondary.pressed.emit()
	route.context_button(hud, 64)
	assert(events.size() == event_count and not route.secondary.visible)
	route.secondary.free()
	route.free()
	var page := Page.new()
	page.state = {"quests": [hud.tracked]}
	Journal.objective_action(page, hud.tracked)
	assert(page.action == "show_map")
	page.action = ""
	Journal.objective_action(page, {"id": "other", "action": "use:other"})
	assert(page.action == "")
	page.state.nearby = [{"id": "inn", "label": "Talk"}]
	Journal.objective_action(page, hud.tracked)
	assert(page.action == "use:inn")
	for action in ["quest:accept:one", "quest:one"]:
		Journal.objective_action(page, {"id":"one", "action":action, "ready":action == "quest:one"})
		assert(page.action == "talk:one")


func _check_exit_actions() -> void:
	var hud := Tracker.new()
	var route := preload("res://quest_route.gd").new()
	hud.sites.inn.kind = "dungeon"
	hud.sites.inn.name = "Return to the mine"
	hud.info.nearby = [{"id": "inn", "label": "Return to the mine", "travel": true}]
	route.refresh(hud, 10)
	assert(route.order == "use:inn" and route.caption == "Leave dungeon  ›")
	hud.info.nearby[0].label = "Exit · Loot remains"
	route.refresh(hud, 10)
	assert(route.order == "use:inn" and route.caption == "Exit · Loot remains  ›")
	hud.info.nearby[0].erase("travel")
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	route.free()


func _check_bell_actions() -> void:
	var hud := Tracker.new()
	var route := preload("res://quest_route.gd").new()
	var events := []
	hud.ordered.connect(func(id): events.append(id))
	for bell in ["dawn", "dusk"]:
		var label: String = "Ring " + bell.capitalize() + " bell"
		hud.sites[bell] = {"kind": "sigil", "tone": .5, "x": 1, "z": 1}
		hud.tracked = {"id": "bells", "action": "use:" + bell, "objective": label}
		hud.info.nearby = []
		route.refresh(hud, 10)
		assert(route.order == "map:" + bell)
		hud.info.nearby = [{"id": bell, "label": label}]
		route.refresh(hud, 10)
		assert(route.order == "use:" + bell and route.caption == label + "  ›")
		route.pressed_order = route.order
		route.follow(hud)
		hud.sites[bell].erase("tone")
		route.refresh(hud, 10)
		assert(route.order == "map:" + bell)
	assert(events == ["use:dawn", "use:dusk"])
	route.free()


func _check_opening_view() -> void:
	var hud := Tracker.new()
	var route := preload("res://quest_route.gd").new()
	var events := []
	route.face_site.connect(func(id): events.append(id))
	hud.tracked.offer = true
	hud.sites.inn.merge({"kind": "story", "prop": "treasure", "name": "Vials"})
	hud.info.quest_hosts = {"inn": "offer"}
	route.refresh(hud, 10)
	assert(route.order == "view:inn" and route.caption.contains("Look at clue"))
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["inn"])
	hud.sites.inn.prop = "npc"
	route.refresh(hud, 10)
	assert(route.caption.contains("Face speaker"))
	hud.info.nearby = [{"id": "inn"}]
	route.refresh(hud, 10)
	route.follow(hud)
	assert(route.order == "use:inn" and events == ["inn"])
	hud.info.nearby = []
	hud.info.target = "enemy"
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	hud.info.erase("target")
	hud.sites.inn.x = 19
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	hud.sites.inn.x = 4
	hud.info.hide_objective = true
	route.refresh(hud, 10)
	assert(not route.visible and not route.order)
	route.free()


func _check_patrol() -> void:
	var advice := Page.new()
	var shapes := []
	advice.formation_requested.connect(func(shape): shapes.append(shape))
	advice.selection = "quests/landing"
	advice.items[advice.selection] = {"formation_hint": "spread"}
	advice.state = {"formation": "wedge"}
	Journal.direct_crew("formation:column", advice)
	Journal.direct_crew("formation:spread", advice)
	assert(shapes == ["spread"] and advice.state.formation == "wedge")
	advice.state.formation = "spread"
	Journal.direct_crew("formation:spread", advice)
	advice.state.formation = "column"
	advice.selection = "quests/other"
	Journal.direct_crew("formation:spread", advice)
	assert(shapes == ["spread"])
	assert(Journal.party_guide({}) == "")
	assert(Journal.party_guide({"party_guide": "Solo", "status": "offer"}) == "Solo")
	assert(Journal.party_guide({"party_guide": "Solo", "ready": true}) == "")
	assert(Journal.party_guide({"party_guide": "Solo", "status": "done"}) == "")
	var hud := Tracker.new()
	var route := preload("res://quest_route.gd").new()
	var events := []
	route.scout_foe.connect(func(id): events.append("select:" + id))
	route.face_foe.connect(func(id): events.append("face:" + id))
	hud.show_map.connect(func(): events.append("map"))
	hud.sites.inn.merge({"kind": "story", "prop": "trail"})
	hud.info.enemies = [{"id": "inn", "hp": 40, "x": 7., "z": 10.}]
	hud.info.scout_id = "other"
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	route.pressed_order = route.order
	hud.info.scout_id = "inn"
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events.is_empty() and route.order == "scout:inn")
	assert(route.destination_delta == Vector2(6, 8) and route.caption.contains("10.0 m"))
	route.pressed_order = route.order
	route.follow(hud)
	hud.info.erase("scout_id")
	hud.info.target = "inn"
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events == ["select:inn"] and route.order == "face:inn")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["select:inn", "face:inn"])
	hud.info.envoy = {"id": "inn"}
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	hud.info.nearby = [{"id": "inn", "trial": true, "label": "Start trial"}]
	route.refresh(hud, 10)
	assert(route.order == "use:inn")
	hud.info.nearby.clear()
	hud.info.erase("envoy")
	hud.info.enemies[0].hp = 0
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	hud.info.enemies[0].hp = 40
	hud.info.combat = true
	route.refresh(hud, 10)
	assert(not route.visible and route.order.is_empty())
	route.free()


func _check_story_work() -> void:
	var hud := Tracker.new()
	hud.sites.inn.kind = "story"
	hud.tracked.choice_site = "tower"
	var route := preload("res://quest_route.gd").new()
	var events := []
	hud.ordered.connect(func(id): events.append(id))
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	route.pressed_order = route.order
	hud.info.nearby = [{"id": "inn", "work_seconds": 1.5}]
	hud.info.quest_hosts = {"tower": "pledge"}
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events.is_empty() and route.order == "use:inn" and route.caption.contains("review pledge"))
	hud.info.quest_hosts.clear()
	route.refresh(hud, 10)
	assert(route.caption == "Start here   ·   1.5 s  ›")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["use:inn"])
	hud.info.nearby[0].missing_trade = "Fishing"
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	hud.info.nearby.clear()
	hud.info.gathering = "inn"
	route.refresh(hud, 10)
	assert(route.order.is_empty() and route.caption == "Stay still to finish")
	route.free()


func _check_rescue_actions() -> void:
	var hud := Tracker.new()
	hud.sites.inn.kind = "frontier"
	hud.info.frontier = {"active": true, "action": "use:inn", "next_site": "inn", "label": "Forge links"}
	hud.tracked = Journal.tracked(hud.info)
	var route := preload("res://quest_route.gd").new()
	var events := []
	hud.ordered.connect(func(id): events.append(id))
	route.refresh(hud, 10)
	assert(route.order == "map:inn" and route.caption.ends_with("Show on map"))
	hud.info.guide_turn = {"site": "inn", "x": 1, "z": 9}
	route.refresh(hud, 10)
	assert(route.order == "map:inn" and route.destination_delta == Vector2(0, 7))
	assert(route.caption.begins_with("Next turn") and route.caption.contains("7 m"))
	hud.info.guide_turn.site = "other"
	route.refresh(hud, 10)
	assert(route.destination_delta == Vector2(-3, 4))
	hud.info.erase("guide_turn")
	hud.info.nearby = [{"id": "inn", "label": "Forge bridge links"}]
	route.refresh(hud, 10)
	assert(route.order == "use:inn" and route.caption == "Forge links  ›")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["use:inn"])
	hud.info.nearby.clear()
	hud.info.gathering = "inn"
	route.refresh(hud, 10)
	route.follow(hud)
	assert(route.order.is_empty() and route.caption == "Stay still to finish" and events.size() == 1)
	var book := Page.new()
	book.state = hud.info
	Journal.objective_action(book, hud.tracked.merged({"id": "confluence", "expedition": true}))
	assert(not book.enabled)
	route.free()


func _check_search_area() -> void:
	var areas := [{"name": "Barley Lane", "x": -32, "z": -17, "w": 10, "d": 18}]
	var wayfinder := preload("res://wayfinder.gd")
	assert(wayfinder.area_name(areas, Vector2(-27, -17)) == "Barley Lane")
	assert(wayfinder.area_name(areas, Vector2(-26, -17)) == "")
	var chart := preload("res://atlas.gd").new()
	chart.world = {"areas": areas}
	assert(chart.district_name(Vector2(-26, -17)) == "")
	areas.append({"name": "Second", "x": 0, "z": -32, "w": 64, "d": 64})
	for x in [-33., -32., -27., -26., 0., 32., 32.01]:
		for z in [-64.01, -64., -17., 0., .01]:
			var point := Vector2(x, z)
			assert(chart.district_name(point) == wayfinder.area_name(areas, point))
	chart.world = {"areas": [areas[1], areas[0]]}
	assert(chart.district_name(Vector2(-32, -17)) == "Second")
	chart.options.free()
	chart.free()
	var hud := Tracker.new()
	var events := []
	hud.journal.connect(func(): events.append("journal"))
	hud.show_map.connect(func(): events.append("map"))
	hud.sites.inn.merge({"resource": true, "search_area": "Barley Lane"})
	var route := preload("res://quest_route.gd").new()
	route.refresh(hud, 10)
	assert(route.caption == "Search Barley Lane  ›")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["journal"])
	hud.ordered.connect(func(id): events.append(id))
	hud.info.nearby = [{"id":"inn", "inspection":"other"}]
	route.refresh(hud, 10)
	assert(route.order == "journal:one")
	hud.info.nearby[0].inspection = "one"
	route.refresh(hud, 10)
	assert(route.order == "use:inn" and route.caption == "Inspect here  ›")
	route.follow(hud)
	assert(events == ["journal"])
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["journal", "use:inn"])
	hud.info.nearby.clear()
	route.refresh(hud, 10)
	assert(route.order == "journal:one")
	route.free()
	var page := Page.new()
	page.state = {"quests": [hud.tracked]}
	page.search_areas = {"inn": "Barley Lane"}
	Journal.objective_action(page, hud.tracked)
	assert(page.action == "")
	page.state.nearby = [{"id": "inn", "label": "Inspect"}]
	Journal.objective_action(page, hud.tracked)
	assert(page.action == "use:inn")


func _check_local_errands() -> void:
	var route := preload("res://quest_route.gd").new()
	var hud := Tracker.new()
	var events := []
	hud.show_map.connect(func(): events.append("map"))
	hud.ordered.connect(func(id): events.append(id))
	hud.info.detour = {"host": "one_0", "speaker": "Kit"}
	hud.sites.inn.kind = "detour_work"
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	route.pressed_order = route.order
	hud.info.nearby = [{"id": "inn", "label": "Cut wheat · 3 left"}]
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events.is_empty() and route.caption == "Cut wheat · 3 left  ›")
	route.pressed_order = route.order
	route.follow(hud)
	assert(events == ["use:inn"])
	hud.info.nearby = [{"id": "other", "label": "Grind flour"}]
	route.refresh(hud, 10)
	route.follow(hud)
	assert(events.size() == 1 and route.order == "map:inn")
	hud.info.nearby = [{"id": "inn", "label": "Bake bread", "missing_trade": "Cooking"}]
	route.refresh(hud, 10)
	assert(route.order == "map:inn")
	hud.sites.inn.kind = "detour"
	hud.info.nearby = [{"id": "inn", "label": "Deliver bread"}]
	route.refresh(hud, 10)
	assert(route.order == "use:inn" and route.caption == "Deliver bread  ›")
	hud.info.detour.stations = ["inn"]
	route.refresh(hud, 10)
	assert(route.order == "map:one" and route.caption == "Map explored stations")
	route.free()


func _check_optional_tasks() -> void:
	var page := Page.new()
	var commands := []
	page.ordered.connect(func(id): commands.append(id))
	var lesson := "lesson:track:yew_key:bond_rook_3"
	page.items = {"bond_rook_3": {"lessons": [{"id": lesson}]}}
	page.selection = "bond_rook_3"
	Journal.direct_crew(lesson, page)
	Journal.direct_crew("lesson:track:yew_key", page)
	page.selection = "vesper"
	Journal.direct_crew(lesson, page)
	assert(commands == [lesson])
	page = Page.new()
	page.state = {
		"legacy": {"name": "Archive", "complete": false, "read": "book"},
		"fellow": {"name": "Guide", "title": "Walk", "active": false, "paused": false, "visit": "camp"},
		"town_work": {"title": "Project", "need": "Repair", "reward": "", "tasks": [
			{"role": "Tank", "site": "Hall", "id": "alden:hall", "ready": true, "dx": -7, "dz": 0}
		]}
	}
	const House := preload("res://heritage_house.gd")
	const Fellow := preload("res://field_fellow.gd")
	const Town := preload("res://homeland_guide.gd")
	var lines := PackedStringArray()
	House.describe(page.state, lines)
	Fellow.describe(page.state, lines)
	Town.project(page.state, lines)
	assert("".join(lines).contains("Hall   ·   W  ·  7 m"))
	assert("[url=track:town:alden:hall]" in "".join(lines))
	assert("[url=story:work:" not in "".join(lines) and "[url=use:" not in "".join(lines))
	page.state.town_work.tasks[0].tracked = true
	lines.clear()
	Town.project(page.state, lines)
	assert("[url=town:unpin]" in "".join(lines) and "[url=track:town:" not in "".join(lines))
	House.follow_link("legacy", page)
	Fellow.follow_link("fellow", page)
	Town.follow_project("story:work:alden:hall:go", page)
	page.state.nearby = [{"id": "camp"}, {"id": "book"}]
	House.describe(page.state, lines)
	Fellow.describe(page.state, lines)
	assert("".join(lines).contains("[url=legacy]") and "".join(lines).contains("[url=fellow]"))
	for paused in [true, false]:
		page.state.fellow.active = not paused
		page.state.fellow.paused = paused
		page.state.combat = true
		lines.clear()
		Fellow.describe(page.state, lines)
		assert("Leave combat" in "".join(lines) and "[url=fellow]" not in "".join(lines))
		Fellow.follow_link("fellow", page)
		page.state.combat = false
		lines.clear()
		Fellow.describe(page.state, lines)
		assert("[url=fellow]" in "".join(lines))


func _check_offers() -> void:
	var easy := {"id": "easy", "level": 1, "done": false, "ready": false, "offer": true, "action": "quest:accept:easy", "progress": "Available"}
	var hard := easy.duplicate()
	hard.merge({"id": "hard", "level": 8, "action": "quest:accept:hard"}, true)
	var active := easy.duplicate()
	active.merge({"id": "active", "level": 4, "offer": false, "action": "use:abbey"}, true)
	var ready := active.duplicate()
	ready.merge({"id": "claim", "ready": true, "action": "quest:claim"}, true)
	var patrol := easy.duplicate()
	patrol.merge({"id": "patrol", "recommended": true}, true)
	var craft := easy.duplicate()
	craft.merge({"id": "craft", "level": 2}, true)
	var camp := {"level": 2, "quests": [craft, patrol]}
	assert(Journal.route_id(camp) == "patrol")
	assert(Journal.ordered(camp.quests, 2) == [patrol, craft])
	camp.pinned = "craft"
	assert(Journal.route_id(camp) == "craft")
	camp.erase("pinned")
	camp.quests.append(active)
	assert(Journal.route_id(camp) == "active")
	var nearby := ready.duplicate()
	nearby.merge({"id": "near", "action": "use:warden", "turn_in_distance": 23.2, "label": "Go to Warden Elin"}, true)
	var distant := ready.duplicate()
	distant.merge({"id": "far", "action": "use:shaft", "turn_in_distance": 59.2}, true)
	assert(Journal.ordered([distant, nearby, ready], 2) == [ready, nearby, distant])
	assert(Journal.caption(nearby) == "Go to Warden Elin   ·   24 m")
	camp.quests.append(ready)
	assert(Journal.route_id(camp) == "claim")
	var info := {"level": 1, "quests": [hard, active, easy]}
	assert(Journal.route_id(info) == "easy")
	info.level = 4
	assert(Journal.route_id(info) == "active")
	info.level = 8
	assert(Journal.route_id(info) == "hard")
	info.quests = [ready, hard, easy]
	assert(Journal.route_id(info) == "claim")
	info.pinned = "easy"
	assert(Journal.route_id(info) == "easy")
	var rows := Journal.ordered(info.quests, 1)
	assert(rows == [ready, easy, hard] and info.quests == [ready, hard, easy])
	var book := {"state": info, "route_id": "easy", "journal_sites": {}}
	assert(Journal.heading(book, hard, "") == "Offer")
	info.erase("pinned")
	assert(Journal.heading(book, easy, "").begins_with("Suggested"))
	info.guidance = "hard"
	assert(is_same(Journal.tracked(info), hard))
	info.hide_objective = true
	assert(Journal.tracked(info).is_empty())
	info.hide_objective = false
	info.frontier = {"available": true}
	info.guidance = "@frontier"
	assert(is_same(Journal.tracked(info), info.frontier))
	info.story = {"id": "rook"}
	info.guidance = "@story"
	assert(is_same(Journal.tracked(info), info.story))
	info.town_work = {"route": {"name": "Hall"}}
	info.guidance = "@work"
	assert(is_same(Journal.tracked(info), info.town_work.route))


func _check_story_notes() -> void:
	var notes := [{"title": "Wheel", "text": "First"}, {"title": "Gate", "text": "Second"}]
	var entries := PackedStringArray()
	var archive := Journal.finished_stories([{"id": "brin"}, {"id": "mira", "name": "Mira", "story_title": "The well", "history": notes}])
	assert(archive.size() == 1 and archive[0].done and archive[0].archive == "mira")
	var page := Page.new()
	var saved := {"story": "River bell", "progress": "2 / 9", "recap": "Found the bell", "objective": "Return to the ferry"}
	var paused := Journal.with_pending_errands([], [
		{"id": "alden", "name": "Alden", "homeland": "Quay", "checkpoint": saved},
		{"id": "rook", "checkpoint": {"progress": "1 / 2", "recap": "Guide only"}}
	])
	assert(paused.size() == 1 and paused[0].paused_story == "alden")
	assert("Paused" in Journal.heading(page, paused[0], "") and "Alden" in Journal.caption(paused[0]))
	Journal.describe(page, paused[0], entries)
	assert(page.action == "bond_hero:alden" and "Return to the ferry" in entries[1] and "camp" in entries[-1])
	entries.clear()
	page.state.can_swap = true
	Journal.describe(page, paused[0], entries)
	assert(page.action == "story:chapter:alden" and page.alternate == "bond_hero:alden")
	assert("Continue as Alden" in entries[-1])
	entries.clear()
	Journal.describe(page, archive[0], entries)
	assert("Second" in entries[0] and "First" in entries[1] and page.action == "bond_hero:mira")
	entries.clear()
	Journal.story_notes(notes, entries, false)
	assert(entries.size() == 1 and "Story so far" in entries[0])
	entries.clear()
	Journal.story_notes(notes, entries, true)
	assert("Back to objective" in entries[0] and "Second" in entries[1] and "First" in entries[2])


func _check_homeland_tracking() -> void:
	var page := Page.new()
	page.state = {"story": {"id": "fenn"}, "guidance": "@story", "detour": {"host": "detour_fenn_0", "speaker": "Inne"}}
	var entry := {"id": "detour_fenn", "local": true, "offer": true, "action": "use:detour_fenn_0", "objective": "Dive raft", "description": "", "reward": "", "ready": false, "done": false}
	for label in ["Track giver", "Stop tracking", "Track objective", "Track turn-in", "Pin quest"]:
		page.state.pinned = entry.id if label == "Stop tracking" else ""
		entry.offer = label in ["Track giver", "Stop tracking", "Pin quest"]
		entry.ready = label == "Track turn-in"
		entry.turn_in = "Inne" if entry.ready else ""
		entry.label = "Return to Inne" if entry.ready else "Dive raft"
		entry.local = label != "Pin quest"
		var lines := PackedStringArray()
		Journal.describe(page, entry, lines)
		var text := "\n".join(lines)
		assert(page.alternate_label == label)
		assert(page.alternate == ("pin:auto" if page.state.pinned else "pin:detour_fenn"))
		assert(text.contains("Vale pins") == (not entry.local))
		assert(text.contains("Talk to Inne to accept.") == (entry.local and entry.offer))


func _check_story_tracking() -> void:
	var page := Page.new()
	var story := {"id": "alden", "prologue": true, "action": "use:origin_alden_0"}
	page.state = {"story": story, "guidance": "detour_alden"}
	page.selection = "quests/alden"
	story.reminder_site = "speaker"
	var targets := []
	page.locate_service.connect(func(id): targets.append(id))
	Journal.direct_crew("reminder:other", page)
	Journal.direct_crew("reminder:speaker", page)
	page.selection = "quests/detour_alden"
	Journal.direct_crew("reminder:speaker", page)
	story.erase("reminder_site")
	page.selection = "quests/alden"
	Journal.direct_crew("reminder:speaker", page)
	assert(targets == ["speaker"] and page.state.guidance == "detour_alden")
	story.choice_site = "mill"
	story.choice_name = "Elin"
	page.state.quest_hosts = {"mill": "pledge"}
	var links := PackedStringArray()
	Journal.story_choice(page.state, story, links)
	assert("choice:mill" in links[0] and "review_choice" not in links[0])
	page.ordered.connect(func(id): targets.append(id))
	Journal.direct_crew("choice:mill", page)
	Journal.direct_crew("review_choice:mill", page)
	page.state.nearby = [{"id": "mill"}]
	Journal.story_choice(page.state, story, links)
	assert("Review optional pledge" in links[1])
	page.state.combat = true
	Journal.direct_crew("review_choice:mill", page)
	page.state.combat = false
	page.selection = "quests/detour_alden"
	Journal.direct_crew("review_choice:mill", page)
	page.selection = "quests/alden"
	Journal.direct_crew("review_choice:other", page)
	assert(not page.closed and targets == ["speaker", "mill"])
	page.state.quest_hosts.mill = "approach"
	Journal.story_choice(page.state, story, links)
	assert("Review trial or combat" in links[2])
	Journal.direct_crew("review_choice:mill", page)
	assert(page.closed and targets == ["speaker", "mill", "use:mill"])
	story.erase("choice_site")
	story.erase("choice_name")
	page.state.nearby.clear()
	for route in ["detour_alden", "aid_alden_0", "keepsake_alden", "rare_alden", "@work"]:
		page.state.guidance = route
		Journal.objective_action(page, story)
		assert(page.action == "pin:story:alden")
		page.action = ""
	page.state.nearby = [{"id": "origin_alden_0", "label": "Talk to Elin"}]
	Journal.objective_action(page, story)
	assert(page.action == story.action and page.chapter == "pin:story:alden")
	page.state.nearby.clear()
	page.state.guidance = "@story"
	page.chapter = ""
	Journal.objective_action(page, story)
	assert(page.action == "show_map" and page.chapter.is_empty())
	page.state.hide_objective = true
	Journal.objective_action(page, story)
	assert(page.action == "pin:story:alden")


func _check_journal_rows() -> void:
	var book := JournalBook.new()
	root.add_child(book)
	var list := GridContainer.new()
	book.add_child(list)
	var row := book._row(list, _check_story_tracking, false)
	var title := row.get_child(1) as Label
	var caption := row.get_child(2) as Label
	var entry := {"id": "letter", "level": 1, "name": "A bell beneath the river", "done": false, "ready": false, "offer": true}
	row.size = Vector2(430, 69)
	title.text = Journal.ranked_name(entry)
	caption.text = "Available in the Vale"
	Journal.decorate(book, row, entry)
	var stamp := row.get_node("Status") as Label
	assert(stamp.text == "Offer" and stamp.position.y == caption.position.y)
	assert(title.get_line_count() == 1 and title.size.x > caption.size.x)
	assert(caption.get_rect().end.x < stamp.position.x)
	var offer_width := caption.size.x
	book.route_id = entry.id
	row.size.x = 320
	Journal.decorate(book, row, entry)
	assert(stamp.text == "Suggested" and caption.size.x < offer_width - 110)
	assert(title.get_line_count() == 2 and row.custom_minimum_size.y > 69)
	assert(title.get_rect().end.y <= caption.position.y)
	assert(caption.get_rect().end.x < stamp.position.x)
	entry.done = true
	title.text = "Crossing"
	Journal.decorate(book, row, entry)
	assert(stamp.text.is_empty() and caption.size.x == title.size.x)
	assert(row.custom_minimum_size.y == 69 and caption.position.y == 35)
	entry.done = false
	entry.offer = false
	entry.completion_reward = "12 XP"
	entry.objective = "Lay out hearth plots with the Tollman"
	Journal.decorate(book, row, entry)
	assert(caption.text == entry.objective and caption.get_line_count() == 2)
	assert(row.custom_minimum_size.y >= 90 and caption.get_rect().end.x < stamp.position.x)
	assert(caption.get_rect().end.y < row.custom_minimum_size.y)
	entry.objective = "Speak to Ada"
	Journal.decorate(book, row, entry)
	assert(caption.get_line_count() == 1 and row.custom_minimum_size.y == 69)
	book.free()


func _check_beacon() -> void:
	var book := Page.new()
	book.route_id = "bell"
	book.state = {"party":[{"x":29, "z":1804}], "leader":0}
	var entry := {"id":"bell", "action":"use:cradle", "beacon":{"x":14, "z":1804}}
	assert(Journal._site_bearing(book, entry) == "W  ·  15 m")
	Journal.objective_action(book, entry)
	assert(book.action == "show_map")


func _initialize() -> void:
	await process_frame
	_check_beacon()
	_check_journal_rows()
	_check_exit_actions()
	_check_bell_actions()
	_check_rescue_actions()
	_check_opening_view()
	_check_patrol()
	_check_story_work()
	_check_homeland_tracking()
	_check_story_tracking()
	_check_story_notes()
	var errand := {"id": "detour_alden", "region": "Quay", "done": false, "ready": true, "objective": "Kit", "description": "Three deliveries", "progress": "3 / 3", "action": ""}
	var original := []
	var pending := Journal.with_pending_errands(original, [{"id": "alden", "pending_errand": errand}, {"id": "mira"}])
	assert(pending.size() == 1 and original.is_empty() and not errand.has("return_home"))
	var trip := Page.new()
	Journal.describe(trip, pending[0], PackedStringArray())
	assert(trip.action == "view_home:alden" and Journal.caption(pending[0]) == "Quay")
	assert(Journal.heading(trip, pending[0], "").begins_with("Return to turn in"))
	var rare := errand.duplicate()
	rare.merge({"id": "rare_alden", "hunt": true, "reward": "Membrane", "ready": false}, true)
	pending = Journal.with_pending_errands(original, [{"id": "alden", "pending_errand": errand, "hunt": {"pending": rare}}])
	assert(pending.size() == 2 and pending[1].id == rare.id)
	trip.state.can_swap = true
	Journal.describe(trip, pending[1], PackedStringArray())
	assert(trip.alternate == "story:visit:alden:rare_alden")
	var guide := errand.duplicate()
	guide.merge({"id": "aid_alden_0", "action": "story:guide:alden", "label": "Alden", "progress": "2 / 4", "reward": "5 gold"}, true)
	pending = Journal.with_pending_errands(original, [{"id": "alden", "pending_guide": guide}])
	Journal.describe(trip, pending[0], PackedStringArray())
	assert(trip.action == guide.action and trip.enabled)
	var solo := guide.duplicate()
	solo.merge({"id": "detour_alden", "action": "story:errand:alden"}, true)
	pending = Journal.with_pending_errands(original, [{"id": "alden", "pending_errand": solo}])
	Journal.describe(trip, pending[0], PackedStringArray())
	assert(trip.action == solo.action and trip.enabled)
	trip.state.can_swap = false
	Journal.describe(trip, pending[0], PackedStringArray())
	assert(not trip.enabled)
	var bond := {"id": "bond_alden_2", "away": true, "companion": "alden", "label": "Alden", "done": false, "progress": "1 / 3", "objective": "Gather sage", "description": "A bitter smell."}
	var next_bond := {"id": "bond_alden_3", "companion": "alden", "done": false}
	var chapters := [{"companion": "alden", "done": true}, {"companion": "rook", "done": false}, next_bond]
	assert(Journal.current_bond(chapters, "alden") == next_bond)
	assert(Journal.current_bond(chapters, "mira").is_empty())
	next_bond.done = true
	assert(Journal.current_bond(chapters, "alden").is_empty())
	var bond_book := Page.new()
	var lines_bond := PackedStringArray()
	Journal.describe(bond_book, bond, lines_bond)
	assert(Journal.caption(bond).contains("Paused") and bond_book.action == "bond_hero:alden")
	assert(Journal.heading(bond_book, bond, "").contains("1 / 3"))
	assert(not "\n".join(lines_bond).contains("1 / 3") and bond_book.alternate == "")
	bond_book.state = {
		"can_swap": true, "leader": 0, "party": [{"hero_id": "brin", "name": "Brin"}],
		"roster": [{"id": "alden", "available": true, "swap": {"slot": 0}}],
		"quests": [{"id": "bond_brin_0", "companion": "brin", "done": false, "name": "Names under stone"}]
	}
	lines_bond.clear()
	Journal.describe(bond_book, bond, lines_bond)
	assert(bond_book.alternate == "resume-bond:bond_alden_2:brin" and bond_book.action == "bond_hero:alden")
	assert("Alden will take the lead." in lines_bond)
	assert("\n".join(lines_bond).contains("pauses Names under stone"))
	bond.turn_in = "Elin"
	bond.reward = "24 XP · 12 gold"
	bond.prize = {"name": "Anchor chain"}
	lines_bond.clear()
	Journal.describe(bond_book, bond, lines_bond)
	assert(Journal.caption(bond) == "Turn in with Alden")
	assert(Journal.heading(bond_book, bond, "").contains("Paused"))
	assert("\n".join(lines_bond).contains(bond.reward) and "Anchor chain" in lines_bond)
	bond_book.state.quests[0].offer = true
	lines_bond.clear()
	Journal.describe(bond_book, bond, lines_bond)
	assert(not "\n".join(lines_bond).contains("pauses"))
	bond_book.state.roster[0].swap.blocked = "Help Brin up or rest before replacing them."
	bond_book.alternate = ""
	lines_bond.clear()
	Journal.describe(bond_book, bond, lines_bond)
	assert(bond_book.alternate.is_empty() and bond_book.action == "bond_hero:alden")
	assert("\n".join(lines_bond).contains("Help Brin up"))
	bond_book.state.roster[0].erase("swap")
	bond_book.alternate = ""
	lines_bond.clear()
	Journal.describe(bond_book, bond, lines_bond)
	assert(bond_book.alternate == "resume-bond:bond_alden_2:" and not "\n".join(lines_bond).contains("lead"))
	bond.done = true
	assert(Journal.caption(bond) == "Complete")
	bond.reward = "9 gold"
	bond.discovery = {"source": "Well", "finding": "A dark vein creeps up each wet stem."}
	lines_bond.clear()
	Journal._objective(bond, lines_bond)
	assert(lines_bond.size() == 3 and "9 gold" in lines_bond[0])
	assert("Well" in lines_bond[1] and bond.discovery.finding in lines_bond[1])
	assert(lines_bond[2] == bond.description)
	var paused := {"id": "aid_alden_0", "action": "story:resume", "label": "Resume quest", "done": false, "ready": false, "objective": "Meet the guide", "reward": "8 XP", "description": "Guide", "progress": "2 / 5"}
	var guide_book := Page.new()
	assert(Journal.heading(guide_book, paused, "").begins_with("Paused"))
	for fighting in [true, false]:
		guide_book.state.combat = fighting
		Journal.describe(guide_book, paused, PackedStringArray())
		assert(guide_book.action == "story:resume" and guide_book.alternate == "" and guide_book.enabled != fighting)
	_check_offers()
	_check_optional_tasks()
	_check_openings()
	_check_receipts()
	_check_practice()
	_check_tracking()
	_check_search_area()
	_check_local_errands()
	assert(Journal.ranked_name({"level": 3, "name": "Ford"}) == "Lv 3  ·  Ford")
	assert(Journal.ranked_name({"name": "Field guide"}) == "Field guide")
	assert(Journal.level_warning(6, 1) == "Dangerous at level 1")
	assert(Journal.level_warning(6, 3) == "Hard at level 3")
	assert(Journal.level_warning(6, 4).is_empty())
	assert(Journal.level_warning(6, 15).is_empty())
	assert(Journal.level_color(15, 10) == Color("ff8173"))
	assert(Journal.level_color(13, 10) == Color("ffa456"))
	assert(Journal.level_color(8, 10) == Color("ffe165"))
	assert(Journal.level_color(7, 10) == Color("83df8d"))
	assert(Journal.level_color(5, 10) == Color("83df8d"))
	assert(Journal.level_color(4, 10) == Color("a6afb6"))
	assert(Journal.level_color(1, 6) == Color("a6afb6"))
	var open := {"id": "one", "done": false, "action": "use:inn", "ready": false}
	var local := {"id": "two", "done": false, "local": true, "action": "use:inn", "ready": false}
	var claim := {"id": "three", "done": false, "action": "quest:three", "ready": true}
	var entries := {"quests/one": open, "quests/two": local, "quests/three": claim}
	var state := {"quests": [open, claim, local]}
	assert(Journal.route_id(state) == "two")
	assert(Journal.preferred(entries, Journal.route_id(state), "") == "quests/two")
	state.pinned = "one"
	assert(Journal.route_id(state) == "one")
	state.hide_objective = true
	assert(Journal.route_id(state) == "")
	assert(Journal.preferred(entries, "", state.pinned) == "quests/one")
	state.hide_objective = false
	state.story = {"id": "fenn"}
	assert(Journal.route_id(state) == "fenn")
	state.town_work = {"route": {"id": "project"}}
	assert(Journal.route_id(state) == "fenn")
	state.erase("town_work")
	state.pinned = "aid_fenn_0"
	state.quests.append({"id": state.pinned, "done": false, "offer": true})
	assert(Journal.route_id(state) == state.pinned)
	state.quests.pop_back()
	assert(Journal.route_id(state) == "fenn")
	state.pinned = "detour_fenn"
	state.quests.append({"id": state.pinned, "done": false})
	assert(Journal.route_id(state) == state.pinned)
	state.frontier = {"active": true}
	assert(Journal.route_id(state) == "confluence")
	assert(Journal.preferred(entries, "", "") == "quests/three")
	var cord_visit := {"prologue": true, "done": false, "ready": false}
	var cord_entry := {"local": true, "done": false, "objective": "Match the cord", "ready": false}
	var cord_rows := {"quests/home": cord_visit, "quests/cord": cord_entry}
	assert(Journal.preferred(cord_rows, "", "") == "quests/cord")
	assert(Journal.preferred(cord_rows, "", "home") == "quests/home")
	assert(Journal.preferred(cord_rows, "home", "") == "quests/home")
	cord_entry.offer = true
	assert(Journal.preferred(cord_rows, "", "") == "quests/home")
	cord_entry.offer = false
	cord_entry.done = true
	assert(Journal.preferred(cord_rows, "", "") == "quests/home")
	var book := {
		"state": {"party": [{"x": 0, "z": 0}], "leader": 0, "pinned": "one"},
		"route_id": "one",
		"journal_sites": {"inn": Vector2(3., 4.)}
	}
	var mission := {"prologue": true, "id": "one", "action": "", "next_site": "inn"}
	assert(Journal.heading(book, mission, "Story") == "SE  ·  5 m    |    Story")
	mission.action = "use:unmarked"
	assert(Journal.heading(book, mission, "Story") == "Story")
	mission.action = "use:inn"
	book.route_id = "detour"
	assert(Journal.heading(book, mission, "Story") == "Story")
	book.route_id = "one"
	book.state.guidance = "@work"
	assert(Journal.heading(book, mission, "Story") == "Story")
	book.state.guidance = "@story"
	book.state.party[0].x = 3
	assert(Journal.heading(book, mission, "Story").begins_with("S  ·  4 m"))
	book.state.party[0].x = 0
	book.state.enemies = [{"id": "inn", "x": -6.21, "z": 0., "hp": 20}]
	book.state.scout_id = "inn"
	assert(Journal.heading(book, mission, "Story").begins_with("W  ·  6.2 m"))
	book.state.erase("scout_id")
	book.state.target = "inn"
	book.state.enemies[0].x = 8.4
	assert(Journal.heading(book, mission, "Story").begins_with("E  ·  8.4 m"))
	book.state.enemies[0].hp = 0
	assert(Journal.heading(book, mission, "Story").begins_with("SE  ·  5 m"))
	book.state.erase("target")
	book.state.erase("enemies")
	open.progress = "1 / 2"
	assert(Journal.heading(book, open, "").ends_with("SE  ·  5 m"))
	book.state.fellow = {"paused": true, "visit": "inn", "guide": {"x": 0, "z": -8}}
	assert(Journal.heading(book, open, "").ends_with("N  ·  8 m"))
	book.state.fellow.paused = false
	assert(Journal.heading(book, open, "").ends_with("SE  ·  5 m"))
	open.action = "use:unmarked"
	assert(not Journal.heading(book, open, "").ends_with(" m"))
	book.route_id = ""
	assert(Journal.heading(book, open, "").begins_with("Pin paused"))
	assert(Journal.heading(book, {"help": true}, "Guide") == "Guide")
	print("Journal mission priority, hidden pins, selection and visible site range passed")
	quit()
