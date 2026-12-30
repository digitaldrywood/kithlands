extends RefCounted
## Route selection and field notes use the same snapshot as the journal.
const Finds := preload("res://field_finds.gd")
enum Tab { ALL, ACTIVE, OFFERS, DONE, RESCUE, GUIDE, BONDS, TRAILS }
const NOTES := [
	[
		"compass",
		"Your first steps",
		"Travel and speak to a local",
		(
			"Click the ground to travel. Press F for the marked action or click another person."
			+ " {movement} Space jumps."
		),
		(
			"Tap the ground to follow a path. Drag the stick lightly to walk. Tap the nearby"
			+ " action when you reach a person. Zoom cycles camera distance."
		),
		(
			"Pin a quest in the journal. Select its objective to see the map. Once you’re"
			+ " beside the quest giver, select the objective again to talk."
		)
	],
	[
		"charm",
		"Find your way",
		"Compass, missions and pins",
		(
			"Left-drag to look around while moving. Right-drag to steer. Scroll to zoom."
			+ " Home or backslash resets the view. Press M for the map, J for the journal or ? for this guide."
		),
		"Tap the round map to expand it. Tap the quest title to open the journal.",
		(
			"Select an open Vale quest and choose Pin quest. A campaign takes priority"
			+ " until you leave it. Use the tracking switch to hide the objective. Compass"
			+ " options control map bearings separately."
		)
	],
	[
		"blade",
		"Read a battle",
		"Targets, skills and cooldowns",
		(
			"Tab targets. End faces the foe. Enter or right-click attacks. Hover for skill details."
		),
		(
			"Tap Look to face a foe. Tap to attack, then again to pursue. Hold a skill for details."
		),
		(
			"Auto-attacks start in range. Move out of red circles or press the teal arrow to run clear."
			+ " A level 3 tank can interrupt with Daze. Shading shows cooldown."
		)
	],
	[
		"food",
		"Between fights",
		"Food, water and First Aid",
		"After combat, press B. Stand still on foot. Eat for health or drink for mana.",
		"After combat, tap Bags. Stand still on foot. Eat for health or drink for mana.",
		"Bandage even in combat. Moving or taking a hit breaks the wrap."
	],
	[
		"armor",
		"Build a company",
		"Recruit, equip and lead",
		(
			"R roster · C gear · P spells · N talents"
			+ "\nF1–F3 lead · T orders · Shift+F formation"
		),
		"Tap the bag for Roster or Party. Tap a portrait to switch leaders.",
		(
			"You can add a third hero during The second lantern. Choose Add hero at camp or an inn."
			+ " Finish their solo story. Bring one Tank, one DPS and one Healer."
		)
	],
	[
		"rally",
		"Take command",
		"Auto, Normal and Boss",
		"Press T. Select the leader and choose Auto for all.",
		"Open Orders. Select the leader and tap Auto for all.",
		(
			"Companions use Boss orders when a boss joins combat. Pin a profile to"
			+ " override Auto. Select a hero to edit and save priorities. Switch leaders"
			+ " to put the last hero back on duty."
		)
	],
	[
		"mend",
		"Heal or attack?",
		"Mana and threat",
		"Shift-click a portrait or press Shift + F1–F3 to heal that ally. Group heals still cover visible allies. Press T to edit healer orders.",
		"Hold the heal icon beside an injured ally to inspect. Tap to heal. Use the action bar for group heals. Tap Orders to edit healer priorities.",
		(
			"Enable Deal damage and Avoid aggro. Set Keep mana to reserve energy for"
			+ " healing. The healer attacks when allies are safe and threat is low."
			+ " Raise the healing threshold for bosses."
		)
	],
	[
		"coffer",
		"Collect your loot",
		"Gold sparks",
		"Click a body or pouch with gold sparks, or press {loot}. Shift-click or press Shift+{loot} to take one nearby pile.",
		"Tap a fallen enemy or pouch with gold sparks.",
		(
			"Some enemies drop nothing. Auto-loot in Bags takes the pile you select."
			+ " Otherwise, tap i to inspect or a row to take it. Leftovers stay in a pouch."
		)
	],
	[
		"gem",
		"Wear your finds",
		"Gear and improvements",
		"Press I for equipment. Drag the preview to rotate your hero.",
		"Open the bag and choose Equipment. Drag the preview to rotate your hero.",
		(
			"Select a slot, compare the bonuses and try a piece on. Armor depends on the"
			+ " class. A workbench or forge offers improvements. Review the cost before"
			+ " confirming."
		)
	],
	[
		"herb",
		"Gather and make",
		"Craft at the station shown on the recipe",
		"Click a plant, ore or ripples. Stand still. Use the prompt marked F. K opens Crafting.",
		"Tap a plant, ore or ripples and stand still. Check the nearby action before tapping it.",
		(
			"To track resources, open Compass settings › Gathering filters and turn on Gathering overlay."
			+ " No filters? Learn a gathering skill in Crafting › Trades, fish once or farm once."
		)
	],
	[
		"song",
		"Gestures",
		"Sit, wave or dance",
		"Press / to start a command. Try /wave and press Enter. Use /emotes to see every gesture. Esc cancels typing.",
		"Tap Gestures below and choose a pose for your hero.",
		"Choose Sit to settle on the ground. Move or choose Stand to get back up."
	],
	[
		"bag",
		"Your adventure",
		"Saves and settings",
		(
			"Press F8 for adventures or F9 for settings. V toggles sound. H hides or"
			+ " restores the interface. Z changes camera distance."
		),
		(
			"Tap Saves or Rest & save to switch adventures. Choose Settings for sound,"
			+ " display and movement. Hold Zoom and release to hide the interface. Drag to turn, pinch to zoom and tap to return."
		),
		(
			"Each adventure has its own company and quest log. The local game server saves"
			+ " progress automatically. Other menus do not pause a fight."
		)
	],
]


static func loot_key(actions: String) -> String:
	for key in "Y0123456789":
		if not actions.contains(key):
			return key
	return ""


static func entries(book) -> Array:
	if book.category == Tab.GUIDE:
		return notes(book.action_keys, book.movement_mode)
	if book.category == Tab.TRAILS:
		return book.trails.entries(book.state)
	return book._journal()


static func movement_tip(actions: String, mode: int) -> String:
	if mode == 2:
		return "Hold both mouse buttons to run."
	if mode == 1:
		return "Move with the arrow keys. Hold Shift to walk."
	var sides := "A/D strafe." if mode == 3 else "A/D turn. Hold the right mouse button to strafe with A/D."
	if mode == 0 and not actions.contains("Q"):
		sides = "A/D turn. Q/E strafe."
	return "W/S move. " + sides + " Hold Shift to walk."


static func notes(actions := "", mode := 0) -> Array:
	var touch := DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")
	var rows := []
	for topic in NOTES:
		rows.append(
			{
				"id": "guide_" + topic[0],
				"help": true,
				"icon": topic[0],
				"name": topic[1],
				"caption": topic[2],
				"description": topic[4 if touch else 3].replace("{loot}", loot_key(actions)).replace("{movement}", movement_tip(actions, mode)),
				"tip": topic[5]
			}
		)
	return rows


