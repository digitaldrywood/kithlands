extends "res://job_props.gd"

const SEA := "427877"
const FOAM := "8cf3ea"
const BRASS := "daa349"
const PEARL := "ffe8bc"
const TIMBER := "81452e"
const STOPS := ["side_refrain_bass","side_refrain_bell","side_refrain_pipe"]
const VENTS := ["side_siphon_west","side_siphon_north","side_siphon_east","side_siphon_south"]
static var songs := {}
var props := {}
var skiff: MeshInstance3D
var lamps := {}
var voices := {}
var vents := {}
var signs := {}
var horn: MeshInstance3D
var crest: MeshInstance3D
var sound: AudioStreamPlayer3D
var previous := ""


static func _note(n: int) -> AudioStreamWAV:
	if not n in songs:
		var hz := [146.83,220.,293.66]
		var wave := AudioStreamWAV.new()
		wave.mix_rate = 16000
		wave.format = AudioStreamWAV.FORMAT_16_BITS
		var data := PackedByteArray()
		data.resize(35200)
		for i in 17600:
			var t := float(i)/16000.
			var a: float = TAU*hz[n-1]*t+.109*sin(28.*t)+.93*exp(-18.*t)
			var core := sin(a)+.55*sin(2.*a)+.287*sin(3.*a+.32)+.094*sin(5.*a)
			var swell := smoothstep(0.,.148,t)*(1.-smoothstep(.56,1.1,t))
			data.encode_s16(i*2,roundi(11100.*core*swell))
		wave.data = data
		songs[n] = wave
	return songs[n]


func _play(a: Dictionary) -> void:
	var id: String = a.get("source","")
	var key := id+str(a.get("playing",0))
	if key==previous:
		return
	previous = key
	if not is_inside_tree() or id=="" or not props.has(id) or AudioServer.get_bus_index(&"Effects")<0:
		return
	if not sound:
		sound = AudioStreamPlayer3D.new()
		sound.bus = &"Effects"
		sound.volume_db = -13.
		sound.max_distance = 23.
		add_child(sound)
	sound.position = props[id].position+Vector3.UP*1.7
	sound.stream = _note(a.voice)
	sound.play()


func _shell() -> Carving:
	var c := Carving.new("Spiral")
	for i in 27:
		var r := .091+.016*i
		var start := Vector3.RIGHT.rotated(Vector3.BACK,i*.368)*r
		var end := Vector3.RIGHT.rotated(Vector3.BACK,(i+1)*.368)*(r+.016)
		c.beam(start,end,.036+i*.005,PEARL if i%3 else BRASS,.041+i*.005)
	return c


func _skiff(mat: Material) -> void:
	var hull := Carving.new("Shutter runner")
	var widths := [.09,.57,.66,.58,.41,.027]
	for i in 5:
		var z := -1.74+.67*i
		var w := float(widths[i])
		var end := float(widths[i+1])
		var y := .45+.047*(i-2)*(i-2)
		var tip := .45+.047*(i-1)*(i-1)
		hull.slab(Vector3(0,.18,z+.335),Vector3(w+end,.32,.69),TIMBER)
		for side in [-1.,1.]:
			var a := Vector3(w*side,y,z)
			var b := Vector3(end*side,tip,z+.67)
			hull.beam(a,b,.074,PEARL)
			hull.beam(a-Vector3.UP*.128,b-Vector3.UP*.128,.106,SEA)
			hull.beam(a-Vector3.UP*.286,b-Vector3.UP*.286,.116,TIMBER)
	for z in [-.68,.18,.77]:
		hull.slab(Vector3(0,.421,z),Vector3(1.078,.064,.18),BRASS)
	hull.beam(Vector3(0,.261,.39),Vector3(0,2.57,.39),.055,TIMBER,.038)
	hull.beam(Vector3(-.87,2.05,.39),Vector3(.87,2.43,.39),.043,TIMBER)
	for i in 6:
		var x := -.84+i*.28
		var a := Vector3(x,2.235+x*.218,.39)
		var b := a+Vector3(.28,.061,0)
		var c := Vector3(x+.28,.91,.69)
		var e := Vector3(x,.91,.69)
		var cloth := PEARL if i%3 else SEA
		hull.quad(a,b,c,e,cloth)
		hull.quad(e,c,b,a,cloth)
	skiff = _part(self,hull,mat)
	skiff.visible = false


