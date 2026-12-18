extends RefCounted


static func describe(option: Dictionary, sites: Dictionary) -> String:
	var site: Dictionary = sites.get(option.id, {})
	if site.is_empty() or site.get("kind") == "detour" or option.get("trial"):
		return option.label
	if option.get("trade_helper"):
		return "Switch to %s\n%s · %s" % [option.trade_helper.name, site.name, option.missing_trade]
	if option.get("missing_trade"):
		return "Review %s\n%s" % [option.missing_trade, site.name]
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