static func with_pending_errands(quests: Array, roster: Array) -> Array:
	var rows := quests.duplicate()
	for hero in roster:
		var saved: Dictionary = hero.get("checkpoint", {})
		if saved.get("story"):
			rows.append({
				"id": "paused_" + hero.id, "paused_story": hero.id, "name": saved.story,
				"label": hero.name, "region": hero.homeland, "progress": saved.progress,
				"description": saved.recap, "objective": saved.get("objective", ""), "action": "", "reward": "",
				"done": false, "ready": false
			})
		var hunt: Dictionary = hero.get("hunt", {})
		for pending in [hero.get("pending_errand"), hero.get("pending_watch"), hunt.get("pending"), hero.get("pending_guide")] + hero.get("pending_side", []):
			if pending:
				var entry: Dictionary = pending.duplicate()
				entry.return_home = hero.id
				rows.append(entry)
	return rows


static func priority(q: Dictionary, level: int) -> int:
	if q.done:
		return 9
	if q.get("paused_story"):
		return 2
	if q.get("return_home"):
		return 3
	if q.get("local", false):
		return 0
	if q.ready:
		return 1 if q.get("action", "").begins_with("quest:") else 2
	var gap := int(q.get("level", level)) - level
	var offer := int(q.get("offer", false))
	if gap >= 3:
		return 7 + offer
	if gap < -2:
		return 5 + offer
	return 3 + offer


static func before(a: Dictionary, b: Dictionary, level: int) -> bool:
	var left := priority(a, level)
	var right := priority(b, level)
	if left != right:
		return left < right
	if left == 2:
		return a.get("turn_in_distance", INF) < b.get("turn_in_distance", INF)
	if left < 2 or a.done:
		return false
	if a.get("recommended", false) != b.get("recommended", false):
		return a.get("recommended", false)
	var delta_a := int(a.get("level", level)) - level
	var delta_b := int(b.get("level", level)) - level
	if absi(delta_a) != absi(delta_b):
		return absi(delta_a) < absi(delta_b)
	if delta_a != delta_b:
		return delta_a < delta_b
	return a.get("action", "").begins_with("quest:") and not b.get("action", "").begins_with("quest:")


static func ordered(quests: Array, level: int) -> Array:
	var rows := []
	var less := before.bind(level)
	for quest in quests:
		rows.insert(rows.bsearch_custom(quest, less, false), quest)
	return rows


static func tracked(info: Dictionary) -> Dictionary:
	var id: String = info.get("pinned", "")
	if info.get("hide_objective"):
		return {}
	var route: String = info.get("guidance", "")
	match route:
		"@mill":
			return info.mill_guide
		"@frontier":
			return info.frontier
		"@work":
			return info.town_work.route
		"@story":
			return info.story
	if route:
		for quest in info.get("quests", []):
			if quest.id == route:
				return quest
	var frontier = info.get("frontier")
	if frontier and frontier.active:
		return frontier
	if info.get("story") and info.story.id:
		if id.begins_with("rare_") or id.begins_with("shift_") or id.begins_with("nursery_") or id.begins_with("apiary_") or id.begins_with("roost_") or id.begins_with("conch_") or id.begins_with("testimony_") or id.begins_with("reedway_") or id.begins_with("assay_") or id.get_slice("_", 0) in ["side", "flue", "swarm", "quorum", "lift", "choir", "hearing", "wage", "grovewalk"] or id.begins_with("plumb_"):
			for quest in info.get("quests", []):
				if quest.id == id:
					return quest
		if info.get("town_work", {}).get("route"):
			return info.town_work.route
		if id.begins_with("detour_") or id.begins_with("keepsake_") or id.begins_with("aid_"):
			for quest in info.get("quests", []):
				if quest.id == id and not quest.done:
					return quest
		return info.story
	var pick := {}
	if info.get("quests"):
		for quest in info.quests:
			if quest.done:
				continue
			if id == quest.id:
				return quest
			if pick.is_empty() or before(quest, pick, info.get("level", 1)):
				pick = quest
	if (
		frontier
		and frontier.available
		and (not frontier.done or frontier.get("next_expedition"))
		and (id == "confluence" or (not pick.get("local") and not pick.get("ready") and (pick.is_empty() or pick.get("offer"))))
	):
		return frontier
	return pick


static func finished_stories(roster: Array) -> Array:
	var rows := []
	for hero in roster:
		if hero.get("story_title"):
			rows.append({
				"id": "history_" + hero.id,
				"name": hero.story_title,
				"caption": hero.name + "   ·   Completed story",
				"archive": hero.id,
				"history": hero.get("history", []),
				"help": true,
				"done": true
			})
	return rows


static func rewards(recent: Array) -> Dictionary:
	return {
		"id": "reward_history",
		"name": "Recent rewards",
		"icon": "gem",
		"caption": "Newest first   ·   Last eight awards",
		"help": true,
		"done": true,
		"receipts": recent
	}


static func _resume_bond(book, entry: Dictionary, lines: PackedStringArray) -> void:
	var hero: Dictionary = book._hero(entry.companion)
	book._action("bond_hero:" + entry.companion, "View %s in roster" % entry.label)
	if entry.get("role_conflict"):
		lines.append("[color=#f3ce87]%s[/color]" % entry.role_conflict)
	if not book.state.get("can_swap") or not hero.get("available") or hero.get("active"):
		lines.append("At camp or an inn, add %s to your party to continue." % entry.label)
		return
	if hero.get("reserve_status"):
		lines.append("%s returns with %s. Rest to recover." % [entry.label, hero.reserve_status])
	var caption := "Add %s to party" % entry.label
	var replaced := ""
	lines.append("Changing the party here also tracks this quest.")
	if hero.get("swap"):
		if hero.swap.get("blocked"):
			lines.append("[color=#f3ce87]%s[/color]" % hero.swap.blocked)
			return
		var slot := int(hero.swap.slot)
		var outgoing: Dictionary = book.state.party[slot]
		replaced = outgoing.hero_id
		caption = "Replace %s with %s" % [outgoing.name, entry.label]
		if slot == int(book.state.leader):
			lines.append("%s will take the lead." % entry.label)
		var quest := current_bond(book.state.get("quests", []), outgoing.hero_id)
		if quest and not quest.get("offer"):
			lines.append("This pauses %s. Your progress is saved." % quest.name)
	book._alternate("resume-bond:" + entry.id + ":" + replaced, caption)


