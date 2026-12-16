extends SceneTree

const Expedition = preload("res://expedition.gd")


func _initialize() -> void:
	var font := ThemeDB.fallback_font as FontFile
	font.allow_system_fallback = false
	Expedition.install_symbols()
	Expedition.install_symbols()
	var failed := false
	if font.fallbacks.count(preload("res://type/KithlandsSymbols.ttf")) != 1:
		push_error("Expected one copy of the field symbols")
		failed = true
	for symbol in "·›’…×•‹–−→“”✓°±●○≤—‘":
		if not font.has_char(symbol.unicode_at(0)):
			push_error("Missing field character " + symbol)
			failed = true
	for formation in ["Wedge", "Column", "Spread"]:
		var text: String = "Shift+F · " + formation
		var width := font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x
		if width > 152:
			push_error("%s needs %d pixels" % [text, width])
			failed = true
	quit(1 if failed else 0)
