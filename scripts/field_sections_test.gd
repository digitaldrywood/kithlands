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
	var joined := [a, a, "d".repeat(32)]
	var recruited := {"section_tags": joined, "roster": [{"active": true, "classes": [{"rank": 1}]}]}
	assert(link._complete(recruited))
	var travelling := {"section_tags": joined}
	assert(link._complete(travelling))
	assert(is_same(travelling.roster, recruited.roster) and travelling.roster.is_read_only())
	assert(travelling.roster[0].is_read_only() and travelling.roster[0].classes.is_read_only())
	assert(travelling.roster[0].classes[0].is_read_only())
	var dismissed := {"section_tags": tags, "roster": []}
	assert(link._complete(dismissed))
	assert(dismissed.roster.is_empty() and travelling.roster[0].active)
	var changed := [a, "b".repeat(32), a]
	var row := {"can_make": true, "needs": [{"amount": 2}]}
	var update := {"section_tags": changed, "recipes": [row]}
	assert(link._complete(update))
	assert(update.inventory[0].nested[0] == 2)
	var hit := {"section_tags": changed}
	assert(link._complete(hit))
	assert(is_same(hit.recipes, update.recipes) and hit.recipes.is_read_only())
	assert(hit.recipes[0].is_read_only() and hit.recipes[0].needs.is_read_only())
	assert(hit.recipes[0].needs[0].is_read_only())
	var replacement := {"section_tags": tags, "recipes": [{"can_make": false}]}
	assert(link._complete(replacement))
	assert(hit.recipes[0].can_make and not replacement.recipes[0].can_make)
	var large := tags + ["c".repeat(32)]
	var looted := {"section_tags": large, "loot": [{"id": "drop-1", "items": [{"id": "mint"}]}]}
	assert(link._complete(looted))
	var reuse := {"section_tags": large}
	assert(link._complete(reuse))
	assert(is_same(reuse.loot, looted.loot) and reuse.loot[0].items[0].is_read_only())
	var fewer := {"section_tags": tags, "loot": []}
	assert(link._complete(fewer) and not link._tables.has("loot") and fewer.loot.is_empty())
	assert(not link._complete({"section_tags": large}))
	assert(not link._complete({"section_tags": changed}))
	assert(not link._complete({"section_tags": [a, a]}))
	assert(not link._complete({"section_tags": [a, "x".repeat(32), a]}))
	link.retry()
	assert(not link._complete({"section_tags": changed}))
	assert(link._complete({"creating": true}))
	assert(link._tables.is_empty() and link._tags.is_empty())
	await process_frame
	var frames := []
	link.snapshot.connect(func(frame): frames.append(frame))
	link.in_flight = true
	link._receive_step([200, '{"party":[{"name":"Tide · Élan"}]}'])
	assert(link.in_flight and frames.is_empty())
	await process_frame
	assert(link.initialized and not link.in_flight and frames.size() == 1)
	assert(frames[0].party[0].name == "Tide · Élan")
	link.arrived = true
	link.initialized = false
	for status in [0, 503, 200]:
		link.in_flight = true
		link.enqueue("inspect")
		link._receive_step([status, "{}"])
		await process_frame
		assert(not link.in_flight and not link.initialized and link.delay > 1.)
		assert(frames.size() == 1 and link.orders.is_empty())
	link.free()
	print("Section cache passed: reset, partial change, mutated view, malformed and stale tags")
	quit()