static func describe(book, e: Dictionary, lines: PackedStringArray) -> void:
	if e.get("paused_story"):
		lines.append("[color=#f3ce87]%s   ·   %s[/color]" % [e.label, e.region])
		if e.objective:
			lines.append("[color=#8de0b2]Next[/color]   " + e.objective)
		lines.append("\n" + e.description)
		if book.state.get("can_swap"):
			lines.append("\nContinue as %s. Your current lineup is saved." % e.label)
			book._action("story:chapter:" + e.paused_story, "Resume solo")
			book._alternate("bond_hero:" + e.paused_story, "View in roster")
		else:
			lines.append("\nReturn to camp or an inn to resume this story.")
			book._action("bond_hero:" + e.paused_story, "View in roster")
		return
	if e.get("archive"):
		if e.history.is_empty():
			lines.append("Opening story…")
		else:
			_append_history(e.history, lines)
		book._action("bond_hero:" + e.archive, "View in roster")
		return
	if e.get("return_home"):
		var next := "Talk to " + str(e.turn_in) if e.get("turn_in") else str(e.objective)
		lines.append("[color=#f3ce87]%s[/color]   ·   %s" % [e.region, next])
		var resume := str(e.get("action", ""))
		if resume.begins_with("story:guide:") or resume.begins_with("story:errand:"):
			lines.append("Solo   ·   " + e.label + "   ·   " + e.progress)
			lines.append(e.description)
			lines.append("Reward   ·   " + e.reward)
			if not book.state.get("can_swap"):
				lines.append("Return to camp or an inn to resume this journey.")
			book._action(e.action, "Resume solo", book.state.get("can_swap", false))
			return
		if e.get("hunt"):
			lines.append("Trophy   ·   " + e.reward)
		elif e.get("ready") and e.get("reward"):
			lines.append("Reward   ·   " + e.reward)
		if not book.state.get("can_swap"):
			lines.append("Gather at camp or an inn to travel with your party.")
		lines.append(e.description)
		book._action("view_home:" + e.return_home, "View homeland")
		if book.state.get("can_swap"):
			book._alternate("story:visit:%s:%s" % [e.return_home, e.id], "Travel & track")
		return
	if paused_bond(e):
		lines.append("[color=#f3ce87]%s[/color]" % e.objective)
		_resume_bond(book, e, lines)
		if e.get("reward"):
			lines.append("[color=#8de0b2]Reward[/color]   " + e.reward)
		if e.get("prize"):
			lines.append(book._quest_prize(e.prize))
		lines.append(e.description)
		_connections(book, e, lines)
		return
	if e.has("trail"):
		book.trails.describe(book, e, lines)
		return
	if e.get("receipts"):
		for row in e.receipts:
			var details := PackedStringArray()
			if row.get("xp"):
				details.append("%d company XP" % row.xp if row.get("training") else "%d XP" % row.xp)
			if row.get("gold"):
				details.append("%d gold" % row.gold)
			if row.get("loot"):
				details.append(row.loot)
			lines.append("[color=#f3ce87]%s[/color]" % row.name)
			lines.append("  ·  ".join(details))
			if row.get("practice_trade"):
				practice_link(book, row.practice_trade, row.student, lines)
			_reward_link(book, row, lines)
			if row.get("training"):
				lines.append("[color=#9edebc]Training   %s[/color]" % row.training)
		book._action("open_log", "Return to journal")
		return
	if e.get("id") == "guide_food":
		_recovery_note(book, e, lines)
		return
	if e.get("help"):
		lines.append("[color=#f3ce87]Controls[/color]")
		lines.append(e.description)
		lines.append(e.tip)
		book._action("open_log", "Return to journal")
		book._alternate("gestures", "Gestures")
		return
	if e.get("prologue"):
		book._story_choices(e, lines)
		return
	if e.done:
		_reward_link(book, e, lines)
	if e.get("expedition"):
		_expedition(book, e, lines)
		if e.active or not e.available:
			return
	else:
		var can_compare: bool = not e.ready and not e.done and e.has("prize") and not e.prize.is_empty()
		var comparing: bool = can_compare and book.comparing_reward
		var clue_first: bool = not comparing and e.has("discovery") and e.has("route_choices")
		if not e.ready and not e.done:
			var level := int(e.get("level", 0))
			var hero := int(book.state.get("level", 1))
			var hint := level_warning(level, hero)
			var heading := "[color=#%s]%s[/color]" % [level_color(level, hero).to_html(false), hint] if hint else ""
			var guide := party_guide(e)
			if guide and not comparing:
				if heading:
					heading += "     ·     "
				if e.get("formation_hint"):
					heading += "[url=formation:%s][color=#91dbef][u]%s[/u][/color][/url]" % [e.formation_hint, guide]
				else:
					heading += "[color=#f3ce87]%s[/color]" % guide
			if can_compare and not clue_first:
				var label := "‹  Quest details" if comparing else "Compare gear  ›"
				if heading:
					heading += "     ·     "
				heading += "[url=compare_reward:%s][color=#91dbef]%s[/color][/url]" % [e.id, label]
			if heading:
				lines.append(heading)
			if not comparing and e.get("alternate_quest"):
				var alternative: Dictionary = e.alternate_quest
				lines.append("[url=chapter:%s][color=#91dbef][u]View %s  ›[/u][/color][/url]" % [alternative.id, alternative.label])
		if not comparing and e.get("action", "").begins_with("use:"):
			var district: String = book.search_areas.get(e.action.trim_prefix("use:"), "")
			var local := nearby(book.state, e.action.trim_prefix("use:"))
			if local.get("inspection") == e.id:
				lines.append("[color=#8de0b2]Ready to inspect[/color]")
			elif district:
				lines.append("[color=#f3ce87]Search   %s[/color]" % district)
		if comparing:
			lines.append("[color=#8de0b2]Reward[/color]   " + e.reward)
			lines.append(book._quest_prize(e.prize))
		else:
			_objective(e, lines, book._quest_prize(e.prize) if e.ready and e.get("prize") else "")
			if can_compare and clue_first:
				lines.append("[url=compare_reward:%s][color=#91dbef]Compare gear  ›[/color][/url]" % e.id)
		if e.get("action") == "story:resume":
			var fighting: bool = book.state.get("combat", false)
			book._action(e.action, "Escape combat first" if fighting else e.label, not fighting)
			return
		objective_action(book, e)
		if e.get("trade_helper"):
			var helper: Dictionary = e.trade_helper
			book._chapter("trade_lead:" + helper.hero, "Switch to %s   ·   %s" % [helper.name, helper.trade])
		_connections(book, e, lines)
	if e.done:
		return
	var pinned: bool = e.id == book.state.get("pinned", "")
	var command: String = "pin:auto" if pinned else "pin:" + e.id
	var caption := "Unpin" if pinned else "Pin quest"
	if e.get("local") and book._story():
		var giver := errand_giver(e, book.state)
		if e.get("offer") and giver:
			lines.append("[color=#f3ce87]Talk to %s to accept.[/color]" % giver)
			caption = "Track giver"
		elif e.get("ready") and e.get("turn_in"):
			caption = "Track turn-in"
		else:
			caption = "Track objective"
		if pinned:
			caption = "Stop tracking"
	elif book._story() or book.state.get("frontier", {}).get("active"):
		lines.append("Vale pins resume after this mission.")
	if e.get("expedition") and e.get("cancel"):
		book._chapter(command, caption)
	else:
		book._alternate(command, caption)


static func patrol(info: Dictionary, id: String) -> Dictionary:
	if not id or info.get("combat") or info.get("envoy", {}).get("id") == id:
		return {}
	if info.get("target") != id and (info.get("target") or info.get("scout_id") != id):
		return {}
	if nearby(info, id):
		return {}
	for enemy in info.get("enemies", []):
		if enemy.id == id and enemy.hp > 0:
			return enemy
	return {}


