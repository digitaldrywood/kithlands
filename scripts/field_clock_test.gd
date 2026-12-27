extends SceneTree
## Run with a private Aftershock drill server on FIELD_PORT and a fresh STUDIO_OUT.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _capture(label: String) -> void:
	if DisplayServer.get_name() == "headless":
		return
	await RenderingServer.frame_post_draw
	var path := out.path_join(label + ".png")
	assert(root.get_texture().get_image().save_png(path) == OK)


func _check_exposure(drill) -> void:
	var foe := {"id": "one", "cast": "Wildfire", "remaining": 2.3}
	drill._measure(foe, 800)
	assert(drill._last_ms == -1)
	drill._observe(foe, true, 1000)
	drill._observe(foe, true, 1100)
	drill._observe(foe, false, 1250)
	drill._observe(foe, false, 3300)
	foe.remaining = 1.8
	drill._observe(foe, true, 4300)
	drill._measure(foe, 4500)
	assert(drill._last_ms == 450)
	foe.remaining = 2.3
	drill._measure(foe, 4550)
	assert(drill._last_ms == -1)
	drill._observe(foe, true, 4600)
	drill._measure(foe, 4660)
	assert(drill._last_ms == 60)
	foe.id = "two"
	drill._measure(foe, 4670)
	assert(drill._last_ms == -1)
	drill._observe(foe, true, 4800)
	foe.cast = "Aftershock"
	drill._observe(foe, true, 4900)
	drill._measure(foe, 5000)
	assert(drill._last_ms == 100)
	var now := Time.get_ticks_msec()
	foe.cast = "Borrowed breath"
	drill._observe(foe, true, now - 150)
	drill.notification(Node.NOTIFICATION_APPLICATION_FOCUS_OUT)
	var shown: int = drill._shown_ms
	assert(drill._visible_since == -1 and shown >= 150)
	drill.notification(Node.NOTIFICATION_APPLICATION_PAUSED)
	drill.notification(Node.NOTIFICATION_APPLICATION_FOCUS_IN)
	drill._observe(foe, true, now + 5000)
	assert(drill._visible_since == -1)
	drill.notification(Node.NOTIFICATION_APPLICATION_RESUMED)
	drill._measure(foe, now + 6000)
	assert(drill._last_ms == -1)
	drill._observe(foe, true, now + 7000)
	drill._measure(foe, now + 7100)
	assert(drill._last_ms == shown + 100)
	foe.cast = "Wildfire"
	drill._observe(foe, true, now - 100)
	drill.get_window().focus_exited.emit()
	var focused_ms: int = drill._shown_ms
	assert(focused_ms >= 100 and drill._visible_since == -1)
	drill._observe(foe, true, now + 200)
	assert(drill._visible_since == -1)
	drill.get_window().focus_entered.emit()
	drill._observe(foe, true, now + 800)
	drill._measure(foe, now + 820)
	assert(drill._last_ms == focused_ms + 20)


func _run() -> void:
	if (
		not DirAccess.dir_exists_absolute(out)
		or not OS.get_environment("FIELD_PORT").is_valid_int()
	):
		quit(1)
		return
	create_timer(40.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	var link = game.link
	var hud = game.hud
	assert(game.state.drill_attempt == 1 and game.state.step_limit == 0.)
	assert(hud.BAR.countdown(.04) == "0.1")
	assert(hud.age == 0.)
	await link.snapshot
	# Defer the next poll. A new server snapshot must bound the local clock.
	link.delay = 10.
	var limit: float = game.state.step_limit
	var warning: float = hud.foe.remaining
	assert(limit > 0. and warning > limit)
	await create_timer(1.2).timeout
	assert(is_equal_approx(hud.age, limit))
	await _capture("stall")
	game.shelf._open()
	await create_timer(warning + .5).timeout
	assert(link.menu_open and hud.age == 0. and hud.foe.remaining == warning)
	await _capture("paused")
	game.shelf._close()
	await create_timer(.65).timeout
	assert(link.intent.has("resume_drill") and hud.age == 0.)
	await _capture("resume")
	link.delay = 0.
	await link.snapshot
	assert(is_equal_approx(hud.foe.remaining, warning))
	for hero in game.state.party:
		assert(not hero.get("impact_guarded", false))
	if "overlap" in OS.get_cmdline_user_args():
		for hero in game.state.party:
			assert(hero.status == "Guarded")
		assert(hud.skills.any(func(s): return s.id == "guard" and s.get("counter", false)))
	var cast: String = hud.foe.cast
	var elapsed := snappedf(float(hud.foe.duration) - warning, .1)
	game.order("guard")
	var reading: String = game.shelf.drill.last_input
	assert(reading.begins_with(cast + "\n"))
	assert(reading.contains("%.1f s in" % elapsed))
	assert(reading.ends_with(hud.BAR.countdown(warning - hud.age) + " s left"))
	await link.snapshot
	for hero in game.state.party:
		assert(hero.get("impact_guarded", false))
	assert(hud.foe.remaining < warning)
	assert(game.shelf.drill.last_input.contains("Guard in time"))
	print("PASS: limit ", limit, ", frozen ", warning, ", next ", hud.foe.remaining)
	await _capture("covered")
	game.shelf._open()
	await process_frame
	await _capture("result")
	_check_feedback(game.shelf.drill, hud, link)
	_check_exposure(game.shelf.drill)
	await process_frame
	unload_current_scene()
	await create_timer(.35).timeout
	quit()

func _check_feedback(drill, hud, link) -> void:
	var hit := {"kind": "interrupt", "actor": "0", "target": hud.foe.id}
	link.sent_action = "interrupt"
	drill.record_input("interrupt", hud)
	link.sent_action = ""
	link.action_reply.emit("interrupt", {"events": [hit]})
	assert(drill.timing.text.contains("Pending"))
	link.action_reply.emit("interrupt", {"events": [hit.merged({"target": "other"}, true), hit.merged({"actor": "1"}, true)]})
	assert(drill.last_input.contains("Unconfirmed"))
	drill.record_input("guard", hud)
	link.action_reply.emit("guard", {"events": null, "message": "Too late to counter."})
	assert(drill.last_input.contains("Too late"))
	for outcome in ["early", "late", "covered", "unavailable", "stopped", "changed", "ended"]:
		var action := "interrupt" if outcome == "stopped" else "guard"
		drill.record_input(action, hud)
		var reply := {"target": hud.foe.id, "cast": hud.foe.cast, "result": outcome}
		if outcome == "changed":
			reply.cast = "Another spell"
		elif outcome == "ended":
			reply.cast = ""
		link.action_reply.emit(action, {"drill_counter": reply, "message": "Party hit"})
		var expected := {
			"early": "Too early", "late": "Too late", "covered": "Guard in time",
			"unavailable": "Unavailable", "stopped": "Interrupted",
			"changed": "Cast changed", "ended": "Cast ended"
		}
		assert(drill.last_input.contains(expected[outcome]))
	drill.record_input("interrupt", hud)
	link.action_reply.emit("interrupt", {"events": [hit]})
	assert(drill.last_input.contains("Hit only"))
	link.orders.assign(["spark", "guard", "mend"])
	drill.record_input("interrupt", hud)
	assert(drill.last_input.contains("Queue full"))
	link.orders.clear()
	drill.record_input("guard", hud)
	drill._lost_reply()
	assert(drill.last_input.contains("Connection lost"))
	print("Practice reply checks passed")
