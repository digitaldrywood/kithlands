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


func place(site: Dictionary,mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id in STOPS:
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
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_refrain",{})
	var h: Dictionary = v.get("side_siphon",{})
	var swell := 0. if still else sin(.006*Time.get_ticks_msec())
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