func _beacon(p: MeshInstance3D,c: Carving,mat: Material,id: String) -> void:
	if id in ["side_beacon_dock","side_beacon_east"]:
		for i in 7:
			c.slab(Vector3(0,.094,(i-3)*.26),Vector3(2.3,.186,.25),TIMBER)
		for x in [-.96,.96]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.86,0),.125,SEA)
			c.beam(Vector3(x,.62,0),Vector3(x,.761,0),.142,BRASS)
		return
	if not skiff:
		_skiff(mat)
	var row := int(id.get_slice("_",2))
	var direction := id.get_slice("_",3)
	var turn := -1 if direction=="west" else 1 if direction=="east" else 0
	c.beam(Vector3.ZERO,Vector3.UP*.26,.43,SEA,.31)
	c.beam(Vector3.UP*.23,Vector3.UP*1.52,.112,TIMBER)
	for y in [1.04,1.67]:
		c.slab(Vector3.UP*y,Vector3(.864,.098,.338),BRASS)
	c.slab(Vector3.UP*1.35,Vector3(.756,.57,.215),SEA)
	for side in [-1,1]:
		c.beam(Vector3(-turn*.217,1.35+side*.187,0),Vector3(turn*.218,1.35,0),.064,PEARL)
	if turn==0:
		c.beam(Vector3.UP*1.35,Vector3.UP*1.64,.159,PEARL,.026)
	var lamp := Carving.new("Signal")
	lamp.beam(Vector3.UP*1.72,Vector3.UP*2.11,.148,FOAM,.084)
	lamps[_part(p,lamp,mat)] = row
	if turn==-1:
		for offset in [-4.,-9.6]:
			c.crag(Vector3(offset,-.36,1.7),Vector3(1.21,1.04,1.61),["38505b","515d65","35404c"])
			c.crag(Vector3(offset-.38,-.14,2.05),Vector3(.65,.92,.87),["38505b","515d65","35404c"])


func _signal(b: Dictionary,swell: float) -> void:
	if not skiff:
		return
	var leg := int(b.get("leg",0))
	var row := leg if leg<=4 else 9-leg
	skiff.visible = b.get("active",false) and b.has("x") and b.has("z")
	for light in lamps:
		light.visible = skiff.visible and lamps[light]==row
	if skiff.visible:
		var pos := Vector3(b.x,0,b.z)
		pos.y = (ground.height(pos) if ground else 0.)+.034*swell
		skiff.position = pos
		skiff.rotation = Vector3(.025*swell,PI if leg>4 else 0.,.24 if b.get("grounded",false) else -.036*swell)


