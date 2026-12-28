extends "res://job_props.gd"

const HOOKS := ["side_masks_clerk","side_masks_guard","side_masks_singer"]
const OAK := "604250"
const BRASS := "dfab63"
const BONE := "f2e2cd"
var audience := {}
var faces := {}
var plates := {}
var worn := {}
var loan := {}
var drape: MeshInstance3D
var seal: MeshInstance3D
var roll: MeshInstance3D


func _mask(i: int) -> Carving:
	var c := Carving.new("mask")
	c.crag(Vector3.DOWN*.26,Vector3(.23,.5,.147),[BONE],8,.62)
	for x in [-.1,.1]:
		c.slab(Vector3(x,.027,.143),Vector3(.121,.041,.042),"382237",0,x)
	if i==0:
		c.slab(Vector3(.21,.049,.067),Vector3(.056,.11,.099),OAK)
	elif i==1:
		for x in [-.09,.09]:
			c.beam(Vector3(x,.149,.035),Vector3(x,.149,.146),.029,BRASS)
	else:
		c.slab(Vector3(0,-.14,.122),Vector3(.266,.054,.051),"ce784a")
	return c


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	var c := Carving.new(id)
	if id.begins_with("side_masks_"):
		faces[id] = p
	else:
		audience[id] = p
	if id in HOOKS:
		var i := HOOKS.find(id)
		c.beam(Vector3.ZERO,Vector3.UP*1.82,.072,OAK)
		c.slab(Vector3.UP*1.26,Vector3(.61,.74,.093),OAK)
		c.beam(Vector3(0,1.49,0),Vector3(0,1.57,.21),.028,BRASS)
		worn[i] = _part(p,_mask(i),mat)
		worn[i].position = Vector3(0,1.23,.15)
	elif id == "side_masks_table":
		for x in [-.71,.71]:
			c.slab(Vector3(x,.441,0),Vector3(.18,.882,.63),OAK)
		c.slab(Vector3.UP*.89,Vector3(1.93,.126,.78),OAK)
		for i in 3:
			loan[i] = _part(p,_mask(i),mat)
			loan[i].position = Vector3((i-1)*.57,1.12,0)
			loan[i].rotation.x = -1.24
		var wax := Carving.new("seal")
		wax.slab(Vector3.UP*.988,Vector3(.73,.069,.46),BONE)
		wax.beam(Vector3.UP*1.02,Vector3.UP*1.067,.111,"af2c41")
		seal = _part(p,wax,mat)
		var book := Carving.new("register")
		for x in [-.21,.21]:
			book.slab(Vector3(x,1.056,0),Vector3(.417,.102,.56),BONE,0,x)
			for i in 5:
				book.slab(Vector3(x,1.121,(i-2)*.087),Vector3(.24,.02,.02),OAK,0,x)
		roll = _part(p,book,mat)
	elif id == "side_whisper_bench":
		for x in [-.77,.77]:
			c.slab(Vector3(x,.26,0),Vector3(.204,.52,.62),OAK)
		c.slab(Vector3.UP*.54,Vector3(2.06,.12,.62),OAK)
		c.slab(Vector3(0,.93,-.3),Vector3(2.06,.74,.089),OAK)
		var felt := Carving.new("felt")
		felt.beam(Vector3(-1.3,2.39,-.53),Vector3(1.3,2.39,-.53),.041,BRASS)
		for x in [-1.16,1.16]:
			felt.beam(Vector3(x,0,-.53),Vector3(x,2.39,-.53),.051,BRASS)
		for i in 14:
			felt.slab(Vector3((i-6.5)*.17,1.24,-.53),Vector3(.2,2.24,.027),"5f5571" if i%2 else "844663",.5 if i%2 else -.5)
		drape = _part(p,felt,mat)
	elif id == "side_whisper_curtain":
		for x in [-.55,.55]:
			c.beam(Vector3(x,0,0),Vector3(x,1.2,0),.061,OAK)
		c.beam(Vector3(-.59,.98,0),Vector3(.59,.98,0),.22,"844663")
	else:
		c.beam(Vector3.ZERO,Vector3.UP*1.5,.093,BRASS)
		var disc := Carving.new("sound mirror")
		disc.beam(Vector3(0,0,-.127),Vector3(0,0,.068),.176,BRASS,.59,16)
		disc.beam(Vector3(0,0,.061),Vector3(0,0,.091),.556,"8ec6dc",.572,16)
		var key := "rear" if id.ends_with("far") else "front"
		plates[key] = _part(p,disc,mat)
		plates[key].position.y = 1.51
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	var echo: Dictionary = v.get("side_whisper",{})
	var masks: Dictionary = v.get("side_masks",{})
	for p in audience.values():
		p.visible = not echo.is_empty()
	for p in faces.values():
		p.visible = not masks.is_empty()
	for key in plates:
		plates[key].rotation.y = [0.,.47,-1.136][int(echo.get(key,0))]
	if drape:
		drape.visible = echo.get("hung",false)
	var hung := int(masks.get("hung",0))
	for i in worn:
		worn[i].visible = (hung & (1<<i)) != 0
	for i in loan:
		loan[i].visible = (hung & (1<<i))==0 and masks.get("holding",0)!=i+1
	if seal:
		seal.visible = masks.get("rule",0)==2
		roll.visible = masks.get("rule",0)==1
