extends RefCounted
## Stories and stop names arrive with the world. Per-frame updates carry
## the company's evidence flags and the result of an attempted reading.
var cards: Array = []


func entries(state: Dictionary) -> Array:
	var rows := []
	var local: String = state.get("contract_id", "")
	if local.is_empty():
		local = state.get("story", {}).get("id", "")
	for card in cards:
		var record: Dictionary = state.get("trails", {}).get(card.id, {})
		var count := 0
		for i in card.stops.size():
			count += (int(record.get("seen", 0)) >> i) & 1
		var complete: bool = record.get("solved", false)
		var ready: bool = count == card.stops.size() and not complete
		var caption := "%d/%d clues" % [count, card.stops.size()]
		if ready:
			caption = "Check evidence" if record.has("review") else "Read clues"
		elif complete:
			caption = "+1 " + card.trade
		var row := {
			"id": "trail_" + card.id,
			"name": card.title,
			"help": true,
			"icon": "charm",
			"caption": card.region + "   ·   " + caption,
			"trail": card,
			"record": record,
			"local": local == card.id,
			"ready": ready,
			"done": complete,
		}
		if row.local:
			rows.push_front(row)
		else:
			rows.append(row)
	return rows


static func _bearing(state: Dictionary, stop: Dictionary) -> String:
	var hero: Dictionary = state.party[int(state.leader)]
	var offset := Vector2(stop.x - hero.x, stop.z - hero.z)
	if offset.length() <= 1.9:
		return "Examine the mark nearby"
	var index := posmod(roundi(offset.angle() / (PI / 4.0)), 8)
	return (
		"%d m %s" % [roundi(offset.length()), ["E", "SE", "S", "SW", "W", "NW", "N", "NE"][index]]
	)


func describe(book, entry: Dictionary, lines: PackedStringArray) -> void:
	var card: Dictionary = entry.trail
	var record: Dictionary = entry.record
	var title := "[color=#8de0b2]+1 %s XP per practice[/color]" % card.trade
	if entry.done:
		lines.append("Learned   ·   " + title)
		lines.append(record.reply)
	elif entry.ready:
		var prompt: Dictionary = record.get("review", card)
		var command := "trail:%s:" % card.id
		if record.has("review"):
			command += "review:"
			lines.append("Check your notes to try again.")
		lines.append("[color=#f3ce87]%s[/color]" % prompt.question)
		book._action(command + "1", prompt.answers[0])
		book._alternate(command + "2", prompt.answers[1])
	else:
		var where := "" if entry.local else "Open Roster → Hero stories to visit %s. " % card.region
		lines.append(where + "Find the %s marks. Select Examine beside each one, in any order." % card.emblem)
		for option in book.state.nearby:
			if option.id.begins_with("examine:%s:" % card.id):
				book._action(option.id, option.label)
	if not record.has("review"):
		lines.append(card.lead)
	var missing := PackedStringArray()
	for i in card.stops.size():
		var stop: Dictionary = card.stops[i]
		if record.has("review") and stop.name != record.review.stop:
			continue
		var found := bool(int(record.get("seen", 0)) & (1 << i))
		var label: String = stop.name
		if not found and entry.local:
			label += "   ·   " + _bearing(book.state, stop)
		var line := "[color=#%s]%s[/color]" % ["f3ce87" if found else "aabed0", label]
		if found:
			lines.append(line + "\n" + stop.note)
		else:
			missing.append(line)
	if not missing.is_empty():
		lines.append("\n".join(missing))
	if record.has("review"):
		lines.append(record.reply)
	if not entry.done:
		lines.append("Company reward   ·   " + title)
