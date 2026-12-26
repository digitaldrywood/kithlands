extends RefCounted
const Frames := preload("res://field_panels.gd")
## One offline render per creature family, without live portrait viewports.
const FAMILIES := [
	"archivist", "bat", "boss", "goblin", "kiln_newt",
	"lockjaw", "reef_mantis", "slime", "tollkeeper", "wolf"
]
static var quarry_sheet: ImageTexture:
	get:
		if not quarry_sheet:
			quarry_sheet = Frames.artwork("res://portraits/quarry.webp")
		return quarry_sheet
const HOMELAND_ATLAS := preload("res://portraits/homelands.webp")
static var patrol_sheet: ImageTexture:
	get:
		if not patrol_sheet:
			patrol_sheet = Frames.artwork("res://portraits/patrols.webp")
		return patrol_sheet
const PATROLS := [
	"brine_wolf", "brine_bat", "rowan_goblin", "rowan_wolf",
	"clinker_slime", "clinker_goblin", "rime_bat", "rime_slime"
]


const QUARRY_GUARDS := ["slate", "mine", "archer", "watch", "drowned"]
const HOMELANDS := ["alden", "rook", "mira", "brin", "kest", "fenn", "vara", "oren", "sol"]


static func homeland_slot(foe: Dictionary, contract := "") -> int:
	var id: String = foe.get("id", "")
	if not (id.begins_with("origin_") or id.begins_with("rare_")):
		return -1
	var region := id.get_slice("_", 1)
	var row := HOMELANDS.find(region)
	if row < 0:
		return -1
	if id == "rare_" + region:
		return row * 4 + 3
	if region == contract or not id.begins_with("origin_"):
		return -1
	var col := ["1", "3", "7"].find(id.get_slice("_", 2))
	return row * 4 + col if col >= 0 else -1


static func patrol_slot(foe: Dictionary) -> int:
	if foe.get("variant") == "quarry" or foe.get("id") == "drowned":
		var index := QUARRY_GUARDS.find(foe.get("id", ""))
		return PATROLS.size() + index if index >= 0 else -1
	if foe.get("variant", "") != "regional":
		return -1
	var id: String = foe.get("id", "")
	return PATROLS.find(id.get_slice("_", 0) + "_" + foe.kind)


static func training_hint(info: Dictionary, foe: Dictionary) -> String:
	var level := int(foe.get("level", 0))
	if level <= 0 or info.get("combat", false):
		return ""
	if level <= int(info.get("leader_gray", 0)):
		return "No kill XP" if level <= int(info.get("party_gray", 0)) else "Ally XP only"
	if not info.get("target") or info.target != foe.get("id"):
		return ""
	var focus: Dictionary = info.get("focus", {})
	var xp := int(focus.get("kill_xp", 0))
	var bonus := int(focus.get("rested_xp", 0))
	if xp <= 0:
		return ""
	return "%d XP + %d rested" % [xp, bonus] if bonus > 0 else "%d XP" % xp


static func target_color(info: Dictionary, level: int) -> Color:
	var party: Array = info.get("party", [])
	var leader := int(info.get("leader", 0))
	var rank := int(info.get("level", level))
	if leader >= 0 and leader < party.size():
		rank = int(party[leader].get("level", rank))
	return preload("res://field_journal.gd").level_color(level, rank)


static func draw(hud, origin: Vector2, foe: Dictionary) -> void:
	var center := origin + Vector2(34, 32)
	if not medallion(hud.sheet, center, foe, hud.info.get("focus", {}).get("elite", false), hud.info.get("contract_id", "")):
		hud._text(Rect2(center - Vector2.ONE * 20, Vector2.ONE * 40), "?", 22, Color("efb363"))
	var level := Rect2(origin + Vector2(11, 51), Vector2(46, 22))
	var tint := target_color(hud.info, foe.level)
	hud._box(level, tint, Color("311623"), 5)
	hud._text(level, "Lv %d" % foe.level, 13, tint)


static func medallion(sheet: CanvasItem, center: Vector2, foe: Dictionary, elite: bool, contract := "") -> bool:
	var slot := homeland_slot(foe, contract)
	var atlas: Texture2D = HOMELAND_ATLAS
	if slot < 0:
		slot = patrol_slot(foe)
		atlas = patrol_sheet if slot >= 0 else quarry_sheet
	if slot < 0:
		slot = FAMILIES.find(foe.get("model", foe.kind))
	var metal := Color("efb363")
	Frames.roundel(sheet, center, 27, Color("271321"))
	Frames.roundel(sheet, center, 24, Color("703433"))
	if slot >= 0:
		var columns := floori(atlas.get_width() / 96.)
		var cell := Vector2(slot % columns, floori(slot / float(columns)))
		var region := Rect2(cell * 96, Vector2.ONE * 96)
		sheet.draw_texture_rect_region(atlas, Rect2(center - Vector2.ONE * 25, Vector2.ONE * 50), region)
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
