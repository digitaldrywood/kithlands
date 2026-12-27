extends SceneTree

const Climate := preload("res://field_climate.gd")
const Region := preload("res://region.gd")
const Profile := preload("res://graphics_profile.gd")

var failures := 0
var samples := 0


class SightActor:
	extends Node3D

	var down := false
	var anchor_height := 2.
	var rig := Node3D.new()
	var warning: MeshInstance3D

	func _init(x: float) -> void:
		position = Vector3(x, 0., 12.)
		add_child(rig)


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _check_threats(weather: Node3D) -> void:
	var actors := {
		"0": SightActor.new(40.), "focus": SightActor.new(41.), "idle": SightActor.new(42.),
		"close": SightActor.new(43.), "far": SightActor.new(47.), "cast": SightActor.new(53.),
		"distant": SightActor.new(59.)
	}
	for actor in actors.values():
		weather.add_child(actor)
	var state := {
		"party": [{"id": "0"}], "target": "focus", "combat": true,
		"enemies": [
			{"id": "focus", "remaining": .5}, {"id": "idle"}, {"id": "distant", "remaining": .2},
			{"id": "far", "victim": "0"}, {"id": "close", "victim": "0"}, {"id": "cast", "remaining": 1.}
		]
	}
	var empty := [Vector4.ZERO, Vector4.ZERO]
	weather.track(state, actors)
	_check(weather.sightlines[3].x == 41., "Selected foe lost its separate sightline")
	_check(weather.threats[0].x == 53. and weather.threats[1].x == 43., "Expected caster then closest attacker")
	_check(weather.threats[0].w > 0. and weather.threats[1].w > 0., "Inactive combat sightlines")
	for actor in [actors.focus, actors.cast]:
		actor.warning = MeshInstance3D.new()
		actor.add_child(actor.warning)
		actor.warning.scale = Vector3(2., 1., 2.)
	actors.cast.warning.global_position = Vector3(40., .25, 12.)
	actors.focus.warning.global_position = Vector3(43., .1, 12.)
	weather.track(state, actors)
	_check(weather.ground_mark == Vector4(40., .25, 12., 2.), "An off-party cast obscured the leader's warning")
	actors.focus.warning.global_position = Vector3(41., .25, 12.)
	weather.track(state, actors)
	_check(weather.ground_mark.x == 41., "The selected foe's earlier cast did not take priority")
	actors.focus.warning.hide()
	weather.track(state, actors)
	_check(weather.ground_mark.x == 40., "A hidden warning retained priority")
	actors.cast.warning.hide()
	weather.track(state, actors)
	_check(weather.ground_mark.x == 40., "Impact cutaway ended before its release")
	weather._mark_until = 0
	weather.track(state, actors)
	_check(weather.ground_mark == Vector4.ZERO, "Expired ground cutaway")
	actors.cast.warning.show()
	actors.cast.hide()
	weather.track(state, actors)
	_check(weather.threats[0].x == 43. and weather.threats[1].x == 47., "Hidden caster displaced an attacker")
	actors.close.down = true
	weather.track(state, actors)
	_check(weather.threats[0].x == 47. and weather.threats[1] == Vector4.ZERO, "Downed foe retained a sightline")
	actors.far.free()
	weather.track(state, actors)
	_check(weather.threats == empty, "Retired, idle or distant foe retained a sightline")
	actors.cast.show()
	weather.track(state, actors)
	_check(weather.threats[0].x == 53., "Returning caster missing")
	weather.track(state, actors, Vector4(45., 1., 12., .9))
	_check(weather.threats == empty, "Attacker sightlines during dialogue")
	_check(weather.ground_mark == Vector4.ZERO, "Combat cutaway during dialogue")
	weather.track(state, actors)
	state.combat = false
	weather.track(state, actors)
	_check(weather.threats == empty, "Attacker sightlines after combat")
	state.combat = true
	weather.track(state, actors)
	actors["0"].hide()
	weather.track(state, actors)
	_check(weather.threats == empty, "Attacker sightlines without a visible leader")
	weather.track({}, {})
	for actor in actors.values():
		if is_instance_valid(actor):
			actor.free()


func _check_camera(climate: Climate, sky: Environment, id: String) -> void:
	if sky.fog_mode != Environment.FOG_MODE_DEPTH:
		return
	var pose := Transform3D(Basis(Vector3.LEFT, .185), Vector3.ZERO)
	for level in Profile.FAR_PLANES.size():
		var far_plane := Profile.homeland_depth(level, id, pose)
		for arm in [4., 20.7]:
			climate.camera_depth(arm, far_plane)
			var label: String = id + " " + Profile.LABELS[level]
			_check(sky.fog_depth_begin < arm and sky.fog_depth_end > arm, label + " hero outside haze")
			_check(sky.fog_depth_end < far_plane, label + " shallow camera clips before fog ends")


func _check_depth_limits() -> void:
	for level in Profile.FAR_PLANES.size():
		var base: float = Profile.FAR_PLANES[level]
		var maximum: float = Profile.FAR_PLANES[Profile.Level.ULTRA]
		for id in ["", "vault", "court", "brine", "rime", "clinker", "rowan", "delta", "alden", "brin", "sol", "fenn", "oren"]:
			_check(Profile.homeland_depth(level, id, Transform3D.IDENTITY) == base, id + " draw distance leaked")
		for id in ["rook", "mira", "kest", "vara"]:
			for yaw in [0., PI]:
				var previous := maximum
				for step in range(12, 61):
					var basis := Basis(Vector3.UP, yaw) * Basis(Vector3.LEFT, step * .01)
					var depth := Profile.homeland_depth(level, id, Transform3D(basis, Vector3.ZERO))
					_check(depth >= base and depth <= previous and previous - depth < 4., id + " abrupt camera transition")
					if step == 19:
						_check(depth == maximum, id + " lost the skyline")
					if step == 58:
						_check(depth == base, id + " overhead draw distance changed")
					previous = depth
		var walls: Array[AABB] = [AABB(Vector3(-5., -5., -60.), Vector3(10., 10., 65.))]
		var inside := Profile.cavern_depth(level, Transform3D.IDENTITY, Vector3.ZERO, walls)
		var outside := Profile.cavern_depth(level, Transform3D.IDENTITY, Vector3.RIGHT * 8., walls)
		_check(inside > 60. and outside == base, "cavern bounds changed")


func _vale_count(region: Region, kind: String) -> int:
	var count := 0
	for child in region.get_children():
		if child is MultiMeshInstance3D and child.multimesh.mesh == region.library[kind]:
			count += child.multimesh.instance_count
	return count


func _check_exterior_finish(materials: Dictionary) -> void:
	_check(materials.Market.get_shader_parameter("market") == true, "Market lost its surface tags")
	_check(not materials.ExteriorRock.get_shader_parameter("market"), "Market tags applied to rock")
	_check(materials.Market.get_meta("exterior", false), "Market missing outdoor weather")
	for rock in [materials.Boulder, materials.Boulder.next_pass]:
		_check(rock.get_shader_parameter("exterior_finish") == true, "Outcrop missing exterior finish")
	for kind in ["ExteriorWood", "ExteriorRock", "ExteriorDeck", "Furnace", "Conservatory", "Market"]:
		_check(materials[kind].get_shader_parameter("exterior_finish") == true, kind + " missing exterior finish")
	for kind in [
		"Wood", "Rock", "Deck", "CarpetWood", "CarpetRock", "Ground", "Reef",
		"Paving", "ExteriorPaving", "ExteriorFlag2", "KilnPaving", "NurseryPaving", "Firebrick", "LitSpan"
	]:
		_check(not materials[kind].get_shader_parameter("exterior_finish"), kind + " inherited exterior finish")


