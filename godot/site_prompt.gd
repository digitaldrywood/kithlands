extends RefCounted


class GatherFocus:
	var site_id := ""
	var helper := ""
	var harvest := ""
	var training := ""
	var confirmed := false
	var start := Vector2.ZERO

	func study(id: String, trade: String, leader: Dictionary) -> void:
		site_id = id
		training = trade
		helper = leader.hero_id
		start = Vector2(leader.x, leader.z)
		confirmed = true

	func nearby(data: Dictionary) -> Dictionary:
		if not training or not site_id or data.combat or data.get("gathering") or not data.get("nearby") or not data.get("available") or site_id not in data.available:
			return {}
		var leader: Dictionary = data.party[int(data.leader)]
		if leader.hero_id != helper or leader.hp <= 0 or Vector2(leader.x, leader.z).distance_to(start) > .1:
			return {}
		for option in data.nearby:
			if option.id == site_id and not option.get("missing_trade") and not option.get("trade_helper"):
				return option
		return {}

	func select(option: Dictionary) -> void:
		training = ""
		helper = option.get("trade_helper", {}).get("hero", "")
		site_id = option.id if helper else ""
		harvest = option.trade_helper.get("harvest", "") if helper else ""
		confirmed = false

	func prioritize(data: Dictionary, sites: Dictionary, options: Array) -> void:
		if site_id.is_empty():
			return
		var site: Dictionary = sites.get(site_id, {})
		if data.combat or data.get("gathering") or not site or not data.get("available") or site_id not in data.available:
			site_id = ""
			return
		var leader: Dictionary = data.party[int(data.leader)]
		if leader.hero_id != helper:
			if confirmed or not options.any(func(o): return o.id == site_id and o.get("trade_helper", {}).get("hero") == helper):
				site_id = ""
			return
		var at := Vector2(leader.x, leader.z)
		if not confirmed:
			start = at
			confirmed = true
		if at.distance_to(start) > .1 or leader.hp <= 0:
			site_id = ""
			return
		for i in options.size():
			if options[i].id == site_id:
				if training and (options[i].get("missing_trade") or options[i].get("trade_helper")):
					return
				options.push_front(options.pop_at(i))
				return
		if training:
			site_id = ""
			return
		var distance := ceili(at.distance_to(Vector2(site.x, site.z)))
		options.push_front({"id": site_id, "label": harvest if harvest else site.name, "preview": "%d m" % distance})


static func describe(option: Dictionary, sites: Dictionary, frontier: Dictionary = {}) -> String:
	if frontier.get("active") and frontier.get("next_site") == option.id and frontier.get("label"):
		return frontier.label
	var site: Dictionary = sites.get(option.id, {})
	if site.is_empty() or site.get("kind") == "detour" or option.get("trial"):
		return option.label
	if option.get("trade_helper"):
		if option.trade_helper.get("harvest"):
			return "Switch to %s\n%s" % [option.trade_helper.name, option.trade_helper.harvest]
		return "Switch to %s\n%s · %s" % [option.trade_helper.name, site.name, option.missing_trade]
	if option.get("missing_trade"):
		return "Review %s\n%s" % [option.missing_trade, site.name]
	if site.get("kind") == "work_order" and site.get("prop") == "treasure":
		return site.name
	if site.get("prop", "") == "npc":
		return "Talk to " + site.name
	var verb: String = (
		{
			"gather": "Gather",
			"herbs": "Gather",
			"mine": "Mine",
			"fish": "Fish for",
			"npc": "Talk to",
			"council": "Talk to",
			"merchant": "Trade at",
			"craft": "Craft at",
			"forge": "Forge at",
			"cook": "Cook at",
			"alchemy": "Brew at",
			"rest": option.label + " at",
			"recruit": "Visit"
		}
		. get(site.kind, "")
	)
	if verb and (option.label == site.name or site.kind == "rest"):
		return verb + " " + site.name
	return option.label
