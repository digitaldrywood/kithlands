extends RefCounted
const Frames := preload("res://field_panels.gd")
## One offline render per creature family, without live portrait viewports.
const FAMILIES := [
	"archivist", "bat", "boss", "goblin", "kiln_newt",
	"lockjaw", "reef_mantis", "slime", "tollkeeper", "wolf"
]
const ATLAS := preload("res://portraits/quarry.webp")


static func draw(hud, origin: Vector2, foe: Dictionary) -> void:
	var center := origin + Vector2(34, 32)
	if not medallion(hud.sheet, center, foe, hud.info.get("focus", {}).get("elite", false)):
		hud._text(Rect2(center - Vector2.ONE * 20, Vector2.ONE * 40), "?", 22, Color("efb363"))
	var level := Rect2(origin + Vector2(11, 51), Vector2(46, 22))
	var tint := preload("res://field_journal.gd").level_color(foe.level, hud.info.level)
	hud._box(level, tint, Color("311623"), 5)
	hud._text(level, "Lv %d" % foe.level, 13, tint)


static func medallion(sheet: CanvasItem, center: Vector2, foe: Dictionary, elite: bool) -> bool:
	var slot := FAMILIES.find(foe.get("model", foe.kind))
	var metal := Color("efb363")
	Frames.roundel(sheet, center, 27, Color("271321"))
	Frames.roundel(sheet, center, 24, Color("703433"))
	if slot >= 0:
		var region := Rect2(Vector2(slot % 5, floori(slot / 5.)) * 96, Vector2.ONE * 96)
		sheet.draw_texture_rect_region(ATLAS, Rect2(center - Vector2.ONE * 25, Vector2.ONE * 50), region)
	Frames.roundel(sheet, center, 25, metal, true)
	if elite:
		# The same eligibility that activates Boss orders. Leave the eyes clear.
		var top := center - Vector2(0, 24)
		var crown := PackedVector2Array([
			Vector2(-15, -6), Vector2(-7, -2), Vector2(-5, -7), Vector2(-3, -4),
			Vector2(0, -8), Vector2(3, -4), Vector2(5, -7), Vector2(7, -2),
			Vector2(15, -6), Vector2(11, 2), Vector2(0, 5), Vector2(-11, 2)
		])
		for i in crown.size():
			crown[i] += top
		sheet.draw_colored_polygon(crown, Color("ffcd6c"))
		Frames.roundel(sheet, top, 3, Color("692132"))
		Frames.roundel(sheet, top - Vector2(.5, .5), 1.7, Color("ff7661"))
	return slot >= 0
