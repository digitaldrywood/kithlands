extends RefCounted
## Session-local arrival order. Retain only IDs still in this company's inventory.
## A new scene (including a save-slot switch) starts with an empty history.
var last_loot: Array = []
var recent := PackedStringArray()
var latest_lesson := ""
var new_lesson := false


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


func lessons_first(recipes: Array) -> Array:
	var lessons := []
	var rest := []
	for recipe in recipes:
		if not recipe.has("lesson_source"):
			rest.append(recipe)
		elif recipe.id == latest_lesson:
			lessons.push_front(recipe)
		else:
			lessons.append(recipe)
	return recipes if lessons.is_empty() else lessons + rest


func collect(before: Dictionary, after: Dictionary) -> Array[Dictionary]:
	var gains: Array[Dictionary] = []
	if before.is_empty() or after.has("world"):
		recent.clear()
		last_loot.clear()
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
