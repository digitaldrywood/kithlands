extends SceneTree

const CAREERS := preload("field_career_data.gd")
## Sample the actual rigid-part vertices and sole pads as nine founders
## fall and rise on a bank. Optional STUDIO_OUT captures one rendered grade.
## STUDIO_OUTFITS=1 checks every frame of every legal starter combination.
## STUDIO_OUTFITS=equipped runs the same route with the upgraded motion-test gear.
const ACTOR := preload("res://field_actor.gd")
var out := OS.get_environment("STUDIO_OUT")
var takes := OS.get_environment("STUDIO_TAKE").split(",", false)
var equipped := OS.get_environment("STUDIO_OUTFITS") == "equipped"
var all_outfits := equipped or OS.get_environment("STUDIO_OUTFITS") == "1"
var stage := SubViewport.new()
var camera := Camera3D.new()
var floor_mesh := MeshInstance3D.new()
var failed := false
var minimum := INF
var maximum := -INF
var resting := .0
var fitted_peak := .0
var fitted_rest := .0
var peak_pose := ""
var rest_pose := ""
var draped := INF
var cloth_drop := Expression.new()
var hem_drop := Expression.new()
var edge_grade: RefCounted
var edge_samples := 0


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if hem_drop.parse(preload("res://field_hems.gd").HEM_DROP, ["gap", "gather"]) != OK:
		_fail(hem_drop.get_error_text())
		quit(1)
		return
	if cloth_drop.parse(preload("res://field_drape.gd").CLOTH_DROP, ["gap", "edge", "sag"]) != OK:
		_fail(cloth_drop.get_error_text())
		quit(1)
		return
	for sample in [[-.0182, .5, .002], [.015, 1., .015], [.224, .5, .124], [.224, 1., .024]]:
		var drop: float = cloth_drop.execute([sample[0], .024, sample[1]])
		if not is_equal_approx(sample[0] - drop, sample[2]):
			_fail("Cloak missed the bank or lost its folds")
	stage.size = Vector2i(496, 400)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	root.add_child(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(floor_mesh)
	if out:
		DirAccess.make_dir_recursive_absolute(out)
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
		floor_mesh.mesh = PlaneMesh.new()
		floor_mesh.mesh.size = Vector2(6, 6)
		var mat := StandardMaterial3D.new()
		mat.albedo_color = Color("677062")
		floor_mesh.material_override = mat
	var roster := CAREERS.roster()
	var outfits := []
	var classes := CAREERS.classes(roster)
	for row in roster:
		for path in (row.paths if all_outfits else [row.trait]):
			var kit: Dictionary = classes[path].duplicate()
			kit.id = row.id
			kit.path = path
			outfits.append(kit)
	if outfits.is_empty() or (all_outfits and outfits.size() != 38):
		_fail("incomplete starter wardrobe")
	if "--edges" in OS.get_cmdline_user_args():
		edge_grade = preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.))
		for row in outfits:
			for offset in [-.75, 0., .75]:
				for yaw in [0., PI]:
					for edge in [8., 17.]:
						_edge(row, edge + offset, yaw)
		if edge_samples != outfits.size() * 108:
			_fail("missing ramp edge poses")
		print("Ramp samples %d minimum %.5f m resting error %.5f m" % [edge_samples, minimum, resting])
		quit(int(failed))
		return
	if "--kest-hem" in OS.get_cmdline_user_args():
		for row in outfits:
			if row.id == "kest" and row.path == "chain":
				equipped = true
				await _route(row, Vector2(-.16, .19))
		if not is_finite(minimum):
			_fail("Missing Kest fall")
		quit(int(failed))
		return
	print("Testing %d outfits" % outfits.size())
	var deck_only := "--deck" in OS.get_cmdline_user_args()
	if not out and (deck_only or not all_outfits):
		for row in outfits:
			if row.id in ["fenn", "rook"]:
				await _route(row, Vector2.ZERO, .119)
	if deck_only:
		if not is_finite(minimum):
			_fail("no deck contacts sampled")
		print("Deck contact %.4f..%.4f m. Resting error %.4f m." % [minimum, maximum, resting])
		quit(int(failed))
		return
	for slope in [Vector2(.17, -.05), Vector2(-.16, .19), Vector2.ZERO]:
		for row in outfits:
			if out and not takes.is_empty() and row.id + "-" + row.path not in takes:
				continue
			await _route(row, slope)
		if out:
			break
	if not is_finite(minimum):
		_fail("No outfit contacts sampled")
	print("Sampled contact %.4f..%.4f m. Resting error %.4f m." % [minimum, maximum, resting])
	if equipped:
		print("Lowest unmodified cloak vertex %.4f m" % draped)
		if not is_finite(draped) or draped < -.031:
			_fail("Fitted cloak lost its support range")
	if not equipped:
		print("Walking starter contact %.4f m (%s). Resting error %.4f m (%s)." % [fitted_peak, peak_pose, fitted_rest, rest_pose])
	if fitted_peak > .011 or fitted_rest > .004:
		_fail("toe, cuff or stowed gear missed the bank")
	quit(int(failed))


