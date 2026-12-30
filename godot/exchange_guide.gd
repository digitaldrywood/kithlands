extends RefCounted
## Interpret the active station and merchant quotes supplied by the field.

const Journal := preload("res://field_journal.gd")
const SKILL_COLORS := {
	"Locked": "f69b90", "Orange": "ffab60", "Yellow": "ffdf72", "Green": "8de0a5", "Gray": "b3bfcb"
}

var notes: Dictionary = {}
var gear: Dictionary = {}
var expanded := ""
var retry_samples := false
var gather_focus
var gather_after := 0
var history: Array[Dictionary] = []
var source_trail: Array[Dictionary] = []
var seller := ""
var supply := ""


func _seller(bag, id: String) -> String:
	var local: Dictionary = bag.state.get("workshop", {})
	if local.get("prices", {}).has(id):
		return local.shop
	if bag.state.get("merchant_prices", {}).has(id):
		return bag.state.get("services", {}).get("merchant", {}).get("id", "")
	return ""


func _quote(bag, id: String, label: String) -> String:
	if bag.state.get("combat") or _seller(bag, id).is_empty():
		return label
	return "[color=#8dd9ec][url=merchant/%s]%s[/url][/color]" % [id, label]


func _recipe_trail(bag) -> Array[Dictionary]:
	var trail := history.duplicate()
	trail.append({
		"key": bag.selection, "filter": bag.category, "title": bag.heading.text,
		"query": bag.craft_search.text, "ingredient": bag.search_ingredient
	})
	return trail


func follow(meta: Variant, bag) -> void:
	if bag.page != "craft":
		return
	if meta == "training-paths":
		bag.review_ids = "" if bag.review_ids == "training-paths" else "training-paths"
		bag.call_deferred("_update")
		return
	if str(meta).begins_with("pin-recipe/"):
		var id := str(meta).trim_prefix("pin-recipe/")
		if bag.selection == "craft/" + id:
			bag.ordered.emit("recipe-pin:" + ("" if bag.state.get("recipe_pin") == id else id))
		return
	if str(meta).begins_with("survey/"):
		var command := str(meta).trim_prefix("survey/")
		var trade := command.get_slice("/", 0)
		for filter in bag._array("survey_filters"):
			if filter.name == trade and filter.learned and command == trade + "/" + _survey_mode(bag, trade):
				bag.ordered.emit("survey:" + command.replace("/", ":"))
				return
		return
	if str(meta).begins_with("merchant/"):
		var id := str(meta).trim_prefix("merchant/")
		var shop := _seller(bag, id)
		var needs: Dictionary = bag.items.get(bag.selection, {}).get("needs", {})
		if not bag.state.get("combat") and shop and needs.get(id, 0) > _held(bag, id):
			source_trail = _recipe_trail(bag)
			seller = shop
			supply = id
			bag.locate_service.emit(shop)
		return
	if str(meta).begins_with("garden/"):
		var seed := str(meta).trim_prefix("garden/")
		var plot := ""
		for crop in bag._array("crops"):
			if crop.id == seed:
				plot = crop.plot
				if crop.ripe:
					break
		source_trail = _recipe_trail(bag)
		bag.show_page("garden")
		bag._filter(1 if plot else 0, "garden/" + (plot if plot else seed))
		bag.call_deferred("_reveal_selection")
		return
	if str(meta).begins_with("release/"):
		var trade := str(meta).trim_prefix("release/")
		if bag.category == 2 and bag.items.get(bag.selection, {}).get("name") == trade:
			handle_review(bag, "review_release")
		return
	if str(meta).begins_with("sample/"):
		retry_samples = false
		var site := str(meta).trim_prefix("sample/")
		expanded = "" if expanded == site else site
		bag.call_deferred("_update")
		reveal.call_deferred(bag)
		return
	var trail := history.duplicate()
	var query := ""
	var ingredient := ""
	var key := "craft/" + str(meta)
	var category := 0
	if meta == "back":
		if trail.is_empty():
			return
		var last: Dictionary = trail.pop_back()
		key = last.key
		category = last.filter
		query = last.get("query", "")
		ingredient = last.get("ingredient", "")
	else:
		if str(meta).begins_with("trade/"):
			category = 2
			key = "craft/" + str(meta).trim_prefix("trade/")
		trail = _recipe_trail(bag)
	bag._filter(category)
	if query or ingredient:
		bag.craft_search.text = query
		bag._search_craft(query, ingredient)
	bag._select(key)
	if bag.rows.has(key):
		bag.rows[key].grab_focus()
	history = trail
	bag._update()
	# Wait for the resized list before scrolling across recipe filters.
	await bag.get_tree().process_frame
	if is_instance_valid(bag) and bag.selection == key:
		bag.call_deferred("_reveal_selection")


func reveal(bag) -> void:
	if expanded.is_empty() or not is_instance_valid(bag) or bag.page != "craft":
		return
	var text: String = bag.lore.text
	var pos := text.find("[url=sample/%s]" % expanded)
	if pos >= 0:
		bag.lore.scroll_to_paragraph(text.count("\n", 0, pos) if pos else 0)


static func here(state: Dictionary, recipe: Dictionary) -> bool:
	var station: String = state.get("station", "")
	if station.is_empty():
		station = state.get("workshop", {}).get("station", "")
	return recipe.station == station


