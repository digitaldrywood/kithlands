extends "res://job_props.gd"

signal note(id: String, at: Vector2, trim: float, pitch: float)

const REEF := "417680"
const PEARL := "f7edd5"
const CORAL := "e37866"
const GOLD := "e8ac52"
const GLASS := "76dcda"
const DEEP := "213947"
const VENUES := {"choir_stage":1,"choir_hall":2}
var clasps: MeshInstance3D
var gauge: MeshInstance3D
var ribs := []
var selector: MeshInstance3D
var shelters := {}
var baffle: MeshInstance3D
var circle: MeshInstance3D
var valves := {}
var voices := {}
var words := {}
var stairs := []
var last_voice := 0


func _init() -> void:
	hide()


static func cue(v: Dictionary) -> String:
	if v.get("surge",0.)>0.:
		if v.get("valve", "") != "":
			return "%s · %.1f s\nOr wait in shelter" % [v.valve, v.surge]
		var shelter := "west shell" if v.shelter=="choir_west" else "east shell"
		return "%s · %.1f s" % ["Hold here" if v.safe else "Run to the "+shelter,v.surge]
	return ""


func place(site: Dictionary, mat: Material) -> void:
	if site.get("prop","")=="npc":
		return
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	if id=="choir_board":
		c.beam(Vector3.ZERO,Vector3.UP*.83,.319,REEF,.219,9)
		c.slab(Vector3.UP*.889,Vector3(1.43,.117,.92),GOLD)
		c.slab(Vector3.UP*.958,Vector3(1.277,.031,.818),PEARL)
		for i in 4:
			var z := .131*(i-1.5)
			c.slab(Vector3(0,.978,z),Vector3(.975,.014,.023),REEF)
			c.beam(Vector3(.39*cos(i*3.7),.988,z),Vector3(.39*cos(i*3.7),1.011,z),.056,DEEP,.056,8)
		var shell := Carving.new(id)
		_fan(shell,Vector3.ZERO,.44)
		clasps = _part(prop,shell,mat)
		clasps.position = Vector3(.412,.986,-.34)
	elif id=="choir_gauge":
		c.beam(Vector3.ZERO,Vector3.UP*1.431,.087,GOLD)
		c.beam(Vector3(0,1.23,-.155),Vector3(0,1.23,.161),.716,REEF,.716,20)
		c.arch(Vector3(0,1.23,.157),.677,.068,.13,[PEARL],20,TAU)
		for i in 11:
			var ray := Vector3.UP.rotated(Vector3.BACK,(i-5)*.287)
			c.beam(Vector3(0,1.23,.194)+ray*.469,Vector3(0,1.23,.194)+ray*.633,.038,GOLD)
		var needle := Carving.new(id)
		needle.beam(Vector3.ZERO,Vector3.UP*.523,.061,CORAL,.019)
		gauge = _part(prop,needle,mat)
		gauge.position = Vector3(0,1.23,.228)
	elif id=="choir_bellows":
		c.beam(Vector3.ZERO,Vector3.UP*.47,.759,REEF,.621,12)
		for i in 5:
			c.beam(Vector3.UP*(.47+i*.117),Vector3.UP*(.588+i*.117),.588 if i%2 else .459,CORAL,.459 if i%2 else .588,12)
		c.beam(Vector3.UP*1.053,Vector3.UP*1.234,.618,GOLD,.311,12)
		for i in 3:
			var pos := Vector3.UP*(1.287+i*.205)
			c.beam(pos,pos+Vector3.UP*.186,.142,DEEP,.142)
			var rib := Carving.new(id)
			rib.beam(pos,pos+Vector3.UP*.18,.286,GLASS,.301,12)
			ribs.append(_part(prop,rib,mat))
	elif id in ["choir_east","choir_west"]:
		_shelter(c,prop,mat,id)
	elif id=="choir_fork":
		c.beam(Vector3.ZERO,Vector3.UP*.907,.211,REEF)
		for x in [-1,1]:
			c.beam(Vector3.UP*.87,Vector3(.691*x,1.33,0),.116,GOLD,.236,9)
			c.beam(Vector3(.691*x,1.33,0),Vector3(.751*x,1.368,0),.21,DEEP,.21,9)
		var hand := Carving.new(id)
		hand.beam(Vector3.ZERO,Vector3.UP*.66,.086,GLASS,.04)
		hand.beam(Vector3.UP*.63,Vector3.UP*.792,.153,PEARL,.022)
		selector = _part(prop,hand,mat)
		selector.position = Vector3(0,.876,.268)
	elif id in VENUES:
		_venue(c,prop,mat,VENUES[id])
	elif id in ["choir_foot","choir_top"]:
		_stair(c,prop,mat)
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)


func _fan(c: Carving, base: Vector3, length: float) -> void:
	for i in 11:
		var ray := Vector3.UP.rotated(Vector3.BACK,.236*(i-5))
		var end := base+ray*length*(1.-.041*absi(i-5))
		c.beam(base,end,length*.043,CORAL if i%2 else GOLD,length*.118,6)
		c.beam(end,end+ray*length*.099,length*.117,PEARL,length*.052,6)


