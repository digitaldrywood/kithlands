extends SceneTree

const QuestHosts := preload("res://quest_hosts.gd")
const Pick := preload("res://field_pick.gd")
const Sign := preload("res://field_sign.gd")
const Region := preload("res://region.gd")
const Finish := preload("res://field_finish.gd")
var studio := SubViewport.new()
var camera := Camera3D.new()
var portrait := preload("res://speaker_portrait.gd").new()
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	var proof := args[1] if args.size() > 1 else ""
	var valley: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0].path_join("field_world.json")))
	var wild: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0].path_join("field_wilderness.json")))
	studio.size = Vector2i(1280, 720)
	studio.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(studio)
	studio.add_child(camera)
	camera.current = true
	camera.fov = 37.
	studio.add_child(portrait)
	portrait.position = Vector2(16., 16.)
	portrait.size = Vector2(220., 188.)
	var light := DirectionalLight3D.new()
	studio.add_child(light)
	light.rotation_degrees = Vector3(-40., -35., 0.)
	var town := preload("res://region_residents.gd").new()
	studio.add_child(town)
	var roads := preload("res://wilderness.gd").new()
	studio.add_child(roads)
	roads.add_child(roads.residents)
	var hosts := {}
	for site in valley.sites:
		if site.kind == "npc":
			town.townsfolk(Region.PEOPLE[site.id], Vector3(site.x, 0., site.z), site.id)
			hosts[site.id] = site
	var before := roads.scatter.size()
	var grounds := 0
	for site in wild.sites:
		if site.kind == "search":
			roads._station(site)
			grounds += 1
	check(grounds > 0 and roads.scatter.size() == before, "Hunting grounds must leave scenery intact")
	roads.library.Cache = BoxMesh.new()
	roads.materials.Rock = StandardMaterial3D.new()
	roads.materials.Craft = StandardMaterial3D.new()
	roads.still_apparatus = true
	for site in wild.sites:
		if site.kind != "secret":
			continue
		site.resource = false
		roads._station(site)
		roads._refresh_harvest({})
		var cache: MeshInstance3D = roads.harvest[site.id]
		var glint: MeshInstance3D = roads._chest_lights[site.id]
		check(not cache.visible and not glint.visible, "Hidden cache revealed before clue")
		roads._refresh_harvest({"available": [site.id]})
		check(cache.visible and glint.visible, "Clue must reveal a sparkling cache")
		roads._refresh_harvest({})
		check(cache.visible and not glint.visible and roads._lids[site.id].rotation.x < -1., "Claimed cache must open without motion")
		roads._inspection_until[site.id] = 0
		roads._refresh_harvest({})
		check(not cache.visible, "Claimed cache must disappear after inspection")
	check(roads._chest_lights.size() == wild.secrets.size(), "Every secret needs a cache")
	var sample: MeshInstance3D = roads.harvest[wild.secrets.keys()[0]]
	await _check_contents(roads, sample)
	for district in wild.regions:
		for site in wild.sites:
			if site.id in [district.hunt.host, district.steps[0].site]:
				site.resource = false
				roads._station(site)
				hosts[site.id] = site
	var delta: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0].path_join("field_sunwash.json")))
	for site in delta.sites:
		if site.id == "sun_home":
			site.resource = false
			roads._station(site)
			hosts[site.id] = site
	check(hosts.size() == 13, "Expected four Vale, four hunt, four story and one Sunwash host")
	var markets := ["brine_trade", "rowan_trade", "clinker_trade", "rime_trade", "sun_trade"]
	for site in wild.sites + delta.sites:
		if site.kind != "merchant":
			continue
		roads._station(site)
		hosts[site.id] = site
	check(roads.residents.locals.is_empty(), "Unvisited speakers should wait for the player")
	for site in hosts.values():
		if site.kind != "npc":
			roads.residents._approach_hosts(Vector3(site.x, 0., site.z))
	check(town.locals.size() + roads.residents.locals.size() == hosts.size(), "Missing resident")
	for people in [town, roads.residents]:
		for person in people.locals:
			check(person.has("talk_site"), "Missing body binding")
			if person.has("talk_site"):
				var site: Dictionary = hosts[person.talk_site]
				if site.kind == "merchant":
					check(person.role == "Trader" and person.origin == site.race, site.id + " wrong merchant model")
					markets.erase(site.id)
				await _inspect(people, person, site, proof)
	check(markets.is_empty(), "Missing merchant bindings " + str(markets))
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0].path_join("field_origins.json")))
	check(origins.stories.size() == 9, "Expected nine workshops")
	for story in origins.stories:
		var shop := preload("res://region_residents.gd").new()
		studio.add_child(shop)
		var counter: Dictionary = story.workshop.layout.counter
		var vendor := {"kind": "merchant", "workshop": true, "model": "Trader", "id": "shop_" + story.id, "name": story.workshop.merchant, "x": counter.x, "z": counter.z}
		shop.populate(story.id, [vendor], [])
		await _inspect(shop, shop.locals[0], vendor, proof)
		shop.free()
	roads.free()
	town.free()
	portrait.free()
	if not failed:
		print("Thirteen quest hosts and fourteen merchants checked for body picks, cues, speech, portrait and visibility")
	quit(int(failed))