func starters(recipes: Array, state: Dictionary) -> Array:
	var wearers: Dictionary = state.get("craft_wearers", {})
	if recipes.is_empty() or not wearers or int(state.level) > 3:
		return recipes
	var simple := {}
	for recipe in recipes:
		if recipe.get("reserved"):
			continue
		var piece: Dictionary = gear.get(recipe.get("output"), {})
		if not piece or not wearers.has(piece.fit) or recipe.level != 1:
			continue
		if recipe.get("pattern") or recipe.get("project") or recipe.get("lesson_source"):
			continue
		if not simple.has(piece.role) or recipe.needs.size() < simple[piece.role].needs.size():
			simple[piece.role] = recipe
	var preferred := {recipes.front().id: recipes.front()}
	for recipe in simple.values():
		preferred[recipe.id] = recipe
	var ordered := preferred.values()
	for recipe in recipes:
		if not preferred.has(recipe.id):
			ordered.append(recipe)
	return ordered


func _gear_preview(bag, piece: Dictionary, lines: PackedStringArray, recipe: Dictionary) -> void:
	var slot: String = piece.slot.capitalize()
	for entry in bag._array("gear_slots"):
		if entry.id == piece.slot:
			slot = entry.name
			break
	var name := ("%s %s" % [piece.get("armor_type", ""), slot]).strip_edges()
	var line := "[color=#f3ce87]%s[/color]" % name
	if piece.base:
		line += "   [color=#9edebe]%s[/color] base" % piece.base
	lines.append(line)
	var wearer: String = bag.state.get("craft_wearers", {}).get(piece.fit, "")
	if wearer:
		var worn: Dictionary = bag._equipment(piece.role, piece.slot)
		var current: String = worn.get("name", "Empty slot")
		lines.append("[color=#bbcada]%s now   ·   %s[/color]" % [wearer, current])
	if recipe.get("replacement"):
		var tint := "#ffb485" if recipe.get("no_upgrade", false) else "#9edebe"
		var quote: String = recipe.replacement
		lines.insert(0, "[color=%s]%s[/color]" % [tint, quote])
		if not recipe.get("higher_recipe"):
			return
	if recipe.get("quality_range"):
		var quality := "Quality   [color=#f3ce87]%s[/color]" % recipe.quality_range
		if recipe.get("higher_recipe"):
			quality = "[color=#f3ce87]Max %s[/color]   ·   [color=#8dd9ec][url=%s][u]Higher quality ›[/u][/url][/color]" % [recipe.quality_range, recipe.higher_recipe]
		lines.append(quality)


static func _survey_mode(bag, trade: String) -> String:
	return "off" if bag.state.get("survey") and trade not in bag.state.get("muted_trades", []) else "track"


static func _tracking(bag, trades: Array, lines: PackedStringArray) -> void:
	for filter in bag._array("survey_filters"):
		if not filter.learned or filter.name not in trades:
			continue
		var mode := _survey_mode(bag, filter.name)
		var active := mode == "off"
		var verb := "Hide" if active else "Track"
		var link := "[color=#8dd9ec][url=survey/%s/%s]%s %s[/url][/color]" % [filter.name, mode, verb, filter.name]
		var hint: String = filter.get("hint", "On both maps") if active else "Show search areas"
		lines.append(link + "    ·    " + hint)
		for profession in bag._array("professions"):
			if profession.name == filter.name and not profession.get("learned", true):
				lines.append("Your ancestry lets you track. Learn %s to gather." % filter.name)
				break


static func _service(bag, id: String, merchant: bool, primary := false) -> void:
	var nearby := not Journal.nearby(bag.state, id).is_empty()
	var command := ("use:" if nearby else "locate:") + id
	var caption := "Map merchant" if merchant else "Map station"
	if nearby:
		caption = "Trade" if merchant else "Open station"
	if primary:
		bag._action(command, "In combat" if bag.state.combat else caption, not bag.state.combat)
	elif not bag.state.combat and bag.secondary_id.is_empty():
		bag._alternate(command, caption)


func supply_hint(row: Button, recipe: Dictionary, stock: Dictionary) -> String:
	var badge := row.get_node_or_null("Supplies") as Label
	var title := row.get_child(1) as Label
	if not recipe.get("needs") or not recipe.has("station") or notes.is_empty():
		if badge:
			badge.hide()
			title.offset_right = -12
		return ""
	var lines := PackedStringArray()
	if recipe.get("skill_required"):
		lines.append(caption(recipe, 0) + "  ·  " + recipe.station_name)
		if recipe.get("skill_hint"):
			lines.append(recipe.skill_hint)
	else:
		lines.append("%s Lv %d  ·  %s" % [recipe.profession, recipe.level, recipe.station_name])
	var ids: Array = recipe.needs.keys()
	ids.sort()
	var missing := 0
	var shortages := 0
	var item := ""
	for id in ids:
		var held := int(stock.get(id, 0))
		var required := int(recipe.needs[id])
		var material: String = notes.get(id, {}).get("name", id)
		var line := "%s    %d / %d" % [material, held, required]
		if held < required:
			item = material
			shortages += 1
			missing += required - held
			line += "    ·    Need %d" % (required - held)
		lines.append(line)
	if recipe.get("quality_range"):
		lines.append("Quality   " + recipe.quality_range)
	if recipe.get("description"):
		lines.append(recipe.description)
	if not badge:
		badge = Label.new()
		badge.name = "Supplies"
		badge.mouse_filter = Control.MOUSE_FILTER_IGNORE
		badge.add_theme_font_size_override("font_size", 15)
		badge.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		badge.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		row.add_child(badge)
		badge.set_anchors_preset(Control.PRESET_TOP_RIGHT)
		badge.offset_right = -12
		badge.offset_top = title.offset_top
		badge.offset_bottom = title.offset_bottom
	badge.show()
	badge.text = "Ready" if recipe.get("can_make", false) else "Stocked"
	if shortages == 1:
		badge.text = "Need %d %s" % [missing, item]
	if shortages > 1 or badge.get_minimum_size().x > 138.:
		badge.text = "Missing %d" % missing
	badge.add_theme_color_override("font_color", Color("ffb485") if missing else Color("9edebe"))
	badge.offset_left = -12. - badge.get_minimum_size().x
	title.offset_right = badge.offset_left - 10.
	return "\n".join(lines)


