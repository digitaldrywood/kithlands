extends RefCounted
## Presentation only. Explicit resolution and shadow switches remain independent.
## Stable indices stored by the preferences endpoint.
enum Level { PERFORMANCE, HIGH, ULTRA }
const LABELS := ["Performance", "High", "Ultra"]
const FAR_PLANES := [36., 42., 112.]
const LEAN := &"kithlands_lean"
const SCATTER := &"kithlands_scatter"
const SHIMMER := &"kithlands_shimmer"


static func recommended() -> int:
	if OS.has_feature("mobile"):
		return Level.PERFORMANCE
	if OS.has_feature("macos") or OS.has_feature("web") or RenderingServer.get_current_rendering_method() != "forward_plus":
		return Level.HIGH
	return Level.ULTRA


# Caldera is streamed. It can appear before or after the settings request.
static func bind_caldera(surface: Node3D) -> void:
	if not surface.is_inside_tree():
		surface.tree_entered.connect(bind_caldera.bind(surface), CONNECT_ONE_SHOT)
		return
	surface.add_to_group(SHIMMER)
	surface.set_shimmer(surface.get_viewport().get_meta(SHIMMER, not OS.has_feature("mobile")))


static func lean_surface(view: Viewport) -> bool:
	return view.get_meta(LEAN, OS.has_feature("mobile"))


# The terrain contact mask already shades these flat, close-to-ground details.
static func bind_scatter(detail: GeometryInstance3D) -> void:
	if not detail.is_inside_tree():
		detail.tree_entered.connect(bind_scatter.bind(detail), CONNECT_ONE_SHOT)
		return
	detail.add_to_group(SCATTER)
	if lean_surface(detail.get_viewport()):
		detail.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF


static func homeland_depth(level: int, land: String, camera: Transform3D) -> float:
	var base: float = FAR_PLANES[level]
	if level == Level.ULTRA or land not in ["rook", "mira", "kest", "vara"]:
		return base
	var overhead := smoothstep(.23, .54, camera.basis.z.y)
	return lerpf(FAR_PLANES[Level.ULTRA], base, overhead)


static func cavern_depth(level: int, camera: Transform3D, focus: Vector3, walls: Array[AABB]) -> float:
	var depth: float = FAR_PLANES[level]
	if level == Level.ULTRA:
		return depth
	var forward := -camera.basis.z
	for wall in walls:
		if wall.grow(1.).has_point(focus):
			var farthest := wall.get_support(forward)
			depth = maxf(depth, forward.dot(farthest - camera.origin) + 1.)
	return depth


static func apply(game: Node, values: Dictionary) -> void:
	var view := game.get_viewport()
	var level := int(values.graphics)
	var full := level == Level.ULTRA
	var lean := level == Level.PERFORMANCE
	var forward := RenderingServer.get_current_rendering_method() == "forward_plus"
	var weather: Node3D = game.weather
	var sky: Environment = weather.sky
	var sun: DirectionalLight3D = weather.sun
	# Keep the HUD at native scale and out of the 3D glow pass.
	view.scaling_3d_scale = [1., .85, .7][int(values.resolution)]
	view.mesh_lod_threshold = [3.5, 2., 1.][level]
	view.msaa_3d = Viewport.MSAA_2X if full and forward else Viewport.MSAA_DISABLED
	game.camera.far = FAR_PLANES[level]
	sun.shadow_enabled = values.shadows == 0
	sun.directional_shadow_max_distance = [18., 24., 32.][level]
	sun.directional_shadow_mode = (
		DirectionalLight3D.SHADOW_PARALLEL_4_SPLITS if full
		else DirectionalLight3D.SHADOW_ORTHOGONAL
	)
	sun.light_angular_distance = .65 if full and forward else 0.
	sky.ssao_enabled = full and forward
	sky.glow_enabled = not lean
	# Compatibility has a simpler, low-dynamic-range bloom filter. Reserve
	# the shoulder for lamps, coals and phosphorescent tips.
	sky.glow_hdr_threshold = 1. if forward else .87
	sky.glow_hdr_scale = 2. if forward else .72
	sky.glow_intensity = (.31 if full else .22) if forward else (.25 if full else .17)
	var motion := int(values.motion) == 0
	weather.motes.emitting = motion
	var shimmer := motion and not lean and (full or not OS.has_feature("mobile"))
	view.set_meta(LEAN, lean)
	for detail in view.get_tree().get_nodes_in_group(SCATTER):
		if detail.get_viewport() == view:
			detail.cast_shadow = (
				GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
				if lean
				else GeometryInstance3D.SHADOW_CASTING_SETTING_ON
			)
	view.set_meta(SHIMMER, shimmer)
	for surface in view.get_tree().get_nodes_in_group(SHIMMER):
		if surface.get_viewport() == view:
			surface.set_shimmer(shimmer)