func _check_contents(roads: Node3D, sample: MeshInstance3D) -> void:
	var before := sample.get_child_count()
	var still: Tween = roads.reveal_contents(sample, false)
	var supplies: MeshInstance3D = sample.get_child(-1)
	check(supplies.get_child_count() == 0, "Reduced motion cache should not pulse")
	roads.still_apparatus = false
	var reveal: Tween = roads.reveal_contents(sample, true)
	var coins: MeshInstance3D = sample.get_child(-1)
	check(coins.mesh != supplies.mesh, "Secret cache should not show gold")
	for item: MeshInstance3D in [coins, supplies]:
		var bounds := item.mesh.get_aabb()
		check(bounds.position.y > .14 and bounds.end.y <= .50, "Parcel crosses floor or lid")
		check(bounds.size.x < 1. and bounds.size.z < .63, "Parcel crosses side boards")
	var spill: OmniLight3D = coins.get_child(0)
	check(spill.light_energy == 0. and not spill.shadow_enabled, "Chest lit before latch")
	reveal.custom_step(.68)
	check(spill.light_energy > 1., "Chest opening did not light nearby actors")
	reveal.custom_step(1.)
	still.custom_step(1.7)
	await process_frame
	check(sample.get_child_count() == before, "Opening effects persisted")


func _speech(person: Dictionary, label: String) -> float:
	var mouth := portrait.eyes.get_blend_shape_value(5)
	check(is_equal_approx(mouth, person.eyes.get_blend_shape_value(5)), label + " world and portrait speech differ")
	check(is_equal_approx(mouth, float(person.get("speech", 0.))), label + " stale speech weight")
	return mouth


func _capture_speech(proof: String, name: String) -> void:
	portrait.set_process(false)
	await RenderingServer.frame_post_draw
	var result := portrait.stage.get_texture().get_image().save_png(proof.path_join(name + ".png"))
	check(result == OK, name + " portrait capture failed")
	portrait.set_process(true)