func _route(row: Dictionary, slope: Vector2, deck := 0.) -> void:
	var id: String = row.id
	var label := id + "-" + str(row.path) if all_outfits else id
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := ACTOR.new()
	stage.add_child(hero)
	hero.spawn(sample, false)
	hero.set_process(false)
	hero.rotation = Vector3.ZERO
	hero.bones._time = .0
	hero.bones.footing = func(at: Vector3) -> float: return slope.dot(Vector2(at.x, at.z))
	if deck > 0.:
		var boards := PlaneMesh.new()
		boards.size = Vector2(6., 6.)
		hero.ground = preload("res://field_footing.gd").new()
		hero.ground.place(boards, Transform3D(Basis.IDENTITY, Vector3.UP * deck), false)
		hero.bones.footing = hero.shoe
	row.hero_id = id
	row.starter_armor = row.get("starter_armor", row.armor_type)
	var kit := CAREERS.fitted(row) if equipped else []
	hero.attire.refresh(kit, row.role, row.title, row)
	var plane := Basis.IDENTITY
	plane.x.y = slope.x
	plane.z.y = slope.y
	hero.shadow.basis = plane
	var vertices := {}
	if out:
		floor_mesh.basis = plane
		camera.size = 2.7 * hero.rig.scale.y
		var center := Vector3(.53, .92, 0.) * hero.rig.scale.y
		camera.position = center + Vector3(1., 1., 5.)
		camera.look_at(center)
	# A bow tip can cross the bank between stills. Probe every tick
	# of the fitted contact paths, including the rise.
	var fitted := not equipped and id != "fenn"
	var links: Array = hero.bones.find_children("*", "BoneAttachment3D", true, false)
	for frame in 142:
		if frame in [0, 30, 92]:
			sample.hp = 0 if frame == 30 else 9
			hero.update(sample, false, 0., null)
			hero.badge.hide()
		hero._process(1. / 60.)
		var still := frame in [29, 40, 46, 51, 56, 60, 65, 84, 99, 106, 117, 138]
		if out and frame in [37, 120, 124]:
			still = true
		if not still and (frame < 29 or (not all_outfits and deck == 0. and id not in ["rook", "kest"])):
			continue
		for link in links:
			link.on_skeleton_update()
		hero.bones._apply()
		if out and still:
			await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			stage.get_texture().get_image().save_png(out.path_join("%s-%03d.png" % [label, frame]))
		var gap := _gap(hero, vertices, slope) - deck
		if equipped and id == "kest" and row.path == "chain" and slope == Vector2(-.16, .19):
			_check_leather(hero, frame, vertices, slope)
		if frame in [84, 138] and id != "fenn":
			_check_hem(hero, label, vertices, slope, deck, frame == 84)
		if equipped and gap < -.011:
			_fail("%s fitted gear crossed the bank on %s frame %d gap %.4f" % [label, slope, frame, gap])
		if deck > 0. and gap < -.011:
			_fail("%s crossed the deck at frame %d gap %.4f" % [label, frame, gap])
		if all_outfits:
			# Fenn hovers until the tail lands. Other starters must keep
			# a contact point close to the bank for the whole transition.
			if gap < -.031 or (id != "fenn" and gap > .031):
				_fail("%s grade %s frame %d gap %.4f" % [label, slope, frame, gap])
		if fitted:
			if absf(gap) > fitted_peak:
				fitted_peak = absf(gap)
				peak_pose = "%s frame %d slope %s deck %.3f" % [label, frame, slope, deck]
			if frame == 84 and absf(gap) > fitted_rest:
				fitted_rest = absf(gap)
				rest_pose = "%s slope %s deck %.3f" % [label, slope, deck]
		if still:
			print("%s %d %.4f" % [label, frame, gap])
		# A swimming hero hovers on the way in and out. Only require
		# sustained ground contact when the tail has landed.
		if id == "fenn" and frame not in [65, 84]:
			if not is_finite(gap) or gap < -.035 or gap > .26:
				_fail("Fenn at frame %d crossed the bank %.4f" % [frame, gap])
		else:
			minimum = minf(minimum, gap)
			maximum = maxf(maximum, gap)
			if frame == 84:
				resting = maxf(resting, absf(gap))
			var rest_limit := .006 if equipped else .035
			if not is_finite(gap) or absf(gap) > (rest_limit if frame == 84 else .05):
				_fail("%s grade %s frame %d gap %.4f" % [label, slope, frame, gap])
		if not hero.position.is_zero_approx() or not hero.rig.transform.is_finite():
			_fail(id + " displaced player")
		if frame == 84 and (hero.bones.fallen < .99 or hero.attire.relics.hand.visible):
			_fail(id + " did not settle")
		if frame == 84:
			var arm: Transform3D = hero.rig.transform * hero.bones.get_bone_global_pose(hero.bones._ids.GloveL)
			var wrist: Transform3D = hero.rig.transform * hero.bones.get_bone_global_pose(hero.bones._ids.WristL)
			var palm := wrist * Vector3(.05, -.32, .15)
			var floor_up := Vector3(-slope.x, 1., -slope.y).normalized()
			if floor_up.dot(palm - arm.origin) > -.1 or floor_up.dot(palm) < .04:
				_fail(label + " free arm did not settle across the chest")
			if hero._drape._cape.get_shader_parameter("settled") != 1.:
				_fail(label + " cloak did not land")
			if deck > 0.:
				var bank: Vector4 = hero._drape._cape.get_shader_parameter("bank_plane")
				if absf(bank.w + deck) > .001:
					_fail(label + " cloak passed through the deck")
		if id == "fenn" and frame == 84:
			# A single fluke touching the ground can mask a floating body.
			var joint: Transform3D = hero.rig.transform * hero.bones.get_bone_global_pose(hero.bones._ids.WristR)
			var palm := joint * Vector3(.2012, .061, -.0329)
			var wrist_gap := palm.y - slope.dot(Vector2(palm.x, palm.z)) - deck
			if wrist_gap > .13:
				_fail("%s balanced on a fin, wrist clearance %.4f" % [label, wrist_gap])
		if id == "fenn" and frame in [56, 65, 84, 99]:
			var tail: Vector3 = hero.bones.get_bone_global_pose(hero.bones._ids.Tail).origin
			var neck: Vector3 = hero.bones.get_bone_global_pose(hero.bones._ids.Cowl).origin
			var mid: Vector3 = hero.rig.transform * ((tail + neck) * .5)
			var patch := hero.shadow.position
			if Vector2(mid.x - patch.x, mid.z - patch.z).length() > .11:
				_fail("Fenn curled away from the contact patch")
			if absf(patch.y - .038 - deck - slope.dot(Vector2(patch.x, patch.z))) > .001:
				_fail("Fenn shadow left the bank")
		if frame == 138:
			if hero._drape._cape.get_shader_parameter("settled") != 0.:
				_fail(label + " cloak did not release")
			if hero.bones.fallen or not hero.rig.position.is_zero_approx():
				_fail(id + " did not rise")
			if not hero.rig.basis.is_equal_approx(Basis.from_scale(hero._rest_scale)):
				_fail(id + " changed scale or posture")
			if not hero.shadow.position.is_equal_approx(Vector3.UP * (.038 + deck)):
				_fail(id + " displaced contact patch")
	# Reverse a partial fall before it settles. No bank angle or scale
	# may persist once control returns to the player.
	for life in [0, 9]:
		sample.hp = life
		hero.update(sample, false, 0., null)
		for i in 13:
			hero._process(1. / 30.)
	if not hero.rig.transform.is_equal_approx(Transform3D(Basis.from_scale(hero._rest_scale), Vector3.ZERO)):
		_fail(id + " interrupted collapse did not reset")
	if deck > 0.:
		_hidden_follower(hero, sample, vertices, deck)
	hero.free()


