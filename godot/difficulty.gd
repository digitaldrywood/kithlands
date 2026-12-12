extends RefCounted


static func options(state: Dictionary) -> Array:
	var d: Dictionary = state.get("difficulty", {})
	if d.is_empty():
		return []
	return [
		{
			"id": "normal",
			"name": "Normal",
			"caption": "Standard combat",
			"active": not d.tempest,
			"description": "Explore the world with standard enemy attacks and rewards.",
		},
		{
			"id": "tempest",
			"name": d.name,
			"caption": "Coordinated party",
			"active": d.tempest,
			"description": d.risk,
		},
	]


static func describe(book, entry: Dictionary, lines: PackedStringArray) -> void:
	var d: Dictionary = book.state.difficulty
	if d.get("blocked") and not entry.active:
		lines.append("[color=#ffbe9f]" + d.blocked + "[/color]")
	lines.append(entry.description)
	if entry.id == "tempest":
		lines.append("[color=#a5e3b4]" + d.incentive + "[/color]")
		lines.append("Spread out. Interrupt casts or guard the party. Solo stories stay Normal.")
	elif entry.active or not d.get("blocked"):
		lines.append("You can change this company’s difficulty at a camp or inn.")
	var label: String = "Active" if entry.active else "Choose " + entry.name
	book._action("difficulty:" + entry.id, label, not entry.active and not d.get("blocked"))
