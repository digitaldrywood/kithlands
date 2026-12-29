extends RefCounted
## Session-local arrival order. Retain only IDs still in this company's inventory.
var last_loot: Array = []
var last_gear := ""
var recent := PackedStringArray()
var latest_lesson := ""
var new_lesson := false


const RATINGS := {
	"power": "Power", "armor": "Armor", "mana": "Mana/s", "haste": "Haste", "ward": "Ward"
}


# Read the server's net change, which includes set thresholds and diminishing returns.
static func _has_change(d: Dictionary, direction: int) -> bool:
	if d.get("gain" if direction > 0 else "loss"):
		return true
	for key in RATINGS:
		if d.get(key, 0) * direction > 0:
			return true
	return false


enum Comparison { SAME, GAIN, LOSS, TRADEOFF }


static func compare_ratings(item: Dictionary) -> Comparison:
	var d: Dictionary = item.get("change", {})
	if d.is_empty():
		return Comparison.SAME
	var loss := _has_change(d, -1)
	if _has_change(d, 1):
		return Comparison.TRADEOFF if loss else Comparison.GAIN
	return Comparison.LOSS if loss else Comparison.SAME


static func rating_changes(d: Dictionary, direction: int) -> PackedStringArray:
	var changes := PackedStringArray()
	for key in RATINGS:
		var amount := int(d.get(key, 0))
		if amount * direction > 0:
			var unit := "%" if key in ["haste", "ward"] else ""
			changes.append("%+d%s %s" % [amount, unit, RATINGS[key]])
	var bonus: String = d.get("gain" if direction > 0 else "loss", "")
	if bonus:
		changes.append(bonus)
	return changes


func last_piece(data: Dictionary) -> Dictionary:
	if last_gear and data.get("inventory"):
		for item in data.inventory:
			if item.id == last_gear and item.slot:
				return item
	return {}


func receipt(data: Dictionary) -> Array:
	var lines := last_loot.duplicate()
	var piece := last_piece(data)
	if piece.get("pack_id"):
		for group in ["party", "roster"]:
			if not data.get(group):
				continue
			for member in data[group]:
				if member.get("hero_id", member.get("id", "")) == piece.pack_id:
					lines.append("In %s’s bag" % member.name)
					return lines
	return lines


# Opening a second homeland cache should point at that recipe, even if
# a previous lesson appears earlier in the workshop catalogue.
func _lessons(before: Dictionary, after: Dictionary) -> void:
	new_lesson = false
	if not before.get("recipes") or not after.get("recipes") or is_same(before.recipes, after.recipes):
		return
	for recipe in after.recipes:
		if recipe.has("lesson_source") and not before.recipes.any(
			func(old): return old.id == recipe.id and old.has("lesson_source")
		):
			latest_lesson = recipe.id
			new_lesson = true
			return


func lessons_first(recipes: Array, at_station := false) -> Array:
	var lessons := []
	var ready := []
	var rest := []
	for recipe in recipes:
		if not recipe.has("lesson_source"):
			if at_station and recipe.get("can_make", false):
				ready.append(recipe)
			else:
				rest.append(recipe)
		elif recipe.id == latest_lesson:
			lessons.push_front(recipe)
		else:
			lessons.append(recipe)
	return recipes if lessons.is_empty() and ready.is_empty() else lessons + ready + rest


func collect(before: Dictionary, after: Dictionary) -> Array[Dictionary]:
	var gains: Array[Dictionary] = []
	if before.is_empty() or after.has("world"):
		recent.clear()
		last_gear = after.get("last_loot_gear", "")
		if last_piece(after):
			recent.append(last_gear)
		last_loot = after.get("loot_receipt", after.get("last_loot", [])).duplicate()
		latest_lesson = ""
		new_lesson = false
		return gains
	_lessons(before, after)
	var held := {}
	for item in before.get("inventory", []) if before.get("inventory") else []:
		held[item.id] = maxi(1, item.quantity)
	var present := {}
	for item in after.get("inventory", []) if after.get("inventory") else []:
		present[item.id] = true
		var count: int = maxi(1, item.quantity) - held.get(item.id, 0)
		if count > 0:
			var gain := {"item": item, "count": count}
			# Gear has its own comparison and can otherwise be buried under reagents.
			if item.slot:
				gains.push_front(gain)
			else:
				gains.append(gain)
	var ordered := PackedStringArray()
	for gain in gains:
		ordered.append(gain.item.id)
		present.erase(gain.item.id)
	for id in recent:
		if present.has(id):
			ordered.append(id)
	recent = ordered
	if after.get("loot_receipt"):
		last_gear = after.get("last_loot_gear", "")
	return gains


func newest_first(items: Array) -> Array:
	if recent.is_empty():
		return items
	var by_id := {}
	for item in items:
		by_id[item.id] = item
	var result := []
	for id in recent:
		if by_id.has(id):
			result.append(by_id[id])
			by_id.erase(id)
	result.append_array(by_id.values())
	return result