func _hidden_follower(hero: Node3D, sample: Dictionary, vertices: Dictionary, deck: float) -> void:
	for hp in [0, 9]:
		hero.update(sample, false, 24., null)
		sample.hp = hp
		hero.update(sample, false, 24., null)
		for tick in 60:
			hero._process(1. / 60.)
		if hero.visible:
			_fail(hero.kind + " lost distance culling")
		hero.update(sample, false, 22., null)
		hero._process(1. / 60.)
		var state := float(hp == 0)
		if not hero.visible or hero.bones.fallen != state or hero._loss != state:
			_fail("%s replayed hidden transition at %d hp, loss %.4f" % [hero.kind, hp, hero._loss])
		if hero._drape._cape.get_shader_parameter("settled") != state:
			_fail(hero.kind + " stale cloak after returning to view")
		if absf(hero.shadow.position.y - deck - ACTOR.PATCH_HEIGHT) > .001:
			_fail(hero.kind + " stale deck shadow after returning to view")
		if hp == 0:
			for link in hero.bones.find_children("*", "BoneAttachment3D", true, false):
				link.on_skeleton_update()
			hero.bones._apply()
			var gap := _gap(hero, vertices, Vector2.ZERO) - deck
			if absf(gap) > .02 or hero.attire.relics.hand.visible:
				_fail("%s reappeared off the deck, gap %.4f" % [hero.kind, gap])
			for tick in 60:
				hero._process(1. / 60.)
		elif not hero.rig.transform.is_equal_approx(Transform3D(Basis.from_scale(hero._rest_scale), Vector3.ZERO)):
			_fail(hero.kind + " remained prone after hidden revival")


