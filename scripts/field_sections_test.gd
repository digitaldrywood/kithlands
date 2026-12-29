extends SceneTree
## Tests the in-memory client cache without a network or a save file.


func _patrol() -> void:
	var link := preload("res://field_link.gd").new()
	var tags := []
	var first := {"section_tags": tags}
	for key in link.SECTIONS:
		tags.append("a".repeat(32))
		first[key] = []
	first.enemies = [{"id":"watch", "x":1., "z":2., "hp":45}, {"id":"wolf", "x":3., "z":4., "hp":34}]
	assert(link._complete(first))
	first.enemies[0].hp = 0.
	var delta := {"section_tags": tags, "enemy_positions":[-2.4, 6., 4., 0.]}
	assert(link._complete(delta) and not delta.has("enemy_positions"))
	assert(delta.enemies[0].id == "watch" and delta.enemies[0].x == -2.4 and delta.enemies[0].hp == 45)
	assert(delta.enemies[1].id == "wolf" and delta.enemies[1].z == 0. and first.enemies[1].z == 4.)
	var stale := tags.duplicate()
	stale[-1] = "b".repeat(32)
	assert(not link._complete({"section_tags":stale, "enemy_positions":[1., 2., 3., 4.]}))
	assert(not link._complete({"section_tags":tags}))
	assert(not link._complete({"section_tags":tags, "enemy_positions":[1., 2.]}))
	assert(not link._complete({"section_tags":tags, "enemy_positions":[1., 2., null, 4.]}))
	assert(not link._complete({"section_tags":tags, "enemies":[], "enemy_positions":[]}))
	assert(not link._complete({"enemy_positions":[]}))
	assert(not link._complete({"section_tags":tags, "enemies":[null]}))
	assert(not link._complete({"section_tags":tags, "combat":true, "enemy_positions":[1., 2., 3., 4.]}))
	var fight := {"section_tags": tags.slice(0, 7), "combat":true, "enemies":[{"id":"wolf", "hp":11}]}
	assert(link._complete(fight) and not link._tables.has("enemies"))
	assert(not link._complete({"section_tags":tags, "enemy_positions":[1., 2., 3., 4.]}))
	link.retry()
	assert(not link._complete({"section_tags":tags, "enemy_positions":[1., 2., 3., 4.]}))
	var fresh := first.duplicate(true)
	fresh.section_tags = stale
	fresh.enemies.reverse()
	assert(link._complete(fresh))
	var moved := {"section_tags":stale, "enemy_positions":[2., 3., 4., 5.]}
	assert(link._complete(moved) and moved.enemies[0].id == "wolf" and moved.enemies[0].x == 2.)
	assert(link._complete({"party":[{}]}) and link._section_version == "3")
	link.free()


func _combat() -> void:
	var link := preload("res://field_link.gd").new()
	var tags := []
	var full := {"section_tags": tags, "combat": true, "enemy_slots": [1.]}
	for key in link.SECTIONS:
		tags.append("a".repeat(32))
		full[key] = []
	var wolf := {"id":"wolf", "x":3., "z":4., "hp":34., "status":"Attack", "cast":"howl", "respawn":0.}
	full.enemies = [{"id":"watch", "x":1., "z":2., "hp":45.}, wolf]
	for slots in [[-1.], [1., 1.], [2.], [.2], [1., 0.], null]:
		var bad := full.duplicate(true)
		bad.enemy_slots = slots
		assert(not link._complete(bad))
	assert(link._complete(full.duplicate(true)))
	var dead := {"id":"wolf", "x":5., "z":6., "hp":0., "status":"Defeated", "loot_id":"drop", "respawn":20.}
	var delta := {"combat":true, "section_tags":tags, "enemy_positions":[1., 2., 5., 6.], "enemy_updates":[dead]}
	for rows in [[], [wolf], [dead, dead], [null], [{"id":"wolf", "x":5., "z":6.}]]:
		var bad := delta.duplicate(true)
		bad.enemy_updates = rows
		assert(not link._complete(bad))
	var renamed := delta.duplicate(true)
	renamed.enemy_updates[0].id = "watch"
	assert(not link._complete(renamed))
	var missing := delta.duplicate(true)
	missing.erase("enemy_updates")
	assert(not link._complete(missing))
	missing.erase("combat")
	assert(not link._complete(missing))
	var down := delta.duplicate(true)
	assert(link._complete(down) and not down.has("enemy_updates"))
	assert(down.enemies[0].is_read_only() and down.enemies[1] == dead and not down.enemies[1].has("cast"))
	var empty := delta.duplicate(true)
	empty.enemy_updates[0].erase("loot_id")
	empty.enemy_updates[0].respawn = 2.
	assert(link._complete(empty) and not empty.enemies[1].has("loot_id") and down.enemies[1].loot_id == "drop")
	link.retry()
	assert(not link._complete(delta.duplicate(true)))
	var fresh := full.duplicate(true)
	fresh.section_tags[-1] = "f".repeat(32)
	fresh.enemy_slots = []
	fresh.enemies[1].status = "Patrol"
	assert(link._complete(fresh) and fresh.enemies[1].hp == 34.)
	assert(not link._complete(delta.duplicate(true)))
	link.free()


func _initialize() -> void:
	_combat()
	_patrol()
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