func _check_vale_ground(region: Region) -> void:
	for index in 9:
		region.follow(Vector3(-300. - 100. * index, 0., 0.))
	_check(not ResourceLoader.has_cached(Region.EARTH), "Vale terrain preloaded in homelands")
	_check(not region._vale_ground, "Vale ground instantiated outside view")
	_check(_vale_count(region, "Wheat") == 0, "Vale crops loaded before approach")
	var start := Time.get_ticks_usec()
	region.follow(Vector3(-225., 0., 0.))
	var soil := region._vale_ground
	_check(is_instance_valid(soil), "Vale ground missing on approach")
	if not soil:
		return
	var tiles := soil.find_children("*", "MeshInstance3D", true, false)
	_check(not tiles.is_empty(), "Vale ground has no surface")
	for tile in tiles:
		_check(tile.material_override == region.materials.Ground, "Vale ground lost weather")
		_check(tile.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF, "Ground shadow changed")
	print("Vale approach took ", Time.get_ticks_usec() - start, " us")
	_check(_vale_count(region, "Wheat") == 0, "Vale scenery loaded with the distant terrain")
	start = Time.get_ticks_usec()
	region.follow(Vector3(-185., 0., 0.))
	print("Vale scenery took ", Time.get_ticks_usec() - start, " us")
	_check(_vale_count(region, "Wheat") == 72, "Vale crops missing on approach")
	_check(_vale_count(region, "Paving") == 70, "Vale market paving missing")
	_check(region.footing.sample(Vector3(-33., 0., .67)) > 0., "Vale paving lacks footing")
	region.follow(Vector3(-300., 0., 0.))
	region.follow(Vector3.ZERO)
	_check(_vale_count(region, "Wheat") == 72, "Vale crops duplicated on return")
	_check(region._vale_ground == soil and soil.get_parent() == region, "Vale ground recreated")


func _wind_probe() -> void:
	var view := SubViewport.new()
	view.size = Vector2i(256, 256)
	view.own_world_3d = true
	view.transparent_bg = true
	view.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(view)
	var camera := Camera3D.new()
	camera.position.z = 4.
	view.add_child(camera)
	var marker := MeshInstance3D.new()
	marker.mesh = QuadMesh.new()
	view.add_child(marker)
	var shader := Shader.new()
	shader.code = """
shader_type spatial;
render_mode unshaded, cull_disabled;
#include "res://field_wind.gdshaderinc"
uniform float height;
uniform float strength;
uniform bool vertical;
void vertex(){
	mat3 model=mat3(MODEL_MATRIX);
	vec3 motion=plant_motion(model,vec3(0.),height,.71,strength,1.,height>2.);
	vec3 tip=model*motion/length(model[1]);
	POSITION=vec4((UV-.5)*.06+vec2(tip.x,vertical?tip.y:tip.z)*6.,0.,1.);
}
void fragment(){
	ALBEDO=vec3(1.);
}
"""
	var material := ShaderMaterial.new()
	material.shader = shader
	marker.material_override = material
	for strength in [1., 2.1]:
		material.set_shader_parameter("strength", strength)
		for height in [0., .6, 4.]:
			material.set_shader_parameter("height", height)
			var reference := Vector2.ZERO
			for angle in [0., 2.4, -1.3, PI]:
				var basis := Basis(Vector3.UP, angle)
				if angle != 0.:
					basis = basis.scaled(Vector3.ONE * .72)
					basis.z *= 1.35
					for axis in [0, 2]:
						basis[axis].y = basis[axis].x * .18 - basis[axis].z * .12
				marker.basis = basis
				for vertical in [false, true]:
					material.set_shader_parameter("vertical", vertical)
					await RenderingServer.frame_post_draw
					var bounds := view.get_texture().get_image().get_used_rect()
					var tip := Vector2(bounds.get_center()) - Vector2(view.size) * .5
					var label := "height %s angle %s wind %s tip %s" % [height, angle, strength, tip]
					_check(bounds.size.x in [7, 8, 9], "Missing wind marker " + label)
					if vertical or height == 0.:
						_check(absf(tip.y) <= 1., "Vertical root or tip motion " + label)
					if height == 0.:
						_check(absf(tip.x) <= 1., "Moving root " + label)
					elif not vertical:
						if angle == 0.:
							reference = tip
							_check(tip.x > 16. * strength, "Missing gust " + label)
						_check(reference.distance_to(tip) <= 1.5, "Wind rotated with mesh " + label)
	view.free()
	print("Wind probe failures ", failures)


func _check_ridge(climate: Climate, place: String, label: String) -> void:
	var weather = climate.environment
	var incoming: Vector3 = weather.backdrop.get_shader_parameter("ridge_light")
	_check(incoming.normalized().dot(weather.sun.transform.basis.z) > .999, label + " detached ridge light")
	_check(incoming.length() <= 1.001 and incoming.length() > .1, label + " invalid ridge intensity")
	var line: float = weather.backdrop.get_shader_parameter("snowline")
	_check(is_equal_approx(line, .083 if place == "vara" else .137 if place == "rime" else 1.), label + " crest snow")
	var tint: Vector3 = weather.backdrop.get_shader_parameter("ridge_tint")
	_check(tint.is_equal_approx(Climate.RIDGE_TINT.get(place, Vector3.ONE)), label + " ridge tint")


func _lighting_at(climate: Climate, packet: Dictionary, at: Vector3, id := "") -> Dictionary:
	climate.update(at, id, true, false, packet)
	var sun: DirectionalLight3D = climate.environment.sun
	var sky: Environment = climate.environment.sky
	var light := sun.light_color
	var fill := sky.ambient_light_color
	var grade := sky.adjustment_color_correction as GradientTexture1D
	var shadow := grade.gradient.sample(.25)
	var highlight := grade.gradient.sample(.81)
	var flecks: CPUParticles3D = climate.environment.motes
	var populations: Vector4 = flecks.mesh.material.get_shader_parameter("populations")
	var size: Vector2 = flecks.mesh.material.get_shader_parameter("mote_size")
	var count := lerpf(populations.x, populations.y, populations.z) if populations.x > 0. else float(flecks.amount)
	if at.x > 400.:
		_check(flecks.amount == 270 and populations.w == flecks.amount and flecks.visible, "island mote capacity")
	return {
		"drift": flecks.gravity,
		"mote_size": size * flecks.mesh.size,
		"mote_count": Vector3.ONE * count,
		"mote_tint": Vector3(flecks.color.r, flecks.color.g, flecks.color.b),
		"relief": climate.environment.backdrop.get_shader_parameter("relief"),
		"tint": climate.environment.backdrop.get_shader_parameter("ridge_tint"),
		"sky_weights": Vector3(
			climate.environment.backdrop.get_shader_parameter("reef_weight"),
			climate.environment.backdrop.get_shader_parameter("kiln_weight"),
			climate.environment.reef.get_shader_parameter("reef_weight")
		),
		"grade_shadow": Vector3(shadow.r, shadow.g, shadow.b),
		"grade_highlight": Vector3(highlight.r, highlight.g, highlight.b),
		"saturation": Vector3.ONE * sky.adjustment_saturation,
		"rotation": sun.rotation_degrees,
		"sun": Vector3(light.r, light.g, light.b),
		"ambient": Vector3(fill.r, fill.g, fill.b),
		"energy": Vector3(sun.light_energy, sky.ambient_light_energy, sun.shadow_opacity)
	}