static func site_point(state: Dictionary, id: String, home: Vector2) -> Vector2:
	var fellow: Dictionary = state.get("fellow", {})
	if fellow.get("paused") and id == fellow.get("visit") and fellow.has("guide"):
		return Vector2(fellow.guide.x, fellow.guide.z)
	return home


static func nearby(state: Dictionary, site_id: String) -> Dictionary:
	for option in state.nearby if state.get("nearby") else []:
		if option.id == site_id:
			return option
	return {}


static func conversation(entry: Dictionary) -> String:
	var id: String = entry.get("id", "")
	var action: String = entry.get("action", "")
	if id and not entry.get("done") and (entry.get("speaker") or action in ["quest:" + id, "quest:accept:" + id]):
		return "talk:" + id
	return ""


static func has_stations(state: Dictionary, entry: Dictionary) -> bool:
	var detour = state.get("detour")
	return detour and detour.get("stations") and detour.host == entry.get("id", "") + "_0"


static func objective_action(book, entry: Dictionary) -> void:
	var info: Dictionary = book.state
	if book.page == "quests" and entry.get("prologue") and entry.id == info.get("story", {}).get("id") and not info.get("contract_id"):
		if info.get("hide_objective") or info.get("guidance", "@story") != "@story":
			var command := "pin:story:" + str(entry.id)
			var caption := "Track main story"
			if info.get("fellow", {}).get("active"):
				caption = "Track guide"
			elif info.get("visiting"):
				caption = "Track visit"
			if entry.action.begins_with("use:") and nearby(info, entry.action.trim_prefix("use:")).is_empty():
				book._action(command, caption)
				return
			book._chapter(command, caption)
	if entry.get("beacon") and entry.action.begins_with("use:") and _tracked_now(book, entry):
		book._action("show_map", "Show on map")
		return
	if not entry.action:
		if entry.get("next_site") and route_id(book.state) == entry.id:
			book._action("show_map", "Show on map")
		elif has_stations(book.state, entry) and route_id(book.state) == entry.id:
			book._action("show_map", "Map explored stations")
		return
	var talk := conversation(entry)
	if talk:
		book._action(talk, "Discuss reward" if entry.get("ready") else "Discuss quest")
		return
	if not entry.action.begins_with("use:"):
		book._action(entry.action, entry.label)
		return
	var destination: String = entry.action.trim_prefix("use:")
	if destination and destination == book.state.get("gathering"):
		book._action(entry.action, "Stay still to finish", false)
		return
	var option := nearby(book.state, destination)
	if option.get("inspection") and option.inspection != entry.id:
		return
	if book.search_areas.has(destination) and (not option or option.get("missing_trade")):
		return
	if option:
		book._action(entry.action, entry.label if entry.get("expedition") and entry.get("active") else option.label)
		return
	if route_id(book.state) == entry.id:
		book._action("show_map", "Show on map")


static func can_review(state: Dictionary, site: String) -> bool:
	return not state.get("combat", false) and state.get("quest_hosts", {}).get(site) in ["pledge", "approach"] and not nearby(state, site).is_empty()


static func story_choice(state: Dictionary, story: Dictionary, lines: PackedStringArray) -> void:
	var site: String = story.get("choice_site", "")
	if not site:
		return
	var kind := "Optional pledge" if state.get("quest_hosts", {}).get(site) == "pledge" else "Trial or combat"
	if can_review(state, site):
		kind = "[url=review_choice:%s][color=#f3ce87]Review %s[/color][/url]" % [site, kind.to_lower()]
	lines.append("%s   ·   [url=choice:%s][color=#91dbef]%s on map[/color][/url]" % [kind, site, story.choice_name])


static func story_notes(notes: Array, lines: PackedStringArray, expanded: bool) -> void:
	var caption := "Back to objective" if expanded else "Story so far   ·   %d" % notes.size()
	lines.append("[url=story_notes][color=#91dbef]%s[/color][/url]" % caption)
	if expanded:
		_append_history(notes, lines)


static func _append_history(notes: Array, lines: PackedStringArray) -> void:
	for index in range(notes.size() - 1, -1, -1):
		var note: Dictionary = notes[index]
		lines.append("\n[color=#f3ce87]%s[/color]\n%s" % [note.title, note.text])


static func _recovery_note(book, entry: Dictionary, lines: PackedStringArray) -> void:
	var stock := {"Eat": 0, "Drink": 0, "Bandage": 0}
	for item in book._array("inventory"):
		var use: String = item.get("use", "")
		if stock.has(use):
			stock[use] += int(item.quantity)
	var note := PackedStringArray()
	note.append("[color=#f3ce87]Food %d   ·   Water %d   ·   Bandages %d[/color]" % [stock.Eat, stock.Drink, stock.Bandage])
	book._action("guide_supplies", "Open Bags")
	for trade in book._array("professions"):
		if trade.name != "First Aid":
			continue
		var hero: Dictionary = book.state.party[int(book.state.leader)]
		var skill := int(trade.get("skill", 0))
		var progress := "%d/%d" % [skill, trade.cap] if skill else "Untrained"
		note.append("[color=#9edebc]%s   ·   %s   ·   %s[/color]" % [hero.name, trade.name, progress])
		if not skill:
			note.append("Learn at a merchant or inn. No slot needed.")
		book._alternate("guide_aid", trade.name)
		break
	if not stock.Eat or not stock.Drink:
		var missing := "food and water" if not stock.Eat and not stock.Drink else "water" if stock.Eat else "food"
		note.append("[color=#f3ce87]Out of %s.[/color] Visit a merchant." % missing)
	else:
		note.append("Restock food and water at a merchant.")
	if book.state.party.size() > 1:
		note.append("Lead the hero who needs shared supplies.")
	note.append(entry.description)
	note.append(entry.tip)
	lines.append("\n".join(note))


static func supply_key(book, urgent_only := false) -> String:
	return supply_choice(book.state, book._array("inventory"), urgent_only)


static func supply_label(data: Dictionary) -> String:
	if data.get("combat") or data.get("recovery") or data.get("cast") or not data.get("inventory"):
		return ""
	var party: Array = data.get("party", [])
	if not party.any(func(member): return member.get("hp", 0) > 0 and (member.hp * 5 < member.get("max_hp", 0) * 3 or member.get("mana", 0) * 5 < member.get("max_mana", 0) * 3)):
		return ""
	var choice := supply_choice(data, data.inventory, true).trim_prefix("bag/")
	if choice:
		for item in data.inventory:
			if item.id == choice:
				return item.use
	return ""