func ingredients(bag, e: Dictionary) -> String:
	if notes.is_empty():
		return e.get("ingredients", "")
	var parts := PackedStringArray()
	var local: Dictionary = bag.state.get("workshop", {})
	var prices: Dictionary = local.get("prices", {})
	var technique := {}
	if local:
		for recipe in bag._array("recipes"):
			if recipe.get("technique") and recipe.station == local.station:
				technique = recipe
				break
	var bill := 0
	var outside := false
	var missing := []
	var ids: Array = e.needs.keys()
	ids.sort()
	for id in ids:
		var note: Dictionary = notes[id]
		var held := _held(bag, id)
		var enough: bool = held >= e.needs[id]
		var tint := "9edebe" if enough else "ffb485"
		var line := "[color=#%s]%d / %d[/color]   %s" % [tint, held, e.needs[id], note.name]
		if note.get("plate"):
			line = _sample(bag, note, 32, line)
		if (
			not enough
			and prices.has(id)
			and e.get("station") == local.station
			and bag.category != 6
		):
			var cost := int(prices[id]) * (int(e.needs[id]) - held)
			bill += cost
			line += "   [color=#f3ce87]%s[/color]" % _quote(bag, id, "%dg to buy" % cost)
		elif note.has("recipe"):
			var verb := "Hunt" if str(note.recipe).begins_with("call_") else "Recipe"
			line += "   [color=#8dd9ec][url=%s]%s[/url][/color]" % [note.recipe, verb]
		elif not enough and expanded != note.get("plate"):
			var hint: String = note.hint
			if bag._array("seeds").any(func(seed): return seed.id == id):
				hint = hint.replace("Garden", "[color=#8dd9ec][url=garden/%s]Garden[/url][/color]" % id)
			var price := int(prices.get(id, bag.state.get("merchant_prices", {}).get(id, 0)))
			if price and _seller(bag, id):
				var quote := _quote(bag, id, "Merchant %dg" % price if int(e.needs[id]) - held == 1 else "Merchant %dg each" % price)
				hint = hint.replace("Merchant", quote) if hint.contains("Merchant") else hint + " or " + quote
			var trade: String = note.get("trade", "")
			if trade and hint.contains(trade):
				var link := "[color=#8dd9ec][url=trade/%s]%s[/url][/color]" % [trade, trade]
				hint = hint.replace(trade, link)
			line += "   [color=#bbcada]%s[/color]" % hint
		if not enough:
			if technique.get("output") == id and technique.id != e.get("id") and technique.id != note.get("recipe"):
				var verb := "Local recipe" if technique.technique.learned else "How to learn"
				line += "\n[color=#8dd9ec][url=%s]%s   ·   %s[/url][/color]" % [technique.id, verb, technique.name]
			missing.append(note.get("trade"))
			if not prices.has(id):
				outside = true
		parts.append(line)
	_tracking(bag, missing, parts)
	if bill > 0:
		var label := "Partial cost" if outside else "Restock"
		var tip := "[color=#f3ce87]%s   %dg[/color]   ·   %s" % [label, bill, local.merchant]
		if bill > bag.state.gold:
			tip += "   [color=#ffb485]Short %dg[/color]" % (bill - bag.state.gold)
		parts.append(tip)
		_service(bag, local.shop, true)
	return "\n".join(parts)


func _samples_ready(_id: String, success: bool, bag) -> void:
	retry_samples = not success
	if success and is_instance_valid(bag) and bag.is_visible_in_tree() and bag.page == "craft":
		bag._update()
		reveal.call_deferred(bag)


func _sample(bag, note: Dictionary, side: int, label: String) -> String:
	var open: bool = expanded == note.plate
	var size := 144 if open else side
	var path := "res://specimens/%s.webp" % note.plate
	if OS.has_feature("web") and bag.is_inside_tree():
		var packs = bag.get_tree().get_first_node_in_group("hero_packs")
		if packs and (retry_samples or not packs.ensure("specimen_art", _samples_ready.bind(bag))):
			path = "res://icons/compass.svg"
	var photo := "[img=%dx%d]%s[/img]" % [size, size, path]
	var verb := "Shrink" if open else "Inspect"
	var link := "[url=sample/%s]%s   [color=#8dd9ec]%s[/color][/url]" % [note.plate, photo, verb]
	if open:
		return link + "\n" + label + "   [color=#bbcada]%s[/color]" % note.hint
	return link + "   " + label


func _samples(bag, e: Dictionary, lines: PackedStringArray) -> void:
	var trades: Array = [e.name]
	trades.append_array(e.get("supports", []))
	var samples := PackedStringArray()
	for note in notes.values():
		if note.get("plate") and (note.get("trade") in trades or note.get("also") in trades):
			samples.append(_sample(bag, note, 70, note.name))
	if not samples.is_empty():
		lines.append("[color=#f3ce87]In the field[/color]")
		var before := lines.size()
		_tracking(bag, trades, lines)
		if before == lines.size() and e.get("common"):
			lines.append("Gather once to unlock map tracking.")
		lines.append("Right-click or tap a resource, then stand still.")
		lines.append("\n".join(samples))


func _harvest(bag, trade: Dictionary) -> Dictionary:
	if not gather_focus or not trade.get("learned"):
		return {}
	if gather_focus.training != trade.name and gather_focus.training not in trade.get("supports", []):
		return {}
	return gather_focus.nearby(bag.state)


