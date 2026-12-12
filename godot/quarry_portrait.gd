extends RefCounted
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
	hud._box(level, Color("be8153"), Color("311623"), 5)
	hud._text(level, "Lv %d" % foe.level, 13, hud.GOLD)


static func medallion(sheet: CanvasItem, center: Vector2, foe: Dictionary, elite: bool) -> bool:
	var slot := FAMILIES.find(foe.get("model", foe.kind))
	var metal := Color("efb363")
	sheet.draw_circle(center, 27, Color("271321"), true, -1, true)
	sheet.draw_circle(center, 24, Color("703433"), true, -1, true)
	if slot >= 0:
		var region := Rect2(Vector2(slot % 5, floori(slot / 5.)) * 96, Vector2.ONE * 96)
		sheet.draw_texture_rect_region(ATLAS, Rect2(center - Vector2.ONE * 25, Vector2.ONE * 50), region)
	sheet.draw_arc(center, 25, 0, TAU, 48, metal, 1.5, true)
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
		sheet.draw_circle(top, 3, Color("692132"), true, -1, true)
		sheet.draw_circle(top - Vector2(.5, .5), 1.7, Color("ff7661"), true, -1, true)
	return slot >= 0