static func supply_choice(data: Dictionary, inventory: Array, urgent_only: bool) -> String:
	var party: Array = data.get("party", [])
	var leader := int(data.get("leader", 0))
	if leader < 0 or leader >= party.size() or party[leader].get("hp", 0) <= 0:
		return ""
	var hero: Dictionary = party[leader]
	var threshold := 0.6 if urgent_only else 1.0
	var wounded: bool = hero.hp < hero.get("max_hp", 0) * threshold
	var thirsty: bool = hero.get("mana", 0) < hero.get("max_mana", 0) * threshold
	if urgent_only and not wounded and not thirsty and party.size() < 2:
		return ""
	var available := {}
	var shared := {}
	for item in inventory:
		if urgent_only and item.get("manual_supply", false):
			continue
		var use: String = item.get("use", "")
		if use not in ["Eat", "Drink", "Bandage"] or (data.get("combat") and use != "Bandage"):
			continue
		if not item.get("use_block") and not available.has(use):
			available[use] = "bag/" + item.id
		if shared.has(use):
			continue
		for option in item.get("share", []):
			if option.get("block"):
				continue
			for ally in party:
				if ally.get("hero_id") != option.hero or ally.get("hp", 0) <= 0:
					continue
				var pool := "mana" if use == "Drink" else "hp"
				if ally.get(pool, 0) < ally.get("max_" + pool, 0) * threshold:
					shared[use] = "bag/" + item.id
	if wounded and (available.has("Eat") or available.has("Bandage")):
		return available.get("Eat", available.get("Bandage"))
	for use in ["Eat", "Bandage"]:
		if shared.has(use):
			return shared[use]
	if thirsty and available.has("Drink"):
		return available.Drink
	if shared.has("Drink"):
		return shared.Drink
	return "" if urgent_only or available.is_empty() else available.values()[0]



static func practice_link(book, trade: String, student: String, lines: PackedStringArray) -> void:
	var leader: Dictionary = book.state.party[int(book.state.leader)]
	if leader.hero_id != student:
		lines.append("Practice earned by " + str(book._hero(student).get("name", student)))
		return
	for profession in book._array("professions"):
		if profession.name == trade:
			var caption := "Review " + trade if not profession.learned else "Open " + trade
			var status := "Rank %d" % profession.level if profession.learned else "Not learned"
			if profession.get("rank"):
				status = "%s   ·   %d/%d" % [profession.rank, profession.skill, profession.cap] if profession.get("skill") else "Untrained"
			lines.append("[url=practice:%s:%s][color=#91dbef]%s   ·   %s[/color][/url]" % [student, trade, caption, status])
			return


static func _reward_link(book, row: Dictionary, lines: PackedStringArray) -> void:
	var piece := _reward_piece(book, row.get("gear_id", ""))
	if piece:
		var location := "Company bag"
		if piece.get("owner_id"):
			location = "Worn by " + str(book._hero(piece.owner_id).get("name", piece.owner_id))
		elif piece.get("pack_id"):
			location = str(book._hero(piece.pack_id).get("name", piece.pack_id)) + "’s bag"
		elif row.get("gear_hero_id"):
			var recipient: Dictionary = book._hero(row.gear_hero_id)
			if recipient.get("role") == piece.get("role") and recipient.get("name"):
				location = "For " + recipient.name
				if not recipient.get("active") and not book.state.get("can_swap"):
					lines.append(location + "   ·   Inspect at camp or an inn")
					location = ""
		if location:
			lines.append("[url=reward:%s][color=#91dbef]Inspect gear   ·   %s[/color][/url]" % [piece.id, location])


static func _reward_piece(book, id: String) -> Dictionary:
	if id:
		for piece in book._array("inventory"):
			if piece.id == id and piece.get("slot"):
				return piece
	return {}


static func direct_crew(meta: Variant, book) -> void:
	if book.page == "quests" and str(meta).begins_with("formation:"):
		var shape: String = book.items.get(book.selection, {}).get("formation_hint", "")
		if shape and meta == "formation:" + shape and shape != book.state.get("formation"):
			book.formation_requested.emit(shape)
		return
	if meta == "review_departure" and book.page == "quests":
		var entry: Dictionary = book.items.get(book.selection, {})
		if departure_upgrades(entry, book.state) > 0:
			book.show_page("bag", "departure")
		return
	if book.page == "quests" and str(meta).begins_with("clue:"):
		var chapter: Dictionary = book.items.get(book.selection, {})
		var clue: Dictionary = chapter.get("optional_loot", {})
		if clue and not chapter.done and meta == "clue:%s:%s" % [chapter.id, clue.id]:
			book.locate_clue.emit(clue)
		return
	if book.page == "quests" and str(meta).begins_with("lesson:"):
		var selected_quest: Dictionary = book.items.get(book.selection, {})
		for lesson in selected_quest.get("lessons", []):
			if meta == lesson.id:
				book.ordered.emit(str(meta))
				return
		return
	if book.page == "quests" and (str(meta).begins_with("patrol:track:") or str(meta).begins_with("bell:track:") or str(meta).begins_with("chest:track:")):
		var quest: Dictionary = book.items.get(book.selection, {})
		for route in quest.get("route_choices", []):
			if meta == route.id:
				book.ordered.emit(str(meta))
				return
		return
	if str(meta).begins_with("detour:track:") and book.page == "quests":
		var selected: Dictionary = book.items.get(book.selection, {})
		for stop in selected.get("other_stops", []):
			if meta == "detour:track:" + stop.id:
				book.ordered.emit(str(meta))
				return
		return
	if str(meta).begins_with("practice:") and book.page == "quests":
		var leader: Dictionary = book.state.party[int(book.state.leader)]
		for profession in book._array("professions"):
			if meta == "practice:%s:%s" % [leader.hero_id, profession.name]:
				book.show_trade(profession.name)
				return
	elif str(meta).begins_with("reward:") and book.page == "quests":
		var piece := _reward_piece(book, str(meta).trim_prefix("reward:"))
		if piece:
			book.show_page("equipment")
			book.equipment.open_item(piece)
	elif str(meta).begins_with("compare_reward:") and book.page == "quests":
		var entry: Dictionary = book.items.get(book.selection, {})
		if entry.get("prize") and not entry.done and not entry.ready and meta == "compare_reward:" + entry.id:
			book.comparing_reward = not book.comparing_reward
			book._update()
			book.lore.scroll_to_line(0)
	elif meta in ["story_notes", "story_homeland"]:
		var current: Dictionary = book._story()
		var homeland := str(meta) == "story_homeland"
		var required := "completion_reward" if homeland else "notes"
		if book.page == "quests" and current.get(required) and book.selection == "quests/" + current.id:
			var section: String = ("home:" if homeland else "") + current.id
			book.reading_story = "" if book.reading_story == section else section
			book._update()
			book.lore.scroll_to_line(0)
	elif book.page == "quests" and str(meta).begins_with("reminder:"):
		var story: Dictionary = book._story()
		if story.get("reminder_site") and book.selection == "quests/" + story.id and meta == "reminder:" + story.reminder_site:
			book.locate_service.emit(story.reminder_site)
	elif book.page == "quests" and (str(meta).begins_with("choice:") or str(meta).begins_with("review_choice:")):
		var story: Dictionary = book._story()
		var site: String = story.get("choice_site", "")
		if not site or book.selection != "quests/" + story.id:
			return
		if meta == "choice:" + site:
			book.locate_service.emit(site)
		elif meta == "review_choice:" + site and can_review(book.state, site):
			book.ordered.emit("use:" + site)
			book.handle_escape()
	elif str(meta).begins_with("chapter:"):
		open_chapter(book, str(meta))
	elif str(meta).begins_with("frontier:crew:"):
		book.ordered.emit(str(meta))