func gather(bag, id: String) -> void:
	if not bag.visible or bag.page != "craft" or bag.category != 2 or Time.get_ticks_msec() < gather_after:
		return
	var site := _harvest(bag, bag.items.get(bag.selection, {}))
	if site and site.id == id:
		gather_focus.site_id = ""
		bag.close_all()
		bag.ordered.emit("use:" + id)


static func _career_actions(bag, e: Dictionary) -> void:
	var prefix: String = "school:" + e.name + ":"
	if e.path != "Maker":
		bag._action(prefix + "maker", "Train Maker")
	if e.path != "Broker":
		bag._alternate(prefix + "broker", "Train Broker")


static func _first_work(bag, e: Dictionary, lines: PackedStringArray, offer: bool) -> void:
	var step: Dictionary = e.get("first", {})
	if step.is_empty():
		return
	var target: String = step.get("recipe", "")
	var caption := "Open recipe"
	if step.get("trade"):
		target = "trade/" + step.trade
		caption = "Show " + str(step.trade)
	if not target.is_empty():
		lines.append("[color=#8dd9ec][url=%s][u]%s[/u][/url][/color]" % [target, step.label])
		if offer and bag.action_id.is_empty():
			bag._action("notebook/" + target, caption)
	lines.append("[color=#9edebe]%s[/color]" % step.hint)


func _training(bag, e: Dictionary, lines: PackedStringArray) -> void:
	var skill := int(e.get("skill", 0))
	var cost := int(e.get("cost", 0))
	bag.lore.add_theme_font_size_override("normal_font_size", 16)
	_first_work(bag, e, lines, not e.get("train") and not e.get("choice"))
	if e.get("lesson"):
		lines.append("[color=#f3ce87]%s[/color]" % e.lesson)
	if e.get("choice") and e.get("train"):
		var toggle := "Back to training" if bag.review_ids == "training-paths" else "Maker and Broker"
		lines.append("[color=#8dd9ec][url=training-paths][u]%s[/u][/url][/color]" % toggle)
	if e.get("train") and not (e.get("choice") and bag.review_ids == "training-paths"):
		var verb := "Train next rank" if skill else "Learn " + str(e.name)
		if cost:
			verb += "  ·  %dg" % cost
		bag._action(e.train, verb, not bag.state.combat and bag.state.gold >= cost)
		if bag.state.gold < cost:
			lines.append("[color=#f69b90]Need %d more gold[/color]" % (cost - bag.state.gold))
	lines.append("%s   ·   Secondary skill   ·   No primary slot" % bag.state.party[int(bag.state.leader)].name)
	if not history.is_empty():
		lines.append("[color=#8dd9ec][url=back]‹  %s[/url][/color]" % history.back().title)
	if e.get("specialty"):
		lines.append(e.specialty)
	var recipes: Array = bag._array("recipes").filter(func(recipe): return recipe.profession == e.name and recipe.get("skill_required", 0) > 0)
	recipes.sort_custom(func(a, b): return a.get("skill_required", 0) < b.get("skill_required", 0))
	lines.append("[color=#f3ce87]Skill   ·   Recipes[/color]")
	for recipe in recipes:
		var difficulty: String = recipe.get("difficulty", "")
		var tint: String = SKILL_COLORS.get(difficulty, "8dd9ec")
		var lock := "   ·   Locked" if difficulty == "Locked" else ""
		lines.append("[color=#%s]%3d    [url=%s]%s[/url]%s[/color]" % [tint, recipe.get("skill_required", 0), recipe.id, recipe.name, lock])


