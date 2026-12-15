extends Panel
## Local fitting room. Only Apply sends a style change to the expedition.
var kit
var traits: Array = []
var hats: Array = []
var selected: Array[int] = []
var captions: Array[Label] = []
var title := Label.new()
var commit := Button.new()
var member := ""
var was_close := false
var previous_turn := 0.


func setup(host) -> void:
	kit = host
	kit._put(kit.right, self, 0, 0, kit.RIGHT, kit.HEIGHT)
	add_theme_stylebox_override("panel", kit._border(kit.INK, kit.OCHRE))
	kit._label(self, title, Rect2(12, 7, 412, 36), 20, kit.OCHRE, true)
	for i in 7:
		var y := 47 + i * 55
		var caption := Label.new()
		kit._label(self, caption, Rect2(67, y, 302, 50), 16, kit.BONE, true)
		captions.append(caption)
		kit._button(self, Button.new(), Rect2(15, y, 48, 48), "‹", _step.bind(i, -1), 24)
		kit._button(self, Button.new(), Rect2(373, y, 48, 48), "›", _step.bind(i, 1), 24)
	kit._button(self, Button.new(), Rect2(15, 439, 120, 48), "Cancel", cancel)
	kit._button(self, Button.new(), Rect2(144, 439, 120, 48), "Original", reset)
	kit._button(self, commit, Rect2(273, 439, 148, 48), "Apply", _apply)
	commit.add_theme_stylebox_override("normal", kit._border(Color("1d534e"), kit.OCHRE))
	hide()


func catalog(data: Dictionary) -> void:
	if data.get("customization"):
		traits = data.customization
		hats = [{"id": "", "name": "None"}] + data.get("headwear", [])


func open() -> void:
	if not traits or visible or kit.modal.visible or kit.appearance_button.disabled or not kit.actor:
		return
	member = kit.who
	was_close = kit.closeup
	previous_turn = kit.turn
	kit.closeup = true
	kit.turn = .12
	var code: String = kit.current.get("appearance", "")
	selected.clear()
	for i in traits.size():
		selected.append(int(code[i]) if i < code.length() else 0)
	var hat: String = kit.current.get("headwear", "")
	selected.append(maxi(0, hats.find_custom(func(h): return h.id == hat)))
	title.text = kit.current.name + "    ·    Appearance"
	show()
	preview()


func _step(i: int, direction: int) -> void:
	var n: int = traits[i].choices.size() if i < traits.size() else hats.size()
	selected[i] = posmod(selected[i] + direction, n)
	kit.closeup = i != 0
	preview()


func code() -> String:
	var word := ""
	for i in traits.size():
		word += str(selected[i])
	return word


func hat_id() -> String:
	return hats[selected.back()].id


func reset() -> void:
	selected.fill(0)
	preview()


func preview() -> void:
	for i in traits.size():
		var t: Dictionary = traits[i]
		var choices: Array = t.get("lineage", {}).get(member, t.choices)
		captions[i].text = t.label + "\n" + choices[selected[i]]
	captions.back().text = "Headwear\n" + hats[selected.back()].name
	kit._spawn()
	kit._show_gear()


func cancel() -> void:
	if visible:
		hide()
		kit.closeup = was_close
		kit.turn = previous_turn
		kit._spawn()
		kit._show_gear()


func _apply() -> void:
	if kit.appearance_button.disabled:
		return
	if member == kit.who:
		kit.ordered.emit("style:%s:%s:%s" % [member, code(), hat_id()])
	cancel()