static func _duty(e: Dictionary, lines: PackedStringArray) -> void:
	var c: Dictionary = e.crew
	var carry := "Bring back " + str(c.supply)
	var aid := "%s  ·  −%d damage within 6 m" % [c.title, c.relief]
	var current := carry if c.hauling else aid
	lines.append("[color=#a8dcb3]%s[/color]" % current)
	if c.committed:
		return
	var mode := "aid" if c.hauling else "haul"
	lines.append(
		(
			"[url=frontier:crew:%s:%s][color=#91dbef]Choose %s[/color][/url]"
			% [mode, e.next_site, aid if c.hauling else carry]
		)
	)
	lines.append("Choose before the patrol spots you.")


static func departure_upgrades(entry: Dictionary, data: Dictionary) -> int:
	if not entry.get("expedition") or entry.get("action") not in ["frontier:go", "frontier:reckoning"]:
		return 0
	if data.get("combat") or not data.get("inventory"):
		return 0
	var count := 0
	for item in data.inventory:
		if Finds.compare_ratings(item) == Finds.Comparison.GAIN:
			count += 1
	return count


static func _expedition(book, e: Dictionary, lines: PackedStringArray) -> void:
	if e.get("cancel", "") and e.get("available"):
		lines.append("[color=#8de0b2]Accepted   ·   Depart from camp with three heroes.[/color]")
	elif e.get("offer") and e.action.begins_with("frontier:accept:"):
		lines.append("[color=#f3ce87]Available   ·   Accept now and depart when ready.[/color]")
	else:
		lines.append("[color=#f3ce87]" + e.objective + "[/color]")
	var upgrades := departure_upgrades(e, book.state)
	if upgrades:
		var label := "Review 1 upgrade" if upgrades == 1 else "Review %d upgrades" % upgrades
		lines.append("[url=review_departure][color=#91dbef][u]%s in Bags[/u][/color][/url]" % label)
	if e.get("escort", ""):
		lines.append(
			(
				"[color=#8de0b2]Escort[/color]   %s   ·   %.1f m"
				% [e.escort, e.get("crew", {}).get("range", 0)]
			)
		)
		if e.get("crew"):
			_duty(e, lines)
	lines.append(e.description)
	if e.reward:
		lines.append("[color=#8de0b2]Reward[/color]   " + e.reward)
	if e.checkpoint and book.site_names.has(e.checkpoint):
		lines.append("Checkpoint   " + book.site_names[e.checkpoint])
	for field in ["rescued", "repaired"]:
		if not e.get(field):
			continue
		var places := PackedStringArray()
		for id in e[field]:
			places.append(book.site_names.get(id, id))
		lines.append(field.capitalize() + "    " + ", ".join(places))
	objective_action(book, e)
	if e.get("cancel", ""):
		book._alternate(e.cancel, "Cancel trip")
	elif e.active and e.action != "frontier:leave":
		book._leave_mission()


static func _connections(book, entry: Dictionary, lines: PackedStringArray) -> void:
	var children := []
	var previous: Dictionary = {}
	var chapters: Array = book.state.get("away_bonds" if entry.get("away") else "quests", [])
	for q in chapters:
		if q.get("previous", "") == entry.id or q.id == entry.get("lead", ""):
			children.append(q)
		if q.id == entry.get("previous", ""):
			previous = q
	if entry.done:
		children = ordered(children, book.state.get("level", 1))
		for i in children.size():
			var child: Dictionary = children[i]
			var caption := "Read" if child.done else ("View" if child.get("offer") else "Continue")
			var command := "chapter:" + str(child.id)
			if paused_bond(child):
				caption = "Paused"
				command = "view_bond:" + str(child.id)
			var text := caption + "  ·  " + ranked_name(child)
			match i:
				0:
					book._action(command, text)
				1:
					book._alternate(command, text)
				2:
					book._chapter(command, text)
				_:
					lines.append("[url=%s][color=#91dbef]%s[/color][/url]" % [command, text])
	if previous:
		lines.append(
			(
				"[url=chapter:%s][color=#91dbef]Earlier  ·  %s[/color][/url]"
				% [previous.id, previous.name]
			)
		)


static func party_alternative(quests: Array, tracked: Dictionary) -> Dictionary:
	if tracked.get("alternate_quest"):
		for entry in quests:
			if entry.get("id") == tracked.alternate_quest.id and entry.get("recommended") and entry.get("offer") and entry.level > tracked.level:
				return entry
	return {}


static func current_bond(quests: Array, hero: String) -> Dictionary:
	for q in quests:
		if q.get("companion") == hero and not q.done:
			return q
	return {}


static func open_chapter(book, command: String) -> bool:
	if command.begins_with("trade_lead:"):
		var helper: Dictionary = book.items.get(book.selection, {}).get("trade_helper", {})
		if book.page == "quests" and helper and command == "trade_lead:" + helper.hero:
			book.trade_lead.emit(helper.hero)
		return true
	if command.begins_with("view_bond:"):
		var key := "quests/" + command.trim_prefix("view_bond:")
		book.show_page("quests")
		book._filter(Tab.BONDS, key)
		book._select(key)
		book.call_deferred("_reveal_selection")
		return true
	if command.begins_with("view_home:"):
		book.show_page("roster")
		book._filter(3, "roster/" + command.trim_prefix("view_home:"))
		book.call_deferred("_reveal_selection")
		return true
	if command.begins_with("bond_hero:"):
		book.show_page("roster")
		book._filter(0)
		book._select("roster/" + command.trim_prefix("bond_hero:"))
		book._reveal_selection()
		return true
	if command == "gestures":
		if book.page == "quests" and book.selection.begins_with("quests/guide_"):
			book.handle_escape()
			book.gestures_requested.emit()
		return true
	if book.selection == "quests/guide_food":
		if command == "guide_supplies":
			book.show_page("bag")
			book._filter(2, supply_key(book))
			book.call_deferred("_reveal_selection")
			return true
		if command == "guide_aid":
			book.show_trade("First Aid")
			return true
	if command == "open_log":
		book._filter(0)
		return true
	if not command.begins_with("chapter:") or book.page != "quests":
		return false
	var key := "quests/" + command.trim_prefix("chapter:")
	if not book.items.has(key):
		var away := false
		for entry in book.state.get("away_bonds", []):
			if key == "quests/" + entry.id:
				away = true
				break
		book._filter(Tab.BONDS if away else Tab.ALL)
	book._select(key)
	book._reveal_selection()
	return true


# Use the same entry as the HUD, including local objectives, story detours
# and the Confluence. A workshop route is part of the current story page.
static func route_id(state: Dictionary) -> String:
	var current := tracked(state)
	if current.is_empty():
		return ""
	if is_same(current, state.get("frontier")):
		return "confluence"
	if is_same(current, state.get("town_work", {}).get("route")):
		return state.story.id
	return current.get("id", "")


