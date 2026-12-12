extends RefCounted
## Interpolate the latest confirmed segment without predicting beyond its end.
## Fewer snapshots arrive during a slow frame or a delayed request. Measuring
## their cadence separately from movement keeps a stationary start responsive.
var _end := Vector3.ZERO
var _origin := Vector3.ZERO
var _elapsed := 0.
var _since_packet := 0.
var _period := .1
var _duration := .1
var _previous_period := .1
var _first := true


func reset(at: Vector3) -> void:
	_end = at
	_origin = at
	_elapsed = 0.
	_since_packet = 0.
	_first = true


func sample() -> void:
	if _since_packet > .046 and _since_packet < .54:
		var rate := .48 if _since_packet > _period else .32
		var span := clampf(_since_packet, .067, .36)
		if absf(_previous_period - span) < .006:
			rate = 1.
		_previous_period = span
		_period = lerpf(_period, span, rate)
	_since_packet = 0.


func advance(at: Vector3, target: Vector3, dt: float) -> Vector3:
	_since_packet += dt
	if target != _end:
		_first = _elapsed > _duration * 1.65
		_elapsed = 0.
		_duration = _period
		_origin = at
		_end = target
	_elapsed += dt
	if at == target or _elapsed >= _duration:
		return target
	var u := _elapsed / _duration
	# Match the incoming speed at the end of the first step.
	if _first:
		u = u * u * (2. - u)
	return _origin.lerp(target, u)
