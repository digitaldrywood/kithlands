extends SceneTree

const QuayWork := preload("res://quay_work.gd")
const Outposts := preload("res://homeland_outposts.gd")
var failed := false


func check(ok: bool, reason: String) -> void:
	if not ok:
		push_error(reason)
		failed = true


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	var path := args[0] if args.size() else ProjectSettings.globalize_path("res://").path_join("../shared/field_detours.json")
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	var sites: Array = data.alden.bakery.sites
	var posts := Outposts.new()
	var camera := Camera3D.new()
	root.add_child(camera)
	var target := camera.get_viewport().get_visible_rect().get_center()
	var stage := Node3D.new()
	root.add_child(stage)
	check(sites.size() == 4, "Expected two wheat stands, a mill and an oven")
	for i in sites.size():
		var site: Dictionary = sites[i].merged({"id": "detour_alden_work_%d" % i, "index": i})
		var bench := QuayWork.new()
		stage.add_child(bench)
		bench.position = Vector3(site.x, 0., site.z)
		bench.build(site)
		posts.worksites[site.id] = bench
		check(bench.stand.mesh != null, site.name + " has no geometry")
		var bounds := bench.stand.get_aabb()
		check(bounds.position.y <= 0. and bounds.end.y < 2.26, site.name + " misses ground or overlaps objective")
	for id in posts.worksites:
		var bench: QuayWork = posts.worksites[id]
		var focus := bench.stand.to_global(bench.stand.get_aabb().get_center())
		for angle in [-.9, 0., .84, PI]:
			camera.position = focus + Vector3(0., 4., 7.).rotated(Vector3.UP, angle)
			camera.look_at(focus)
			for touch in [false, true]:
				check(posts.pick(camera, target, posts.worksites.keys(), touch) == id, id + " missed")
				check(posts.pick(camera, target, ["other"], touch) == "", id + " unavailable")
				bench.hide()
				check(posts.pick(camera, target, [id], touch) == "", id + " hidden")
				bench.show()
	var west: QuayWork = posts.worksites.detour_alden_work_0
	var east: QuayWork = posts.worksites.detour_alden_work_1
	var rows := west.wheat_rows.multimesh
	var capacity := int(data.alden.bakery.capacity)
	for cut in range(capacity + 1):
		posts.refresh({"capacity": capacity, "harvest": {"detour_alden_work_0": cut, "detour_alden_work_1": 0}})
		check(rows.visible_instance_count == capacity - cut, "Harvest should remove one row at a time")
		check(east.wheat_rows.multimesh.visible_instance_count == capacity, "West harvest changed east bed")
	posts.refresh({"capacity": capacity, "harvest": {"detour_alden_work_0": 0}})
	check(west.wheat_rows.multimesh == rows and rows.visible_instance_count == capacity, "Restore a full plot without rebuilding")
	var mill: QuayWork = posts.worksites.detour_alden_work_2
	var oven: QuayWork = posts.worksites.detour_alden_work_3
	posts.refresh({}, false, "detour_alden_work_2")
	mill._process(.1)
	check(mill.plume.emitting and mill.moving.rotation.y > 0. and not oven.hearth.visible, "Grinding should animate only the mill")
	posts.refresh({}, false, "detour_alden_work_3")
	mill._process(.5)
	check(not mill.plume.emitting and not mill.is_processing(), "Idle mill must coast to rest")
	check(oven.hearth.visible and oven.moving.visible and oven.plume.emitting, "Oven did not ignite")
	posts.refresh({}, true, "detour_alden_work_3")
	check(oven.hearth.visible and not oven.is_processing() and not oven.plume.emitting, "Reduced motion oven must stay still")
	posts.refresh({}, true, "detour_alden_work_2")
	check(not mill.is_processing() and not mill.plume.emitting and not oven.hearth.visible, "Interrupted or reduced motion work left effects active")
	stage.free()
	check(posts.pick(camera, target, posts.worksites.keys(), false) == "", "Stale target after leaving Alden")
	if not failed:
		print("Quay stations checked from four angles with mouse and touch, disabled, hidden and unloaded")
	quit(int(failed))