static func preferred(items: Dictionary, route: String, pin: String) -> String:
	for id in [route, pin]:
		var key := "quests/" + str(id)
		if id and items.has(key) and not items[key].done:
			return key
	for key in items:
		var entry: Dictionary = items[key]
		if entry.get("local") and not entry.get("offer") and not entry.done and entry.get("objective"):
			return key
	var first := ""
	for key in items:
		var q: Dictionary = items[key]
		if q.get("active") or q.get("prologue") or (q.ready and q.get("action", "").begins_with("quest:")):
			return key
		if (
			first.is_empty()
			or (not q.done and (items[first].done or q.ready and not items[first].ready))
		):
			first = key
	return first


static func level_risk(level: int, hero_level: int) -> String:
	if level >= hero_level + 5:
		return "Dangerous"
	if level >= hero_level + 3:
		return "Hard"
	return ""


static func level_warning(level: int, hero_level: int) -> String:
	var risk := level_risk(level, hero_level)
	return "%s at level %d" % [risk, hero_level] if risk else ""


static func level_color(level: int, hero_level: int) -> Color:
	var difference := level - hero_level
	if difference >= 5:
		return Color("ff8173")
	if difference >= 3:
		return Color("ffa456")
	if difference >= -2:
		return Color("ffe165")
	if hero_level > 5 and difference <= -5 - floori(hero_level / 10.):
		return Color("a6afb6")
	return Color("83df8d")


static func party_guide(entry: Dictionary) -> String:
	if entry.get("ready") or entry.get("done") or entry.get("status", "") in ["ready", "done"]:
		return ""
	return entry.get("party_guide", "")


static func ranked_name(entry: Dictionary) -> String:
	if entry.get("level", 0) > 0:
		return "Lv %d  ·  %s" % [entry.level, entry.name]
	return entry.name


static func story_progress(entry: Dictionary) -> String:
	if entry.get("completion_reward"):
		if entry.get("offer"):
			return "Quest available"
		var progress := str(entry.progress).replace(" / ", "/")
		if progress.get_slice("/", 0).is_valid_int() and progress.get_slice("/", 1).is_valid_int():
			return progress + " steps complete"
		return progress
	return str(entry.get("progress", ""))


static func story_notice(entry: Dictionary, message: String) -> String:
	if not entry.get("notes"):
		return message
	var clue := str(entry.notes.back().text)
	if clue.is_empty() or not entry.description.begins_with(clue):
		return message
	var receipt := message.trim_suffix("  •  " + entry.objective)
	var suffix := "  •  " + clue
	if not receipt.ends_with(suffix):
		suffix = " • " + clue
		if not receipt.ends_with(" mastery" + suffix) and not receipt.ends_with(" XP" + suffix):
			return message
	var reward := receipt.trim_suffix(suffix)
	return reward if receipt == message else reward + "   ·   " + entry.objective


static func story_task(entry: Dictionary, lines: PackedStringArray) -> void:
	var title := "[color=#f3ce87]%s[/color]" % entry.objective
	if not entry.get("completion_reward"):
		lines.append(title + "   " + str(entry.progress))
		return
	lines.append(title)
	lines.append("[color=#8de0b2]Story reward[/color]   " + entry.completion_reward.replace("[", "[lb]"))


static func errand_giver(entry: Dictionary, state: Dictionary) -> String:
	var detour = state.get("detour")
	if not entry.get("local") or not detour or detour.get("host") != entry.get("id", "") + "_0":
		return ""
	return detour.get("speaker", "")


static func tracker_line(entry: Dictionary, state: Dictionary = {}) -> String:
	var objective: String = entry.label if entry.get("ready", false) else entry.objective
	if entry.get("offer"):
		var giver := errand_giver(entry, state)
		return "Talk to " + giver if giver else objective
	if entry.get("ready") and entry.get("turn_in") and errand_giver(entry, state):
		return objective
	if entry.get("subtask", false) or entry.get("completion_reward"):
		return objective
	var progress := str(entry.get("progress", "")).replace(" / ", "/")
	var count := progress.get_slice(" ", 0)
	if count.get_slice_count("/") == 2 and count.get_slice("/", 0).is_valid_int() and count.get_slice("/", 1).is_valid_int():
		return count + "    " + objective
	return objective if objective else progress


static func paused_bond(e: Dictionary) -> bool:
	return e.get("away", false) and not e.done


static func caption(e: Dictionary) -> String:
	if e.get("paused_story"):
		return e.label + "   ·   " + e.region
	if e.get("return_home"):
		return e.region
	if paused_bond(e):
		return ("Turn in with " if e.get("turn_in") else "Paused   ·   ") + e.label
	if e.done:
		return "Complete"
	var label: String = e.get("label", "")
	if e.ready:
		if e.has("turn_in_distance"):
			return "%s   ·   %d m" % [label, ceili(e.turn_in_distance)]
		return label if label else "Ready to claim"
	if not e.get("action", "") and label:
		return label
	return e.objective


static func _fit_title(row: Button) -> void:
	var title := row.get_child(1) as Label
	var caption := row.get_child(2) as Label
	var stamp := row.get_node("Status") as Label
	var extra := 24 if title.get_line_count() > 1 else 0
	var wrap := 21 if caption.get_line_count() > 1 else 0
	row.custom_minimum_size.y = 69 + extra + wrap
	title.offset_bottom = 35 + extra
	caption.offset_top = 35 + extra
	caption.offset_bottom = 63 + extra + wrap
	stamp.offset_top = caption.offset_top
	stamp.offset_bottom = caption.offset_bottom


static func _tracked_now(book, entry: Dictionary) -> bool:
	return book.route_id == entry.id and not (entry.get("prologue") and book.state.get("guidance") == "@work")


static func decorate(book, row: Button, entry: Dictionary) -> void:
	if entry.get("help") or entry.has("trail"):
		return
	var tracked_now := _tracked_now(book, entry)
	var pinned: bool = book.state.get("pinned", "") == entry.id
	var stamp := row.get_node_or_null("Status") as Label
	if not stamp:
		stamp = Label.new()
		stamp.name = "Status"
		row.add_child(stamp)
		book._label(stamp, 14, book.GOLD)
		stamp.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		stamp.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		stamp.anchor_left = 1.
		stamp.anchor_right = 1.
		stamp.offset_right = -13
		var title := row.get_child(1) as Label
		title.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		title.max_lines_visible = 2
		title.clip_text = true
		row.resized.connect(_fit_title.bind(row))
	var status := ""
	var tint: Color = book.MUTED
	if entry.done:
		status = ""
	elif entry.get("return_home"):
		status = "Turn in" if entry.ready else "Away"
		tint = book.GOLD
	elif entry.get("paused_story") or entry.get("action") == "story:resume":
		status = "Paused"
		tint = book.GOLD
	elif pinned:
		status = "Pinned"
		tint = book.GOLD if tracked_now else book.MUTED
	elif tracked_now:
		status = "Suggested" if entry.get("offer") else "Tracking"
		tint = book.GOLD
	elif entry.get("offer"):
		status = "Offer"
		tint = book.GOLD
	elif entry.ready:
		status = "Ready"
		tint = Color("8de0b2")
	else:
		var progress := str(entry.get("progress", ""))
		if progress.contains("/") and progress.length() <= 10:
			status = progress
	stamp.text = status
	stamp.add_theme_color_override("font_color", tint)
	var font := stamp.get_theme_font("font")
	var width := ceilf(font.get_string_size(status, HORIZONTAL_ALIGNMENT_LEFT, -1, stamp.get_theme_font_size("font_size")).x)
	stamp.offset_left = stamp.offset_right - width - 2
	var caption := row.get_child(2) as Label
	caption.offset_right = stamp.offset_left - 10 if status else -12
	if entry.get("completion_reward") and entry.get("objective"):
		caption.text = entry.objective
		caption.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		caption.max_lines_visible = 2
		caption.clip_text = true
	_fit_title(row)
	row.get_child(2).add_theme_color_override(
		"font_color", Color("8de0b2") if entry.ready else book.MUTED
	)


