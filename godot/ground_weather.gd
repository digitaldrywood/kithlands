extends Node
## Transient layers on each homeland's exposed ground. Use the expedition
## clock, never the player's wall clock or the frame count. No save fields.
var _layers := {}
var _terrain := {}
var _indexed := 0
var _active_zone := ""
var _exteriors: Array[ShaderMaterial] = []
var _active: ShaderMaterial
var _current := Vector4.ZERO
var _target := Vector4.ZERO
var _start := Vector4.ZERO
var _time := 0.


func _ready() -> void:
	set_process(false)


# X is wet soil, Y is new powder over the permanent ice, Z is loose ash.
# The road clears before the banks. Thaw water remains after the snow fades.
static func advance(layer: Vector3, front: String, minutes: float) -> Vector3:
	var rain := front in ["Storm", "Rain"]
	var drying := 42. if front == "Breeze" else 71. if front == "Mist" else 56.
	var thaw := 30. if rain else 128. if front == "Mist" else 88.
	var snow := move_toward(
		layer.y, float(front == "Snow"), minutes / (72. if front == "Snow" else thaw)
	)
	var ash := move_toward(
		layer.z, float(front == "Ash"), minutes / (64. if front == "Ash" else drying)
	)
	var wet := move_toward(
		layer.x, float(rain), minutes / ((18. if front == "Storm" else 36.) if rain else drying)
	)
	if snow < layer.y:
		# Only dry for time left after the last powder melts.
		var melted := layer.y - snow
		wet = maxf(
			wet,
			clampf(1.4 * melted + layer.x, 0., .82) - maxf(0., minutes - melted * thaw) / drying
		)
	return Vector3(wet, snow, ash)


func register_surfaces(surfaces: Array) -> bool:
	if _indexed == surfaces.size():
		return false
	for index in range(_indexed, surfaces.size()):
		var material: ShaderMaterial = surfaces[index]
		if material.has_meta("homeland"):
			_terrain[material.get_meta("homeland")] = material
		elif material.has_meta("exterior"):
			_exteriors.append(material)
		elif material.get_shader_parameter("ground"):
			if material.get_shader_parameter("vale"):
				_terrain["vale"] = material
			match material.get_shader_parameter("streamed_ground"):
				1:
					_terrain["confluence"] = material
				2:
					_terrain["roads"] = material
	_indexed = surfaces.size()
	return true


func observe(surfaces: Array, zone: String, front: String, report: Dictionary, shared := "") -> void:
	register_surfaces(surfaces)
	var surface: ShaderMaterial = _terrain.get(shared if shared else zone)
	var place := "vale" if shared == "confluence" else zone
	if zone == "fenn" or report.get("place", place) != place:
		surface = null
	if _active and _active != surface:
		if _active.has_meta("homeland"):
			_write_exteriors(Vector4.ZERO)
		else:
			_write(Vector4.ZERO)
	if not surface:
		_active = null
		_active_zone = ""
		set_process(false)
		return
	if shared == "confluence":
		zone = shared + "_" + zone
	var switched := surface != _active or zone != _active_zone
	var clock := int(report.get("day", 1)) * 1440 + int(report.minute)
	var state: Dictionary = _layers.get(zone, {})
	var automatic: bool = report.get("look", "") in ["", "auto"]
	# Previewing a downpour cannot wet the expedition,
	# nor can previewing noon melt a snowbank.
	var gap := clock - int(state.get("clock", clock))
	if state.is_empty() or gap < 0 or gap >= 180:
		# Join an existing front in progress. At midnight change may be
		# truncated, so avoid guessing an age for that short watch.
		var change := int(report.get("change", 0))
		gap = clampi(180 - change + int(report.minute), 0, int(report.minute)) if change > 0 else 0
		state = {"layer": Vector3.ZERO, "clock": clock}
		_layers[zone] = state
	elif (
		gap == 0
		and state.get("front") == front
		and state.get("automatic") == automatic
		and not switched
	):
		return
	if automatic and state.get("automatic", true):
		# A short rest can span a boundary. Apply the observed remainder
		# of the previous front before advancing the newly reported one.
		var prior := clampi(int(state.get("boundary", 0)) - int(state.clock), 0, gap)
		if prior > 0 and clock >= int(state.boundary):
			state.layer = advance(state.layer, state.front, prior)
			gap -= prior
		state.layer = advance(state.layer, front, gap)
	var end := int(report.get("change", 0))
	state.boundary = clock - int(report.minute) + (1440 if end == 0 else end)
	state.clock = clock
	state.front = front
	state.automatic = automatic
	var layer: Vector3 = state.layer if automatic else Vector3.ZERO
	var goal := Vector4(
		layer.x, layer.y, layer.z, .22 if automatic and front in ["Rain", "Storm"] else 0.
	)
	if switched or not automatic or gap > 1:
		_active_zone = zone
		_active = surface
		_target = goal
		_write(goal)
		set_process(false)
	elif goal != _target:
		# Switch the sky baseline immediately, interpolate only the deposits.
		if goal.w != _current.w:
			_write(Vector4(_current.x, _current.y, _current.z, goal.w))
		_start = _current
		_target = goal
		_time = 0.
		set_process(true)


# Interpolate changed samples on terrain and exterior materials. At most ten
# updates per second per material, none on a settled front.
func _process(delta: float) -> void:
	var last := floori(_time * 10.)
	_time += delta
	if _time >= 1.:
		_write(_target)
		set_process(false)
	elif floori(_time * 10.) != last:
		_write(_start.lerp(_target, _time))


func _write(value: Vector4) -> void:
	_current = value
	_active.set_shader_parameter("deposits", value)
	if _active.has_meta("homeland"):
		_write_exteriors(value)
	elif _active.has_meta("exposed"):
		for material in _active.get_meta("exposed"):
			material.set_shader_parameter("deposits", value)


func _write_exteriors(value: Vector4) -> void:
	for material in _exteriors:
		material.set_shader_parameter("deposits", value)
