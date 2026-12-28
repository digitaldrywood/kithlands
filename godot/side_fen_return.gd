extends "res://job_props.gd"

const BARK := "6d442e"
const RUSH := "e0b95b"
const LEAF := "64834a"
const MUD := "4e3327"
const BONE := "eedbb3"
const BLUE := "63e2fc"
const POTS := ["side_grazer_mud","side_grazer_willow","side_grazer_ash"]
const BEDS := ["side_winter_nest","side_winter_willow","side_winter_shingle"]
var props := {}
var elders := {}
var flags := {}
var maps := {}
var shell: MeshInstance3D


func _walker() -> Carving:
	var c := Carving.new("Moss")
	c.beam(Vector3.UP*.165,Vector3.UP*1.239,.327,BARK,.211,10)
	c.crag(Vector3.UP*.998,Vector3(.345,.522,.321),[BARK,"8e6246"],9,.793)
	for i in 3:
		var x := (i-1)*.283
		c.beam(Vector3(x*.472,.404,.086),Vector3(x,.079,.357 if i!=1 else .198),.126,BARK,.042)
	for s in [-1.,1.]:
		c.beam(Vector3(.058*s,1.296,.314),Vector3(.204*s,1.312,.265),.026,"181413")
		c.beam(Vector3(.183*s,.966,0),Vector3(.456*s,.574,.244),.113,BARK,.063)
		c.beam(Vector3(.456*s,.574,.244),Vector3(.219*s,.437,.329),.062,BARK,.024)
		c.beam(Vector3(.12*s,1.377,0),Vector3(.413*s,1.959,-.063),.142,BARK,.036)
		c.crag(Vector3(.42*s,1.699,-.065),Vector3(.341,.417,.327),[LEAF,"8f9848",RUSH])
	for i in 5:
		c.beam(Vector3(0,1.487+i*.045,.079),Vector3(0,1.538+i*.045,.079),.167+i*.028,BONE,.194+i*.028,9)
	for i in 2:
		c.beam(Vector3(.163*i-.082,1.703,.087),Vector3(.163*i-.082,1.831,.137),.079,BLUE,.062)
		c.beam(Vector3(.163*i-.082,1.796,.171),Vector3(.163*i-.082,1.788,.303),.047,RUSH,.004)
	return c


func place(site: Dictionary,mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id in BEDS:
		var i := BEDS.find(id)
		c.beam(Vector3.UP*.043,Vector3.UP*.132,.678,LEAF,.589,12)
		elders[i] = _part(p,_walker(),mat)
		if i:
			c.beam(Vector3.RIGHT*.773,Vector3(.773,.993,0),.065,BARK)
			c.slab(Vector3(.773,.867,0),Vector3(.661,.459,.076),BARK)
			var chart := Carving.new("Wintering map")
			chart.slab(Vector3(.773,.867,.053),Vector3(.582,.371,.03),BONE)
			for j in 6:
				chart.slab(Vector3(.548+j*.091,.867+sin(j*1.25)*.091,.07),Vector3(.041,.059,.014),MUD)
			maps[i] = _part(p,chart,mat)
	elif id in POTS:
		var i := POTS.find(id)
		if not i:
			c.beam(Vector3.UP*.012,Vector3.UP*.058,1.427,MUD,1.46,16)
			for j in 8:
				var n := Vector3.RIGHT.rotated(Vector3.UP,.745*j)*1.237
				c.beam(n,n+Vector3.UP*.102,.116,BARK,.138)
		else:
			for j in 14:
				var n := Vector3.RIGHT.rotated(Vector3.UP,TAU*j/14.)
				var b := Vector3.RIGHT.rotated(Vector3.UP,TAU*(j+1)/14.)
				c.beam(n*.679,n*.819+Vector3.UP*.516,.052,BARK)
				for k in 3:
					var r := .687+k*.046
					var y := Vector3.UP*(.081+k*.139)
					c.beam(n*r+y,b*r+y,.033,RUSH)
		c.beam(Vector3.FORWARD*.91,Vector3(0,1.544,-.91),.043,BARK)
		var flag := Carving.new("Bait")
		flag.quad(Vector3.ZERO,Vector3(.658,-.08,.08),Vector3(.59,-.407,.041),Vector3.DOWN*.332,BLUE)
		flags[i] = _part(p,flag,mat)
		flags[i].position = Vector3(0,1.541,-.91)
	elif id.ends_with("hull") or id.ends_with("prow"):
		c.beam(Vector3.UP*.181,Vector3.UP*.409,.441,BARK,.603)
		var hull := Carving.new("Hull")
		preload("res://iron_grazer.gd").carapace(hull)
		var cover := _part(p,hull,mat)
		cover.position.y = .688
		if id.ends_with("prow"):
			shell = cover
	elif id.ends_with("cord"):
		for x in [-.497,.497]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.897,0),.079,BARK)
			c.beam(Vector3(x,.897,0),Vector3.UP*.599,.041,RUSH)
	else:
		c.slab(Vector3.UP*.082,Vector3(1.216,.168,.949),BARK)
		for j in 3:
			var h := .192 if j==1 and id.ends_with("scar") else .349
			var x := .228*(j-1)
			c.beam(Vector3(x,.167,-.24),Vector3(x,.167,h),.098,MUD,.061)
			for s in [-1.,1.]:
				c.beam(Vector3(x,.167,h-.082),Vector3(x+s*.086,.186,h+.061),.039,LEAF if h<.3 else RUSH,.011)
		if id.ends_with("stump"):
			c.beam(Vector3(.462,.152,.141),Vector3(.462,.189,.141),.081,MUD)
	_commit(p,c,mat)


func refresh(v: Dictionary,still: bool) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_winter",{})
	var h: Dictionary = v.get("side_grazer",{})
	var wave := 0. if still else sin(Time.get_ticks_msec()*.0034)
	for k in elders:
		elders[k].visible = k==0 if not a.get("returned",false) else k==a.get("nest",0)
		elders[k].rotation.z = .026*wave
		if k:
			maps[k].visible = a.get("returned",false) and k==a.get("nest",0)
	for k in flags:
		flags[k].visible = h.get("active",false) and h.get("open",0.)<=0. and k==h.get("last",0)
		flags[k].rotation.y = .3*wave
	if shell:
		shell.visible = h.get("trophy",false)
	if props.has("side_grazer_hull"):
		props.side_grazer_hull.visible = h.get("defeated",false) and not h.get("trophy",false)