func _road_light(climate: Climate, point: Vector3, place: String, look: String, front: String) -> Dictionary:
	var packet := {"minute": 480, "look": look, "place": place, "weather": front}
	var sample := _lighting_at(climate, packet, point)
	var fog: Color = climate.environment.sky.fog_light_color
	sample.fog = Vector3(fog.r, fog.g, fog.b)
	sample.snowline = Vector3.ONE * climate.environment.backdrop.get_shader_parameter("snowline")
	_check(climate.district == place, place + " wrong ground district")
	if look == "auto":
		_check(climate.daylight.key[2] == front, place + " changed local front")
	return sample


func _check_road_crossings(climate: Climate, book: Dictionary) -> void:
	var places := ["brine", "rowan", "clinker", "rime", "delta"]
	var crossings := [Vector3(0, 0, 200), Vector3(-21, 0, 280), Vector3(19, 0, 360), Vector3(0, 0, 448)]
	for i in crossings.size():
		var start: String = places[i]
		var finish: String = places[i + 1]
		for minute in [480, 1320]:
			for pair in [["Breeze", "Rain"], ["Snow", "Storm"], ["Mist", "Ash"]]:
				var fronts := {start: pair[0], finish: pair[1]}
				var packet := {"minute": minute, "look": "auto", "road_fronts": fronts}
				var prior := {}
				for side in [start, finish, start]:
					packet.place = side
					packet.weather = fronts[side]
					var sample := _lighting_at(climate, packet, crossings[i])
					_check(climate.daylight.key[2] == fronts[side], side + " lost local weather")
					if not prior.is_empty():
						for key in ["sun", "ambient", "energy"]:
							_check(sample[key].distance_to(prior[key]) < .0001, side + " changed cloud light " + key)
					prior = sample
		for look in ["sun", "moon", "rain", "auto"]:
			var references := {}
			for place in [start, finish]:
				var front: String = book.places[place].weather[3]
				references[front] = [
					_road_light(climate, crossings[i] + Vector3.FORWARD * 20., start, look, front),
					_road_light(climate, crossings[i] + Vector3.BACK * 20., finish, look, front)
				]
			for direction in [1., -1.]:
				for distance in [-20., -16., -12., -8., -4., -.05, .05, 4., 8., 12., 16., 20.]:
					var offset: float = direction * distance
					var place := start if offset < 0. else finish
					var front: String = book.places[place].weather[3]
					var sample := _road_light(climate, crossings[i] + Vector3.BACK * offset, place, look, front)
					var label := "%s %s %s m" % [place, look, offset]
					if absf(offset) >= 16.:
						_check(climate.neighbor_weight == 0., label + " neighboring light leaked")
						_check_ridge(climate, place, label)
					var weight := smoothstep(-16., 16., offset)
					for key in sample:
						var ends: Array = references[front]
						var goal: Variant = ends[0][key].lerp(ends[1][key], weight)
						_check(sample[key].distance_to(goal) < .0001, label + " discontinuous " + key)
	print("Checked four Far Roads crossings both ways in sun, moonlight, rain and 08:00 weather")


func _check_caverns(climate: Climate) -> void:
	for at in [Vector3(243, 0, 0), Vector3(246, 0, -150), Vector3(350, 0, -38)]:
		var reference := {}
		for scene in ["rain", "moon", "sun"]:
			var packet := {"minute": 720, "weather": "Fair", "look": scene, "place": "vale"}
			var outside := _lighting_at(climate, packet, Vector3.ZERO)
			var inside := _lighting_at(climate, packet, at)
			if reference.is_empty():
				reference = inside
			for key in ["rotation", "energy", "sun", "ambient"]:
				_check(inside[key].is_equal_approx(reference[key]), "%s inherited %s from %s" % [at, key, scene])
			var returned := _lighting_at(climate, packet, Vector3.ZERO)
			_check(outside.rotation.is_equal_approx(returned.rotation), "Lost outdoor light after leaving %s" % at)


func _check_crossings(climate: Climate, materials: Dictionary) -> void:
	var material: ShaderMaterial = materials.fenn
	var fading := ["Boulder", "Crown", "Grove", "Thicket", "Cinder"]
	var districts := ["fenn", "oren", "rook", "brin"]
	var crossings := [Vector3(720., 0., -80.), Vector3(480., 0., 0.), Vector3(720., 0., 80.)]
	for scene in ["sun", "moon", "Rain", "Storm"]:
		var live: bool = scene in ["Rain", "Storm"]
		var packet := {
			"minute": 720 if scene == "sun" else 1320,
			"look": "auto" if live else scene,
			"weather": scene if live else "Fair",
			"place": "vale"
		}
		var reference := {}
		for id in districts:
			reference[id] = _lighting_at(climate, packet, Vector3.ZERO, id)
			for hero in ["fenn", "rook"]:
				_check(is_equal_approx(climate.influence(hero), float(hero == id)), id + " homeland light")
		var island := {}
		for i in districts.size():
			var id: String = districts[i]
			var sample := _lighting_at(climate, packet, Vector3(480., 0., i * 80. - 120.))
			var grove_day: bool = id == "oren" and scene == "sun" and RenderingServer.get_current_rendering_method() == "gl_compatibility"
			for key in sample:
				var tuned: bool = grove_day and key in ["grade_shadow", "grade_highlight"]
				_check(sample[key].is_equal_approx(reference[id][key]) != tuned, scene + " island " + id + " " + key)
			island[id] = sample
		var arrival := {}
		for index in crossings.size():
			var center: Vector3 = crossings[index]
			var start: Dictionary = island[districts[index]]
			var finish: Dictionary = island[districts[index + 1]]
			var forward := {}
			for direction: float in [1., -1.]:
				var previous: Dictionary = start if direction > 0. else finish
				var last_haze := Vector4.ZERO
				for step in range(-20, 21):
					var offset := step * direction
					var at := center + Vector3.BACK * offset
					var sample := _lighting_at(climate, packet, at)
					var label := "%s %s %s " % [scene, at, direction]
					_check(climate.active == districts[index + int(offset >= 0.)], label + "wrong district")
					climate.camera_depth(10., 42.)
					var sky: Environment = climate.environment.sky
					var haze := Vector4(sky.fog_depth_begin, sky.fog_depth_end, sky.fog_density, sky.fog_depth_curve)
					_check(sky.fog_mode == Environment.FOG_MODE_DEPTH, label + "fog mode")
					if step > -20:
						_check(absf(haze.x - last_haze.x) < .4 and absf(haze.y - last_haze.y) < .6, label + "fog range jump")
						_check(absf(haze.z - last_haze.z) < .05 and absf(haze.w - last_haze.w) < .03, label + "fog falloff jump")
					last_haze = haze
					var reef := climate.influence("fenn")
					_check(is_equal_approx(material.get_shader_parameter("reef_weight"), reef), label + "water light")
					for key in fading:
						var surface: ShaderMaterial = materials[key]
						var fade := surface.next_pass as ShaderMaterial
						var weight: float = surface.get_shader_parameter("reef_weight")
						if not fade or fade.get_shader_parameter("reef_weight") != weight:
							_check(false, label + key + " fade loses water light")
							return
					_check(climate.environment.shelf.visible == (reef > 0.), label + "shelf visibility")
					if offset == 0.:
						for hero in ["fenn", "rook"]:
							var influence := .5 if hero in [districts[index], districts[index + 1]] else 0.
							_check(is_equal_approx(climate.influence(hero), influence), label + hero + " light")
					if direction > 0.:
						forward[offset] = sample
					for key in sample:
						var span: float = start[key].distance_to(finish[key])
						var delta: float = previous[key].distance_to(sample[key])
						_check(delta <= span * .15 + .0001, label + "abrupt " + key)
						_check(sample[key].is_equal_approx(forward[offset][key]), label + "direction-dependent " + key)
						if absf(offset) == 20.:
							var edge: Dictionary = start if offset < 0. else finish
							_check(sample[key].is_equal_approx(edge[key]), label + "endpoint changed " + key)
					previous = sample
			if index > 0:
				_lighting_at(climate, packet, center + Vector3.FORWARD)
				var returned := _lighting_at(climate, packet, crossings[index - 1] + Vector3.BACK)
				for key in returned:
					_check(returned[key].is_equal_approx(arrival[key]), "Retained opposite neighbor " + key)
			arrival = forward[1.]
			var mid := _lighting_at(climate, packet, center)
			var home := _lighting_at(climate, packet, Vector3.ZERO, districts[index + 1])
			var layered: bool = districts[index + 1] in climate.daylight.HAZE_WIDTH
			_check((climate.environment.sky.fog_mode == Environment.FOG_MODE_DEPTH) == layered, "Island fog leaked into homeland")
			var back := _lighting_at(climate, packet, center)
			for key in mid:
				_check(home[key].is_equal_approx(reference[districts[index + 1]][key]), "Crossing leaked into homeland " + key)
				_check(back[key].is_equal_approx(mid[key]), "Teleport changed crossing " + key)
	var motes: CPUParticles3D = climate.environment.motes
	var emitting := motes.emitting
	motes.emitting = false
	var noon := {"minute": 720, "look": "sun", "weather": "Fair", "place": "vale"}
	for center: Vector3 in crossings:
		for step in [-17., -.05, .05, 17.]:
			_lighting_at(climate, noon, center + Vector3.BACK * step)
			_check(not motes.emitting, "Crossing reenabled particles in reduced motion")
	for id in districts:
		_lighting_at(climate, noon, Vector3.ZERO, id)
		_check(not motes.emitting, id + " reenabled particles in reduced motion")
	motes.emitting = emitting
	print("Checked three Confluence crossings in both directions at noon, moonlight and two live night fronts")


