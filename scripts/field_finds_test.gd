extends SceneTree
## Isolated satchel and HUD. No network or saved company needed.
const Finds := preload("res://field_finds.gd")
const Satchel := preload("res://satchel.gd")
const Hud := preload("res://field_hud.gd")
var failures := 0
var opened := PackedStringArray()


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, what: String) -> void:
	if not ok:
		push_error(what)
		failures += 1


func _check_combat_notices(hud: Hud) -> void:
	var original := hud.sheet.size
	var was_touch := hud.touch
	for view in [Vector2(940, 600), Vector2(1024, 768), Vector2(1280, 720), Vector2(1440, 900), Vector2(672, 1016)]:
		hud.sheet.size = view
		for mobile in [false, true]:
			hud.touch = mobile
			var pitch := minf(72., (view.x - (40. if view.x < 940 else 580.)) / 10.)
			var key := Rect2((view.x - pitch * 10.) * .5, view.y - 104, pitch - 6, pitch - 6)
			var badge := Hud.GUIDE.badge_rect(hud, key, 132.)
			var cast := hud._cast_rect("Forge bridge links from both salvaged parts")
			check(cast.size.x >= 306. and cast.end.x <= view.x - 16., "long cast escaped screen")
			check(cast.end.y <= badge.position.y, "cast hides combo at " + str(view))
			check(hud._cast_rect("Heal").size.x == 306., "short cast changed width")
			if view.x >= 1100:
				check(cast.size.x > 306., "long objective should use available space")
			for rows in [0, 4]:
				hud.receipt_lines.resize(rows)
				var area := hud._reward_rect()
				if view.y > view.x * 1.25:
					var credit := Rect2(view.x - 338, 242, 296, 27)
					check(not area.grow(6.).intersects(credit), "notice hides quest progress")
				if rows == 0:
					area.size.y += 8.
				check(not area.grow(4.).intersects(badge), "notice hides combo at " + str(view))
				check(not area.grow(4.).intersects(cast), "notice hides cast at " + str(view))
	var previous := hud.steps.get_rect()
	var showing := hud.steps.visible
	hud.steps.show()
	hud.touch = false
	hud.sheet.size = Vector2(1280, 720)
	hud.steps.position = Vector2(16, 410)
	hud.steps.size = Vector2(280, 130)
	for count in [0, 4]:
		hud.receipt_lines.resize(count)
		check(not hud._reward_rect().grow(8.).intersects(hud.steps.get_rect()), "recruitment covers the gear reward")
	hud.steps.position = previous.position
	hud.steps.size = previous.size
	hud.steps.visible = showing
	hud.sheet.size = Vector2(672, 1016)
	hud.receipt_lines.clear()
	var foe := hud.foe
	hud.foe = {"id": "bat"}
	hud.handoff_notice = true
	var handoff := hud._reward_rect().grow(8.)
	check(handoff.end.y < hud.sheet.size.y - 322., "handoff hides the movement stick")
	check(handoff.position.y > 500., "handoff hides the selected opponent")
	hud.handoff_notice = false
	hud.foe = foe
	hud.sheet.size = original
	hud.touch = was_touch


