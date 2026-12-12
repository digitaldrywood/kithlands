extends RefCounted


static func describe(option: Dictionary, sites: Dictionary) -> String:
	var site: Dictionary = sites.get(option.id, {})
	if site.is_empty():
		return option.label
	if site.get("prop", "") == "npc":
		return "Talk to " + site.name
	var verb: String = (
		{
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