func _check_parapets(region: Region, weather: Node3D) -> void:
	var finishes := {}
	for course in ["Wall", "Coping"]:
		for stone in ["Flood", "Resin"]:
			var kind: String = stone + course
			region.batches[[kind, 0, 0]] = [Transform3D.IDENTITY]
			region.flush()
			var batch: MultiMeshInstance3D = region.get_child(-1)
			var surface: ShaderMaterial = batch.material_override
			var height := batch.multimesh.mesh.get_aabb().end.y
			_check(surface != region.materials.Rock and surface in weather.surfaces, kind + " lacks a dedicated wall finish")
			_check(is_equal_approx(surface.get_shader_parameter("parapet_height"), height), kind + " wrong wall height")
			_check(finishes.get(course, surface) == surface, kind + " did not share the wall finish")
			finishes[course] = surface
			batch.free()
	_check(finishes.Wall != finishes.Coping, "Tall and low walls share a cutaway height")


func _facades(region: Region, weather: Node3D) -> Array[ShaderMaterial]:
	var result: Array[ShaderMaterial] = []
	for kind in ["Inn", "Smithy", "Lodge", "Bazaar", "Cabin", "Barn", "Apothecary"]:
		var mesh: Mesh = region.library[kind]
		var bounds := mesh.get_aabb()
		for cell in 2:
			region.batches[[kind, cell, 0]] = [Transform3D.IDENTITY]
			region.flush()
			var batch: MultiMeshInstance3D = region.get_child(-1)
			var facade: ShaderMaterial = batch.material_override
			_check(facade in weather.surfaces, kind + " facade missed the weather list")
			_check(facade.get_shader_parameter("house_size") == bounds.size, kind + " wrong dimensions")
			_check(facade.get_shader_parameter("house_center") == bounds.get_center(), kind + " wrong center")
			if cell == 0:
				result.append(facade)
			else:
				_check(result.back() == facade, kind + " repeated its material in a second cell")
			batch.free()
	if region.materials.Ground.get_shader_parameter("streamed_ground") in [1, 2]:
		for finish in [region.materials.Conservatory, region.materials.Furnace]:
			_check(finish in weather.surfaces and not finish.has_meta("exterior"), "Streamed facade received homeland weather")
			result.append(finish)
	return result


func _check_facades(facades: Array[ShaderMaterial], ground: ShaderMaterial, label: String) -> void:
	for facade in facades:
		_check(facade.get_shader_parameter("wet") == ground.get_shader_parameter("wet"), label + " wetness")
		_check(facade.get_shader_parameter("deposits") == _terrain_layer(ground), label + " deposits")


func _check_floors(region: Region, kinds: Array) -> void:
	var layer := _terrain_layer(region.materials.Ground)
	for kind in kinds:
		var base: ShaderMaterial = region.materials.Deck if kind == "Planks" else region.materials[kind]
		_check(base.get_shader_parameter("deposits") in [null, Vector4.ZERO], kind + " leaked deposits into sheltered surfaces")
		_check(base.get_shader_parameter("floor_lift") in [null, Vector2.ZERO], kind + " altered sheltered lighting")
		var count := 0
		for batch in region.get_children():
			if not batch is MultiMeshInstance3D or batch.multimesh.mesh != region.library[kind]:
				continue
			var finish: ShaderMaterial = batch.material_override
			_check(finish != base and _terrain_layer(finish) == layer, kind + " missed outdoor deposits")
			var adjustment = finish.get_shader_parameter("floor_lift")
			var lift: Vector2 = Vector2.ZERO if adjustment == null else adjustment
			if kind == "Planks" and region.materials.Ground.get_shader_parameter("streamed_ground") == 1:
				_check(lift.x > lift.y and lift.y > .08, "Crossing grain needs less lift in rain")
			elif kind == "Planks":
				_check(lift.x > 0. and lift.x < .08 and lift.y == lift.x, "Road planks inherited crossing brightness")
			elif kind == "Paving":
				_check(lift.x > 0. and lift.y < 0. and lift.y > -.31, "Vale stone lost its wet contrast")
			else:
				_check(lift == Vector2.ZERO, kind + " inherited a different floor finish")
			_check(finish.get_shader_parameter("deck" if kind == "Planks" else "dressed"), kind + " lost finish")
			count += batch.multimesh.instance_count
		_check(count > 0, kind + " missing outdoor batch")


func _check_lamp_sources(area: Region, expected: int) -> void:
	var count := 0
	for key in area.batches:
		if key[0] not in ["Spirit", "Ember", "Beacon"]:
			continue
		for pose: Transform3D in area.batches[key]:
			var source := pose * Vector3(0., 2.12 if key[0] == "Beacon" else 1.96, 0.)
			var matches := 0
			for node in area.get_children():
				if node is Light3D and node.position.is_equal_approx(source) and node.distance_fade_enabled:
					matches += 1
			_check(matches == 1, "Missing or duplicated light at " + str(source))
			count += 1
	_check(count == expected, "Unexpected lamp count " + str(count))