func _run() -> void:
	var recruit := {"level": 2, "company_level": 11}
	check(not Hud.gained_level(recruit, {"level": 11}), "returning to a veteran company is not a level gain")
	check(Hud.gained_level(recruit, {"level": 12}), "company reached a new level on return")
	check(Hud.gained_level(recruit, {"level": 3, "company_level": 11}), "personal level during recruitment")
	var history := Finds.new()
	var old := {
		"id": "first", "name": "First", "slot": "", "icon": "herb", "quantity": 1,
		"value": 3, "equipped": false, "rarity": "common", "description": "A test stack."
	}
	var stack := old.duplicate()
	stack.id = "stack"
	var base := {
		"inventory": [old, stack], "leader": 0, "skills": [], "combat": false,
		"message": "", "gold": 0, "level": 1, "cast": ""
	}
	check(history.collect({}, base).is_empty(), "joining should never replay old loot")
	var reward := base.duplicate(true)
	reward.inventory[1].quantity = 4
	var gear := {"id": "gear-24", "slot": "head", "quantity": 0}
	reward.inventory.append(gear)
	var gains := history.collect(base, reward)
	check(gains.size() == 2 and gains[0].item == gear, "gear should lead a mixed pickup")
	check(gains[0].count == 1 and gains[1].count == 3, "gear and stack delta")
	var listed := history.newest_first(reward.inventory)
	check(listed[0] == gear and listed[1].id == "stack", "recent items first")
	check(reward.inventory[0] == old, "do not mutate authoritative order")
	var roster := reward.duplicate(true)
	roster.leader = 1
	roster.inventory.reverse()
	roster.inventory[0].equipped = true
	check(history.collect(reward, roster).is_empty(), "no loot for handoff or equip")
	check(history.recent[0] == gear.id, "handoff retained arrival order")
	history.collect(roster, base)
	check(gear.id not in history.recent, "sold gear must be removed")
	check(history.collect(base, {"world": {}, "inventory": [gear]}).is_empty(), "new company")
	check(history.recent.is_empty(), "no history across company loads")

	var hud := Hud.new()
	var bag := Satchel.new()
	root.add_child(hud)
	hud.hide()
	_check_combat_notices(hud)
	root.add_child(bag)
	bag.finds = hud.finds
	hud.view_find.connect(func(id): opened.append(id))
	hud.view_find.connect(bag.show_find)
	reward.inventory.pop_back()
	hud.info = base
	var pickup := hud._gain(reward)
	check(pickup == "+3 First", "new card identifies the pickup")
	hud.info = reward
	check(hud._gain(reward).is_empty(), "a lingering card cannot hide another message")
	bag.refresh(reward)
	check(hud.find_id == "stack" and "+3" in hud.reward_title, "exact gained item")
	hud.pressed_find = "first"
	hud._open_find()
	check(opened.is_empty(), "card changed mid-press")
	hud.pressed_find = "stack"
	hud.info.combat = true
	hud._open_find()
	hud.info.combat = false
	hud.finger = 0
	hud._open_find()
	hud.finger = -1
	check(opened.is_empty(), "movement or combat should block inspection")
	hud.find_button.show()
	hud.set_bag_open(true)
	check(not hud.find_button.visible and not hud._find_available(), "bag hides the pickup target")
	hud.set_bag_open(false)
	hud._open_find()
	check(opened.is_empty(), "opening bags cancels the pending pickup press")
	hud.pressed_find = "stack"
	hud.find_button.position = Vector2(350, 410)
	hud.find_button.size = Vector2(58, 66)
	hud.members[0].position = hud.find_button.position
	hud.members[0].size = Vector2(230, 60)
	hud.members[0].show()
	hud._open_find()
	check(opened.is_empty(), "member control takes precedence")
	hud.members[0].hide()
	hud._open_find()
	hud._open_find()
	check(opened == PackedStringArray(["stack"]), "single open on valid press")
	check(bag.selection == "bag/stack" and bag.items.keys()[0] == "bag/stack", "focused stack")
	check(bag.SORT_KEYS[bag.sort_order] == "auto", "default supply grouping")
	bag._sort()
	check(bag.SORT_KEYS[bag.sort_order] == "newest", "newest follows auto")
	bag._sort()
	bag.show_find("stack")
	check(bag.SORT_KEYS[bag.sort_order] == "name" and bag.selection == "bag/stack", "keep explicit sort")
	var coins := reward.duplicate(true)
	coins.gold = 6
	hud._gain(coins)
	check(hud.gold_gain == 6 and hud.gold_left > 0, "show gold separately")
	hud.info = coins
	coins = coins.duplicate(true)
	coins.gold += 4
	hud._gain(coins)
	check(hud.gold_gain == 10 and hud.find_id == "stack", "combine pickups without losing item")
	hud.info = base
	reward.loot_receipt = ["+6 gold", "First ×3"]
	hud._gain(reward)
	hud.info = reward
	coins.loot_receipt = ["+4 gold"]
	hud._gain(coins)
	check(hud.receipt_lines == PackedStringArray(["+6 gold", "First ×3", "+4 gold"]), "lost first pickup")
	check(hud.find_id == "stack", "gold hid item inspection")
	var handoff := coins.duplicate(true)
	handoff.erase("loot_receipt")
	handoff.party = [{"name": "First"}, {"name": "Second", "role": "Healer"}]
	hud.info = handoff.duplicate(true)
	handoff.leader = 1
	hud.reward_left = 1.4
	hud._gain(handoff)
	check(hud.receipt_lines == PackedStringArray(["+6 gold", "First ×3", "+4 gold"]), "handoff erased loot")
	check(hud.find_id == "stack" and is_equal_approx(hud.reward_left, 1.4), "handoff changed inspection or timer")
	hud.info.party[0].hp = 4
	handoff.party[0].hp = 0
	handoff.party[1].hp = 10
	hud.pressed_find = hud.find_id
	hud._gain(handoff)
	check(hud.rescue_left > 0. and hud.rescue_name == "Second" and hud.fallen_name == "First", "missing leader loss")
	check(not hud.pressed_find and not hud._find_available(), "rescued during item press")
	hud._advance_reward(5.)
	check(hud.rescue_left > 0., "loss hidden by overlay")
	hud.show()
	hud._advance_reward(3.)
	check(hud.rescue_left == 0. and is_equal_approx(hud.reward_left, 1.4), "lost reading time during rescue")
	check(hud.find_id == "stack" and hud.receipt_lines.size() == 3, "lost item on rescue")
	hud.hide()
	hud.info = coins
	coins = coins.duplicate(true)
	coins.loot_receipt = ["Fourth", "Fifth"]
	hud._gain(coins)
	check(is_equal_approx(hud.reward_duration, 9.0), "second page missing")
	hud._advance_reward(5.)
	check(hud.reward_left == 9., "hidden HUD lost rewards")
	hud.show()
	hud.pressed_find = hud.find_id
	hud._open_find()
	hud._open_find()
	check(opened.size() == 2 and opened[-1] == "stack", "receipt view should only open once")
	check(hud.reward_left == 9., "inspection discarded the next page")
	hud.set_bag_open(true)
	hud._advance_reward(5.)
	hud.set_bag_open(false)
	hud.receipt_covered = true
	hud._advance_reward(5.)
	hud.receipt_covered = false
	hud.hovered = 0
	hud._advance_reward(5.)
	hud.hovered = -1
	check(hud.reward_left == 9., "covered page expired")
	hud._advance_reward(4.2)
	hud.hide()
	coins.loot_receipt = ["Sixth"]
	hud._gain(coins)
	check(is_equal_approx(hud.reward_left, 4.8), "new loot stalled a full page")
	hud.reward_left = 2.3
	coins.loot_receipt = ["Seventh"]
	hud._gain(coins)
	check(hud.receipt_lines == PackedStringArray(["Fifth", "Sixth", "Seventh"]), "replayed read page")
	hud.reward_left = 0.
	hud._gain(coins)
	check(hud.receipt_lines == PackedStringArray(["Seventh"]), "expired pickup returned")
	hud.reward_left = 0.
	coins.loot_receipt = ["+18 gold", "Sword", "Trout", "Sage", "Pattern", "Lesson"]
	hud._gain(coins)
	var speaker := {"id": "speaker", "kind": "story", "prop": "npc", "name": "Elin"}
	var receipt = hud.receipt_lines.duplicate()
	hud.approach_site(speaker)
	hud._check_approach({"nearby": []})
	check(hud.toast.contains("talk to Elin") and hud.receipt_lines == receipt, "speaker replaced loot")
	var original_info = hud.info
	var original_touch = hud.touch
	hud.info = {"party": [{"x": 0., "z": 0.}, {"x": 2., "z": 3.}], "leader": 1}
	hud.sites[speaker.id] = {"x": 2., "z": -4.}
	hud.touch = false
	check(hud.approach_hint() == "N  ·  7 m  ·  Then press F  ·  Esc to cancel", "wrong leader or binding")
	hud.info.fellow = {"paused": true, "visit": speaker.id, "guide": {"x": 2., "z": 8.}}
	check(hud.approach_hint() == "S  ·  5 m  ·  Then press F  ·  Esc to cancel", "directions point to the guide’s former post")
	hud.touch = true
	hud.info.fellow.guide.x = 14.
	check(hud.approach_hint() == "SE  ·  13 m  ·  Then tap again", "guide position did not update")
	hud.info.fellow.visit = "other"
	check(hud.approach_hint().begins_with("N  ·  7 m"), "unrelated speaker moved with guide")
	hud.info.fellow.visit = speaker.id
	hud.info.fellow.paused = false
	hud.info.party[1].z = -1.
	hud.touch = true
	check(hud.approach_hint() == "N  ·  3 m  ·  Then tap again", "stale touch distance")
	hud.touch = original_touch
	hud.info = original_info
	hud.sites.erase(speaker.id)
	hud._check_approach({"nearby": [speaker]})
	check(hud.toast.is_empty() and hud.receipt_lines == receipt, "prompt stayed after arrival")
	var original_options = hud.options
	hud.options = [{"id": "other"}, speaker]
	hud._prioritize_arrival()
	check(hud.options[0] == speaker, "F ignored chosen speaker")
	hud._check_approach({"nearby": []})
	check(not hud.arrival_id, "retained speaker after leaving")
	var sent := []
	var record := func(id): sent.append(id)
	hud.ordered.connect(record)
	hud.options = [{"id": "shop"}]
	hud.approach_site(speaker)
	hud.interact_first()
	check(sent.is_empty() and hud.approach_id == speaker.id, "early F opened unrelated site")
	hud.cancel_approach()
	hud.interact_first()
	check(sent == ["use:shop"] and not hud.toast, "cancel did not restore nearby action")
	hud.approach_site(speaker)
	hud.interact_option({"id": "other"})
	check(sent == ["use:shop", "use:other"] and not hud.approach_id, "explicit selection lost")
	hud.ordered.disconnect(record)
	hud.options = original_options
	hud.approach_site(speaker)
	hud._check_approach({"combat": true, "nearby": [speaker]})
	check(not hud.arrival_id and not hud.toast, "combat kept speaker")
	hud.approach_site(speaker)
	hud.toast_left = 0.
	hud._check_approach({"nearby": [speaker]})
	check(not hud.arrival_id, "expired click changed interaction")
	hud.approach_site(speaker)
	hud.notify("New message")
	hud._check_approach({"nearby": [speaker]})
	check(hud.toast == "New message", "arrival hid another message")
	hud._notice(null, "Another notice", "")
	bag.review_loot.connect(hud.review_loot)
	bag.show_page("bag")
	check(bag.last_loot.is_visible_in_tree(), "missing Last loot button")
	bag.last_loot.pressed.emit()
	check(not bag.visible, "bag covers replay")
	check(hud.receipt_lines == PackedStringArray(coins.loot_receipt), "review lost chest contents")
	check(hud.reward_title == "Last loot" and hud.reward_left == 9., "review lost pages")
	hud.reward_left = 3.
	hud.info = coins.duplicate(true)
	var herbs := coins.duplicate(true)
	herbs.erase("loot_receipt")
	herbs.inventory[0].quantity += 1
	check(hud._gain(herbs) == "+1 First", "duplicate herb notice")
	check(hud.receipt_lines == PackedStringArray(["Pattern", "Lesson", "+1 First"]), "harvest erased unread lines")
	check(hud.find_id == "first" and hud.reward_title == "Recent gains", "wrong mixed receipt")
	hud.info = herbs
	var stashed := herbs.duplicate(true)
	stashed.inventory.pop_front()
	hud._gain(stashed)
	check(hud.reward_left > 0. and hud.find_id.is_empty(), "stashing hid the receipt")
	hud.info = stashed
	hud.info.quests = [{"id": "ford", "done": false}]
	var turn_in := stashed.duplicate(true)
	turn_in.quests = [{"id": "ford", "done": true, "name": "Ford", "reward": "15 XP"}]
	hud._gain(turn_in)
	check(hud.receipt_lines == PackedStringArray(["Pattern", "Lesson", "+1 First", "Complete   ·   Ford", "15 XP"]), "turn-in erased unread loot")
	check(hud.finds.last_loot == coins.loot_receipt, "other gains changed Last loot")
	hud.reward_left = 0.
	hud.info = base.duplicate(true)
	hud.info.skills = [{"learned": false}]
	var unlock := reward.duplicate(true)
	unlock.skills = [{"name": "Shield", "learned": true, "icon": "shield"}]
	unlock.level = 2
	hud.reward_left = 0.
	hud._gain(unlock)
	check(hud.receipt_lines[0] == "+6 gold" and hud.receipt_lines[1] == "First ×3", "loot lost on unlock")
	check(hud.find_id == "stack" and "Shield" in hud.receipt_lines[-1], "inspect after unlock")
	check(unlock.loot_receipt.size() == 2, "receipt mutated")
	hud.info = unlock.duplicate(true)
	unlock.erase("loot_receipt")
	unlock.skills[0].upgraded = true
	unlock.skills[0].name = "Guard"
	hud._gain(unlock)
	check(hud.receipt_lines[0] == "+6 gold" and "Guard" in hud.receipt_lines[-1], "upgrade erased loot")
	hud.info = unlock.duplicate(true)
	unlock.level = 3
	hud._gain(unlock)
	check(hud.receipt_lines[0] == "+6 gold" and hud.receipt_lines[-1] == "Level 3", "level erased loot")
	var old_keys := hud.action_keys
	var old_touch := hud.touch
	hud.action_keys = "123456789Q"
	for mobile in [false, true]:
		hud.touch = mobile
		hud.reward_left = 0.
		hud.info = base.duplicate(true)
		for slot in 10:
			hud.info.skills.append({"learned": false})
		hud._show_loot(["Unread loot"], {})
		var art := hud.info.duplicate(true)
		art.level = 8
		art.skills[9] = {"id": "art_spring_mira", "name": "Second breath", "short_name": "Breath", "learned": true, "description": "Double below half health.", "upgrade_description": "Readies Mend."}
		hud._gain(art)
		var notice := " ".join(hud.receipt_lines.slice(0, Hud.RECEIPT_ROWS))
		check("Unread loot" in hud.receipt_lines and "Level 8" in hud.receipt_lines, "lesson lost loot")
		check(("Tap Breath" if mobile else "[Q] Second breath") in notice and "Double below half health." in notice, notice)
		hud.info = art.duplicate(true)
		hud.reward_left = 0.
		art.skills[9].upgraded = true
		art.skills[9].name += " II"
		art.level = 12
		hud._gain(art)
		check("Readies Mend." in hud.receipt_lines and "Double below half health." not in hud.receipt_lines, "mastery hint")
	hud.action_keys = old_keys
	hud.touch = old_touch
	hud.reward_left = 0.
	hud.info = base.duplicate(true)
	hud.info.quests = [{"id": "ford", "done": false}]
	hud.info.party = [{"hero_id": "alden", "name": "Alden"}]
	hud.info.skills = [{"owner": 0}, {"owner": 0}]
	var track := {"xp": 4, "spent": 1, "available": 0, "technique_rank": 0}
	hud.info.roster = [{"id": "alden", "name": "Alden", "talents": track}]
	var promotion := hud.info.duplicate(true)
	promotion.quests = turn_in.quests
	promotion.level = 2
	promotion.inventory[1].quantity = 4
	promotion.skills = [
		{"owner": 0, "name": "Guard", "learned": true},
		{"owner": 0, "name": "Strike", "follow_through": "Reap · After a hit"}
	]
	promotion.roster[0].talents.xp = 5
	promotion.roster[0].talents.available = 1
	hud._gain(promotion)
	var report := " ".join(hud.receipt_lines)
	for detail in ["Ford", "+3 First", "Level 2", "Alden · [1] Guard", "Reap", "+1 talent point", "[N]"]:
		check(detail in report, "missing " + detail + " from " + report)
	check(hud.find_id == "stack", "promotion lost the item")
	hud.reward_left = 0.
	promotion.party[0].hero_id = "rook"
	promotion.roster[0].talents.spent = 0
	promotion.quests = []
	promotion.level = 1
	promotion.inventory = base.inventory
	hud._gain(promotion)
	check(hud.reward_left <= 0., "recruit or point refund replayed a gain")
	coins.erase("loot_receipt")
	coins.world = {}
	hud._gain(coins)
	check(hud.gold_left == 0, "no receipt on load")
	check(hud.finds.last_loot.is_empty(), "previous company loot available for review")
	bag.show_page("bag")
	check(not bag.last_loot.visible, "empty Last loot button")
	check(hud.reward_left <= 0., "previous company loot still visible")
	hud.info = {}
	coins.last_loot = ["+18 gold", "Sword"]
	hud._gain(coins)
	check(hud.reward_left <= 0. and hud.gold_left == 0, "replayed loot on resume")
	bag.show_page("bag")
	check(bag.last_loot.visible, "missing saved loot")
	bag.last_loot.pressed.emit()
	check(hud.receipt_lines == PackedStringArray(coins.last_loot), "lost saved receipt")
	check(hud.find_id.is_empty(), "legacy receipt opened unrelated gear")
	var helm := old.duplicate()
	helm.merge({"id": "gear-33", "name": "Helm", "slot": "head", "role": "Tank", "change": {"armor": 4}}, true)
	var duplicate := helm.duplicate(true)
	duplicate.id = "gear-34"
	var saved := {"world": {}, "inventory": [duplicate, helm], "party": [{"role": "Tank", "name": "Brin"}],
		"last_loot": ["Helm"], "last_loot_gear": helm.id}
	hud.info = {}
	hud._gain(saved)
	hud.info = saved
	hud.review_loot()
	check(hud.find_id == helm.id and hud.finds.recent == PackedStringArray([helm.id]), "duplicate gear confused receipt")
	check(hud._receipt_heading(208.) == "Upgrade for Brin", "missing upgrade")
	helm.rarity = "rare"
	check(hud._receipt_caption(245.) == "Rare · Upgrade for Brin", "missing gear rarity")
	check(hud._receipt_caption(84.) == "Upgrade", "rarity displaced comparison")
	helm.change = {"power": 1, "haste": 1}
	check(hud._receipt_gain(208.) == "+1 Power · +1% Haste", "missing seal benefit on compact pickup")
	check(hud._receipt_gain(42.).is_empty(), "partial stat list shown on narrow receipt")
	hud.receipt_lines.append("+1 gold")
	check(hud._receipt_gain(208.).is_empty(), "gain displaced another pickup")
	hud.receipt_lines.resize(1)
	helm.change.loss = "Crag 2pc"
	check(hud._receipt_gain(208.).is_empty(), "set loss shown as a pure gain")
	check(hud._receipt_heading(208.) == "Trade-off for Brin", "set loss hidden")
	helm.requirement = "Requires level 3"
	helm.change.erase("loss")
	check(hud._receipt_gain(208.).is_empty(), "blocked gear offered gains")
	check(hud._receipt_heading(208.) == "Last loot", "blocked gear marked upgrade")
	saved.inventory = [duplicate]
	hud.finds.collect({"inventory": [helm, duplicate]}, {"inventory": [duplicate]})
	hud.reward_left = 0.
	hud.review_loot()
	check(hud.find_id.is_empty(), "missing gear redirected to namesake")
	helm.pack_id = "brin"
	saved.party[0].hero_id = "brin"
	saved.inventory = [duplicate, helm]
	hud.finds.collect({"inventory": [duplicate]}, {"inventory": saved.inventory})
	hud.review_loot()
	check(hud.find_id == helm.id and hud.receipt_lines[-1] == "In Brin’s bag", "missing withdrawn gear")
	check(hud.finds.last_loot == ["Helm"], "bag label persisted on the raw receipt")
	saved.inventory = [duplicate]
	hud.finds.collect({}, saved)
	check(hud.finds.last_piece(saved).is_empty(), "vaulted gear is not carried")
	saved.inventory.append(helm)
	hud.finds.collect({"inventory": [duplicate]}, {"inventory": saved.inventory})
	check(hud.finds.last_piece(saved).id == helm.id, "lost vaulted gear on reload")
	hud.finds.collect(saved, {"loot_receipt": ["+4 gold"], "inventory": saved.inventory})
	check(hud.finds.last_piece(saved).is_empty(), "new receipt points at older gear")
	hud.queue_free()
	bag.queue_free()
	await process_frame
	print("Pickup review failures: ", failures)
	quit(1 if failures else 0)
