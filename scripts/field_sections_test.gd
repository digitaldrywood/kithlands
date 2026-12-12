extends SceneTree
## Tests the in-memory client cache without a network or a save file.


func _initialize() -> void:
	var link := preload("res://field_link.gd").new()
	var a := "1234567890abcdef".repeat(2)
	var tags := [a, a, a]
	var data := {
		"section_tags": tags, "inventory": [{"nested": [2]}], "roster": [], "recipes": null
	}
	assert(link._complete(data))
	assert(not data.has("section_tags"))
	data.inventory[0].nested[0] = 6
	var next := {"section_tags": tags, "combat": true}
	assert(link._complete(next))
	assert(next.recipes == null and next.roster == [])
	assert(next.inventory[0].nested[0] == 2 and next.combat)
	next.inventory.clear()
	var changed := [a, "b".repeat(32), a]
	var update := {"section_tags": changed, "recipes": [{"can_make": true}]}
	assert(link._complete(update))
	assert(update.inventory[0].nested[0] == 2)
	assert(not link._complete({"section_tags": tags}))
	assert(not link._complete({"section_tags": [a, a]}))
	assert(not link._complete({"section_tags": [a, "x".repeat(32), a]}))
	link.retry()
	assert(not link._complete({"section_tags": changed}))
	assert(link._complete({"creating": true}))
	assert(link._tables.is_empty() and link._tags.is_empty())
	link.free()
	print("Section cache passed: reset, partial change, mutated view, malformed and stale tags")
	quit()