func _check_leather(hero: Node3D, frame: int, vertices: Dictionary, slope: Vector2) -> void:
	var coat: MeshInstance3D = hero.attire._hem._coat
	var mat: ShaderMaterial = coat.get_active_material(0)
	var value = mat.get_shader_parameter("hem_contact")
	var contact := float(value) if value != null else 0.
	var weight := smoothstep(.64, 1., hero._loss)
	if not is_equal_approx(contact, smoothstep(0., .5, weight)):
		_fail("Kest coat failed to ease into contact at frame %d" % frame)
	if frame != 66:
		return
	hero.attire._process(0.)
	var knee: Vector4 = mat.get_shader_parameter("knee")
	var plane: Vector4 = mat.get_shader_parameter("hem_plane")
	var normal := Vector3(plane.x, plane.y, plane.z)
	if not normal.is_equal_approx(Vector3(-slope.x, 1., -slope.y).normalized()) or minf(knee.y, knee.w) <= 0.:
		_fail("Kest roll lost its bank or folded knee")
		return
	var lift := Expression.new()
	if lift.parse(preload("res://field_hems.gd").HEM_LIFT, ["gap", "hem_contact"]) != OK:
		_fail(lift.get_error_text())
		return
	var lowest := INF
	var reach: float = mat.get_shader_parameter("length_scale")
	var flex: float = mat.get_shader_parameter("flexible")
	for point: Vector3 in vertices[coat.mesh]:
		var drop := .979 - point.y
		if point.x < .19 or point.z > -.04 or drop <= .15 or drop >= .32:
			continue
		var gain := smoothstep(0., reach, drop) * flex
		point.x += knee.z * gain * .78
		point.x += (1. - smoothstep(.25, .44, drop)) * (.016 + .042 * smoothstep(.04, .27, absf(knee.w)))
		lowest = minf(lowest, normal.dot(coat.to_global(point)) + plane.w)
	var corrected := lowest + float(lift.execute([lowest, contact]))
	if not is_finite(lowest) or lowest > -.1 or not is_equal_approx(corrected, .002):
		_fail("Kest leather seam missed the bank")
	print("Kest leather seam %.4f m before support, %.4f m after" % [lowest, corrected])


