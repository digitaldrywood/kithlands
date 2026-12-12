extends RefCounted


static func roster_row(book, row: Button, entry: Dictionary, category: int) -> void:
	if category == 3:
		row.get_child(2).text = (
			"Visiting"
			if entry.id == book.state.get("visiting", "")
			else ("Open" if entry.get("visit_open") else "Finish story")
		)
	elif category == 2:
		var path := str(entry.get("mastery", "")).capitalize()
		row.get_child(2).text = (
			"Rank %d" % entry.get("mastery_rank", 0) + (" · " + path if path else "")
		)
	elif category == 1:
		row.get_child(1).text = book._hero(entry.id).get("name", entry.name)
		row.get_child(2).text = (
			"Tier %d  ·  %s"
			% [entry.tier, "Active" if entry.active else ("Ready" if entry.available else "Locked")]
		)
	else:
		row.get_child(2).text = (
			entry.role
			+ (
				"  ·  Active"
				if entry.active
				else ("  ·  Ready" if entry.available else "  ·  Story")
			)
		)
	row.get_child(0).modulate = Color.WHITE if entry.available else Color("bdb7bc")


static func describe(book, e: Dictionary, lines: PackedStringArray) -> void:
	if book.state.get("visiting", "") == e.id:
		book._story_choices(book._story(), lines)
		return
	book._heritage(e, lines)
	if book._story():
		lines.append("Return to camp before visiting another homeland.")
		book._leave_mission()
		return
	if not e.get("visit_open", false):
		lines.append("Finish %s’s story to open this homeland to your company." % e.name)
		return
	lines.append("[color=#f3ce87]Free visit[/color]   Keep your party and story progress.")
	lines.append("Trade at the workshop, train or track a local errand in the journal.")
	lines.append("Return to camp through the gate or this tab.")
	if not book.state.get("can_swap", false):
		lines.append("Gather at camp or an inn to travel.")
	book._action("story:visit:" + e.id, "Visit homeland", book.state.get("can_swap", false))
