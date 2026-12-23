extends RefCounted
## Interpolate the latest confirmed segment without predicting beyond its end.
## Fewer snapshots arrive during a slow frame or a delayed request. Measuring
## their cadence separately from movement keeps a stationary start responsive.
const WINDOW := 6
const MIN_INTERVAL := .046
const MIN_SEGMENT := .067
const MAX_INTERVAL := .4

var _end := Vector3.ZERO
var _origin := Vector3.ZERO
var _elapsed := 0.
var _since_packet := 0.
var _period := .1
var _duration := 0.
var _previous_period := .1
var _ease := 1.
var _interval := 0.
var _previous := Vector2.ZERO
var _gaps: Array[float] = []
var _history: Array[Vector2] = []


func reset(at: Vector3) -> void:
	_end = at
	_origin = at
	_duration = 0.
	_elapsed = 0.
	_since_packet = 0.
	_ease = 1.
	_interval = 0.
	_previous = Vector2.ZERO
	_history.clear()
	_gaps.clear()
	_period = .1
	_previous_period = .1


func sample() -> void:
	_interval = _since_packet
	if _since_packet > MIN_INTERVAL and _since_packet < .54:
		var rate := .48 if _since_packet > _period else .32
		var span := clampf(_since_packet, MIN_SEGMENT, .36)
		if absf(_previous_period - span) < .006:
			rate = 1.
		_previous_period = span
		_period = lerpf(_period, span, rate)
	_since_packet = 0.


func advance(at: Vector3, target: Vector3, dt: float) -> Vector3:
	_since_packet += dt
	if target != _end:
		var starting := _duration == 0. or _elapsed > _duration * 1.65
		_elapsed = 0.
		_duration = _span(at, target, starting)
		if not starting:
			_duration += minf(.024, _duration * .2) * _ease
		_origin = at
		_end = target
	_elapsed += dt
	if at == target or _elapsed >= _duration:
		return target
	var u := _elapsed / _duration
	# Match the incoming speed at the end of the first step.
	u = lerpf(u, u * u * (2. - u), _ease)
	return _origin.lerp(target, u)


# Estimate speed over a short straight stretch. A shorter response interval
# need not mean a faster hero. Keep a little confirmed distance in reserve
# so that a late response doesn't turn a run into repeated stop poses.
func _span(at: Vector3, target: Vector3, starting: bool) -> float:
	var step := Vector2(target.x - _end.x, target.z - _end.z)
	var distance := step.length()
	var alignment := step.normalized().dot(_previous.normalized())
	_previous = step
	_ease = 1. if starting else smoothstep(.35, 1., -alignment)
	if starting or _interval < .001 or _interval > MAX_INTERVAL or distance < .001:
		_history.clear()
		_gaps.clear()
		return _period
	_gaps.append(_interval)
	if _gaps.size() > WINDOW:
		_gaps.pop_front()
	var remaining := Vector2(target.x - at.x, target.z - at.z).length()
	var total := Vector2.ZERO
	var low: float = _gaps.min()
	var high: float = _gaps.max()
	for pair in _history:
		total += pair
	# Respond immediately to a switch between running and precision walking.
	if total.y > 0.:
		var ratio := distance * total.y / (_interval * total.x)
		var reliable_interval := _interval >= MIN_INTERVAL or _history.size() >= 2
		if reliable_interval and (ratio < .43 or ratio > 2.3):
			_history.clear()
			_history.append(Vector2(distance, _interval))
			return clampf(high, _period, _period + .065)
	var current := Vector2(distance, _interval)
	var count := _history.size() + 1
	_history.append(current)
	if count >= WINDOW:
		_history.pop_front()
	if total.y == 0. or (high - low < .006 and remaining <= distance + .0001):
		return clampf(high, _period, _period + .065)
	total += current
	var moving_time := remaining * total.y / total.x
	# With stable timing, gradually spend any spare distance. Allow up to
	# 65 ms of margin for jitter without extending isolated stops indefinitely.
	var reserve := minf(.065, (high - low) * .9)
	var ideal := total.y / count + reserve
	var adjustment := clampf((moving_time - ideal) * 2., -.2, .24)
	var floor_time := MIN_INTERVAL
	if high - low > .006 or alignment < .5 or low < MIN_INTERVAL:
		floor_time = clampf(high, MIN_INTERVAL, _period + .065)
	return clampf(moving_time / (1. + adjustment), floor_time, minf(MAX_INTERVAL, _period + .105))
