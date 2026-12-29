extends "res://job_props.gd"

const Judge := preload("res://silver_advocate.gd")
const ICE := "bbe3ee"
const INK := "25263e"
const PAPER := "f2dea1"
const GOLD := "dfac4d"
const WOOD := "804831"
const MARKS := ["west","north","east","south"]
var props := {}
var notice: MeshInstance3D
var stamps := {}
var faces := {}
var shadows := {}
var badge: MeshInstance3D
var seal: MeshInstance3D
var book: MeshInstance3D


func _stubs(id: String,p: MeshInstance3D,c: Carving,mat: Material) -> void:
	if id=="side_stubs_row":
		for x in [-1.25,1.25]:
			c.beam(Vector3(x,0,0),Vector3(x,.52,0),.164,INK)
			c.beam(Vector3(x,0,-.31),Vector3(x,1.26,-.31),.083,GOLD)
		for y in [.84,1.11]:
			c.slab(Vector3(0,y,-.321),Vector3(3.11,.209,.08),WOOD)
		c.slab(Vector3.UP*.494,Vector3(3.16,.112,.661),WOOD)
		var board := Carving.new("Public notice")
		board.slab(Vector3(0,1.4,-.38),Vector3(1.45,.91,.072),INK)
		for i in 5:
			board.slab(Vector3(0,1.71-.13*i,-.332),Vector3(.684 if i==0 else 1.146,.049,.03),GOLD if i==0 else PAPER)
		notice = _part(p,board,mat)
		return
	for x in [-.676,.676]:
		c.beam(Vector3.RIGHT*x,Vector3(x,.819,0),.143,INK,.11)
	c.slab(Vector3.UP*.843,Vector3(1.87,.127,.956),WOOD)
	if id=="side_stubs_frame":
		p.position.x -= 2.15
		c.slab(Vector3(1.974,.047,0),Vector3(2.152,.081,1.24),INK)
		for edge in [-.51,.51]:
			c.slab(Vector3(1.973,.099,edge),Vector3(2.13,.028,.041),GOLD)
		for x in [-.849,.849]:
			c.beam(Vector3(x,.894,0),Vector3(x,2.257,0),.068,GOLD)
		for y in [1.026,2.128]:
			c.slab(Vector3.UP*y,Vector3(1.82,.079,.087),GOLD)
		for side in [-1,1]:
			var mid := Vector3(.389*side,1.581,0)
			c.slab(mid,Vector3(.716,.854,.063),PAPER)
			for j in 4:
				c.slab(mid+Vector3(0,.326-.077*j,0),Vector3(.354+.063*(j%2),.035,.09),INK)
			var stripe := Carving.new("Ink impression")
			stripe.slab(mid+Vector3(-.036*side,-.153,0),Vector3(.692,.131,.112),"175dbe")
			stamps[side] = _part(p,stripe,mat)
	elif id=="side_stubs_press":
		c.slab(Vector3.UP*.933,Vector3(1.16,.048,.58),PAPER)
		c.beam(Vector3(-.589,.946,0),Vector3(.438,1.532,0),.065,INK,.094)
		c.beam(Vector3(.438,1.532,0),Vector3(.691,1.676,0),.096,GOLD)
	else:
		for i in 4:
			c.slab(Vector3(-.58+.391*i,.987+.034*i,0),Vector3(.35,.124+.068*i,.68),PAPER)
			c.slab(Vector3(-.58+.391*i,1.062+.068*i,0),Vector3(.371,.036,.71),INK if i%2 else "893738")
			c.slab(Vector3(-.58+.391*i,1.089+.068*i,0),Vector3(.08,.023,.734),GOLD)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	var i := MARKS.find(id.get_slice("_",2))
	if id.begins_with("side_stubs_"):
		_stubs(id,p,c,mat)
	elif i>=0:
		c.beam(Vector3.ZERO,Vector3.UP*.196,.541,INK,.538,10)
		c.beam(Vector3.UP*.183,Vector3.UP*.694,.412,ICE,.264,10)
		c.beam(Vector3.UP*.671,Vector3.UP*.719,.411,GOLD,.421,10)
		var face := Carving.new("Counsel")
		face.beam(Vector3.UP*.713,Vector3.UP*.878,.305,INK,.109)
		Judge.mask(face,Vector3.UP*.986)
		faces[i+1] = _part(p,face,mat)
		var shadow := Carving.new("One shadow")
		shadow.slab(Vector3(0,.052,1.06),Vector3(.552,.033,1.656),"121029")
		shadow.beam(Vector3(0,.034,2),Vector3(0,.069,2),.421,"121029",.402,9)
		shadow.slab(Vector3(.432,.053,1.302),Vector3(.457,.038,.109),"121029")
		shadow.slab(Vector3(.643,.054,1.302),Vector3(.182,.041,.411),"121029")
		shadows[i+1] = _part(p,shadow,mat)
		shadows[i+1].rotation.y = [PI*.5,0.,-PI*.5,PI][i]
		shadows[i+1].cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		p.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		faces[i+1].cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	elif id.ends_with("wall"):
		c.slab(Vector3.UP*.889,Vector3(1.432,1.78,.122),WOOD)
		var shield := Carving.new("Signed buckler")
		var at := Vector3(0,1,.073)
		for j in 3:
			shield.beam(at,at+Vector3.BACK*.061,[.609,.559,.177][j],[GOLD,ICE,INK][j],-1.,16)
			at.z+=.055
		for j in 11:
			var r := TAU*j/11.
			var sig := Vector3(.331*cos(r),1.+.331*sin(r),.198)
			shield.beam(sig,sig+Vector3(.12*cos(r+.22),.12*sin(r+.22),0),.019,INK)
		badge = _part(p,shield,mat)
	elif id.ends_with("winch") or id.ends_with("bar"):
		for x in [-.462,.462]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.894,0),.096,WOOD)
		c.beam(Vector3(-.59,.801,0),Vector3(.59,.801,0),.077,GOLD)
		if id.ends_with("winch"):
			for j in 8:
				var x := -.321+j*.081
				c.beam(Vector3(x,.801,0),Vector3(x+.071,.801,0),.207,PAPER)
			for j in 6:
				c.beam(Vector3(-.241,.781,.154),Vector3(-.423+j*.071,.211+.08*(j%3),.348),.026,PAPER,.006)
	elif id.ends_with("buoy"):
		c.beam(Vector3.UP*.028,Vector3.UP*.491,.246,WOOD,.368)
		c.beam(Vector3.UP*.486,Vector3.UP*.793,.368,"ac4130",.216)
		c.beam(Vector3.UP*.792,Vector3.UP*1.128,.072,GOLD)
		c.slab(Vector3.UP*1.14,Vector3(.92,.283,.11),PAPER)
		c.beam(Vector3(0,1.237,.068),Vector3(0,1.05,.068),.024,INK)
		for x in [-.114,.114]:
			c.beam(Vector3(x,1.121,.068),Vector3(0,1.05,.068),.021,INK)
	else:
		c.slab(Vector3.UP*.72,Vector3(1.094,.104,.578),WOOD)
		for x in [-.426,.426]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.683,0),.072,WOOD)
		if id.ends_with("horn"):
			c.beam(Vector3(-.328,.85,0),Vector3(.334,1.174,0),.066,GOLD,.265,12)
		elif id.ends_with("boss"):
			c.beam(Vector3.UP*.774,Vector3.UP*.911,.21,ICE,.169,12)
		else:
			c.slab(Vector3.UP*.798,Vector3(.76,.034,.438),PAPER)
			for j in 4:
				c.slab(Vector3(-.1,.819,-.142+.071*j),Vector3(.393,.012,.014),INK)
			if id.ends_with("seal"):
				var stamp := Carving.new("Judgment")
				stamp.beam(Vector3(.231,.813,0),Vector3(.231,.863,0),.121,"a52224")
				stamp.beam(Vector3(.231,.863,0),Vector3(.231,.88,0),.076,GOLD)
				seal = _part(p,stamp,mat)
				var cover := Carving.new("Closed case")
				cover.slab(Vector3.UP*.835,Vector3(.795,.033,.472),INK)
				book = _part(p,cover,mat)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var inquiry: Dictionary = v.get("side_stubs",{})
	if notice:
		notice.visible = inquiry.get("policy",0)==1
	for side in stamps:
		stamps[side].visible = inquiry.get("step",0)>=3 and (side==1 or inquiry.get("seal",0)==1)
	var a: Dictionary = v.get("side_appeal",{})
	var h: Dictionary = v.get("side_counsel",{})
	if seal:
		seal.visible = a.get("filed",false)
		book.visible = a.get("seal",0)==2
		if props.has("side_appeal_copy"):
			props.side_appeal_copy.visible = a.get("route",0)==2
		if props.has("side_appeal_horn"):
			props.side_appeal_horn.visible = a.get("route",0)==1
	if badge:
		badge.visible = h.get("trophy",false)
	if props.has("side_counsel_boss"):
		props.side_counsel_boss.visible = h.get("defeated",false) and not h.get("trophy",false)
	for k in faces:
		faces[k].visible = h.get("active",false) and h.get("open",0.)<=0.
		shadows[k].visible = faces[k].visible and k==h.get("last",0)