func place(site: Dictionary,mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id.begins_with("side_beacon_"):
		_beacon(p,c,mat,id)
	elif id in STOPS:
		var n := STOPS.find(id)+1
		c.beam(Vector3.ZERO,Vector3.UP*(.411+.112*n),.269,SEA,.322,10)
		c.beam(Vector3.UP*(.4+.112*n),Vector3.UP*(.842+.112*n),.097,BRASS,.37,12)
		var note := Carving.new("Calling shell")
		note.beam(Vector3.ZERO,Vector3.UP*.23,.281,FOAM,.024)
		voices[n] = _part(p,note,mat)
		voices[n].position.y = .841+n*.112
	elif id in VENTS:
		c.beam(Vector3.ZERO,Vector3.UP*.113,1.21,BRASS,1.2,12)
		c.beam(Vector3.UP*.114,Vector3.UP*.152,1.03,SEA,1.,12)
		for j in range(-2,3):
			c.slab(Vector3(0,.182,j*.313),Vector3(1.65-.118*j*j,.068,.127),PEARL)
		var air := Carving.new("Air escaping")
		for j in 12:
			var ring := Vector3.RIGHT.rotated(Vector3.UP,TAU*j/12.)*1.098
			air.beam(ring,ring+Vector3.UP*(.49+.125*(j%3)),.102,FOAM,.029)
		vents[VENTS.find(id)] = _part(p,air,mat)
	elif id=="side_refrain_quay":
		for x in [-.266,.266]:
			c.beam(Vector3.RIGHT*x,Vector3(x,2.164,0),.124,TIMBER)
		c.slab(Vector3.UP*1.37,Vector3(1.016,.448,.134),BRASS)
		var bell := Carving.new("Cricket")
		bell.beam(Vector3(0,2.137,-.225),Vector3(0,2.26,.589),.089,BRASS,.489,14)
		bell.beam(Vector3(0,2.26,.589),Vector3(0,2.266,.628),.384,SEA,.396,14)
		horn = _part(p,bell,mat)
		for n in [1,2]:
			var plate := Carving.new("Plaque")
			if n==1:
				plate.beam(Vector3(-.316,1.285,.083),Vector3(.316,1.285,.083),.058,SEA)
				plate.beam(Vector3(0,1.358,.083),Vector3(0,1.506,.083),.114,PEARL,.021)
			else:
				for j in 5:
					plate.beam(Vector3((j-2)*.113,1.241,.084),Vector3((j-2)*.113,1.485,.084),.027,SEA)
			signs[n] = _part(p,plate,mat)
	elif id in ["side_siphon_spiral","side_siphon_rail"]:
		c.slab(Vector3.UP*.438,Vector3(.644,.876,.432),TIMBER)
		var spiral := _part(p,_shell(),mat)
		spiral.position.y = 1.281
		if id.ends_with("rail"):
			crest = spiral
	elif id=="side_siphon_chain":
		c.beam(Vector3.ZERO,Vector3.UP*2.,.141,SEA)
		c.slab(Vector3.UP*1.93,Vector3(1.217,.135,.182),TIMBER)
		for j in 9:
			c.slab(Vector3(.431,.768+j*.124,0),Vector3(.089,.158,.116),BRASS if j%2 else SEA)
	else:
		c.slab(Vector3.UP*.67,Vector3(1.162,.125,.581),TIMBER)
		for x in [-.462,.462]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.65,0),.086,TIMBER)
		if id.ends_with("jar"):
			c.beam(Vector3.UP*.722,Vector3.UP*1.163,.223,SEA,.139)
			c.beam(Vector3.UP*1.15,Vector3.UP*1.213,.174,PEARL)
		elif id.ends_with("reed"):
			c.beam(Vector3(-.413,.851,0),Vector3(.451,.948,0),.074,BRASS,.199)
		else:
			c.slab(Vector3.UP*.754,Vector3(.771,.072,.399),PEARL)
			for j in 3:
				c.slab(Vector3(0,.798,(j-1)*.085),Vector3(.539,.016,.025),SEA)
	_commit(p,c,mat)


func refresh(v: Dictionary,still: bool) -> void:
	for id: String in props:
		props[id].visible = v.has("side_beacon") if id.begins_with("side_beacon_") else v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_refrain",{})
	var h: Dictionary = v.get("side_siphon",{})
	var swell := 0. if still else sin(.006*Time.get_ticks_msec())
	_signal(v.get("side_beacon",{}),swell)
	_play(a)
	for i in signs:
		signs[i].visible = i==a.get("credit",0)
	if horn:
		horn.visible = a.get("open",false)
		horn.rotation.x = .081*swell if int(a.get("playing",0))>0 else 0.
	for i in voices:
		voices[i].visible = i==a.get("cue",0) or i==a.get("voice",0)
	var lit := (int(h.get("hits",0))+2*int(h.get("last",0)))%4
	for i in vents:
		vents[i].visible = h.get("active",false) and h.get("open",0.)<=0. and lit==i
		vents[i].scale.y = 1.+.283*swell
	if crest:
		crest.visible = h.get("trophy",false)
	if props.has("side_siphon_spiral"):
		props.side_siphon_spiral.visible = h.get("defeated",false) and not h.get("trophy",false)