func workshop(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if _reviewing(bag, e, lines):
		return
	if bag.category == 6:
		bag.lore.add_theme_font_size_override("normal_font_size", 16)
		var task: String = "[color=#f3ce87]%s[/color]" % e.task
		if e.get("reason"):
			task += "   [color=#ffb485]%s[/color]" % e.reason
		lines.append(task)
		if e.get("needs"):
			lines.append(ingredients(bag, e))
		lines.append("[color=#9edebe]While packed[/color]   " + e.perk)
		lines.append("Both kits share the first two steps.\n" + e.trail)
		if e.get("lot"):
			bag._action("check_lot:" + e.lot.command, "Review supplies")
		else:
			bag._action(e.get("command", ""), e.action, e.has("command"))
		return
	if bag.category == 2:
		if e.get("rank"):
			_training(bag, e, lines)
			if e.get("choice") and bag.action_id.is_empty():
				_career_actions(bag, e)
			return
		var leader: Dictionary = bag.state.party[int(bag.state.leader)]
		var primaries: Array = leader.get("primaries", [])
		var direct: bool = e.name in primaries
		var titles := ", ".join(primaries) if primaries else "None chosen"
		lines.append(
			"[color=#f3ce87]%s   ·   %d/%d primary[/color]   %s"
			% [leader.name, primaries.size(), bag.state.get("primary_limit", 2), titles]
		)
		if bag.review_ids.begins_with("release:"):
			if bag.review_ids == _release_quote(bag, e):
				lines.append("[color=#f3ce87]Free one primary slot?[/color]")
				if e.get("loses"):
					lines.append("[color=#ffb485]Lose access to " + ", ".join(e.loses) + "[/color]")
				if e.get("keeps"):
					lines.append("Still available   ·   " + ", ".join(e.keeps))
				lines.append("Keep earned ranks, recipes and materials.")
				bag._action("cancel_lot", "Keep profession")
				bag._alternate(bag.review_ids, "Confirm release")
				return
			bag.review_ids = ""
		if not e.get("learned") and e.get("primary") and (e.get("level", 1) > 1 or e.get("xp", 0) > 0):
			lines.append("[color=#8de0b2]Saved practice   ·   Lv %d   ·   %d/5 XP[/color]" % [e.level, e.xp])
		var harvest := _harvest(bag, e)
		if harvest:
			lines.append("[color=#9edebe]Ready here   ·   %s[/color]" % harvest.label)
			lines.append("Stand still until gathering finishes.")
		elif e.get("reason") and (not e.get("first") or not direct):
			lines.append(e.reason)
		_first_work(bag, e, lines, not harvest and not e.get("choice"))
		if e.get("editable") and not harvest:
			if direct:
				if e.get("choice") or not bag.action_id.is_empty():
					lines.append("[url=release/%s]Review release of %s[/url]" % [e.name, e.name])
				else:
					bag._action("review_release", "Review release")
			else:
				bag._action("trade:learn:" + e.name, "Learn " + e.name)
		if not e.get("learned") and e.get("primary"):
			for trade in bag._array("professions"):
				if e.name in trade.get("supports", []):
					lines.append("Included with [color=#8dd9ec][url=trade/%s]%s[/url][/color]" % [trade.name, trade.name])
		if e.get("suggested") and not e.get("first"):
			for recipe in bag._array("recipes"):
				if recipe.id == e.suggested:
					lines.append("[color=#8dd9ec][url=%s]For your party   ·   %s[/url][/color]" % [recipe.id, recipe.name])
					break
		_samples(bag, e, lines)
		lines.append(e.specialty)
		if harvest:
			bag._action("gather_here:" + harvest.id, harvest.label)
		elif e.get("choice") and (direct or not e.get("editable")):
			_career_actions(bag, e)
		if not history.is_empty():
			if bag.secondary_id.is_empty():
				bag._alternate("notebook/back", "Back to trade" if history.back().filter == 2 else "Back to recipe")
			else:
				lines.append("[color=#8dd9ec][url=back]‹  %s[/url][/color]" % history.back().title)
		lines.append("[color=#f3ce87]Recipes[/color]")
		for recipe in bag._array("recipes"):
			if recipe.profession == e.name:
				lines.append(
					(
						"Lv %d    [color=#8dd9ec][url=%s]%s[/url][/color]"
						% [recipe.level, recipe.id, recipe.name]
					)
				)
		return
	if not history.is_empty():
		lines.append("[color=#8dd9ec][url=back]‹  %s[/url][/color]" % history.back().title)
	var review_trade := false
	var trained := false
	var requirement := ""
	for profession in bag._array("professions"):
		if profession.name != e.profession:
			continue
		if e.get("skill_required"):
			var skill := int(profession.get("skill", 0))
			trained = skill >= int(e.skill_required) and e.get("difficulty") != "Locked"
			review_trade = not trained
			var progress := "%d/%d" % [skill, profession.get("cap", 0)] if skill else "Untrained"
			requirement = "[color=#8dd9ec][url=trade/%s][u]%s   ·   %s[/u][/url][/color]" % [e.profession, e.profession, progress]
			if e.get("skill_hint"):
				requirement += "\n" + str(e.skill_hint)
			break
		review_trade = profession.get("primary", false) and not profession.get("learned", true)
		trained = not review_trade and profession.level >= e.level
		if review_trade:
			requirement = "[color=#ffb485]%s   ·   Not learned[/color]" % e.profession
		elif not trained:
			requirement = "[color=#ffb485]%s   ·   Lv %d required, now %d[/color]" % [e.profession, e.level, profession.level]
		break
	var materials := "[color=#f3ce87]Materials[/color]   [color=#bbcada]Have / Need[/color]"
	if e.get("needs") and not e.get("technique") and not e.id.begins_with("quest_") and not e.id.begins_with("call_rare_"):
		var pin := "Unpin recipe" if bag.state.get("recipe_pin") == e.id else "Pin recipe"
		materials += "      [color=#8dd9ec][url=pin-recipe/%s]%s[/url][/color]" % [e.id, pin]
	var equipment_note := ""
	var wearable: bool = not e.get("reserved", false) and gear.has(e.get("output"))
	if wearable:
		_gear_preview(bag, gear[e.output], lines, e)
	elif requirement:
		lines.append(requirement)
	if e.get("pattern") and not e.get("learned"):
		lines.append("[color=#f3ce87]Discover[/color]   %s" % e.source)
	if e.has("technique"):
		bag.lore.add_theme_font_size_override("normal_font_size", 17)
		var art: Dictionary = e.technique
		var benefit := "[color=#9edebe]%s[/color]" % art.benefit
		if not art.learned:
			var house: Dictionary = bag.state.legacy
			var hint := "Restore %s to learn this technique." % house.name
			if preload("res://field_journal.gd").nearby(bag.state, house.read):
				bag._action("use:" + house.read, "Read restoration clue", not bag.state.combat)
			elif bag.journal_sites.has(house.read):
				var hero: Dictionary = bag.state.party[int(bag.state.leader)]
				var offset: Vector2 = bag.journal_sites[house.read] - Vector2(hero.x, hero.z)
				hint += "\nWalk to the entrance   ·   " + preload("res://quest_route.gd").bearing(offset)
			lines.append("[color=#f3ce87]%s[/color]" % hint)
			lines.append(benefit + "\n" + e.description)
			lines.append(e.ingredients + "\n" + art.source)
			return
		lines.append(benefit + "\n" + e.description)
	elif e.get("description"):
		var effect: String = e.description
		if review_trade:
			effect = effect.trim_prefix("Learn " + e.profession + " in Crafting › Trades. ").strip_edges()
		if wearable:
			equipment_note = effect
		elif effect:
			lines.append(effect)
	if e.get("quarry"):
		var rewards := PackedStringArray()
		for recipe in bag._array("recipes"):
			if recipe.needs.has(e.trophy):
				rewards.append("[url=%s]%s[/url]" % [recipe.id, recipe.name])
		lines.append("Craft   [color=#8dd9ec]%s[/color]" % "  /  ".join(rewards))
		var lead: String = e.quarry if e.quarry.begins_with("rare_") else "hunt_" + e.quarry
		var quest := {}
		for row in bag._array("quests"):
			if row.id == lead:
				quest = row
				break
		if e.get("hunting") or quest.get("trophy_site"):
			if e.get("hunting"):
				lines.append("Already called. The quarry stays until defeated.")
			if quest:
				var pinned: bool = bag.state.get("pinned") == lead and not bag.state.get("hide_objective")
				var label := "Pin trophy" if quest.get("trophy_site") else "Pin hunt"
				bag._action("show_map" if pinned else "pin:" + lead, "Show on map" if pinned else label)
			else:
				bag._action("", "Hunt active", false)
			return
	if e.has("project"):
		var p: Dictionary = e.project
		if p.get("alternative"):
			lines.append("[color=#8dd9ec][url=%s][u]%s[/u][/url][/color]" % [p.alternative, p.alternative_label])
		var status := "Perk active" if p.complete else "First craft unlocks"
		var benefit: String = p.benefit
		if p.get("trigger"):
			benefit = "[color=#8dd9ec][url=%s]%s[/url][/color]" % [p.trigger, benefit]
		lines.append("[color=#f3ce87]%s[/color]   %s" % [status, benefit])
		var intro := "Joint craft" if p.linked else "Unlock joint craft"
		var bill: String = p.finish
		var source: Dictionary = notes.get(p.catalyst, {})
		if source.get("recipe"):
			bill += "   [color=#8dd9ec][url=%s]Recipe[/url][/color]" % source.recipe
		elif source.get("hint"):
			bill += "\n" + source.hint
		lines.append(
			(
				"%s  [color=#8dd9ec][url=%s]%s[/url][/color]\n%s"
				% [intro, p.partner_id, p.partner, bill]
			)
		)
	if lines.size() == 1:
		lines.append("")
	lines.append(materials)
	lines.append(ingredients(bag, e))
	if wearable and requirement:
		lines.append(requirement)
	if equipment_note:
		lines.append(equipment_note)
	if e.has("technique"):
		lines.append(e.technique.source)
	var local: Dictionary = bag.state.get("workshop", {})
	var elsewhere: bool = e.station != bag.state.get("station", "")
	if local and e.station != local.station:
		lines.append("[color=#bbcada]%s   ·   Kingfisher Vale[/color]" % e.station_name)
	elif elsewhere:
		if local:
			lines.append("%s   ·   %s" % [local.room, e.station_name])
			_service(bag, local.bench, false)
		else:
			var bench: Dictionary = bag.state.get("services", {}).get(e.station, {})
			if bench:
				if bench.name != e.get("station_name"):
					lines.append("[color=#bbcada]%s[/color]" % bench.name)
				_service(bag, bench.id, false)
			elif e.get("station_name", "") not in bag.subtitle.text:
				lines.append("Visit " + e.station_name)
	if review_trade and not bag.state.combat:
		var label := "View " + str(e.profession) if e.get("skill_required") else "Review trade"
		bag._action("notebook/trade/" + e.profession, label)
		return
	var caption := "Call quarry" if e.get("quarry") else "Craft"
	if e.get("reserved"):
		caption = "Fill order"
	elif e.get("provision"):
		caption = "Pack meal"
	if not e.can_make:
		caption = "At station only" if e.get("stocked") else "Missing supplies"
		if not trained:
			caption = "%s Lv %d needed" % [e.profession, e.level]
		if e.get("full"):
			caption = "Meal packed"
		if e.get("pattern") and not e.get("learned"):
			caption = "Discover pattern"
		if bag.state.combat:
			caption = "In combat"
	if e.get("batch_review") and e.can_make:
		bag._action("check_lot:" + e.batch_review.command, "Review order" if e.get("reserved") else "Review craft")
	else:
		bag._action("make:" + e.id, caption, e.can_make)
	if e.get("can_keep") and e.can_make:
		if e.get("keep_review"):
			bag._alternate("check_lot:" + e.keep_review.command, "Review for self")
		else:
			bag._alternate("make:keep:" + e.id, "Craft for self")


static func empty_shop(bag, message: String) -> String:
	bag.review_ids = ""
	if bag.state.get("vendor", false):
		if bag.category == 1:
			var market := str(bag.state.get("market", ""))
			var task := Journal.tracked(bag.state)
			var destination := str(task.get("action", "")).trim_prefix("use:")
			if task.get("supply") and Journal.nearby(bag.state, destination):
				for supply in bag._array("shop"):
					if supply.id == task.supply:
						bag.heading.text = supply.name
						bag.illustration.texture = bag._art(supply)
						bag.subtitle.text = "Next purchase   ·   Tracked quest"
						bag._action("shop/" + supply.id, "View in Buy")
						return task.objective
			if not bag.items.is_empty():
				bag.heading.text = "Choose an item"
				return "Select an item for a quote.\n\n" + market
			return "Nothing to sell yet.\n\n" + market
		return message
	var local: Dictionary = bag.state.get("workshop", {})
	if local.is_empty():
		var shop: Dictionary = bag.state.get("services", {}).get("merchant", {})
		if not shop:
			return "Visit a merchant to trade."
		bag.heading.text = shop.name
		bag.subtitle.text = "Local merchant"
		_service(bag, shop.id, true, true)
		return "Trade supplies, sell finds and check local orders at the merchant’s stall."
	bag.heading.text = local.merchant
	bag.subtitle.text = local.room
	_service(bag, local.shop, true, true)
	return str(local.get("bids", "")) + "\n\nIn Crafting, choose Here for local recipes."


static func trade(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if _reviewing(bag, e, lines):
		return
	if bag.category == 5:
		_tools(bag, e, lines)
		return
	if bag.category == 4:
		bag.lore.add_theme_font_size_override("normal_font_size", 16)
		for i in e.options.size():
			var opt: Dictionary = e.options[i]
			var reason: String = opt.get("blocked", "")
			var note: String = "[color=#e9bb7f]" + opt.verb + "[/color]    " + opt.cost
			if e.options.size() > 1:
				note += "\n[color=#84d8c2]" + opt.payout + "[/color]"
			if reason:
				note += "   [color=#f3b298]" + reason + "[/color]"
			lines[0] += "\n" + note
			var command: String = opt.command
			var caption: String = opt.verb
			if opt.get("lot"):
				command = "check_lot:" + opt.lot.command
				caption = "Review " + opt.verb.to_lower()
			if i == 0:
				bag._action(command, caption, reason.is_empty())
			else:
				bag._alternate(command, caption)
				bag.secondary.disabled = not reason.is_empty()
		return
	if bag.category == 2:
		bag._surplus(lines)
		return
	var state: Dictionary = bag.state
	if bag.category == 3:
		if e.get("charter"):
			bag.lore.add_theme_font_size_override("normal_font_size", 16)
			lines.insert(0, "[color=#f3ce87]Choose one[/color]   " + e.reward)
		else:
			lines.append("[color=#f3ce87]Reward[/color]   " + e.reward)
		if not e.get("patron_slot"):
			lines.append("Guild seals held   %d" % state.get("seals", 0))
		if e.get("charter") and e.ready:
			bag._action("check_lot:" + e.charter.gear.command, "Review gear")
			bag._alternate("check_lot:" + e.charter.freight.command, "Review freight")
		elif e.has("lot"):
			bag._action("check_lot:" + e.lot.command, e.progress)
		else:
			bag._action("order:" + e.id, "Exchange" if e.ready else e.progress, e.ready)
		return
	if e.get("slot"):
		if e.has("lot"):
			bag._action("check_lot:" + e.lot.command, "Review sale · %dg" % e.value)
		else:
			bag._action(
				"",
				(
					"Locked"
					if e.get("locked")
					else "In combat" if state.combat else "Visit a merchant"
				),
				false
			)
		return
	var buy: bool = bag.category == 0
	if not buy and e.value <= 0:
		bag._action("", "No resale value", false)
		return
	var merchant: bool = state.get("vendor", false)
	var held := _held(bag, e.id)
	var affordable: bool = not buy or state.gold >= e.value
	var enabled: bool = merchant and not state.combat and affordable
	var command := str(e.get("sale_command", "sell:" + str(e.id)))
	var caption := "Sell one    ·    %d gold" % e.value
	if buy:
		var quote := _purchase_quote(bag, e, held)
		if bag.review_ids.begins_with("purchase:"):
			if enabled and bag.review_ids == quote:
				lines.clear()
				lines.append("[color=#f3ce87]Buy 1 × %s for %d gold?[/color]" % [e.name, e.value])
				lines.append(
					"In bag    %d to %d\nGold       %d to %d"
					% [held, held + 1, state.gold, state.gold - e.value]
				)
				bag._action(quote, "Pay %d gold" % e.value)
				bag._alternate("cancel_lot", "Cancel")
				return
			bag.review_ids = ""
		command = "check_lot:" + quote
		caption = "Review ×1"
	elif e.get("quest_sale"):
		command = "check_lot:" + e.quest_sale.command
		caption = "Review quest sale · %dg" % e.value
	var stock := "[color=#f3ce87]In bag    %d[/color]" % held
	if enabled:
		var balance: int = state.gold - e.value if buy else state.gold + e.value
		var verb := "buying" if buy else "selling"
		stock += "    ·    %d gold after %s one" % [balance, verb]
	lines.insert(0, stock)
	if e.get("price_tip"):
		lines.append("[color=#8dd9ec]" + e.price_tip + "[/color]")
	lines.append(state.get("market", "Visit a merchant to trade."))
	if state.combat:
		caption = "In combat"
	elif not merchant:
		caption = "Visit a merchant"
	elif not affordable:
		caption = "Need %d more gold" % (e.value - state.gold)
	bag._action(command, caption, enabled)


# Shop rows quote one unit, even when the satchel contains none or many.
static func _held(bag, id: String) -> int:
	for item in bag._array("inventory"):
		if item.id == id:
			return int(item.quantity)
	return 0


# Local review only. The server still checks the merchant and charges its own price.
static func _purchase_quote(bag, e: Dictionary, held: int) -> String:
	return "purchase:" + JSON.stringify(
		[e.id, e.value, held, bag.state.gold, bag.state.get("market", "")]
	)


static func _release_quote(bag, item: Dictionary) -> String:
	if bag.page != "craft" or bag.category != 2 or not item.get("editable") or bag.state.combat:
		return ""
	var hero: Dictionary = bag.state.party[int(bag.state.leader)]
	if item.name not in hero.get("primaries", []):
		return ""
	return "release:" + JSON.stringify([hero.hero_id, hero.primaries, item.name, item.get("loses"), item.get("keeps")])


static func handle_review(bag, id: String) -> bool:
	if id == "review_release" or id.begins_with("release:"):
		var item: Dictionary = bag.items.get(bag.selection, {})
		var quote := _release_quote(bag, item)
		if id == "review_release":
			bag.review_ids = quote
		else:
			var approved: bool = id == bag.review_ids and id == quote
			bag.review_ids = ""
			if approved:
				var hero: Dictionary = bag.state.party[int(bag.state.leader)]
				bag.ordered.emit("trade:forget:%s:%s" % [item.name, hero.hero_id])
	elif id.begins_with("check_lot:"):
		bag.review_ids = id.trim_prefix("check_lot:")
	elif id.begins_with("purchase:"):
		var item: Dictionary = bag.items.get(bag.selection, {})
		var approved: bool = (
			bag.page == "shop"
			and bag.category == 0
			and bag.review_ids == id
			and bag.state.get("vendor", false)
			and not bag.state.combat
			and not item.is_empty()
			and bag.state.gold >= item.value
			and id == _purchase_quote(bag, item, _held(bag, item.id))
		)
		bag.review_ids = ""
		if approved:
			bag.ordered.emit("buy:" + item.id)
	elif id == "cancel_lot":
		bag.review_ids = ""
	elif (
		id.begins_with("sell:gear-")
		or ((id.begins_with("make:") or id.begins_with("workkit:") or id.begins_with("works:")) and id.contains(":review:"))
		or id.begins_with("lot:")
		or id.begins_with("finish:")
		or id.begins_with("order:review:")
		or id.begins_with("order:patron:")
		or id.begins_with("order:charter:")
		or id.begins_with("invest:")
	):
		if id != bag.review_ids:
			return true
		bag.review_ids = ""
		bag.ordered.emit(id)
	else:
		return false
	bag.lore.scroll_to_line(0)
	bag._update()
	return true


static func _reviewing(bag, e: Dictionary, lines: PackedStringArray) -> bool:
	var offer: Dictionary = e.get("lot", {})
	if bag.page == "shop" and bag.category == 4:
		for option in e.options:
			if option.get("lot") and bag.review_ids == option.lot.command:
				offer = option.lot
				break
		if offer.is_empty():
			bag.review_ids = ""
	for key in ["batch_review", "keep_review"]:
		if e.get(key) and bag.review_ids == e[key].command:
			offer = e[key]
			break
	if bag.page == "shop" and bag.category == 1 and e.get("quest_sale"):
		if bag.review_ids != e.quest_sale.command:
			return false
		offer = e.quest_sale
	if e.get("charter") and e.ready:
		for quote in e.charter.values():
			if bag.review_ids == quote.command:
				offer = quote
				break
	if offer.is_empty() or (bag.page == "shop" and bag.category == 2):
		return false
	if bag.review_ids != offer.command:
		if bag.page == "craft" and bag.category == 6:
			return false
		if bag.page != "shop" or (bag.category not in [3, 5] and not e.get("slot")):
			var caption: String = offer.label
			if bag.page == "shop" and bag.category == 0:
				caption = "Review " + caption.trim_prefix("Buy ")
			bag._alternate("check_lot:" + offer.command, caption)
		return false
	lines.clear()
	lines.append("[color=#f3ce87]Review   ·   " + offer.label + "[/color]")
	if bag.page == "shop" and bag.category in [0, 1] and not e.get("slot"):
		lines.append("In bag    %d\n%s" % [_held(bag, e.id), offer.detail])
	else:
		lines.append(offer.detail)
	bag._action(offer.command, offer.get("confirm", "Confirm"))
	bag._alternate("cancel_lot", "Cancel")
	return true


static func _tools(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if e.has("lot"):
		bag._action("check_lot:" + e.lot.command, "Review installation")
		return
	if not e.has("moves"):
		return
	var text: String = e.description
	for i in 2:
		var tint := "89d4bb" if e.current[i] == e.target[i] else "ffcd87"
		text += "\n[color=#%s]%s     %d / %d[/color]" % [tint, e.axes[i], e.current[i], e.target[i]]
	text += "\nMatch both exactly. Going over resets the gauges."
	for i in 2:
		var move: Dictionary = e.moves[i]
		var label := "%s   +%d / +%d" % [move.label, move.first, move.second]
		if i == 0:
			bag._action(move.command, label)
		else:
			bag._alternate(move.command, label)
	lines[0] = text


static func caption(e: Dictionary, category: int) -> String:
	if category == 2 and e.get("rank"):
		if not e.get("skill"):
			return "Untrained   ·   Secondary skill"
		return "%s   ·   %d / %d" % [e.rank, e.skill, e.cap]
	if e.get("skill_required"):
		return "%s %d   ·   %s" % [e.profession, e.skill_required, e.get("difficulty", "")]
	if e.get("lesson_source") and category in [0, 1]:
		return "Cache lesson   ·   " + e.profession
	if e.has("technique"):
		var status := "Learned" if e.technique.learned else "To learn"
		return "Local   ·   %s   ·   %s" % [e.profession, status]
	if category == 6:
		return e.caption
	if category == 5:
		return (
			"%s   ·   %s"
			% [e.profession, "Perk active" if e.project.complete else "Lv %d" % e.level]
		)
	if category == 2:
		if e.get("supports") and not e.get("learned"):
			return "Includes " + " and ".join(e.supports)
		var tag := "Common" if e.get("common") else ("Active" if e.get("learned") else "Primary")
		return "%s  ·  Lv %d  ·  %d/5 XP" % [tag, e.level, e.xp]
	if e.get("pattern"):
		var tag := "Learned" if e.get("learned") else "Discover"
		return "%s  ·  %s  ·  Lv %d" % [tag, e.profession, e.level]
	return (
		"%s    ·    Lv %d    ·    %s"
		% [e.profession, e.level, e.get("station_name", str(e.station).capitalize())]
	)