func _check_inlay(mesh: Mesh, motif: String) -> void:
	_check(mesh.get_surface_count() == 1, motif + " extra paving draw")
	var a := mesh.surface_get_arrays(0)
	var points: PackedVector3Array = a[Mesh.ARRAY_VERTEX]
	var pigment: PackedColorArray = a[Mesh.ARRAY_COLOR]
	var index: PackedInt32Array = a[Mesh.ARRAY_INDEX]
	var area := 0.
	var lowest := INF
	for i in points.size():
		if pigment[i].a > .8:
			lowest = minf(lowest, points[i].y)
	for i in range(0, index.size(), 3):
		if pigment[index[i]].a > .8:
			continue
		var v := points[index[i]]
		var edge := points[index[i+1]] - v
		var triangle := edge.cross(points[index[i+2]] - v)
		if triangle.y >= 0. or v.y >= lowest:
			_check(false, motif + " inverted or raised paver at " + str(v))
			return
		area -= triangle.y * .5
	_check(area > 20. and area < 26., motif + " paving area " + str(area))


func _check_reef_lights(crossing: Node3D, roads: Node3D) -> void:
	var compatibility := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	for street in [false, true]:
		var reef := Vector3(480., 2., -120.)
		var bright := 2.8 if street else 4.
		var base := .9 if street and compatibility else 1.35
		var coast := 1.18 if street else 1.86
		var signpost: Light3D = crossing._place_lamp(reef, Color.WHITE, 1.15, street)
		var hue := Color("58dffa") if street else Color("f7ac3e")
		var lamp: Light3D = crossing._place_lamp(reef, hue, bright, street)
		var inland: Light3D = crossing._place_lamp(Vector3(480., 2., -40.), Color.WHITE, bright, street)
		var swamp: Light3D = roads._place_lamp(Vector3(0., 2., 160.), Color.WHITE, bright, street)
		var dim := signpost.get_param(Light3D.PARAM_ATTENUATION)
		var falloff := lamp.get_param(Light3D.PARAM_ATTENUATION)
		_check(is_equal_approx(dim, coast if compatibility else base), "Dim marker light changed")
		_check(signpost.light_color == Color.WHITE and inland.light_color == Color.WHITE and swamp.light_color == Color.WHITE, "Tint leaked outside strong reef lights")
		if compatibility:
			_check(lamp.light_color.g < hue.g and lamp.light_color.b <= 1., "Reef highlight compression")
			_check(lamp.light_color.b <= hue.b if street else lamp.light_color.b > hue.b, "Reef highlight hue")
		else:
			_check(lamp.light_color == hue, "Native lamp tint changed")
		_check(falloff > dim if compatibility else is_equal_approx(falloff, base), "Strong reef light falloff")
		_check(is_equal_approx(inland.get_param(Light3D.PARAM_ATTENUATION), base), "Reef lighting reached inland")
		_check(is_equal_approx(swamp.get_param(Light3D.PARAM_ATTENUATION), dim), "Reef lighting reached Brine")
		for light in [signpost, lamp, inland, swamp]:
			light.free()


func _check_restored_lamps(crossing: Node3D) -> void:
	crossing._focus = Node3D.new()
	crossing.add_child(crossing._focus)
	crossing.show()
	var repairs := ["cf02", "cf12", "cf13"]
	var rescues := ["cf03", "cf07", "cf11"]
	for count in [0, 1, 2, 3, 0]:
		crossing.refresh({"frontier": {"rescued": rescues.slice(0, count), "repaired": repairs.slice(0, count)}})
		var center: Vector3 = crossing._markers.cf13.position
		for side: float in [-.68, 0., .68]:
			for i in range(-3, 4):
				var point := center + Vector3(2.04 * i, 0., side)
				var expected := .04538 if count == 3 or absi(i) > 1 else 0.
				var height: float = crossing.footing.sample(point)
				_check(absf(height - expected) < .001, "Repair %d board %s got %.4f expected %.4f" % [count, point, height, expected])
				_check(is_zero_approx(crossing.footing.height(point)), "Deck applied twice")
		for i in 3:
			var beacon: Node3D = crossing._markers.cf01.lights[i]
			var fixed: Node3D = crossing._markers[repairs[i]].fixed
			for post in [beacon, fixed]:
				var lights: Array = post.find_children("*", "Light3D", true, false)
				_check(lights.size() == 1, "Expected one light per restored fixture")
				for light: Light3D in lights:
					var height := 2.12 if post == beacon else 1.96
					_check(light.position.is_equal_approx(Vector3.UP * height), "Light displaced from restored fixture")
					_check(light.is_visible_in_tree() == (i < count), "Lighting disagrees with expedition progress")
					_check(light.distance_fade_enabled and light.light_energy > 0., "Invalid lamp falloff")
					if count == 1:
						var at: Vector3 = crossing.to_local(light.global_position)
						var reference: Light3D = crossing._place_lamp(at, light.light_color, light.light_energy, true)
						var expected := reference.get_param(Light3D.PARAM_ATTENUATION)
						_check(is_equal_approx(light.get_param(Light3D.PARAM_ATTENUATION), expected), "Restored lamp uses wrong district at " + str(at))
						reference.free()
	crossing.hide()


func _sunwash_finishes(roads: Region, delta: Dictionary, weather: Node3D) -> Array[ShaderMaterial]:
	var pillar: ShaderMaterial = roads._facades.Column
	var bounds: AABB = roads.library.Column.get_aabb()
	_check(pillar != roads._facades.Arcade and pillar.next_pass != null, "Road pillars need independent camera fades")
	for surface in [pillar, pillar.next_pass]:
		if surface == null:
			continue
		_check(surface in weather.surfaces and surface.get_shader_parameter("pillar"), "Pillar fade lost climate lighting")
		_check(surface.get_shader_parameter("house_size") == bounds.size and surface.get_shader_parameter("house_center") == bounds.get_center(), "Pillar fade missed mesh bounds")
	var quay := preload("res://sunwash.gd").new()
	roads.add_child(quay)
	quay.setup(roads, {"sunwash": {"decor": delta.sunwash.decor, "residents": []}, "blocks": delta.blocks, "sites": []})
	var finishes: Array[ShaderMaterial] = []
	for kind in ["SunHouse", "SunTower", "SunArch", "SunMarket", "SunFloor", "SunPath", "DatePalm", "SunFan"]:
		var count := 0
		for batch in roads.get_children():
			if not batch is MultiMeshInstance3D or batch.multimesh.mesh != roads.library[kind]:
				continue
			count += batch.multimesh.instance_count
			var surface: ShaderMaterial = batch.material_override
			if kind in ["DatePalm", "SunFan"]:
				_check(surface.get_shader_parameter("foliage") == true, kind + " missing wind motion")
				_check(surface.get_shader_parameter("canopy") == (kind == "DatePalm"), kind + " has wrong canopy clearance")
				continue
			_check(surface in weather.surfaces and surface.get_shader_parameter("exterior_finish") == true, kind + " missed outdoor lighting")
			if kind in ["SunFloor", "SunPath"]:
				_check(surface.get_shader_parameter("dressed") == true and surface.get_shader_parameter("course") == Vector2.ZERO, kind + " needs stone without a second grout grid")
				_check(not surface.get_shader_parameter("waystone"), kind + " inherited the waystone metal mask")
			elif kind == "SunMarket":
				_check(surface.get_shader_parameter("crafted") == true, "Market awning inherited rock grain")
			else:
				_check(surface == roads._facades.Arcade, kind + " lost masonry finish")
			if surface not in finishes:
				finishes.append(surface)
		_check(count > 0, kind + " missing from Sunwash")
	_check(finishes.size() == 3, "Expected shared Sunwash masonry, stall and paving finishes")
	return finishes


