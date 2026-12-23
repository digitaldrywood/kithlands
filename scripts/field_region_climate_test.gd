extends SceneTree

const Climate := preload("res://field_climate.gd")
const Region := preload("res://region.gd")
const Profile := preload("res://graphics_profile.gd")

var failures := 0
var samples := 0


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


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
	for kind in ["ExteriorWood", "ExteriorRock", "ExteriorDeck", "Furnace", "Conservatory"]:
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


func _run() -> void:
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
	var started := Time.get_ticks_usec()
	region.setup({"areas": [], "blocks": [], "sites": []}, weather)
	print("Region setup took ", Time.get_ticks_usec() - started, " us")
	_check_exterior_finish(region.materials)
	_check_vale_ground(region)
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
			if id == "rook":
				var incoming: Vector3 = weather.backdrop.get_shader_parameter("ash_light")
				_check(incoming.normalized().dot(weather.sun.transform.basis.z) > .999, label + "detached ridge light")
				_check(incoming.length() <= 1.001 and incoming.length() > .1, label + "invalid ridge intensity")
			_check(weather.backdrop.get_shader_parameter("kiln") == (id == "rook"), label + "kiln sky")
			_check(material.get_shader_parameter("submerged") == (id == "fenn"), label + "underwater lighting")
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
		if id == "kest" and RenderingServer.get_current_rendering_method() == "gl_compatibility":
			_check(ratio > .90 and ratio < 1., "Forest shade should keep detail after dusk")
		else:
			_check(ratio > .74 and ratio < .78, id + " unexpected ambient light at night")
		noon.look = "sun"
		climate.update(Vector3.ZERO, id, true, false, noon)
		_check(is_equal_approx(weather.sky.ambient_light_energy, noon_fill), id + " retained night lighting")
	var count: int = origins.stories.size()
	_check(count >= 9 and skies.size() == count and daylight.size() == count, "Missing distinct daylight or horizon")
	_check(samples == count * 8, "Missed regional weather samples")
	climate.free()
	weather.free()
	print(RenderingServer.get_current_rendering_method(), " climate regions ", count, ", samples ", samples, ", failures ", failures)
	quit(int(failures > 0))