func _check_cadence(person: Dictionary, site_id: String, proof: String) -> void:
	var line := "Go, Kit."
	portrait.say(line)
	check(not portrait.is_processing() and is_zero_approx(_speech(person, site_id)), site_id + " reduced motion started speech")
	var words := portrait._syllables("Go Kit.")
	var paused := portrait._syllables(line)
	if words.size() != 2 or paused.size() != 2:
		check(false, site_id + " expected two spoken beats")
		return
	check(paused[0].z > paused[1].z, site_id + " identical vowel openings")
	var rest := paused[0].x + paused[0].y
	var resume := paused[1].x - paused[1].y
	check(is_equal_approx(paused[0].x, words[0].x) and paused[1].x > words[1].x + .08 and resume > rest, site_id + " comma did not leave a pause")
	portrait.present(person, false)
	portrait.phase = 0.
	portrait.say(line)
	var times := [paused[0].x, (rest + resume) * .5, paused[1].x, paused[1].x + paused[1].y + .1]
	for i in times.size():
		portrait._process(times[i] - portrait.elapsed)
		var amount := _speech(person, site_id)
		if i == 0 or i == 2:
			check(is_equal_approx(amount, paused[i >> 1].z), site_id + " incorrect spoken beat %d" % i)
		else:
			check(is_zero_approx(amount), site_id + " missing silence %d" % i)
		if proof and site_id == "shop_alden":
			await _capture_speech(proof, site_id + "-cadence-%d" % i)
		portrait.say(line)
	portrait._process(paused[0].x)
	check(is_zero_approx(_speech(person, site_id)), site_id + " refresh replayed finished line")
	var longer := "Go now and ring the bell."
	portrait.say(longer)
	portrait._process(words[0].x)
	check(_speech(person, site_id) > .1, site_id + " new line did not start")
	portrait.say("Ah!")
	portrait._process(portrait._syllables(longer).back().x - words[0].x)
	check(is_zero_approx(_speech(person, site_id)), site_id + " interrupted speech persisted")


func _answer(people: Node3D, person: Dictionary, site_id: String, proof: String) -> void:
	var rig: Node3D = person.rig
	var head: Node3D = person.body.get_node("Cowl")
	var visitor := rig.position + rig.basis.z * 2.
	person.speaking = true
	person.attention = 1.
	person.listener = visitor + Vector3.UP * head.global_position.y
	var face: MeshInstance3D = person.eyes
	if face.find_blend_shape_by_name("Relief") != 4 or portrait.eyes.find_blend_shape_by_name("Relief") != 4:
		check(false, site_id + " missing reply expression")
		return
	if face.find_blend_shape_by_name("Speak") != 5 or portrait.eyes.find_blend_shape_by_name("Speak") != 5:
		check(false, site_id + " missing Speak expression")
		return
	portrait.acknowledge()
	check(is_zero_approx(_speech(person, site_id)), site_id + " still speaker moved")
	check(is_zero_approx(portrait.eyes.get_blend_shape_value(4)), site_id + " still portrait reacted")
	check(not person.has("reply_time"), site_id + " moved with reduced motion")
	await _check_cadence(person, site_id, proof)
	portrait.present(person, false)
	portrait._process(.05)
	check(is_zero_approx(_speech(person, site_id)), site_id + " spoke before greeting")
	portrait._process(.17)
	check(_speech(person, site_id) > .05, site_id + " silent greeting")
	if proof:
		await _capture_speech(proof, site_id + "-speaking")
	portrait._process(2.28)
	check(is_zero_approx(_speech(person, site_id)), site_id + " greeting stuck")
	if proof:
		await _capture_speech(proof, site_id + "-settled")
	portrait.present(person, false)
	for hz: int in [30, 60, 120]:
		var dt := 1. / hz
		for i in hz:
			portrait._process(dt)
			people._receive(person, visitor, i * dt, dt)
		var level := head.rotation.x
		portrait.acknowledge()
		var speech_peak := 0.
		var peak := 0.
		var speed := 0.
		for i in hz:
			var previous := head.rotation.x
			var prior := face.get_blend_shape_value(4)
			portrait._process(dt)
			people._receive(person, visitor, i * dt, dt)
			var weight := _speech(person, site_id)
			speech_peak = maxf(speech_peak, weight)
			if portrait.last_pose - portrait.answered >= .82:
				check(is_zero_approx(weight), site_id + " reply speech stuck")
			peak = maxf(peak, head.rotation.x - level)
			speed = maxf(speed, absf(head.rotation.x - previous) / dt)
			var lift := face.get_blend_shape_value(4)
			check(absf(lift - prior) < 6.9 * dt, site_id + " abrupt expression")
			if i == int(.35 * hz):
				check(lift > .95 and portrait.eyes.get_blend_shape_value(4) > .88, site_id + " missing relief")
			if i == int(.25 * hz):
				check(portrait.head.rotation.x > .105 and head.rotation.x > level + .10, site_id + " portrait and speaker out of step")
		check(is_zero_approx(face.get_blend_shape_value(4)) and is_zero_approx(portrait.eyes.get_blend_shape_value(4)), site_id + " expression stuck")
		check(speech_peak > .05, site_id + " silent reply at %d Hz" % hz)
		check(peak > .11 and peak < .24 and speed < 2., site_id + " nod peak %f speed %f" % [peak, speed])
		check(absf(head.rotation.x - level) < .025 and not person.has("reply_time"), site_id + " nod stuck")
	portrait.present(person, false)
	portrait._process(.22)
	check(_speech(person, site_id) > .05, site_id + " silent before dismissal")
	portrait.clear()
	check(is_zero_approx(face.get_blend_shape_value(5)) and is_zero_approx(float(person.get("speech", 0.))), site_id + " still speaking after dismissal")
	person.erase("speaking")
	person.erase("listener")
	portrait.present(person, true)