func _check_witnesses(roads: Node3D) -> void:
	var relay: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_crossing.json"))
	var tones := {}
	var lit := []
	for site in relay.sites:
		if not roads.VOICES.has(site.get("emblem", site.prop)):
			continue
		site.resource = ""
		roads._station(site)
		if not site.has("emblem"):
			lit.append(site.id)
			tones[site.prop] = roads.sound_witness(site.id)
	_check(roads._witnesses.size() == 6 and tones.size() == 3, "Crossing needs three shrine and bell pairs")
	_check(tones.values().min() > 0. and tones.values().count(tones.Spring) == 1 and tones.Anvil != tones.Glowcaps, "Indistinct witness pitches")
	roads._light_witnesses(roads._witnesses.keys())
	for site in relay.sites:
		if not site.has("emblem"):
			continue
		_check(roads._witnesses[site.id].rays.visible, "Unlit solved bell " + site.id)
		_check(roads.sound_witness(site.id) == tones[site.emblem], "Mismatched bell " + site.id)
		var bell: Dictionary = roads._vault_bells[site.id]
		_check(bell.has("swing"), "Silent bell " + site.id)
		bell.shell.rotation.x = .25
	roads.still_apparatus = true
	roads._light_witnesses(lit)
	for id in roads._witnesses:
		_check(roads._witnesses[id].rays.visible == lit.has(id), "Wrong reset " + id)
		if roads._vault_bells.has(id):
			var bell: Dictionary = roads._vault_bells[id]
			_check(not bell.has("swing") and bell.shell.rotation.x == 0., "Motion continued " + id)
	roads.still_apparatus = false


func _check_streamed_weather(climate: Climate, region: Region, book: Dictionary) -> void:
	var packet := {"minute": 690, "change": 840, "look": "auto", "weather": "Rain", "place": "vale"}
	climate.update(Vector3.ZERO, "", true, false, packet)
	_check_ridge(climate, "", "Vale")
	var vale: ShaderMaterial = region.materials.Ground
	var village := _facades(region, climate.environment)
	village.append(region.materials.Boulder)
	village.append(region.materials.Boulder.next_pass)
	_check_facades(village, vale, "Vale rain")
	_check_floors(region, ["Paving"])
	_check(is_equal_approx(_terrain_layer(vale).x, 30. / 36.), "Vale road stayed dry")
	var roads := preload("res://wilderness.gd").new()
	var crossing := preload("res://frontier.gd").new()
	root.add_child(roads)
	root.add_child(crossing)
	var at := Vector3(0, 0, 160)
	packet.place = "brine"
	climate.update(at, "", true, false, packet)
	_check(_terrain_layer(vale) == Vector4.ZERO, "Vale deposits carried onto the Far Roads")
	roads.footing = region.footing
	roads.setup({"wilderness": {"x": 0, "z": 381, "w": 218, "d": 530}, "areas": []}, climate.environment)
	roads._terrain_kit()
	_check_witnesses(roads)
	var map: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_wilderness.json"))
	var cargo := {}
	for site in map.sites:
		if not site.get("wild") or site.get("prop") != "Skiff":
			continue
		site.resource = ""
		roads._station(site)
		var frame: MeshInstance3D = roads.get_node(site.id + "_cradle")
		var mesh := frame.mesh
		var origin := Vector3(site.x, 0., site.z)
		_check(frame.has_node("GroundContact"), site.id + " missing runner shadows")
		_check(mesh.get_aabb().end.x < -.7, site.id + " blocked the interaction point")
		cargo[hash(mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX])] = true
		var decks := 0
		var boarding := false
		var boats := 0
		for key in roads.batches:
			for pose: Transform3D in roads.batches[key]:
				if pose.origin.distance_to(origin) > 5.:
					continue
				if key[0] == "Planks":
					decks += 1
					if pose.origin.distance_to(origin) < 1.:
						var deck: AABB = pose * roads.library.Planks.get_aabb()
						boarding = deck.has_point(origin)
				if key[0] == "Skiff":
					boats += 1
					var hull: AABB = pose * roads.library.Skiff.get_aabb()
					_check(hull.position.y > .1 and hull.intersects(frame.transform * mesh.get_aabb()), site.id + " missing cradle support")
		_check(boarding and decks == 4 and boats == 1, site.id + " incomplete landing")
	_check(cargo.size() == 4, "Expected four different ferry loads")
	var delta: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_sunwash.json"))
	for site in map.sites + delta.sites:
		if site.get("kind") == "rest":
			site.resource = ""
			roads._station(site)
	var cookware: Array[AABB] = []
	for key in roads.batches:
		if key[0] in ["Kettle", "Ember", "Bushel"]:
			for pose: Transform3D in roads.batches[key]:
				var bounds: AABB = pose * roads.library[key[0]].get_aabb()
				for prior in cookware:
					_check(not bounds.intersects(prior), "Camp equipment overlaps " + str(bounds))
				cookware.append(bounds)
	_check(cookware.size() == 15, "Missing camp equipment")
	_check_lamp_sources(roads, 5)
	roads.still_apparatus = true
	roads.flush()
	_check(roads._outposts.fire.get_shader_parameter("still"), "Animated campfire on arrival")
	_check_floors(region, ["Paving"])
	var ground: ShaderMaterial = roads.materials.Ground
	var outposts := _facades(roads, climate.environment)
	outposts.append_array(_sunwash_finishes(roads, delta, climate.environment))
	climate.update(at, "", true, false, packet)
	_check(_terrain_layer(ground).x > .8 and ground.get_shader_parameter("wet") == 1., "Late arrival lost the current rain")
	for district in ["brine", "rowan", "clinker", "rime", "delta"]:
		packet.place = district
		var fronts: Array = book.places[district].weather
		for slot in fronts.size():
			packet.minute = slot * 180 + 30
			packet.change = slot * 180 + 120
			packet.weather = fronts[slot]
			climate.update(at, "", true, false, packet)
			var layer := _terrain_layer(ground)
			var label: String = district + " " + packet.weather
			_check_facades(outposts, ground, label)
			_check_floors(roads, ["Planks"])
			_check(climate.district == district, label + " wrong district")
			_check_ridge(climate, district, label)
			_check((layer.x > 0) == (packet.weather in ["Rain", "Storm"]), label + " rain")
			_check((layer.y > 0) == (packet.weather == "Snow"), label + " snow")
			_check((layer.z > 0) == (packet.weather == "Ash"), label + " ash")
	_check(_terrain_layer(region.materials.ExteriorWood) == Vector4.ZERO, "Road weather reached the homeland roof")
	packet.merge({"minute": 690, "change": 840, "place": "rime", "weather": "Snow"}, true)
	climate.update(at, "", true, false, packet)
	var snow := _terrain_layer(ground)
	packet.place = "clinker"
	packet.weather = "Ash"
	climate.update(at, "", true, false, packet)
	_check(_terrain_layer(ground).z > 0. and _terrain_layer(ground).y == 0., "Snow crossed into Clinker")
	packet.place = "rime"
	packet.weather = "Snow"
	climate.update(at, "", true, false, packet)
	_check(snow.y > 0. and _terrain_layer(ground) == snow, "Same-minute return lost Rime snow")
	packet.place = "vale"
	packet.weather = "Storm"
	crossing.footing = region.footing
	crossing.setup({"frontier": {"x": 480, "z": 0, "w": 160, "d": 320}, "areas": []}, climate.environment)
	for land in [roads, crossing]:
		_check(land.residents.elevation == region.footing.resident_height, "Resident footing differs from party")
	crossing._terrain_kit()
	var valley := Region.KIT.instantiate()
	var lodge: Mesh = valley.get_node("Lodge").mesh
	for landscape in [region, roads, crossing]:
		_check(landscape.library.get("Lodge") == lodge, "Lost the timber lodge in " + landscape.get_script().resource_path)
	var quarry_gate: String = preload("res://homeland_trades.gd").GATES.brin
	_check(region.library.has(quarry_gate) and region.library[quarry_gate] != lodge, "Missing separate quarry entrance")
	valley.free()
	for z in [-40., 120.]:
		crossing._route({"x": 480., "z": z, "w": 50., "d": 10.})
	crossing._route({"x": 520., "z": -40., "w": 10., "d": 50.})
	for center in [Vector3(480., 0., -40.), Vector3(520., 0., -40.)]:
		_check(absf(region.footing.sample(center) - .03) < .001, "Causeway lost the wood surface")
	var lengths := [0, 0]
	for key in crossing.batches:
		if key[0] != "Planks":
			continue
		for tile: Transform3D in crossing.batches[key]:
			var vertical := tile.origin.x > 510.
			var bounds: AABB = tile * crossing.library.Planks.get_aabb()
			var length := bounds.size.z if vertical else bounds.size.x
			_check(length >= 1.94 and length < 2.1, "Planks leave a gap in the causeway")
			lengths[int(vertical)] += 1
	_check(lengths == [25, 25], "Missing causeway planks")
	for z in [-120., 40.]:
		crossing._route({"x": 480., "z": z, "w": 50., "d": 10.})
	var islands_map: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_frontier.json"))
	for site in islands_map.sites:
		if site.prop in ["camp", "station", "watch", "signal", "forge", "bridge", "gate", "rescue"]:
			crossing._landmark(site)
	_check_lamp_sources(crossing, 49)
	_check_restored_lamps(crossing)
	_check_reef_lights(crossing, roads)
	for motif in crossing.SYMBOLS:
		crossing.place(motif, 560., 120., 1., 0.)
	crossing.flush()
	var gate: Dictionary = crossing._markers.cf15
	for arch in [gate.damaged, gate.fixed]:
		_check(arch.material_override == crossing._facades.Column, "Gate and supports use different finishes")
		_check(arch.material_override.get_shader_parameter("exterior_finish"), "Gate missed exterior lighting")
	var restored := 0
	var permanent := 0
	for board in crossing.find_children("*", "MeshInstance3D", true, false):
		if board.mesh != crossing.library.Planks:
			continue
		_check(board.material_override == crossing._bridge_finish, "Bridge board missed deck finish")
		if board.get_parent() == crossing._markers.cf13.fixed:
			restored += 1
		else:
			permanent += 1
	_check(restored == 6 and permanent == 8, "Chain bridge board count changed")
	var channel: ShaderMaterial = crossing.materials.Ground
	var islands := _facades(crossing, climate.environment)
	islands.append(gate.fixed.material_override)
	var bridge: ShaderMaterial = crossing._bridge_finish
	var lift: Vector2 = bridge.get_shader_parameter("floor_lift")
	var path: Vector2 = crossing._outdoor_floors.Planks.get_shader_parameter("floor_lift")
	_check(lift.x > path.x and lift.y < path.y, "Chain bridge inherited causeway lighting")
	_check(bridge in climate.environment.surfaces and bridge.get_shader_parameter("deck"), "Bridge lost exposed timber")
	islands.append(bridge)
	for motif in crossing.SYMBOLS:
		_check_inlay(crossing.library[motif], motif)
		var finish: ShaderMaterial = crossing._outdoor_floors[motif]
		_check(finish.get_shader_parameter("waystone"), motif + " missing metal finish")
		_check(finish.get_shader_parameter("exterior_finish") and finish.get_shader_parameter("dressed"), motif + " needs exposed cut stone")
		var count := 0
		for batch in crossing.get_children():
			if batch is MultiMeshInstance3D and batch.multimesh.mesh == crossing.library[motif]:
				_check(batch.material_override == finish, motif + " wrong inlay material")
				count += batch.multimesh.instance_count
		_check(count > 0, motif + " missing landmark")
		islands.append(finish)
	for z in [-40., 40., 120., -120.]:
		climate.update(Vector3(480, 0, z), "", true, false, packet)
		_check_facades(outposts, ground, "Left Rime")
		_check_facades(islands, channel, "Confluence")
		_check_floors(roads, ["Planks"])
		_check_floors(crossing, ["Planks", "Flag0", "Flag1", "Flag2"])
		_check(_terrain_layer(ground) == Vector4.ZERO, "Far Roads retained active snow")
		_check(_terrain_layer(channel).x == (0. if z == -120. else 1.), "Confluence storm at " + str(z))
		_check(channel.get_shader_parameter("reef_weight") == float(z == -120.), "Confluence tide at " + str(z))
	roads.free()
	crossing.free()
	print("Checked Vale, 40 Far Roads fronts and four Confluence districts")