func _shelter(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*.053,.837,REEF,.816,12)
	_fan(c,Vector3(0,0,-1.013),.771)
	shelters[id] = prop.position
	if shelters.size()!=2:
		return
	var ring := Carving.new("refuge")
	ring.arch(Vector3.ZERO,.938,.061,.023,[GLASS,PEARL],24,TAU)
	circle = _part(self,ring,mat)
	circle.rotation.x = PI*.5
	var wall := Carving.new("baffle")
	for i in 9:
		var x := (i-4)*.371
		wall.slab(Vector3(x,.821,0),Vector3(.363,1.654-.17*absi(i-4),.199),REEF if i%2 else DEEP)
	for y in [.57,1.077]:
		wall.slab(Vector3(0,y,0),Vector3(3.512,.093,.289),GOLD)
	_fan(wall,Vector3(0,.573,.214),.712)
	baffle = _part(self,wall,mat)


func _venue(c: Carving, prop: Node3D, mat: Material, venue: int) -> void:
	if venue==1:
		c.beam(Vector3.ZERO,Vector3.UP*.267,1.57,REEF,1.421,18)
		c.arch(Vector3(0,1.,-.61),1.233,.165,.218,[PEARL,CORAL],15)
		for x in [-1.293,1.293]:
			c.beam(Vector3(x,0,-.61),Vector3(x,1.,-.61),.133,CORAL)
	else:
		c.slab(Vector3.UP*.13,Vector3(2.86,.26,1.66),DEEP)
		for x in [-1.324,1.324]:
			c.beam(Vector3(x,0,-.45),Vector3(x,2.488,-.45),.117,REEF)
		for i in 9:
			c.slab(Vector3((i-4)*.353,2.501,-.307),Vector3(.352,.129,1.26),PEARL if i%2 else REEF)
	var horn := Carving.new("blower")
	horn.beam(Vector3.UP*.265,Vector3.UP*.601,.324,GOLD,.151,9)
	horn.beam(Vector3.UP*.601,Vector3.UP*.948,.151,GLASS,.311,9)
	valves[venue] = _part(prop,horn,mat)
	var choir := []
	for i in 3:
		var base := Vector3((i-1)*.671,.261,-.277)
		var tip := base+Vector3.UP*(1.29-.149*i)
		c.beam(base,tip,.11,REEF,.076,8)
		c.beam(tip,tip+Vector3.UP*.24,.076,GOLD,.204,8)
		var glow := Carving.new("note")
		glow.slab(Vector3.ZERO,Vector3(.218,.218,.078),GLASS,0.,PI*.25)
		var light := _part(prop,glow,mat)
		light.position = tip+Vector3.UP*.42
		choir.append(light)
	voices[venue] = choir
	var lyric := Label3D.new()
	lyric.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	lyric.font_size = 48
	lyric.modulate = Color(PEARL)
	lyric.outline_size = 11
	lyric.position.y = 3.07
	lyric.visibility_range_end = 14.
	lyric.layers = preload("res://field_sign.gd").HUD_MASK
	prop.add_child(lyric)
	words[venue] = lyric


func _stair(c: Carving, prop: Node3D, mat: Material) -> void:
	for x in [-.916,.916]:
		c.beam(Vector3(x,0,0),Vector3(x,1.323,0),.131,REEF)
		_fan(c,Vector3(x,1.197,0),.421)
	var steps := Carving.new("coral")
	for i in 5:
		var h := .149*(i+1)
		steps.slab(Vector3(0,h*.5,.631-i*.318),Vector3(1.733,h,.311),CORAL if i%2 else PEARL)
	steps.arch(Vector3(0,1.324,-.711),.831,.125,.182,[GLASS,GOLD],14)
	stairs.append(_part(prop,steps,mat))


func refresh(v: Dictionary, still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		last_voice = 0
		return
	if clasps:
		clasps.visible = v.get("brooch",false)
	if gauge:
		gauge.rotation.z = (5-int(v.get("reserve",0)))*.287
	for i in ribs.size():
		ribs[i].visible = i<int(v.get("ribs",0))
	if baffle:
		var target: String = v.get("shelter","")
		baffle.visible = target in shelters
		circle.visible = baffle.visible
		if baffle.visible:
			var start: Vector3 = shelters.choir_east if target=="choir_west" else shelters.choir_west
			baffle.position = start.lerp(shelters[target],smoothstep(0.,1.,v.slide))+Vector3(0,0,-1.719)
			circle.position = shelters[target]+Vector3.UP*.093
			circle.scale = Vector3.ONE*float(v.radius)
	var venue := int(v.get("venue",0))
	var voice := int(v.get("voice",0))
	if selector:
		selector.rotation.z = .951 if venue==1 else -.951 if venue==2 else 0.
	for key in voices:
		valves[key].visible = key==venue
		words[key].text = v.get("lyric","") if key==venue else ""
		for i in voices[key].size():
			var light: MeshInstance3D = voices[key][i]
			light.visible = key==venue and voice==i+1
			if light.visible:
				light.rotation.y = 0. if still else .47*sin(Time.get_ticks_msec()*.004)
	for step in stairs:
		step.visible = v.get("open",false)
	if voice!=last_voice and voice in [1,2,3] and venue in voices:
		var source: Vector3 = valves[venue].get_parent().position
		note.emit("tuning_fork",Vector2(source.x,source.z),-3.,[.749,1.,1.499][voice-1])
	last_voice = voice