func _check_wardrobe(body: Node3D, site_id: String) -> void:
	var figure := portrait.head.get_parent()
	var originals := body.find_children("*", "MeshInstance3D", true, false)
	var copies := figure.find_children("*", "MeshInstance3D", true, false)
	check(originals.size() == copies.size(), site_id + " missing portrait pieces")
	for index in mini(originals.size(), copies.size()):
		var source: MeshInstance3D = originals[index]
		var copy: MeshInstance3D = copies[index]
		var label := site_id + " " + str(body.get_path_to(source))
		if source is Finish.OpenGLMorph:
			check(copy is Finish.OpenGLMorph and source.part == source.get_parent() and copy.part == copy.get_parent(), label + " detached expression")
			continue
		check(source.mesh == copy.mesh and source.visible == copy.visible, label + " changed in dialogue")
		if not source.mesh or source.mesh != copy.mesh:
			continue
		for surface in source.mesh.get_surface_count():
			check(source.get_active_material(surface) == copy.get_active_material(surface), label + " changed material in dialogue")


func _inspect(people: Node3D, person: Dictionary, site: Dictionary, proof: String) -> void:
	var rig: Node3D = person.rig
	var feet := rig.global_position
	check(Vector2(feet.x, feet.z).distance_to(Vector2(site.x, site.z)) < 1.9, site.id + " outside interaction range")
	people.follow(feet + Vector3.BACK * 2.)
	portrait.present(person, true)
	await _answer(people, person, site.id, proof)
	check(portrait.visible and portrait.head.mesh == person.body.get_node("Cowl").mesh, site.id + " portrait")
	_check_wardrobe(person.body, site.id)
	var tag := Sign.new()
	studio.add_child(tag)
	tag.prepare(site)
	tag.show()
	QuestHosts.align(tag, site.id, people.locals, camera)
	check(is_equal_approx(tag.global_position.z, feet.z), site.id + " anchor")
	var head: MeshInstance3D = person.body.get_node("Cowl")
	check(tag.global_position.y > (head.global_transform * head.get_aabb()).end.y, site.id + " marker intersects head")
	for piece in head.get_children():
		if piece is MeshInstance3D and piece.visible:
			check(tag.global_position.y > (piece.global_transform * piece.get_aabb()).end.y, site.id + " marker intersects headwear")
	var focus := feet + Vector3.UP * 1.26
	for angle: float in [-1.6, 3.14, 0.]:
		camera.position = focus + Vector3(0., 2.6, 5.8).rotated(Vector3.UP, angle)
		camera.look_at(focus)
		for touch in [false, true]:
			for height: float in [.12, .9, 1.67]:
				var click := camera.unproject_position(feet + rig.global_basis.y * height)
				check(Pick.host(camera, people.locals, click, touch) == site.id, site.id + " missed")
	if site.kind == "merchant":
		var anchor := camera.unproject_position(tag.global_position)
		var obstruction := Rect2(anchor - Vector2(0., 6.), Vector2(68., 52.))
		tag.present(camera, site, "", false, [obstruction], Rect2(), {}, true)
		check(tag.text.contains("Shop") and tag.text.contains("Mailbox"), site.id + " missing services")
		check(not Sign.caption_bounds(camera, tag).intersects(obstruction), site.id + " covered visitor")
		rig.hide()
		QuestHosts.align(tag, site.id, people.locals, camera)
		check(not tag.visible and Pick.host(camera, people.locals, camera.unproject_position(focus), true).is_empty(), site.id + " hidden merchant")
		tag.free()
		portrait.clear()
		return
	for status in ["offer", "active", "ready"]:
		var cue := QuestHosts.cue(site, {site.id: status})
		tag.present(camera, site, "", false, [], Rect2(), cue)
		var sign: String = {"offer": "!", "ready": "?", "active": "In progress"}[status]
		check(tag.visible and tag.quest_mark.visible and (tag.quest_mark.text + tag.text).contains(sign), site.id + " " + status)
		if proof and (status == "offer" or site.id == "warden"):
			await RenderingServer.frame_post_draw
			studio.get_texture().get_image().save_png(proof.path_join(site.id + "-" + status + ".png"))
		for touch in [false, true]:
			var tip := camera.unproject_position(tag.global_position)
			var tracker := Rect2(Vector2.ZERO, tip - Vector2(0., 26.))
			tag.present(camera, site, "", touch, [tracker], Rect2(), cue)
			check(tag.quest_mark.visible and tag.text.is_empty(), site.id + " caption behind tracker")
			check(tag.click_point().is_equal_approx(tag.quest_mark.global_position), site.id + " hidden click")
	for zoom: float in [5., 12., 20.7]:
		for pitch: float in [.24, .94]:
			camera.position = focus + Vector3(0., sin(pitch), cos(pitch)) * zoom
			camera.look_at(focus)
			QuestHosts.align(tag, site.id, people.locals, camera)
			for touch in [false, true]:
				tag.present(camera, site, "", touch, [], Rect2(), QuestHosts.cue(site, {site.id: "offer"}))
				check(tag.quest_mark.visible, site.id + " missing projected marker")
				var bottom := camera.unproject_position(tag.click_point()).y + (24. if touch else 21.)
				for part in [head] + head.get_children():
					if part is MeshInstance3D and part.visible:
						var bounds: AABB = part.global_transform * part.get_aabb()
						for i in 8:
							if camera.unproject_position(bounds.get_endpoint(i)).y < bottom + 3.:
								check(false, "%s marker covers head at %.1f m pitch %.2f touch %s" % [site.id, zoom, pitch, touch])
								break
	check(QuestHosts.cue(site, null).is_empty() and QuestHosts.cue(site, {}).is_empty(), "Absent state")
	tag.present(camera, site, "", true)
	check(not tag.quest_mark.visible and tag.text.is_empty() and tag.badge.visible and tag.badge.texture == Sign.PERSON, "No quest remaining")
	person.body.hide()
	QuestHosts.align(tag, site.id, people.locals, camera)
	check(not tag.visible and Pick.host(camera, people.locals, camera.unproject_position(focus), true).is_empty(), "Covered host")
	person.body.show()
	tag.show()
	rig.hide()
	QuestHosts.align(tag, site.id, people.locals, camera)
	check(not tag.visible and Pick.host(camera, people.locals, camera.unproject_position(focus), false).is_empty(), "Hidden host")
	portrait.clear()
	tag.free()
