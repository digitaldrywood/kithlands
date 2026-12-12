extends RefCounted
## Support reactions have their own presentation clock. A mend can accompany
## a damaging strike, including self-heals, without restarting the attack.

var weight := 0.
var spine := Vector3.ZERO
var hips := Vector3.ZERO
var nod := 0.
var release := 0.
var lead := Vector3.ZERO
var free := Vector3.ZERO
var swivel := 0.
var grip := 0.
var pronation := 0.
var _time := 1.
var _guard := false


func start(brace: bool) -> void:
	# A single cast can emit a mend for each party member.
	if _time < 1.:
		return
	_time = 0.
	_guard = brace


func advance(dt: float, available: float, career: String) -> void:
	if _time >= 1.:
		return
	_time = minf(1., _time + dt / (.75 if _guard else .68))
	# Plant first. The fingers and eyes follow the chest into recovery.
	var set_weight := smoothstep(0., .22, _time) * (1. - smoothstep(.55, .96, _time))
	weight = smoothstep(.035, .30, _time) * (1. - smoothstep(.56, 1., _time)) * available
	var reach := smoothstep(.23, .52, _time)
	var load := set_weight * available
	if _guard:
		_brace(career, reach, load)
	else:
		_mend(career, reach, load)


func _brace(career: String, reach: float, load: float) -> void:
	# Keep the off-hand high. The shield absorbs the recoil before the
	# shoulder and pelvis settle back above both planted soles.
	var check := smoothstep(.26, .36, _time) * (1. - smoothstep(.36, .64, _time))
	var depth := .105
	lead = Vector3(-.35, -1.12, .36)
	free = Vector3(-.31, -1.25, .12)
	swivel = 1.12
	match career:
		"Stonebreaker":
			depth = .155
			lead = Vector3(-.13, -.91, .53)
			free = Vector3(-.57, -.97, .16)
			swivel = 1.18
		"Dusk Knight":
			depth = .085
			lead = Vector3(-.61, -.94, .2)
			free = Vector3(-.29, -1.36, .10)
			swivel = .96
	free.x += .31 * check
	free.y -= .42 * check
	spine = Vector3(.13 - .11 * check, -.24 + .14 * reach, .064) * load
	hips = Vector3(-.042, -depth - .024 * check, .051 - .096 * check) * load
	nod = (.087 - .11 * reach) * weight
	grip = -.09 * reach
	pronation = -.87
	release = 0.


func _mend(career: String, reach: float, load: float) -> void:
	# Gather a spark close to the chest, then lift or offer it. The main
	# hand can retain a long prop throughout the free-hand gesture.
	var collect := Vector3(-.38, -1.56, .26)
	var offer := Vector3(-1.38, -.44, .61)
	var bend := .084
	lead = Vector3(.04, -.66, .39)
	swivel = .38
	match career:
		"Field Alchemist":
			# Tip the flask before extending the opposite arm.
			lead = Vector3(-.95, -.57, .28).lerp(Vector3(-.32, -.74, .5), reach)
			offer = Vector3(-1.58, -.31, .27)
			swivel = .17
		"Fen Druid":
			# Scoop low and lift, knees rising with the unfurling hand.
			collect = Vector3(-.74, -.34, .48)
			offer = Vector3(-1.71, -.42, .71)
			bend = .24
			lead = Vector3(-.45, -.18, .51)
			swivel = .56
	free = collect.lerp(offer, reach)
	spine = Vector3(lerpf(bend, -.08, reach), -.17 + .35 * reach, -.048) * load
	hips = Vector3(.036 - .08 * reach, -.017 - bend * .47 * (1. - reach), .03) * load
	nod = (.27 - .38 * reach) * weight
	grip = -.28 + .63 * reach
	release = reach
	pronation = .16 * reach