func _check_hem(hero: Node3D, label: String, vertices: Dictionary, slope: Vector2, deck: float, resting_pose: bool) -> void:
	var hem = hero.attire._hem
	var cloth: bool = hero.attire._armor == "Cloth"
	var up := Vector3(-slope.x, 1., -slope.y).normalized()
	var plane := Vector4(up.x, up.y, up.z, -deck * up.y)
	for surface in hem._surfaces:
		var weight = surface.get_shader_parameter("hem_settled")
		if not cloth:
			if weight:
				_fail(label + " gathered rigid armor")
			continue
		if weight != float(resting_pose):
			_fail(label + " robe did not follow the fall and recovery")
		var actual = surface.get_shader_parameter("hem_plane")
		if resting_pose and (not actual is Vector4 or not plane.is_equal_approx(actual)):
			_fail(label + " robe missed the bank plane")
	if not cloth or not resting_pose:
		return
	if hem._surfaces.is_empty():
		_fail(label + " robe has no draped surfaces")
		return
	var pieces := [hem._coat]
	if equipped:
		var apron: MeshInstance3D = hero.attire._body.get_node("FittedLegs")
		if apron.material_override not in hem._surfaces or not apron.is_visible_in_tree() or not apron.mesh:
			_fail(label + " fitted apron lost its lining")
			return
		pieces.append(apron)
	for part in pieces:
		var highest := -INF
		var lowest := INF
		var raised := Vector3.ZERO
		for point in vertices[part.mesh]:
			if point.y > .45:
				continue
			var gap := up.dot(part.global_transform * point) + plane.w
			lowest = minf(lowest, gap)
			if gap > highest:
				highest = gap
				raised = point
		if not is_finite(highest):
			_fail(label + " missing lower robe vertices")
			continue
		var drop := .979 - raised.y
		var gather := smoothstep(.21, .80, drop) * (.54 + .04 * cos(24. * raised.z + 5. * drop))
		var sink: float = hem_drop.execute([highest, gather])
		if sink < .015 or highest - sink < .229 or sink > .581 * (highest - .23):
			_fail("%s %s high hem %.4f dropped %.4f" % [label, part.name, highest, sink])
		var low_sink: float = hem_drop.execute([lowest, .58])
		if low_sink < 0. or low_sink > maxf(0., lowest - .23):
			_fail(label + " robe moved its planted edge through the bank")


func _edge(row: Dictionary, distance: float, yaw: float) -> void:
	var id: String = row.id
	var sample := {"hero_id": id, "id": "0", "x": edge_grade.center.x + distance, "z": 0., "hp": 9}
	var hero := ACTOR.new()
	stage.add_child(hero)
	var floor_grid := preload("res://field_footing.gd").new()
	floor_grid.grades.append(edge_grade)
	hero.ground = floor_grid
	hero.spawn(sample, false)
	hero.set_process(false)
	hero.rotation.y = yaw
	hero.bones._time = .0
	hero.bones.footing = hero.shoe
	row.hero_id = id
	row.starter_armor = row.get("starter_armor", row.armor_type)
	var kit := CAREERS.fitted(row) if equipped else []
	hero.attire.refresh(kit, row.role, row.title, row)
	var links: Array = hero.bones.find_children("*", "BoneAttachment3D", true, false)
	var vertices := {}
	for frame in 139:
		if frame in [0, 30, 92]:
			sample.hp = 0 if frame == 30 else 9
			hero.update(sample, false, 0., null)
		hero._process(1. / 60.)
		if frame not in [40, 52, 60, 65, 84, 99, 106, 114, 124]:
			continue
		for link in links:
			link.on_skeleton_update()
		hero.bones._apply()
		var gap := _gap(hero, vertices, Vector2.ZERO)
		edge_samples += 1
		minimum = minf(minimum, gap)
		if frame == 84:
			resting = maxf(resting, absf(gap))
			var grade: Vector4 = edge_grade.parameters()
			if hero._drape._cape.get_shader_parameter("fabric_grade") != grade:
				_fail(id + " cloak missed the ramp")
			for surface in hero.attire._hem._surfaces:
				if surface.get_shader_parameter("fabric_grade") != grade:
					_fail(id + " hem missed the ramp")
		if not is_finite(gap) or gap < -.012 or (frame == 84 and gap > .012):
			_fail("%s %s edge %.2f yaw %.2f frame %d gap %.5f" % [id, row.path, distance, yaw, frame, gap])
	hero.free()


func _edge_gap(point: Vector3) -> float:
	return point.y - edge_grade.height(Vector2(point.x, point.z))