func _terrain_layer(surface: ShaderMaterial) -> Vector4:
	return surface.get_shader_parameter("deposits")


func _screen_attackers() -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(320, 320)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color.BLACK
	camera.position = Vector3(0., 2., 6.)
	stage.add_child(camera)
	var backdrop := MeshInstance3D.new()
	var panel := QuadMesh.new()
	panel.size = Vector2(12., 4.)
	backdrop.mesh = panel
	backdrop.position.y = 2.
	stage.add_child(backdrop)
	var material := ShaderMaterial.new()
	backdrop.material_override = material
	for i in [-1, 0, 1]:
		var target := MeshInstance3D.new()
		target.mesh = SphereMesh.new()
		var paint := StandardMaterial3D.new()
		paint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		paint.albedo_color = Color.MAGENTA
		target.material_override = paint
		target.position = Vector3(i * 2.65, 2., -3.)
		stage.add_child(target)
	RenderingServer.global_shader_parameter_set("field_lead", Vector4(15., 2., 1., 1.))
	RenderingServer.global_shader_parameter_set("field_mark", Vector4(0., 2., -3., 1.))
	var out := OS.get_environment("STUDIO_OUT")
	for surface in ["ribbon_kelp", "heartwood", "wild_falls", "camp_surface", "amber_lamp", "patina", "glass", "shell_font", "bell_inlay"]:
		material.shader = load("res://" + surface + ".gdshader")
		if surface == "amber_lamp":
			material.set_shader_parameter("coals", true)
			material.set_shader_parameter("kiln", true)
		for mode in ["selected", "caster", "both", "behind", "shadow", "clear"]:
			var a := Vector4(-2.65, 2., -3., 1.)
			var b := Vector4(2.65, 2., -3., 1.)
			if mode == "behind":
				a.z = 4.
				b.z = 4.
			if mode in ["selected", "clear"]:
				a = Vector4.ZERO
			if mode in ["selected", "caster", "clear"]:
				b = Vector4.ZERO
			RenderingServer.global_shader_parameter_set("field_threat_a", a)
			RenderingServer.global_shader_parameter_set("field_threat_b", b)
			if mode == "shadow":
				camera.set_orthogonal(9., .05, 30.)
			else:
				camera.set_perspective(65., .05, 30.)
			for frame in 3:
				await RenderingServer.frame_post_draw
			var image := stage.get_texture().get_image()
			var label: String = surface + "-" + mode
			if out:
				_check(image.save_png(out.path_join(label + ".png")) == OK, label)
			var visible := []
			for x in [-2.65, 0., 2.65]:
				var point := Vector2i(camera.unproject_position(Vector3(x, 2., -3.)))
				var color := image.get_pixelv(point)
				visible.append(color.r > .85 and color.g < .15 and color.b > .85)
			print(label, " ", visible)
			_check(visible == [mode in ["caster", "both"], mode != "shadow", mode == "both"], label + " visibility")
	stage.free()


