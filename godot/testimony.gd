extends "res://job_props.gd"

const SHALE := "354061"
const RIME := "8dbbe3"
const SNOW := "e1f6ff"
const BRASS := "dca460"
const PIPE := "bc6742"
const INK := "21233e"
const GUARDS := {"testimony_arch": 1, "testimony_steps": 2}
const MASKS := {"testimony_dais": 1, "testimony_cell": 2}
const BEARINGS := ["North", "East", "South", "West"]
var accounts := {}
var traces := {}
var clasp: MeshInstance3D
var dial: MeshInstance3D
var echo: MeshInstance3D
var cracks: MeshInstance3D
var linen: MeshInstance3D
var grille: MeshInstance3D


static func cue(v: Dictionary) -> String:
	if v.get("freed", false):
		return "Tor can speak"
	if v.get("quiet", false):
		return "Listen at the prisoner’s mask"
	if v.get("exposed", false):
		return "Dodge the reflected bolts"
	if int(v.get("masks", 0)) == 3:
		return "Mirror · " + BEARINGS[posmod(int(v.get("angle", 0)), 4)]
	if float(v.get("delay", 0)) > 0:
		return "Listen · %.1f s" % v.delay
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	if id in GUARDS:
		var bit: int = GUARDS[id]
		prop.position.x += -1. if bit == 1 else 1.
		c.beam(Vector3.ZERO, Vector3.UP*.91, .19, SHALE, .14, 8)
		c.beam(Vector3.UP*.91, Vector3.UP*1.04, .23, BRASS, .24, 8)
		c.beam(Vector3.UP*1.04, Vector3.UP*1.4, .21, RIME, .17, 8)
		c.beam(Vector3.UP*1.4, Vector3.UP*1.7, .25, SHALE, .012, 8)
		var record := Carving.new(id)
		record.slab(Vector3(0,.75,.17), Vector3(.29,.42,.035), SNOW)
		record.beam(Vector3(0,.83,.17), Vector3(0,.83,.22), .08, "b63b36")
		accounts[bit] = _part(prop, record, mat)
	elif id in MASKS:
		_mask(c, prop, mat, MASKS[id])
	elif id == "testimony_mirror":
		_mirror(c, prop, mat)
	elif id == "testimony_board":
		c.slab(Vector3.UP*.85, Vector3(1.55,.14,.84), "61414d")
		for side in [-1., 1.]:
			c.slab(Vector3(side*.54,.41,0), Vector3(.17,.82,.65), SHALE)
			c.beam(Vector3(side*.32,.98,-.23), Vector3(side*.32,.98,.28), .072, "f3d4a5")
		c.slab(Vector3.UP*.935, Vector3(.64,.024,.49), "f3d4a5")
		c.beam(Vector3(.57,.92,0), Vector3(.57,1.1,0), .096, INK)
		c.beam(Vector3(.57,1,0), Vector3(.76,1.5,-.04), .014, SNOW, .049)
	elif id == "testimony_loom":
		c.slab(Vector3.UP*.43, Vector3(.95,.86,.57), SHALE)
		for x in [-.54,.54]:
			c.slab(Vector3(x,.78,0), Vector3(.1,1.56,.18), "764657")
			c.beam(Vector3(x-.12,1.42,0), Vector3(x+.12,1.42,0), .09, BRASS)
		c.slab(Vector3.UP*1.17, Vector3(.96,.69,.035), SNOW)
		for side in [-1.,1.]:
			c.beam(Vector3(side*.22,1.1,.022),Vector3(side*.22,1.31,.022),.093,RIME,.145)
		var clamp := Carving.new(id)
		for side in [-1.,1.]:
			clamp.slab(Vector3(side*.42,0,.08), Vector3(.09,.6,.12), BRASS)
		clasp = _part(prop, clamp, mat)
		clasp.position.y = 1.19
	else:
		prop.queue_free()
		return
	_commit(prop, c, mat)


