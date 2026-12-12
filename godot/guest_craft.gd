extends RefCounted
## The travels of one keepsake. Only the server's current visit offers an action.
var town := ""
var command := ""
var title := ""
var timing := ""
var counter := ""


func next(a):
	var places := _places(a)
	town = places[(places.find(town) + 1) % places.size()]


func _places(a) -> Array:
	var stops := [a.sky.place]
	var ledger: Dictionary = a.sky.get("mementos", {})
	for id in a.book.traditions.towns:
		var from_id: String = a.book.traditions.towns[id].source
		if ledger.get(from_id, 0) < 0 and id != a.sky.place:
			stops.append(id)
	return stops


func refresh(a):
	var c: Dictionary = a.book.traditions.towns[town]
	var original: Dictionary = a.book.circles[c.source]
	var watch: String = a.book.watches[int(c.watch)].name
	var count: Array = a.sky.get("openings", [])
	var installed := town in count
	var same: bool = a.sky.place == town
	var work: Dictionary = a.sky.get("work", {}) if same else {}
	var mark: int = -int(a.sky.get("mementos", {}).get(c.source, 0))
	var source: String = a.book.places[c.source].name
	var recipient: String = a.book.places[town].name
	var square: String = (
		"camp"
		if town in ["vale", "brine", "rowan", "rime", "clinker", "delta"]
		else "arrival square"
	)
	var destination: String = "%s %s at %s" % [recipient, square, watch]
	var hosts: String = " & ".join(a.book.circles[town].hosts)
	title = c.title + "    ·    " + recipient
	counter = "%d / %d" % [count.size(), a.book.traditions.towns.size()]
	a.note.position.y = 306.
	a.note.size = Vector2(582, 70)
	a.note.text = c.greeting
	command = work.get("command", "")
	a.record.hide()
	a.page.position.y = 380.
	a.page.disabled = _places(a).size() < 2
	a.page.text = "Next village   ›"
	a.choice_a.visible = not command.is_empty()
	a.choice_b.hide()
	if mark <= 0:
		var start: String = a.book.watches[int(original.begin)].name
		var end: String = a.book.watches[int(original.end)].name
		var clue: String = (
			"Meet %s in %s at %s. Return at %s." % [original.hosts[0], source, start, end]
		)
		if mark < 0:
			clue = "Return to %s in %s at %s." % [original.hosts[0], source, end]
		a.note.text = hosts + "     " + c.greeting + "\n" + clue
		timing = "Choose Local stories at their camp or square."
	elif installed:
		a.note.text = c.works[mark - 1].line
		timing = destination
		if work.get("wait", 0) > 0:
			timing = "Next share in %d min of play   ·   %s" % [ceili(work.wait / 60.), watch]
		elif command:
			a.choice_a.text = "Collect share"
			timing = "+1 " + work.prize
		elif same:
			timing = "Visit the %s at %s when safe." % [square, watch]
	else:
		var item: String = original.choices[mark - 1].token
		a.note.text = item + "   ·   " + c.greeting
		timing = destination
		if command:
			a.choice_a.text = "Share pattern"
			timing = "+1 " + work.prize
		elif same:
			timing = "Visit the %s at %s when safe." % [square, watch]
	a.paper.queue_redraw()


func draw(a):
	a._text(24, 294, title, a.IVORY, 18)
	a._text(542, 294, counter, a.BRASS, 15)
	var x := 236 if command else 24
	var width: float = (430. if a.page.visible else 607.) - x
	var pt := 16
	while (
		pt > 12
		and (
			ThemeDB.fallback_font.get_string_size(timing, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x
			> width
		)
	):
		pt -= 1
	a._text(x, 405, timing, a.BRASS, pt)