func _run() -> void:
	if "--sight" in OS.get_cmdline_user_args():
		await _screen_attackers()
		quit(int(failures > 0))
		return
	if "--wind" in OS.get_cmdline_user_args():
		await _wind_probe()
		quit(int(failures > 0))
		return
	_check_depth_limits()
	var weather := preload("res://atmosphere.gd").new()
	var climate := Climate.new()
	var camera := Camera3D.new()
	var region := Region.new()
	root.add_child(weather)
	weather.add_child(camera)
	weather.add_child(region)
	weather.setup(region, camera)
	if DisplayServer.get_name() != "headless":
		for frame in 2:
			await RenderingServer.frame_post_draw
	_check_threats(weather)
	var started := Time.get_ticks_usec()
	region.setup({"areas": [], "blocks": [], "sites": [], "vault": []}, weather)
	print("Region setup took ", Time.get_ticks_usec() - started, " us")
	_check_exterior_finish(region.materials)
	_check_vale_ground(region)
	_check_parapets(region, weather)
	root.add_child(climate)
	climate.environment = weather
	climate.add_child(climate.daylight)
	climate.add_child(climate.ground_weather)
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_origins.json"))
	var book: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_almanac.json"))
	var daylight := {}
	var skies := {}
	var terrain := {}
	for story in origins.stories:
		var id: String = story.id
		var material: ShaderMaterial = region.materials.get(id)
		if not (material and book.places.has(id) and Climate.PALETTES.has(id) and climate.daylight.LIGHT.has(id)):
			_check(false, id + " missing starter surface, climate, sun bearing or almanac entry")
			continue
		_check(material not in terrain.values(), id + " shares a mutable weather surface")
		terrain[id] = material
		_check(not material.get_shader_parameter("exterior_finish"), id + " terrain inherited exterior finish")
		_check(material.get_meta("homeland") == id and material in weather.surfaces, id + " detached paving")
		_check(material.get_shader_parameter("ground") and material.get_shader_parameter("habitat") > 0, id + " missing terrain")
		for texture in ["geology", "lithic", "cleft", "moraine", "scatter", "grain"]:
			_check(material.get_shader_parameter(texture) is Texture2D, id + " missing " + texture)
		var fronts: Array = book.places[id].weather
		_check(fronts.size() == 8, id + " incomplete weather cycle")
		for slot in fronts.size():
			var front: String = fronts[slot]
			var report := {"minute": slot * 180 + 30, "change": slot * 180 + 120, "look": "auto", "weather": front, "place": id}
			climate.update(Vector3.ZERO, id, true, false, report)
			var label := "%s %s %d " % [id, front, slot]
			_check(climate.active == id and climate.daylight.key[2] == front, label + "wrong weather")
			_check(weather.sun.light_energy > 0 and weather.sky.fog_density > 0, label + "unlit or missing haze")
			_check(weather.backdrop.get_shader_parameter("horizon") == weather.sky.fog_light_color, label + "sky seam")
			var base := .68 if id == "fenn" else 1.
			var day_fill: bool = weather.current == 1 and RenderingServer.get_current_rendering_method() == "gl_compatibility"
			var opacity: float = Climate.COMPATIBILITY_DAY_SHADOWS.get(id, base) if day_fill else base
			_check(is_equal_approx(weather.sun.shadow_opacity, opacity), label + "outdoor shadows")
			if id in Climate.COMPATIBILITY_DAY_SHADOWS:
				climate.update(Vector3.ZERO, id, true, true, report)
				_check(is_equal_approx(weather.sun.shadow_opacity, base), label + "indoor shadows")
				climate.update(Vector3.ZERO, id, true, false, report)
				_check(is_equal_approx(weather.sun.shadow_opacity, opacity), label + "leaving shelter")
			_check(weather.shelf.visible == (id == "fenn"), label + "reef shelf")
			_check_ridge(climate, id, label)
			_check(weather.backdrop.get_shader_parameter("kiln_weight") == float(id == "rook"), label + "kiln sky")
			_check(material.get_shader_parameter("reef_weight") == float(id == "fenn"), label + "underwater lighting")
			_check(climate.daylight.emitting == (front in ["Storm", "Rain", "Ash", "Swell", "Snow"]), label + "precipitation")
			_check((weather.sky.adjustment_color_correction != null) == Climate.GRADES.has(id), label + "grade leaked")
			if id != "fenn":
				var layer: Vector4 = material.get_shader_parameter("deposits")
				_check(layer.is_finite(), label + "invalid deposits")
				if front == "Snow":
					_check(layer.y > 0, label + "missing snow")
				elif front == "Ash":
					_check(layer.z > 0, label + "missing ash")
				elif front in ["Storm", "Rain"]:
					_check(layer.x > 0, label + "missing rain")
			_check_camera(climate, weather.sky, id)
			var wind: float = material.get_shader_parameter("wind_strength")
			_check(wind > 0 and (wind > 1.) == (front in ["Rain", "Storm", "Swell"]), label + "wrong wind")
			climate.update(Vector3.ZERO, id, true, true, report)
			_check(not climate.daylight.visible, label + "weather inside shelter")
			climate.update(Vector3.ZERO, id, true, false, report)
			_check(climate.daylight.visible, label + "weather missing after leaving shelter")
			samples += 1
		var noon := {"minute": 720, "look": "sun", "weather": "Fair", "place": id}
		climate.update(Vector3.ZERO, id, true, false, noon)
		daylight[weather.sun.rotation_degrees] = true
		skies[weather.sky.fog_light_color] = true
		var sun := weather.sun.light_energy
		var noon_fill := weather.sky.ambient_light_energy
		noon.look = "moon"
		climate.update(Vector3.ZERO, id, true, false, noon)
		_check(weather.sun.light_energy < sun, id + " missing night transition")
		var ratio := weather.sky.ambient_light_energy / noon_fill
		if id == "kest":
			_check(ratio > 1.5 and ratio < 1.7, "Forest shade should keep detail after dusk")
		else:
			_check(ratio > .74 and ratio < .78, id + " unexpected ambient light at night")
		noon.look = "sun"
		climate.update(Vector3.ZERO, id, true, false, noon)
		_check(is_equal_approx(weather.sky.ambient_light_energy, noon_fill), id + " retained night lighting")
	var count: int = origins.stories.size()
	_check(count >= 9 and skies.size() == count and daylight.size() == count, "Missing distinct daylight or horizon")
	_check(samples == count * 8, "Missed regional weather samples")
	_check_caverns(climate)
	_check_crossings(climate, region.materials)
	_check_road_crossings(climate, book)
	_check_streamed_weather(climate, region, book)
	climate.free()
	weather.free()
	print(RenderingServer.get_current_rendering_method(), " climate regions ", count, ", samples ", samples, ", failures ", failures)
	quit(int(failures > 0))