static func _site_bearing(book, entry: Dictionary) -> String:
	if entry.get("beacon") and book.state.get("party"):
		var at: Dictionary = book.state.party[int(book.state.leader)]
		return preload("res://quest_route.gd").bearing(Vector2(entry.beacon.x - at.x, entry.beacon.z - at.z))
	var action := str(entry.get("action", ""))
	var site := action.trim_prefix("use:") if action.begins_with("use:") else str(entry.get("next_site", ""))
	if not site or not book.journal_sites.has(site) or not book.state.get("party"):
		return ""
	var hero: Dictionary = book.state.party[int(book.state.leader)]
	var enemy := patrol(book.state, site) if entry.get("prologue") else {}
	var target := Vector2(enemy.x, enemy.z) if enemy else site_point(book.state, site, book.journal_sites[site])
	return preload("res://quest_route.gd").bearing(target - Vector2(hero.x, hero.z), not enemy.is_empty())


static func heading(book, e: Dictionary, caption_text: String) -> String:
	if e.get("help") or e.get("expedition") or e.has("trail") or e.get("done"):
		return caption_text
	if e.get("prologue"):
		var direction := _site_bearing(book, e) if _tracked_now(book, e) else ""
		if direction:
			var progress := story_progress(e) if e.get("completion_reward") else caption_text
			return direction + "    |    " + progress
		return caption_text
	if paused_bond(e):
		return "Paused    ·    Turn in with " + e.label if e.get("turn_in") else "Paused    ·    " + str(e.progress)
	var state := "Offer" if e.get("offer") else "In progress"
	if e.get("return_home"):
		state = "Return to turn in" if e.ready else "Away"
	elif e.get("paused_story") or e.get("action") == "story:resume":
		state = "Paused"
	elif e.get("ready"):
		state = "Ready"
	if e.id == book.state.get("pinned", ""):
		state = "Pinned" if book.route_id == e.id else "Pin paused"
	elif book.route_id == e.id:
		state = "Suggested" if e.get("offer") else "Tracking"
	var details := PackedStringArray([state])
	if e.get("offer"):
		if state != "Offer":
			details.append("Offer")
	elif e.progress:
		details.append(str(e.progress))
	var bearing := _site_bearing(book, e) if e.action.begins_with("use:") else ""
	if bearing:
		details.append(bearing)
	return "    ·    ".join(details)


static func _objective(e: Dictionary, lines: PackedStringArray, prize := "") -> void:
	if e.done:
		if e.reward:
			lines.append("[color=#8de0b2]Earned[/color]   " + e.reward)
		if e.get("discovery"):
			lines.append("[color=#a8cbe1]%s[/color]\n%s" % [e.discovery.source, e.discovery.finding])
		lines.append(e.description)
		return
	var clue_start := lines.size()
	if e.get("optional_loot"):
		var clue: Dictionary = e.optional_loot
		lines.append("[url=clue:%s:%s][color=#91dbef]Map clue   ›   %s   +%dg[/color][/url]" % [e.id, clue.id, clue.name, clue.bonus])
	var place := "[color=#a8cbe1]%s[/color]   ·   " % e.region if e.get("region") else ""
	if e.ready:
		var contact := str(e.get("turn_in", ""))
		if contact:
			var location := str(e.get("turn_in_place", ""))
			lines.append("[color=#8de0b2]Turn in[/color]   " + contact + ("   ·   " + location if location and location != contact else ""))
			var stop := str(e.label).trim_prefix("Go to ").trim_prefix("To ")
			if e.action.begins_with("use:") and stop and stop.trim_prefix("Return to ") != contact:
				lines.append("[color=#f3ce87]Next stop[/color]   " + stop)
			elif not e.action and e.label:
				lines.append("[color=#f3ce87]%s[/color]" % e.label)
			if e.get("turn_in_effect"):
				lines.append("[color=#91dbef]Unlocks[/color]   " + e.turn_in_effect)
			lines.append("[color=#8de0b2]Reward[/color]   " + e.reward)
		else:
			lines.append(place + "[color=#8de0b2]Ready to claim[/color]    " + e.reward)
			if not e.action and e.label:
				lines.append("[color=#f3ce87]%s[/color]" % e.label)
	else:
		var objective_index := lines.size()
		lines.append(place + "[color=#f3ce87]%s[/color]" % e.objective)
		for hunt in e.get("shared_hunts", []):
			lines.append("[url=chapter:%s][color=#91dbef]%s[/color][/url]" % [hunt.id, hunt.label])
		for stop in e.get("other_stops", []):
			var label := "Track %s instead" % stop.label
			if stop.get("preview"):
				label = "Track %s   ·   %s" % [stop.label, stop.preview]
			lines.append("[url=detour:track:%s][color=#91dbef]%s[/color][/url]" % [stop.id, label])
		if e.get("lessons"):
			var lessons := PackedStringArray(["[color=#f3ce87]Prepare one carving before combat[/color]"])
			for lesson in e.lessons:
				if lesson.id:
					lessons.append("[url=%s][color=#91dbef]%s[/color][/url]" % [lesson.id, lesson.label])
				else:
					lessons.append("[color=#8de0b2]%s[/color]" % lesson.label)
			lines.append("\n".join(lessons))
		if e.get("discovery"):
			lines.append("[color=#a8cbe1]%s[/color]\n%s" % [e.discovery.source, e.discovery.finding])
		if e.get("route_choices"):
			for route in e.route_choices:
				if route.id:
					var label := str(route.label) if route.id.ends_with(":auto") else "Track   " + str(route.label)
					lines.append("[url=%s][color=#91dbef]%s[/color][/url]" % [route.id, label])
				else:
					lines.append("[color=#8de0b2]Tracking   %s[/color]" % route.label)
			if e.get("discovery") and not (DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")):
				var summary := "\n".join(lines.slice(objective_index))
				lines.resize(objective_index)
				lines.append(summary)
		elif e.get("patrol_progress"):
			lines.append(e.patrol_progress)
		if e.description:
			lines.append("[color=#d9e3eb]" + e.description + "[/color]")
		if e.reward:
			lines.append("[color=#8de0b2]Reward[/color]   " + e.reward)
	if e.ready and e.get("optional_loot"):
		var handoff := "\n".join(lines.slice(clue_start))
		lines.resize(clue_start)
		lines.append(handoff)
	if prize:
		lines.append(prize)
	if e.ready and e.description:
		lines.append("[color=#becbd6]" + e.description + "[/color]")