func _mask(c: Carving, prop: Node3D, mat: Material, bit: int) -> void:
	var judge := bit == 1
	var enamel := SNOW if judge else RIME
	c.beam(Vector3.ZERO, Vector3.UP*.24, .47, SHALE, .34, 10)
	c.beam(Vector3.UP*.24, Vector3.UP*1.46, .16, SHALE, .1)
	c.beam(Vector3.UP*1.1, Vector3.UP*1.56, .13 if judge else .24, enamel, .36, 12)
	c.beam(Vector3.UP*1.56, Vector3.UP*1.78, .36, enamel, .18, 12)
	for side in [-1.,1.]:
		c.slab(Vector3(.142*side,1.55,.303), Vector3(.186,.061,.052), INK, side*.3, side*.19)
		c.beam(Vector3(side*.26,1.63,.13), Vector3(side*.45,2.04,.02), .112, BRASS, .01)
	c.beam(Vector3(0,1.39,.39), Vector3(0,1.6,.32), .073, BRASS, .031)
	if judge:
		for i in 3:
			var p := Vector3(.063*(i-1),1.27,.19)
			c.beam(p, p+Vector3.BACK*.054, .028, INK, .028, 8)
	else:
		c.beam(Vector3(0,1.24,.23),Vector3(0,1.13,.48),.09,PIPE)
		c.beam(Vector3(0,1.13,.48),Vector3(1.18,1.13,.48),.09,PIPE)
		c.beam(Vector3(1.18,1.13,.48),Vector3(1.18,0,.48),.09,PIPE)
		var bars := Carving.new("grille")
		for i in 3:
			bars.slab(Vector3((i-1)*.135,1.23,.403),Vector3(.045,.34,.05),INK)
		grille = _part(prop,bars,mat)
	var trace := Carving.new("matching_print")
	trace.beam(Vector3.UP*.24,Vector3.UP*.31,.35,BRASS,.34,10)
	trace.beam(Vector3.UP*1.78,Vector3.UP*1.99,.117,"76ebe9",.01)
	traces[bit] = _part(prop, trace, mat)


func _mirror(c: Carving, prop: Node3D, mat: Material) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*.19,1.16,SHALE,1.05,24)
	c.beam(Vector3.UP*.19,Vector3.UP*.23,1.05,BRASS,1.05,24)
	c.beam(Vector3.UP*.23,Vector3.UP*.28,.99,INK,.99,24)
	for side in [-1.,1.]:
		c.beam(Vector3(side*.75,.25,0),Vector3(side*.69,1.65,0),.16,SHALE,.07)
		c.beam(Vector3(side*.68,1.64,0),Vector3(side*.86,1.64,0),.132,BRASS)
	var origin := Vector3.UP*1.65
	for i in 24:
		var a := TAU*i/24.
		var b := TAU*(i+1)/24.
		var start := origin + Vector3(.69*cos(a),1.09*sin(a),0)
		var end := origin + Vector3(.69*cos(b),1.09*sin(b),0)
		c.beam(start,end,.068,BRASS,.068,6)
		for face in [-1.,1.]:
			var middle: Vector3 = origin + Vector3.BACK*.125*face
			var glaze: String = ["699dcf","a9d9e4","5d80b4","c0e5fd"][i/6]
			if face > 0:
				c.quad(middle,end,start,middle,glaze)
			else:
				c.quad(middle,start,end,middle,glaze)
	c.beam(Vector3.UP*2.76,Vector3.UP*2.96,.134,RIME,.012)
	var pointer := Carving.new("compass")
	pointer.beam(Vector3.UP*.33,Vector3(0,.33,-.65),.048,BRASS)
	pointer.beam(Vector3(0,.33,-.64),Vector3(0,.33,-1.03),.18,SNOW,.01,5)
	dial = _part(prop,pointer,mat)
	var pulse := Carving.new("answer")
	for side in [-.16,.16]:
		pulse.arch(Vector3(0,0,side),.42,.032,.065,[SNOW],20,TAU)
	echo = _part(prop,pulse,mat)
	echo.position = origin
	var fault := Carving.new("fracture")
	for side in [-1.,1.]:
		var p: Vector3 = origin+Vector3.BACK*.14*side
		fault.beam(p,p+Vector3(.29,.37,0),.028,INK)
		fault.beam(p+Vector3(.29,.37,0),p+Vector3(.11,.85,0),.025,INK,.008)
		fault.beam(p,p+Vector3(-.32,-.76,0),.026,INK,.008)
		fault.beam(p,p+Vector3(.54,-.24,0),.022,INK,.008)
	cracks = _part(prop,fault,mat)
	var slip := Carving.new("linen")
	slip.slab(Vector3(-.47,1.1,0),Vector3(.19,.86,.21),SNOW)
	linen = _part(prop,slip,mat)


func refresh(v: Dictionary, still: bool) -> void:
	for bit in accounts:
		accounts[bit].visible = bool(int(v.get("guards",0)) & bit)
	for bit in traces:
		traces[bit].visible = bool(int(v.get("masks",0)) & bit)
	if clasp:
		clasp.scale.x = 1. if v.get("fixed",false) else 1.32
	if grille:
		grille.visible = not v.get("freed",false)
	if dial:
		dial.rotation.y = -PI*.5*float(v.get("angle",0))
		cracks.visible = v.get("exposed",false) or v.get("quiet",false) or v.get("freed",false)
		linen.visible = v.get("heard",false) and not v.get("fixed",false)
		echo.visible = v.get("delay",0.) > 0
		if echo.visible:
			var wave := 1. if still else .47+.87*fmod(float(v.delay)*1.4,1.)
			echo.scale = Vector3(wave, wave*1.34, 1.)