func _blended_gap(part: MeshInstance3D, vertices: Dictionary, normal: Vector3) -> float:
	var bones := part.get_parent() as Skeleton3D
	var skin := part.skin
	var first := bones.global_transform * bones.get_bone_global_pose(skin.get_bind_bone(0)) * skin.get_bind_pose(0)
	var second := bones.global_transform * bones.get_bone_global_pose(skin.get_bind_bone(1)) * skin.get_bind_pose(1)
	if not vertices.has(part.mesh):
		var surfaces := []
		for i in part.mesh.get_surface_count():
			var data := part.mesh.surface_get_arrays(i)
			var joints: PackedInt32Array = data[Mesh.ARRAY_BONES]
			var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
			for j in range(0, joints.size(), 4):
				if joints[j] != 0 or joints[j + 1] != 1 or absf(weights[j] + weights[j + 1] - 1.) > .0001:
					_fail("Unexpected two-bone weights on " + part.name)
					break
			surfaces.append([data[Mesh.ARRAY_VERTEX], weights])
		vertices[part.mesh] = surfaces
	var low := INF
	for surface in vertices[part.mesh]:
		var points: PackedVector3Array = surface[0]
		var weights: PackedFloat32Array = surface[1]
		for i in points.size():
			var point := (second * points[i]).lerp(first * points[i], weights[4 * i])
			low = minf(low, _edge_gap(point) if edge_grade else normal.dot(point))
	return low


func _gap(hero: Node3D, vertices: Dictionary, slope: Vector2) -> float:
	var normal := Vector3(-slope.x, 1., -slope.y)
	var low := INF
	for leg in hero.bones._legs:
		# Below the ankle, every vertex has full weight on the sole bone.
		if not leg.shoe.visible:
			continue
		var mesh: Mesh = leg.shoe.mesh
		if not vertices.has(mesh):
			var pad := PackedVector3Array()
			for surface in mesh.get_surface_count():
				for p in mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]:
					if p.y <= leg.lower.y:
						pad.append(p - leg.lower)
			vertices[mesh] = pad
		var foot: Transform3D = hero.rig.global_transform * hero.bones.get_bone_global_pose(leg.foot)
		for point in foot * vertices[mesh]:
			low = minf(low, _edge_gap(point) if edge_grade else normal.dot(point))
	for part in hero.rig.find_children("*", "MeshInstance3D", true, false):
		if not part.mesh or not part.layers or not part.is_visible_in_tree():
			continue
		if part.name in ["Throat", "ArticulatedTail"]:
			low = minf(low, _blended_gap(part, vertices, normal))
			continue
		# Skip secondary fabric and shader-only offsets, and measure the
		# skin below the ankle separately using its actual bone transform.
		if part.name in ["ArticulatedBootL", "ArticulatedBootR", "Mantle", "Cape"]:
			continue
		if not vertices.has(part.mesh):
			var points := PackedVector3Array()
			for i in part.mesh.get_surface_count():
				var surface: Array = part.mesh.surface_get_arrays(i)
				var verts: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
				if part.name == "Coat" and surface[Mesh.ARRAY_INDEX] != null:
					# Fitted gear removes faces but can retain their unused vertices.
					var used := PackedByteArray()
					used.resize(verts.size())
					for index in surface[Mesh.ARRAY_INDEX]:
						if not used[index]:
							used[index] = 1
							points.append(verts[index])
				else:
					points.append_array(verts)
			vertices[part.mesh] = points
		var pts: PackedVector3Array = part.global_transform * vertices[part.mesh]
		if part.name == "FittedCloak" and hero._drape._cape.get_shader_parameter("settled"):
			if edge_grade:
				continue
			var plane: Vector4 = hero._drape._cape.get_shader_parameter("bank_plane")
			if part.material_override != hero._drape._cape or not Vector3(plane.x, plane.y, plane.z).is_equal_approx(normal.normalized()):
				_fail("Fitted cloak lost its support plane")
			var raw := INF
			for point in pts:
				raw = minf(raw, plane.dot(Vector4(point.x, point.y, point.z, 1.)))
			draped = minf(draped, raw)
			if raw < 0. and not is_equal_approx(raw - float(cloth_drop.execute([raw, .024, 1.])), .002):
				_fail("Fitted cloak crossed the bank")
			continue
		for point in pts:
			low = minf(low, _edge_gap(point) if edge_grade else normal.dot(point))
	return low


func _fail(message: String) -> void:
	failed = true
	push_error(message)
