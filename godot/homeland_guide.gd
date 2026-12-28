extends RefCounted


static func roster_row(book, row: Button, entry: Dictionary, category: int) -> void:
	if category == 3:
		var hunt: Dictionary = entry.get("hunt", {})
		row.get_child(2).text = (
			"Visiting"
			if entry.id == book.state.get("visiting", "")
			else "Trophy" if hunt.get("unclaimed")
			else "Hunting" if hunt.get("active")
			else "Quest" if entry.get("pending_errand") or entry.get("pending_watch") or entry.get("pending_guide")
			else "New quest" if entry.get("guide_offer")
			else "Open" if entry.get("visit_open") else "Finish story"
		)
	elif category == 2:
		var path := str(entry.get("mastery", "")).capitalize()
		row.get_child(2).text = (
			"Rank %d" % entry.get("mastery_rank", 0) + (" · " + path if path else "")
		)
	elif category == 1:
		row.get_child(1).text = book._hero(entry.id).get("name", entry.name)
		var status := "Ready" if entry.available else "Locked"
		if entry.active:
			status = "Active"
		elif entry.get("booked", false):
			status = "Accepted"
		row.get_child(2).text = "Lv %d · %s" % [entry.level, status]
	elif entry.get("checkpoint"):
		row.get_child(2).text = ("Active" if entry.active else entry.role) + " · Resume"
	elif entry.get("open_class"):
		var suggestion: Dictionary = book.picker.suggested_class(entry, book.state)
		row.get_child(2).text = "%s → %s" % [entry.role, suggestion.get("role", entry.role)]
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
	if book._story() or not e.get("visit_open", false):
		book._heritage(e, lines)
	if book._story():
		lines.append("Return to camp before visiting another homeland.")
		book._leave_mission()
		return
	if not e.get("visit_open", false):
		if e.get("pending_watch") or e.get("pending_errand"):
			var pending: Dictionary = e.get("pending_watch", e.get("pending_errand"))
			lines.append("[color=#f3ce87]%s[/color]   ·   %s" % [pending.name, pending.progress])
			lines.append(pending.objective)
			book._action(pending.action, "Resume solo", book.state.get("can_swap", false))
		lines.append("Finish %s’s story to open this homeland to your company." % e.name)
		return
	var hunt: Dictionary = e.get("hunt", {})
	var pending_hunt: Dictionary = hunt.get("pending", {})
	if pending_hunt:
		var heading := "Unclaimed" if hunt.get("unclaimed") else "On the trail"
		lines.append("[color=#f3ce87]%s   ·   Lv %d   %s[/color]" % [heading, hunt.level, hunt.name])
		if hunt.get("unclaimed"):
			lines.append("Follow the marker and loot the remains for %s." % hunt.trophy)
		else:
			lines.append(hunt.lead)
			lines.append("Trophy   ·   " + hunt.trophy)
		lines.append("")
	var guide: Dictionary = e.get("pending_guide", e.get("guide_offer", {}))
	if guide:
		var phase := "New quest" if guide.get("offer") else ("Turn in" if guide.get("ready") else "Resume")
		lines.append("[color=#f3ce87]%s   ·   Lv %d   %s[/color]" % [phase, guide.level, guide.name])
		if guide.get("offer"):
			lines.append(guide.description)
		lines.append(guide.objective)
		lines.append("Bring your party. Decide when you arrive." if guide.get("offer") else "Bring your party back to the guide.")
	else:
		lines.append("[color=#f3ce87]Free visit[/color]   Keep your party and story progress.")
	if e.get("pending_watch") or e.get("pending_errand"):
		var quest: Dictionary = e.get("pending_watch", e.get("pending_errand"))
		lines.append("[color=#f3ce87]%s[/color]   ·   %s" % [quest.name, quest.progress])
		lines.append(quest.objective)
	elif not guide:
		lines.append("Trade, train or pick up work. Return through the gate or this tab.")
	if hunt and not pending_hunt:
		lines.append("")
		lines.append("[color=#f3ce87]Rare hunt   ·   Lv %d   %s[/color]" % [hunt.level, hunt.name])
		lines.append(hunt.lead)
		lines.append("Trophy   ·   " + hunt.trophy)
	var ready: bool = book.state.get("can_swap", false)
	var visit: String = "story:visit:" + e.id
	if not ready:
		lines.append("Gather at camp or an inn to travel.")
	if pending_hunt:
		var label := "Return & track trophy" if hunt.get("unclaimed") else "Return & track hunt"
		book._action(visit + ":" + pending_hunt.id, label, ready)
		if ready:
			if guide:
				book._alternate(guide.action, "Return & track quest")
			else:
				book._alternate(visit, "Visit homeland")
	else:
		book._action(visit, "Visit homeland", ready)
		if guide and ready:
			book._alternate(guide.action, "Travel & track")


static func project(state: Dictionary, lines: PackedStringArray) -> void:
	var work: Dictionary = state.get("town_work", {})
	if not work:
		return
	var tasks: Array = work.get("tasks", [])
	var badge := "Town project" if tasks else "Completed"
	lines.append("[color=#f3ce87]%s   ·   %s[/color]" % [badge, work.title])
	for task in tasks:
		if task.get("options"):
			lines.append("[color=#8de0b2]%s    %s[/color]" % [_worker(task), task.site])
			lines.append(task.clue)
			for i in task.options.size():
				lines.append(_project_link(task.id, str(i + 1), task.options[i]))
			if str(state.get("message", "")).begins_with("Try again"):
				lines.append("[color=#f3ce87]Try the other approach.[/color]")
	lines.append(work.need)
	for task in tasks:
		if task.get("done") or task.get("options"):
			continue
		var label: String = task.role + "   ·   " + task.site
		if task.get("ready"):
			var bearing := preload("res://quest_route.gd").bearing(Vector2(task.dx, task.dz))
			lines.append("[color=#f3ce87]%s   ·   %s[/color]    %s" % [task.site, bearing, _worker(task)])
			if not task.get("tracked"):
				lines.append("[url=track:town:%s][color=#91dbef][u]Track %s[/u][/color][/url]" % [task.id, task.site])
		else:
			lines.append(label + "    " + task.status)
	for task in tasks:
		if task.get("tracked"):
			lines.append("[url=town:unpin][color=#91dbef][u]Stop tracking %s[/u][/color][/url]" % task.site)
		elif task.get("done"):
			lines.append("[color=#8de0b2]%s   ·   %s[/color]" % [task.role, task.status])
	if work.reward:
		lines.append("[color=#f3ce87]" + work.reward + "[/color]")
	lines.append("")


static func _worker(task: Dictionary) -> String:
	return task.role + (" · " + task.status if task.get("status") else "")


static func _project_link(id: String, step: String, label: String) -> String:
	var link := "[url=story:work:%s:%s][color=#91dbef][u]%s[/u][/color][/url]" % [id, step, label]
	return "[font_size=19]" + link + "[/font_size]"


static func follow_project(meta: Variant, book) -> void:
	var cmd := str(meta)
	if cmd.begins_with("track:town:") or cmd == "town:unpin":
		book.ordered.emit("pin:auto" if cmd == "town:unpin" else cmd)
		book.handle_escape()
		return
	if not cmd.begins_with("story:work:") or cmd.ends_with(":go"):
		return
	book.ordered.emit(cmd)
	book.lore.scroll_to_line(0)
