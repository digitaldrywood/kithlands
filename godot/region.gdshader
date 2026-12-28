shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
#include "res://field_wind.gdshaderinc"
#include "res://stream_bed.gdshaderinc"
#include "res://regional_materials.gdshaderinc"
uniform sampler2D cleft : repeat_enable, filter_linear_mipmap_anisotropic;
uniform bool natural_rock;
uniform float parapet_height = 0.;
uniform bool boulder;
global uniform vec4 field_ground_mark;
uniform bool frosted_outcrop;
uniform bool nursery;
uniform bool conservatory;
uniform bool furnace;
uniform bool spring;
uniform bool basalt;
uniform bool caldera;
uniform bool lava_bounce;
uniform bool channel_rock;
uniform float channel_level;
uniform bool orchard_ash;
uniform bool crafted;
uniform bool market;
uniform bool tabletop;
uniform bool hearth;
uniform bool framed;
uniform bool pillar;
uniform bool exterior_finish;
uniform bool indoor_finish;
uniform vec3 house_size;
uniform vec3 house_center;
uniform bool dressed;
uniform bool waystone;
uniform bool kiln;
uniform float orchard_coals = 1.;
uniform bool bridge_span;
uniform bool wagon_span;
uniform float vent_radius;
uniform bool deck;
uniform vec2 floor_lift = vec2(0.);
uniform sampler2D lithic : repeat_enable, filter_linear_mipmap_anisotropic;
uniform vec2 course;
varying vec4 cutting;
varying flat int finish;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D oak : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D moraine : repeat_enable, filter_linear_mipmap_anisotropic;
#include "res://refracted_light.gdshaderinc"
uniform sampler2D scatter : repeat_enable, filter_linear_mipmap_anisotropic;
// Leaf variation on trees, baked contact on terrain. These surfaces never
// coincide, so the WebGL sampler count stays unchanged.
uniform sampler2D canopy_or_bed : hint_default_white, repeat_enable, filter_linear_mipmap;
uniform bool canopy;
uniform bool colony;
uniform bool atoll;
uniform bool cinder;
uniform bool kelp;
uniform bool thicket;
uniform int habitat;
uniform bool limestone;
uniform vec4 bed_area;
uniform bool ground_spill;
uniform int estuary;
uniform float wet;
// Rain film, powder depth, airborne ash and overcast baseline.
uniform vec4 deposits;
uniform float wind_strength = 1.0;
uniform bool foliage;
uniform bool timber;
uniform bool entrance;
uniform bool hall_carpet;
uniform bool hall_finish;
uniform bool ground;
uniform int streamed_ground = 0;
uniform bool vale;
uniform vec2 toll;
uniform bool pool;
uniform bool pier_field;
uniform int gallery = 0;
uniform bool lava;
uniform bool reef;
uniform float reef_weight = 0.;
varying vec3 position;
varying vec3 axis;
float boulder_cover(vec3 eye, vec3 center, float scale, vec4 subject){
	if(subject.w<=0.) return 0.;
	vec3 ray=subject.xyz-eye;
	vec3 offset=center-eye;
	float depth=dot(offset,ray)/max(.001,dot(ray,ray));
	float along=clamp(depth,0.,1.);
	vec3 radius=vec3(.87,.46,.87)*scale+subject.w*(.30+.39*along);
	float gap=length((offset-ray*along)/radius);
	return 1.-smoothstep(.97,1.32,gap);
}

float house_cover(vec3 eye, vec3 center, vec3 span, vec4 subject){
	if(subject.w<=0.) return 0.;
	vec2 arm=eye.xz-subject.xz;
	float reach=max(.01,length(arm));
	vec2 along=arm/reach;
	vec2 offset=center.xz-subject.xz;
	float depth=dot(offset,along);
	vec2 side=vec2(-along.y,along.x);
	float width=dot(abs(side),span.xz);
	float radius=dot(abs(along),span.xz);
	float edge=abs(dot(offset,side))-width;
	float near_t=clamp((depth-radius)/reach,0.,1.);
	float ray_height=mix(subject.y,eye.y,near_t);
	vec2 outside=abs(offset-arm*.5)-abs(arm)*.5-span.xz;
	float gap=max(edge,max(outside.x,outside.y));
	gap=max(gap,ray_height-center.y-span.y);
	float margin=subject.w*mix(.68,.25,near_t);
	return smoothstep(-.22,.22,depth)*(1.-smoothstep(margin,margin+.36,gap));
}

float table_overlap(vec4 subject, mat4 model){
	if(subject.w<=0.) return 0.;
	vec2 offset=subject.xz-model[3].xz;
	vec2 local=vec2(dot(offset,model[0].xz),dot(offset,model[2].xz));
	vec2 gap=abs(local)-vec2(.68,.424);
	return 1.-smoothstep(.025,.18,max(gap.x,gap.y));
}

bool leafy_bough(float tag){
	return thicket && !timber && abs(tag-.25)<.005;
}

float parapet_cover(vec3 eye, vec3 center, vec3 span, vec4 actor){
	if(actor.w<=0.) return 0.;
	vec4 feet=vec4(actor.x,center.y-span.y+.05,actor.z,actor.w+1.2);
	return house_cover(eye,center,span,feet);
}

void vertex(){
#ifndef CAMERA_BLEND
	if(parapet_height>0. && PROJECTION_MATRIX[3][3]<.5){
		vec3 span=vec3(.5,parapet_height*.5,.5);
		vec3 center=MODEL_MATRIX[3].xyz+vec3(0.,span.y,0.);
		float cover=max(parapet_cover(CAMERA_POSITION_WORLD,center,span,field_lead),parapet_cover(CAMERA_POSITION_WORLD,center,span,field_second));
		cover=max(cover,parapet_cover(CAMERA_POSITION_WORLD,center,span,field_third));
		VERTEX.y-=(parapet_height-.105)*cover;
	}
	if(kiln && COLOR.a < .22){
		float chapter = round(COLOR.a * 16.);
		if(chapter > orchard_coals){
			COLOR.rgb *= vec3(.19,.14,.21);
			COLOR.a = .75;
		} else {
			COLOR.a = .125;
		}
	}
	if(entrance || (hall_carpet && abs(VERTEX.x)>1.53)){
		float reach=max(VERTEX.z-3.88,0.);
		float compression=1./(1.+reach*4.);
		float height=clamp((VERTEX.y-3.2)/1.1,0.,1.);
		float overhead=height*height*(3.-2.*height);
		float setback=reach*(1.-compression);
		VERTEX.z-=setback*(1.-overhead);
		float slope=mix(compression*compression,1.,overhead);
		float rise=setback*6.*height*(1.-height)/1.1;
		float nz=NORMAL.z/slope;
		NORMAL=normalize(vec3(NORMAL.x,NORMAL.y-rise*nz,nz));
	}
	bool vent=caldera && COLOR.r>.79 && length(VERTEX.xz)<.5;
	if(vent){
		float pulse=sin(TIME*2.8+dot(MODEL_MATRIX[3].xz,vec2(.38,.61))+VERTEX.x*6.-VERTEX.z*4.);
		VERTEX.xz*=1.26;
		VERTEX.y=.965+.16*(VERTEX.y-.416)+.047*pulse;
		NORMAL=normalize(vec3(NORMAL.x,NORMAL.y/.16,NORMAL.z));
	} else if(caldera && COLOR.r>.98){
		float sector=round(atan(VERTEX.z,VERTEX.x)*7./TAU);
		float seed=dot(MODEL_MATRIX[3].xz,vec2(.06711,.00583));
		float exposure=fract(52.982*fract(seed+.373*sector));
		float height=mix(.24,1.,exposure);
		float spread=mix(.87,.96,exposure);
		VERTEX.xz*=spread;
		VERTEX.y=(VERTEX.y+.223)*height-.223;
		NORMAL=normalize(vec3(NORMAL.x,NORMAL.y*spread/height,NORMAL.z));
	}
	if(nursery && COLOR.r>.79 && abs(VERTEX.z)>.2 && PROJECTION_MATRIX[3][3]<.5
			&& field_lead.w+field_second.w+field_third.w>0.){
		float row=round(VERTEX.x/.57);
		float arch=3.96-.071*row*row;
		float side=sign(VERTEX.z);
		vec3 anchor=(MODEL_MATRIX*vec4(.57*row,arch,side*1.30,1.)).xyz;
		anchor.y=clamp(CAMERA_POSITION_WORLD.y,MODEL_MATRIX[3].y,anchor.y);
		float reveal=smoothstep(2.46,3.14,distance(CAMERA_POSITION_WORLD,anchor));
		float drop=arch-VERTEX.y;
		float arc=drop>.4 ? sqrt(max(0.,drop)/5.42) : (abs(VERTEX.z)+.867*drop)/4.6;
		float t=round(arc*14.)/14.;
		vec3 spine=vec3(row*.57,arch-5.42*t*t,side*t*(4.6+t*(-4.7+1.4*t)));
		float taper=smoothstep(.72*t,.72*t+.28,reveal);
		VERTEX=mix(spine,VERTEX,taper);
	}
#endif
	position = (MODEL_MATRIX*vec4(VERTEX,1.0)).xyz;
	axis = abs(normalize(MODEL_NORMAL_MATRIX * NORMAL));
	// Vary the cut of each batch instance and each pigmented paver.
	cutting = vec4(0.,0.,0.,VERTEX.y);
	if((canopy || thicket) && field_lead.w>0. && PROJECTION_MATRIX[3][3]<.5){
		vec2 back=CAMERA_POSITION_WORLD.xz-field_lead.xz;
		float reach=max(.01,length(back));
		vec2 along=back/reach;
		vec2 offset=MODEL_MATRIX[3].xz-field_lead.xz;
		float depth=dot(offset,along);
		float across=abs(dot(offset,vec2(-along.y,along.x)));
		vec4 lead=PROJECTION_MATRIX*VIEW_MATRIX*vec4(field_lead.xyz,1.);
		float limit=min(1.45,reach*.24);
		float block=smoothstep(.31*limit,limit,depth)*(1.-smoothstep(5.4,6.8,across));
		cutting.z=block*(1.-smoothstep(1.,1.12,max(abs(lead.x),abs(lead.y))/max(.001,lead.w)));
	}
	if(boulder && !channel_rock){
		cutting.xy=fract(MODEL_MATRIX[3].xz*vec2(.313,.527)+MODEL_MATRIX[0].xz*.23);
	}
	if(channel_rock) cutting.x=INSTANCE_CUSTOM.r;
	if(boulder && field_lead.w>0. && PROJECTION_MATRIX[3][3]<.5){
		vec3 eye=CAMERA_POSITION_WORLD;
		vec3 center=MODEL_MATRIX[3].xyz+MODEL_MATRIX[1].xyz*.37;
		float scale=length(MODEL_MATRIX[0].xyz);
		float cover=boulder_cover(eye,center,scale,field_lead);
		cover=max(cover,boulder_cover(eye,center,scale,field_second));
		cover=max(cover,boulder_cover(eye,center,scale,field_third));
		cutting.z=max(cover,boulder_cover(eye,center,scale,field_mark));
	}
#ifdef CAMERA_BLEND
	finish=CERAMIC;
#else
	if(caldera){
		vec3 offset=mat3(MODEL_MATRIX)*VERTEX;
		cutting.xy=offset.xz/max(.001,length(MODEL_MATRIX[0].xyz));
		cutting.z=vent ? 1. : 0.;
	}
	if(colony && field_lead.w>0. && PROJECTION_MATRIX[3][3]<.5){
		vec3 eye=CAMERA_POSITION_WORLD;
		vec3 center=MODEL_MATRIX[3].xyz+MODEL_MATRIX[1].xyz;
		vec3 span=vec3(.83,1.,.83)*length(MODEL_MATRIX[1].xyz);
		float cut=house_cover(eye,center,span,field_lead);
		cut=max(cut,house_cover(eye,center,span,field_second));
		cut=max(cut,house_cover(eye,center,span,field_third));
		cut=max(cut,house_cover(eye,center,span,field_mark));
		cutting.z=max(cut,1.-smoothstep(3.9,4.55,distance(eye,MODEL_MATRIX[3].xyz+vec3(0.,1.6,0.))));
	}
	if(wagon_span){
		cutting.xyz=vec3(MODEL_MATRIX[0].xz,VERTEX.x);
	}
	if(dressed || deck){
		cutting.xy=fract(MODEL_MATRIX[3].xz*vec2(.391,.623) + COLOR.rb*vec2(17.,31.));
		cutting.zw=VERTEX.xz;
	}
	finish = crafted ? object_finish(COLOR.rgb) : CERAMIC;
	if(market){
		finish=int(round(UV.x));
		if(finish==LINEN && UV.y>.5){
			float gust=sin(TIME*3.1+position.x*2.3+position.z);
			VERTEX+=vec3(.032*gust,.013*abs(gust),.046*gust)*wind_strength;
		}
	}
	// The opaque coffer reserves half alpha for its stained planks.
	if(crafted && abs(COLOR.a-.5)<.004){
		finish=OAK;
		cutting.xy=vec2(abs(NORMAL.x)>.8 ? VERTEX.z : VERTEX.x, VERTEX.y-.82*VERTEX.z);
		cutting.z=1.;
	}
	if(tabletop){
		cutting.w=0.;
		if(PROJECTION_MATRIX[3][3]<.5 && field_lead.w>0.){
			float overlap=max(table_overlap(field_lead,MODEL_MATRIX),table_overlap(field_second,MODEL_MATRIX));
			overlap=max(overlap,table_overlap(field_third,MODEL_MATRIX));
			vec3 top=MODEL_MATRIX[3].xyz+vec3(0.,.72,0.);
			float cover=view_coverage(top,CAMERA_POSITION_WORLD,PROJECTION_MATRIX,vec2(1.44,6.25),.57);
			cutting.w=max(overlap,smoothstep(.18,.6,cover));
		}
	}
	if(hearth && field_lead.w>0. && PROJECTION_MATRIX[3][3]<.5){
		vec3 center=MODEL_MATRIX[3].xyz+vec3(0.,1.2,0.);
		float depth=-(VIEW_MATRIX*vec4(center,1.)).z;
		float hero_depth=-(VIEW_MATRIX*vec4(field_lead.xyz,1.)).z;
		cutting.z=(1.-smoothstep(2.9,3.85,depth))*smoothstep(.25,1.15,hero_depth-depth);
	}
	if(spring){
		cutting.xy=VERTEX.xz;
		if(VERTEX.y>1.29 && COLOR.g>.55 && COLOR.b>.55) finish=REEF_BEACON;
	}
	if(spring && PROJECTION_MATRIX[3][3]<.5 && field_lead.w>0.){
		vec3 center=MODEL_MATRIX[3].xyz;
		vec3 eye=CAMERA_POSITION_WORLD;
		vec3 lower=center+MODEL_MATRIX[1].xyz*.88;
		vec3 upper=center+MODEL_MATRIX[1].xyz*2.;
		float cover=max(view_coverage(lower,eye,PROJECTION_MATRIX,vec2(1.44,6.25)),view_coverage(upper,eye,PROJECTION_MATRIX,vec2(1.44,6.25)));
		cutting.z=smoothstep(.12,.48,cover);
	}
#endif
	if(framed || pillar){
#ifndef CAMERA_BLEND
		if(framed) finish=house_finish(COLOR.rgb);
#endif
		if(PROJECTION_MATRIX[3][3]<.5 && field_lead.w>0.){
			vec3 center=(MODEL_MATRIX*vec4(house_center,1.)).xyz;
			vec3 span=abs(MODEL_MATRIX[0].xyz)*house_size.x*.5+abs(MODEL_MATRIX[1].xyz)*house_size.y*.5+abs(MODEL_MATRIX[2].xyz)*house_size.z*.5;
			float cut=house_cover(CAMERA_POSITION_WORLD,center,span,field_lead);
			cut=max(cut,house_cover(CAMERA_POSITION_WORLD,center,span,field_second));
			cut=max(cut,house_cover(CAMERA_POSITION_WORLD,center,span,field_third));
			cut=max(cut,house_cover(CAMERA_POSITION_WORLD,center,span,field_mark));
			vec3 clearance=abs(CAMERA_POSITION_WORLD-center)-span;
			float near_wall=max(clearance.y,max(clearance.x,clearance.z));
			cutting.z=max(cut,1.-smoothstep(.04,.32,near_wall));
		}
	}
#ifndef CAMERA_BLEND
	if(furnace){
		finish=furnace_finish(COLOR.rgb);
		cutting.xy=VERTEX.xz;
		cutting.z=max(0.,dot(NORMAL,normalize(vec3(0.,5.04,0.)-VERTEX)));
	}
	if(conservatory){
		finish=conservatory_finish(COLOR.rgb,VERTEX);
		cutting.xy=VERTEX.xz;
		cutting.z=length(VERTEX.xz)>2.51 ? 28. : 32.;
		if(finish==REEF_BEACON){
			vec3 shape=VERTEX.y>6.30 ? vec3(.208,.488,6.806) : vec3(.31,.55,5.44);
			cutting=vec4(VERTEX.xz/shape.x,shape.x/shape.y,(VERTEX.y-shape.z)/shape.y);
		}
	}
	if(kelp){
		// A shared wave moves through each bed, with the tips lagging
		// the anchored bases. Displace in world space across rotated tufts.
		cutting.xy=VERTEX.xz;
		cutting.z=NORMAL.x*NORMAL.x/max(.001,dot(NORMAL.xz,NORMAL.xz));
		float bend=smoothstep(.04,2.6,VERTEX.y);
		float phase=dot(position.xz,vec2(.56,.27))-TIME*1.13+VERTEX.y*.71;
		vec3 flow=vec3(.21*sin(phase),-.018,.086*cos(phase*.79))*bend;
		VERTEX+=transpose(mat3(MODEL_MATRIX))*flow;
	} else
#endif
	if(foliage || (finish == PETAL && !market) || leafy_bough(COLOR.a)){
		float sway=leafy_bough(COLOR.a) && UV.x>=1. ? UV.y*UV.y : 1.;
		VERTEX+=plant_motion(mat3(MODEL_MATRIX),position,VERTEX.y,TIME,wind_strength,sway,canopy || thicket);
	}
#ifdef CAMERA_BLEND
	if(cutting.z<=.001 || cutting.z>=.999) VERTEX=vec3(0.);
#else
	if(pool){
		VERTEX.y+=.021*sin(TIME*1.9+position.x*1.75+position.z)*smoothstep(.0,.31,-.244-UV.y);
	}
#endif
}
bool foreground_growth(vec3 p,vec3 eye,mat3 view,mat4 projection,float strength){
	if(field_lead.w<=0. || projection[3][3]>.5) return false;
	if(cuts_threat(p,eye,projection)) return true;
	if(canopy || thicket) return false;
	float high=p.y-field_lead.y;
	if(high<=-.54) return false;
	vec3 path=field_lead.xyz-eye;
	float squared=max(.001,dot(path,path));
	vec3 leader=view*path;
	if(leader.z>=-.001) return false;
	float along=dot(p-eye,path)/squared;
	if(along>.78) return false;
	float amount=(1.-smoothstep(.61,.78,along))*smoothstep(-.54,.28,high);
	vec2 projected=abs(leader.xy*vec2(projection[0][0],projection[1][1]));
	amount*=1.-smoothstep(-leader.z,-1.18*leader.z,max(projected.x,projected.y));
	return amount*strength>.18;
}
vec2 lava_flow(vec2 at, float clock){
	vec2 stream=at*vec2(.26,.33);
	float crust=texture(grain,stream+vec2(-.08,.11)*clock).r;
	float heat=texture(grain,stream*.62+vec2(.09,-.05)*clock+crust*.31).r;
	return vec2(crust,heat);
}
vec3 nursery_light(vec3 pane, vec3 eye, float grain_value){
	vec3 shell=pane-vec3(0.,2.489,0.);
	vec3 inward=refract(-eye,normalize(shell),.71);
	float b=dot(shell,inward);
	float depth=-b-sqrt(max(.0,b*b+4.-dot(shell,shell)));
	vec3 bed=shell+inward*depth;
	float sector=atan(bed.z,bed.x+.00001)*14./TAU;
	float edge=clamp(length(fwidth(bed))*.56,.009,.14);
	float frame=abs(fract(sector+.5)-.5)*length(bed.xz)*TAU/14.;
	float rib=1.-smoothstep(.025,.037+edge,min(frame,abs(bed.y-.94)));
	float height=bed.y+.18;
	float stem=fract(sector)-.5;
	float phase=floor(sector)*(TAU*5./14.);
	float growth=.5+.5*sin(phase);
	float lean=.14*sin(height*3.7+phase);
	float spine=abs(stem-lean*(1.-4.*stem*stem));
	float blade=fract(height*(3.6+growth)+step(lean,stem)*.5-spine*2.3+growth);
	float leaf=sin(PI*blade)*(.235+.035*growth-.081*height);
	float frond=1.-smoothstep(max(.012,leaf),max(.012,leaf)+edge,spine);
	frond*=1.-smoothstep(1.04,1.23,height-.53*growth+spine*.65);
	float backlight=smoothstep(.55,1.95,bed.y);
	vec3 glow=mix(vec3(.04,.26,.23),vec3(.25,.62,.54),backlight);
	glow*=.81+.4*grain_value;
	glow=mix(glow,vec3(.01,.083,.088),frond*.89);
	return mix(glow,vec3(.025,.075,.09),rib*.87);
}
float pier_shadow(vec2 water, vec3 incident, vec2 tilt){
	vec3 ray=reflect(incident, normalize(vec3(tilt.x*.39,1.,tilt.y*.39)));
	float reach=max(.001,length(ray.xz));
	vec2 direction=ray.xz/reach;
	vec2 start=water-bed_area.xy;
	float shade=0.;
	for(int i=0;i<4;i++){
		vec2 cell=floor(start+direction*(float(i)*1.55))+.5;
		vec4 post=textureLod(canopy_or_bed,clamp(cell,vec2(.5),bed_area.zw-.5)/bed_area.zw,0.);
		if(post.a>0.){
			vec2 delta=cell-start+4.*(post.rg-.5);
			float along=dot(delta,direction);
			float across=abs(dot(delta,vec2(-direction.y,direction.x)));
			float height=max(0.,along-post.b)*max(.04,ray.y)/reach;
			float blur=.06+.052*max(0.,along);
			float body=1.-smoothstep(post.b-blur,post.b+blur,across);
			body*=smoothstep(-post.b,0.,along)*(1.-smoothstep(4.,5.35,along));
			shade=max(shade,body*(1.-smoothstep(post.a*8.-.19,post.a*8.+.19,height)));
		}
	}
	return shade;
}

void fragment(){
	if((boulder || basalt || foliage) && field_ground_mark.w>0. && PROJECTION_MATRIX[3][3]<.5 && position.y>field_ground_mark.y){
		vec3 ray=position-CAMERA_POSITION_WORLD;
		if(ray.y<-.001){
			vec2 below=position.xz+ray.xz*((field_ground_mark.y-position.y)/ray.y);
			vec2 offset=below-field_ground_mark.xz;
			float radius=field_ground_mark.w+.07;
			if(dot(offset,offset)<radius*radius) discard;
		}
	}
	if(tabletop && cutting.w>fract(52.982*fract(dot(FRAGCOORD.xy,vec2(.06711,.00583))))) discard;
#ifdef CAMERA_BLEND
	ALPHA=(1.-cutting.z)*(1.-cutting.z);
#else
	if((canopy || thicket || boulder || pillar) && cutting.z>.001) discard;
#endif
	if((colony || (hearth && cutting.w>.12)) && cutting.z>0. && cutting.z>fract(52.982*fract(dot(FRAGCOORD.xy,vec2(.06711,.00583))))) discard;
	float margin_foliage=kelp ? smoothstep(.21,.35,abs(SCREEN_UV.x-.5)) : 0.;
	if((foliage || thicket) && foreground_growth(position,CAMERA_POSITION_WORLD,mat3(VIEW_MATRIX),PROJECTION_MATRIX,1.-margin_foliage)) discard;
	vec2 clearance=vec2(1.44,6.25);
	if(nursery) clearance=vec2(.64,1.96);
	if(kelp) clearance=mix(clearance,vec2(.25,1.),margin_foliage);
	bool upper=(framed && cutting.w>.22) || (spring && cutting.w>.41 && dot(cutting.xy,cutting.xy)<1.);
	if(upper && cutting.z>0. && cutting.z>fract(52.982*fract(dot(FRAGCOORD.xy,vec2(.06711,.00583))))) discard;
	if(gallery>0 && PROJECTION_MATRIX[3][3]<.5 && field_lead.w>0.){
		if(gallery==2 && CAMERA_POSITION_WORLD.y>4.1 && distance(position.xz,field_lead.xz)<16.) discard;
		if(view_coverage(position,CAMERA_POSITION_WORLD,PROJECTION_MATRIX,vec2(4.,13.),2.55)>.39) discard;
	}
	bool walking_surface=bridge_span && cutting.w<=.14;
	if(foliage || thicket){
		if(view_coverage(position,CAMERA_POSITION_WORLD,PROJECTION_MATRIX,clearance)>.40) discard;
	}else if(!boulder && !pillar && !walking_surface && !tabletop && !spring && !framed && !ground && !pool && cuts_view_range(position,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX,clearance)) discard;
	vec2 p = axis.y>max(axis.x,axis.z) ? position.xz : vec2(axis.x>axis.z ? position.z:position.x,position.y);
	// Keep broad stains continuous over ridges even when the dominant axis changes.
	bool exposed_stone=(natural_rock && (!market || finish==CERAMIC)) || (thicket && !timber && abs(COLOR.a-.625)<.005);
	if(exposed_stone) p = position.xz + position.y * vec2(.47,.81);
	if(crafted && finish==OAK && cutting.z>.99) p=cutting.yx*vec2(1.28,.57);
	float stain = texture(grain,p*0.25).r;
	float detail = texture(grain,p*(timber ? vec2(1.46,0.19):vec2(0.96))+stain*0.06).r;
	// Keep broad weathering independent from the grain of each substrate.
	float grit = .5 + (detail-.5)*.46;
	float variation = clamp(.81+.22*stain+.16*detail,.84,1.16);
	float molten_bank=channel_rock ? cutting.x : (streamed_ground!=0 ? 1.-COLOR.a : 0.);
	float rise_above_channel=max(0.,position.y-channel_level);
	float bank_warmth=molten_bank*(1.-smoothstep(.18,1.21,rise_above_channel));
	float damp=deposits.w>0. ? mix(deposits.w,1.,deposits.x) : max(wet,deposits.x);
	damp*=1.-bank_warmth;
	float sheen=damp*smoothstep(0.38,0.72,stain*0.85+grit*0.15)*((foliage || leafy_bough(COLOR.a)) ? 0.17:1.0);
	ALBEDO = COLOR.rgb*variation*(1.0-0.22*sheen);
	ROUGHNESS=mix(0.9,0.26,sheen);
	SPECULAR=0.15+0.23*sheen;
	if (COLOR.r>0.98 && COLOR.g>0.35) EMISSION=vec3(1.0,0.46,0.07)*0.9;
	else if(COLOR.g>0.75 && COLOR.b>0.67) EMISSION=vec3(0.04,0.62,0.67)*0.74;
	if(OUTPUT_IS_SRGB && exterior_finish){
		EMISSION=sqrt(max(EMISSION,vec3(0.)));
	}
#ifndef CAMERA_BLEND
	if(pool){
		// Two sets of waves meet on the same bank as the dry ground.
		vec4 roll=texture(swell,position.xz*.17+vec2(.021,-.043)*TIME);
		vec4 wake=texture(swell,position.zx*vec2(.24,.32)+vec2(-.024,.069)*TIME+.04*roll.b);
		vec2 tilt=(roll.rg-.5)*.66+(wake.gr-.5)*.39;
		vec3 incident = mat3(INV_VIEW_MATRIX) * -VIEW;
		vec3 upward = normalize(vec3(tilt.x,1.,tilt.y));
		NORMAL=normalize((VIEW_MATRIX*vec4(tilt.x,1.,tilt.y,0.)).xyz);
		float depth=UV.y<0. ? -.244-UV.y : .44;
		float shoal=1.-smoothstep(.01,.42,depth+.08*(roll.b-.5));
		float rim=1.-smoothstep(.0,.11,depth-.045*sin(TIME*2.4+position.x+roll.b*4.));
		float lace=.61*wake.a+.39*roll.a;
		float wash=1.-smoothstep(.018,.051,abs(depth-.095-.07*(roll.b-.5)));
		float foam=max(rim*smoothstep(.39,.78,lace),wash*smoothstep(.53,.75,lace)*.64);
		float facing=clamp(dot(NORMAL,VIEW),0.,1.);
		float fresnel=.021+.979*pow(1.-facing,4.);
		// Trace the mirrored view through the district's actual contact
		// field. Low roots interrupt the waterline. Higher samples widen
		// the reflected silhouette away from the bank.
		float cover = 0.;
		bool local_bank=estuary==1 || estuary==4 || estuary==7;
		float skyline = 0.;
		float high_bank = 0.;
		if (local_bank) {
			vec3 mirror = reflect(incident,upward);
			vec2 slope = mirror.xz/max(.28,mirror.y);
			vec2 base = (position.xz-bed_area.xy)*bed_area.zw+.5;
			vec2 step_uv = slope*bed_area.zw;
			float foot = textureLod(canopy_or_bed,clamp(base+step_uv*.39,.003,.997),.45).r;
			float trunk = textureLod(canopy_or_bed,clamp(base+step_uv*1.18,.006,.994),1.5).r;
			float crown = textureLod(canopy_or_bed,clamp(base+step_uv*2.43,.012,.988),2.5).r;
			cover = 1. - foot*trunk*crown;
			// Filter the capillary waves for the longer ray. Otherwise
			// distant tree tops sparkle across several metres per ripple.
			vec3 high = reflect(incident,normalize(vec3(tilt.x*.37,1.,tilt.y*.37)));
			vec2 reach = high.xz * bed_area.zw / max(.33,high.y);
			float middle = textureLod(canopy_or_bed,clamp(base+reach*3.95,.018,.982),2.15).r;
			float upper = textureLod(canopy_or_bed,clamp(base+reach*6.35,.025,.975),2.82).r;
			high_bank=smoothstep(.09,.62,1.-middle*upper);
			skyline=smoothstep(.041,.73,1.-middle*upper*crown*trunk);
		}
		vec3 bed=mix(vec3(.007,.093,.122),vec3(.072,.292,.235),shoal);
		if(estuary==1){
			// Shallow, silt-laden millrace with a visible downstream current.
			bed=mix(vec3(.022,.135,.116), vec3(.18,.24,.128),shoal);
			float stream=texture(swell,position.xz*vec2(.34,.086)+vec2(.013,TIME*.052)).b;
			foam+=.2*smoothstep(.63,.87,stream);
		}else if(estuary==7){
			// Slow tannin pools beneath the cypress roots.
			bed=mix(vec3(.009,.054,.064),vec3(.041,.19,.102),shoal);
			foam*=.39;
		}else if(estuary==4){
			// Deep open harbour turning aquamarine at the limestone cliffs.
			bed=mix(vec3(.014,.062,.156),vec3(.067,.36,.38),shoal);
			foam=max(foam,smoothstep(.71,.88,lace)*(.19+.49*shoal));
		}
		bed=mix(bed,bed*vec3(1.45,1.04,.83),shoal*lace);
		bed = bed_light(moraine, position.xz, incident, upward, max(.04, depth),
				lace, bed, (.39 + .49 * shoal) * (1. - fresnel));
		float open_sky=1.-smoothstep(.04,.75,cover);
		// Blue-green light travels further through limestone shallows.
		if(estuary==4){
			bed*=mix(vec3(.39,1.58,1.21),vec3(.81,1.29,1.05),shoal);
		}
		ALBEDO=mix(bed*(.68+.36*roll.b+.28*wake.b)*(.47+.53*open_sky),vec3(.52,.74,.72),foam);
		EMISSION=(1.-foam)*open_sky*(vec3(.135,.235,.29)*fresnel+bed*vec3(.033,.125,.14));
		ROUGHNESS=mix(.115+shoal*.14,.78,foam);
		SPECULAR=.15+.46*open_sky;
		if(pier_field){
			float pier=pier_shadow(position.xz,incident,tilt);
			float weight=pier*(1.-foam)*(.87-.37*facing);
			vec3 stone=mix(vec3(.028,.048,.053),vec3(.25,.174,.086),.22+.54*roll.b);
			ALBEDO=mix(ALBEDO,stone,weight);
			EMISSION*=1.-weight;
			SPECULAR=mix(SPECULAR,.14,weight);
		}
		if(local_bank){
			// Keep reflected colours in the lighting path so they track
			// sunlight and moonlight, including in Compatibility.
			vec3 shade=vec3(.029,.047,.033);
			vec3 edge=vec3(.144,.111,.043);
			if(estuary==7){
				shade=vec3(.008,.026,.026);
				edge=vec3(.086,.153,.058);
			}else if(estuary==4){
				shade=vec3(.034,.067,.092);
				edge=vec3(.266,.239,.165);
			}
			float weight=(1.-foam)*skyline*(.83-.34*facing)*(.99-.51*shoal);
			vec3 bank=mix(shade,edge,high_bank*(1.-.79*cover));
			ALBEDO=mix(ALBEDO,bank*(.74+.52*roll.b),weight);
			EMISSION*=1.-weight;
			SPECULAR=mix(SPECULAR,.11,weight);
			ROUGHNESS=mix(ROUGHNESS,.23,weight);
			if(OUTPUT_IS_SRGB && estuary==4){
				vec3 radiance=max(EMISSION,vec3(0.));
				EMISSION=mix(radiance,sqrt(radiance),vec3(.12,.83,1.));
			}
		}
	}
	if(lava){
		vec2 flow=lava_flow(position.xz,TIME);
		float crust=flow.x;
		float heat=flow.y;
		float edge=smoothstep(0.49,0.8,heat+crust*0.12);
		vec4 raft=texture(geology,position.xz*.17+vec2(.012,-.017)*TIME+heat*.043);
		float cooled=smoothstep(.36,.68,crust+.13*raft.g)*(1.-raft.r);
		ALBEDO=vec3(0.065,0.002,0.003);
		EMISSION=mix(vec3(0.58,0.017,0.0),vec3(1.55,0.58,0.011),edge)*smoothstep(0.31,0.45,crust+heat*0.18);
		EMISSION*=.22+.73*(1.-cooled);
		ALBEDO+=cooled*vec3(.055,.017,.015);
		ROUGHNESS=0.8;
	}
	float tide=streamed_ground==1 ? 1.-smoothstep(.0,1.,UV2.x) : 0.;
	if((reef || tide>0.) && habitat==0){
		vec2 uv=position.xz*vec2(0.28,0.36);
		float a=texture(grain,uv+TIME*vec2(0.038,0.051)+detail*0.11).r;
		float b=texture(grain,uv*0.71-TIME*vec2(0.027,0.043)).r;
		float foam=1.0-smoothstep(0.0,0.058,abs(a+b-1.01));
		float depth=reef ? 1. : tide*(.36+.64*smoothstep(.0,.38,UV.y));
		EMISSION=vec3(0.032,0.14,0.159)*foam*depth;
		ROUGHNESS=mix(ROUGHNESS,.76,depth);
	}
#endif
	// Signed face orientation before the two-sided lighting fix and detail
	// normals. Undersides of eaves must stay bare.
	float skyward = dot(NORMAL,VIEW_MATRIX[1].xyz);
	vec3 n = axis;
	if(dot(NORMAL, VIEW)<0.0) NORMAL=-NORMAL;
#ifndef CAMERA_BLEND
	if(dressed){
		// The natural outcrop's fault lines would run through the grout.
		// Dressed stone has a much finer grain, unique to each slab.
		vec4 stone=texture(lithic,p*.81+cutting.xy);
		vec2 tilt=(stone.rg-.5)*.72;
		if(course.x>0. && n.y>.8){
			// Inset curb, chipped shoulder and a polished crown. The pitch
			// includes the gap. Only small cobbles have alternate row offsets.
			vec2 plane=cutting.zw;
			if(course.x<.5){
				plane.x-=.09*mod(floor(plane.y/course.y),2.);
			}
			vec2 cell=fract(plane/course+.5*step(vec2(1.),course))-.5;
			vec2 lip=(.5-abs(cell))*course;
			float margin=min(lip.x,lip.y) + .012*(stone.b-.93);
			float wear=1.-smoothstep(.016,.049,margin);
			vec2 axis2=lip.x<lip.y ? vec2(sign(cell.x),0.) : vec2(0.,sign(cell.y));
			tilt+=axis2*wear*.46;
			stone.b*=mix(.64,1.,smoothstep(.006,.024,margin));
			stone.a=clamp(stone.a+.17*wear+.14*(cutting.y-.5),.21,1.);
		}
		NORMAL=projected_bump(n,tilt,VIEW_MATRIX,NORMAL);
		ALBEDO*=stone.b*(1.46-.61*stone.a);
		AO=stone.b;
		ROUGHNESS=clamp(stone.a-.4*sheen,.21,.96);
		SPECULAR=.36;
		if(waystone){
			float oxide=smoothstep(.44,.72,.36*stain+.48*detail+.48*(1.-stone.b));
			if(COLOR.a>.8){
				float brass=step(COLOR.b,COLOR.g)*step(COLOR.g,COLOR.r);
				ALBEDO=mix(ALBEDO,vec3(.055,.145,.126),brass*oxide*.65);
				METALLIC=brass*(.5-.27*oxide);
				ROUGHNESS=mix(.31,.62,oxide);
				SPECULAR=.46;
			}else{
				vec4 fissure=texture(cleft,p*.61+cutting.xy);
				ALBEDO*=.64+.46*fissure.b;
				AO*=fissure.b;
				ROUGHNESS=mix(ROUGHNESS,fissure.a,.35);
			}
		}
		if(kiln){
			// Per-face finishes from caldera_plaza. The trim is hammered,
			// the clay porous and the worn paving dark and slightly glossy.
			if(COLOR.a < .62){
				if(COLOR.a < .22) EMISSION += COLOR.rgb * vec3(.88,.62,.27);
				float bronze = 1. - step(.38,COLOR.a);
				float oxide = smoothstep(.46,.71,.60*detail+.40*stain+.22*(1.-stone.b));
				float polish = 1.-oxide;
				vec3 patina = mix(vec3(.15,.051,.022),vec3(.058,.135,.108),bronze);
				ALBEDO = mix(ALBEDO*(1.09+.32*polish),patina,oxide*.68);
				METALLIC = .29+.43*polish;
				ROUGHNESS = .34+.27*oxide+.12*stone.a;
				SPECULAR = .48;
			} else {
				float fired = 1.-step(.88,COLOR.a);
				// Offset the old fracture map per block. Seams should stop
				// at the masonry joints and never cross the brass inlay.
				vec4 pits = texture(cleft,p*.57+cutting.xy);
				float wear = mix(.78,.43,fired);
				vec2 lane=abs(cutting.zw);
				float radius=length(lane);
				float verge=smoothstep(1.35,2.42,min(lane.x,lane.y));
				float shoulder=smoothstep(2.15,4.3,radius)*(.26+.74*verge);
				float hollow=1.-smoothstep(.54,.96,min(stone.b,pits.b));
				float scour=smoothstep(.29,.62,.48*stain+.52*detail+.24*hollow);
				float drift=shoulder*scour;
				vec4 grit=texture(scatter,position.xz*.74+.045*vec2(detail,stain));
				float contact=mix(1.,grit.b,drift);
				float chips=grit.a*drift;
				vec2 relief=(pits.rg-.5)*wear+tilt*(.24+.31*shoulder)+(grit.rg-.5)*drift*1.54;
				NORMAL = projected_bump(n,relief,VIEW_MATRIX,NORMAL);
				AO *= mix(1.,pits.b,wear)*contact;
				ALBEDO *= mix(.95,1.14,fired)*(.73+.49*detail)*mix(1.,pits.b,wear);
				ALBEDO=mix(ALBEDO,vec3(.125,.101,.095)*(.62+.7*detail),.43*drift);
				ALBEDO=mix(ALBEDO,mix(vec3(.018,.013,.017),vec3(.34,.21,.112),stain),chips)*contact;
				ROUGHNESS = clamp(.29+.21*stone.a+.21*fired+.14*stain+.31*drift-.32*sheen,.22,.94);
			}
			vec2 quadrant = abs(cutting.zw);
			vec2 vent = vec2(quadrant.x + quadrant.y, quadrant.x - quadrant.y) * .70710678;
			vent.x -= vent_radius;
			vec2 edge = max(abs(vent) - vent_radius * vec2(.073,.177), vec2(0.));
			float falloff = vent_radius > 0. ? max(0., 1. - dot(edge,edge) * 1.36) : 0.;
			float draft = .92 + .055*sin(TIME*2.4+cutting.z) + .025*sin(TIME*5.1+cutting.w);
			float iron = 1.-step(.62,COLOR.a);
			float bounce = falloff*falloff*draft*(.52+.65*detail)*stone.b;
			EMISSION += vec3(.54,.125,.018)*bounce*(.62+.38*iron);
			ROUGHNESS = mix(ROUGHNESS,.32,bounce*.34);
		}
	} else if(deck){
		// Board length follows X. Rotate the grain and its tangent normal together.
		bool top=n.y>max(n.x,n.z);
		vec4 board=texture(oak,(top?p.yx:p)*vec2(.92,.46)+cutting.xy);
		vec2 slope=top?board.gr:board.rg;
		NORMAL=projected_bump(n,(slope-.5)*1.46,VIEW_MATRIX,NORMAL);
		ALBEDO*=board.b*(.39+1.08*board.a);
		AO=board.b;
		ROUGHNESS=clamp(.96-.46*board.a-.41*sheen,.23,.95);
		SPECULAR=.27;
		if(top){
			float end_grain=abs(cutting.z);
			float across=cutting.w/.19;
			float center=abs(fract(across+.5)-.5);
			float bevel=smoothstep(.27,.46,center);
			float split=smoothstep(.62,.97,end_grain+.14*(detail-.5));
			float wear=fract(floor(across+.5)*.618+cutting.x);
			ALBEDO*=mix(vec3(.71,.63,.52),vec3(1.35,1.25,1.04),wear);
			ALBEDO*=1.-.37*bevel-.28*split;
			float pitch=length(vec2(end_grain-.86,center*.19));
			float pixel=clamp(.48*length(fwidth(cutting.zw)),.002,.061);
			float stud=1.-smoothstep(.026-pixel,.026+pixel,pitch);
			float rust=1.-smoothstep(.035,.082,pitch+.03*(stain-.5));
			ALBEDO=mix(ALBEDO*(1.-rust*.53),vec3(.29,.18,.086),stud);
			ROUGHNESS=mix(ROUGHNESS,.35,stud);
			SPECULAR+=.28*stud;
		}
	} else if(framed && finish==LIME){
		// Limewash pools over the aggregate. Wetting and dirt rise
		// unevenly from the stone footing rather than darkening the gable.
		vec4 sand=texture(lithic,p*1.13);
		vec4 wash=texture(moraine,p*.34+stain*.071);
		float heel=1.-smoothstep(.45,1.48,position.y+wash.a*.36-stain*.45);
		float pores=sand.b*mix(.76,1.,wash.b);
		vec2 slope=(sand.rg-.5)*.73+(wash.rg-.5)*.38;
		NORMAL=projected_bump(n,slope,VIEW_MATRIX,NORMAL);
		AO=pores*(1.-.18*heel);
		ALBEDO*=pores*(.77+.34*wash.a+.14*stain)*mix(vec3(1.),vec3(.68,.61,.49),heel);
		ROUGHNESS=clamp(.8+.16*sand.a-.19*sheen,.54,.98);
		SPECULAR=.15;
	} else if(framed && finish==GLASS_PANE){
		float edge=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		float pane=.66+.19*detail+.18*stain;
		ALBEDO=COLOR.rgb*pane;
		EMISSION=vec3(.89,.32,.048)*pane+vec3(.15,.21,.25)*edge*edge;
		ROUGHNESS=.16+.1*stain;
		SPECULAR=.56;
	} else if(market && finish==GLASS_PANE){
		float rim=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		ALBEDO*=.55;
		EMISSION=COLOR.rgb*(.29+.16*detail+.18*rim*rim)*(OUTPUT_IS_SRGB ? 1.42 : 1.);
		if(UV.y>.5){
			float wick=1.-smoothstep(.015,.245,abs(UV.y-1.));
			float halo=wick*(1.-rim*rim);
			EMISSION+=mix(COLOR.rgb,sqrt(COLOR.rgb),.4)*(.21+halo*(OUTPUT_IS_SRGB ? .64 : 1.32));
		}
		ROUGHNESS=.21;
		SPECULAR=.46;
	} else if(market && finish==SKYLIGHT){
		float rim=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		float pearl=smoothstep(.13,.86,rim+.22*(detail-.5));
		ALBEDO=mix(ALBEDO,vec3(.83,.58,.63),pearl*.32);
		ROUGHNESS=.26+.13*stain-.08*sheen;
		SPECULAR=.56;
	} else if((market || framed) && finish==LINEN){
		vec2 thread=p*vec2(125.,173.);
		vec2 weave=cos(thread)*(1.-smoothstep(vec2(.4),vec2(3.),fwidth(thread)));
		ALBEDO*=.88+.18*detail+.058*(weave.x+weave.y);
		ROUGHNESS=.94-.22*sheen;
		SPECULAR=.13;
	} else if((crafted && finish!=OAK) || (framed && finish==ALLOY) || (market && (finish==ALLOY || finish==IRON || finish==VIAL || finish==PETAL))){
		float grazing=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		float glint=grazing*grazing*grazing;
		ROUGHNESS=.67+.14*detail;
		if(market && (finish==IRON || finish==ALLOY)){
			float oxide=smoothstep(.37,.76,stain*.56+detail*.44);
			vec3 tarnish=finish==IRON ? vec3(.26,.082,.038) : vec3(.065,.24,.18);
			ALBEDO=mix(ALBEDO,tarnish,oxide*.44);
			METALLIC=.77-.39*oxide;
			ROUGHNESS=.26+.31*oxide-.09*sheen;
			SPECULAR=.46;
			EMISSION+=ALBEDO*glint*.16;
		}else if(finish==ALLOY){
			METALLIC=.72;
			ROUGHNESS=.27+.22*stain;
			SPECULAR=.48;
			ALBEDO *= 1.1;
			EMISSION += COLOR.rgb*glint*.24;
		} else if(finish==VIAL){
			// Opaque coloured glass avoids a transparency sorting pass for
			// the stacked bottles. Thin edges pick up a cool skylight.
			ROUGHNESS=.14;
			SPECULAR=.49;
			float band=1.-smoothstep(.015,.13,abs(NORMAL.x+.38));
			float shade=.47+.29*max(0.,NORMAL.y);
			ALBEDO=mix(COLOR.rgb*shade,vec3(.74,.86,.89),.47*glint+.18*band);
			EMISSION=.13*COLOR.rgb+vec3(.2,.32,.36)*(glint+.56*band);
		} else if(finish==PETAL){
			ALBEDO*=.84;
			EMISSION+=ALBEDO*(.091+.14*glint);
			ROUGHNESS=.68;
		} else {
			vec4 clay=texture(cleft,p*.72);
			ALBEDO*=(.91+.16*clay.a)*clay.b;
			NORMAL=projected_bump(n,(clay.rg-.5)*.43,VIEW_MATRIX,NORMAL);
			ROUGHNESS=clamp(clay.a-.13*sheen,.37,.93);
		}
	} else if(atoll){
		vec4 pores=texture(lithic,p*2.74);
		float branch=UV.x*smoothstep(.06,.75,1.-UV.y);
		float bud=branch*smoothstep(.27,.61,COLOR.g);
		float rim=smoothstep(.42,.81,COLOR.g)*smoothstep(.28,.55,COLOR.b);
		float tissue=max(branch,rim);
		float translucence=.67+.32*pores.a;
		EMISSION=translucence*(branch*COLOR.rgb*.29+vec3(.84,.27,.09)*bud+vec3(.035,.52,.63)*rim);
		NORMAL=projected_bump(n,(pores.rg-.5)*mix(.62,.21,tissue),VIEW_MATRIX,NORMAL);
		ALBEDO*=mix(.77,1.11,pores.b);
		ROUGHNESS=mix(.81,.38,tissue);
		SPECULAR=.32;
	} else if(colony){
		// Pale new growth on the tips. The grooves in the old limestone
		// are much finer than the surrounding fractured reef.
		vec4 pores=texture(lithic,p*2.74);
		float tips=smoothstep(.19,.77,COLOR.g);
		float blue=smoothstep(.0,.30,COLOR.b-COLOR.r);
		float glow=.82+.18*sin(TIME*1.35+dot(position,vec3(.67,1.48,.27)));
		vec3 light=mix(vec3(1.,.37,.15),vec3(.16,.94,1.),blue);
		EMISSION=COLOR.rgb*.135+light*glow*tips*(.30+.49*pores.a);
		NORMAL=projected_bump(n,(pores.rg-.5)*.47,VIEW_MATRIX,NORMAL);
		ALBEDO*=mix(.76,1.14,pores.b);
		ROUGHNESS=.63-.31*tips;
		SPECULAR=.33;
	} else
#endif
	if(foliage || leafy_bough(COLOR.a)){
		ALBEDO *= mix(vec3(.53,.58,.53),vec3(.90,.98,.86),smoothstep(0.,(canopy || thicket)?4.2:.38,cutting.w));
		if(leafy_bough(COLOR.a) || (canopy && (cinder || cutting.w>.59))){
			// The crown atlas is projected using the rest position, so its
			// veins and notches travel with the vertex wind motion.
			vec4 leaf=texture(canopy_or_bed,position.xz*.46+position.y*vec2(.31,.19));
			bool wood=COLOR.r>COLOR.g*1.24 && COLOR.b<COLOR.g*.81 && COLOR.r<.19;
			if(leafy_bough(COLOR.a) && UV.x>=1.){
				float across=abs(UV.x-1.5)*2.;
				float shoot=(UV.y-.18*across)*8. + .15*leaf.g;
				float taper=1.-abs(fract(shoot)-.5)*2.;
				float close=1.-smoothstep(.24,.83,fwidth(shoot));
				float fringe=.73+close*(.56*taper-.32+.22*(leaf.b-.5));
				if(across>fringe)discard;
				float lit=.76+.39*leaf.b+.24*taper*close+.17*UV.y;
				ALBEDO*=lit;
				EMISSION+=ALBEDO*(.085+.09*across);
				ROUGHNESS=.78-.22*sheen;
			}else if(cinder && UV.x>.001){
				float side=UV.x*2.-1.;
				float midrib=abs(side);
				float spread=min(UV.y/.43,(1.-UV.y)/.57);
				float width=max(.001,spread*(1.-.23*spread*spread*spread));
				float edge=midrib/width;
				float scale=max(fwidth(UV.x),fwidth(UV.y));
				float close=1.-smoothstep(.035,.165,scale);
				float branch=UV.y-.31*midrib-.13*side*side;
				float rib=abs(fract(branch*6.5+.5)-.5);
				float bevel=smoothstep(.75,1.,edge);
				float margin=.054*close*(rib*2.+.45-stain);
				if(edge>1.-margin)discard;
				float spine=1.-smoothstep(.018,.055+scale,midrib);
				float veins=(1.-smoothstep(.02,.095+scale,rib))*(1.-bevel);
				float gold=close*(.50*spine+.21*veins+.24*bevel);
				ALBEDO*=mix(vec3(.77,.65,.57),vec3(1.19,1.28,1.08),UV.y)*(.86+.34*leaf.b);
				ALBEDO=mix(ALBEDO,vec3(.96,.39,.075),gold);
				NORMAL=normalize(NORMAL+(VIEW_MATRIX*vec4(leaf.r-.5,0.,leaf.g-.5,0.)).xyz*.32);
				ROUGHNESS=clamp(.79-.23*leaf.b-.32*sheen,.29,.96);
				EMISSION+=ALBEDO*(.09+.14*bevel+.16*gold);
			}else if(leafy_bough(COLOR.a) || (!wood && cutting.w>1.23)){
				if(leaf.a<.21)discard;
				ALBEDO*=.73+.66*leaf.b;
				NORMAL=normalize(NORMAL+(VIEW_MATRIX*vec4(leaf.r-.5,0.,leaf.g-.5,0.)).xyz*.54);
				ROUGHNESS=clamp(.81-.26*leaf.b-.32*sheen,.29,.96);
				EMISSION+=ALBEDO*.084;
			}else{
				vec4 bark=texture(oak,p*vec2(.76,.36));
				ALBEDO*=(.52+.81*bark.a)*bark.b;
				NORMAL=projected_bump(n,(bark.rg-.5)*.89,VIEW_MATRIX,NORMAL);
				ROUGHNESS=clamp(.93-.28*bark.a-.24*sheen,.35,.94);
				AO=bark.b;
				if(cinder){
					float warmth=1.-smoothstep(.08,1.52,cutting.w);
					float ash=1.-smoothstep(.24,.65,bark.b*detail);
					ALBEDO*=1.+.57*warmth;
					EMISSION+=vec3(.21,.047,.009)*warmth*(.23+.88*ash);
				}
			}
		}
		else if(!canopy){
			// Lift backlit young growth and leave the soil contact dark.
			float tips=smoothstep(.025,.4,cutting.w);
			ALBEDO*=mix(vec3(.75,.77,.71),vec3(1.04,1.,.84),tips);
			ROUGHNESS=.81-.14*tips-.36*sheen;
			SPECULAR=.22;
			if(UV.x>=2. && UV.x<=3. && !kelp){
				float blade=abs(UV.x-2.5)*2.;
				float branch=UV.y-.19*blade-.045*blade*blade;
				float pixel=max(fwidth(blade),fwidth(UV.y));
				float resolve=1.-smoothstep(.08,.36,pixel);
				float spine=1.-smoothstep(.015,.075+pixel,blade);
				float vein=abs(fract(branch*8.+.5)-.5);
				float ribs=1.-smoothstep(.025,.14+pixel,vein);
				float margin=smoothstep(.74,1.,blade);
				float tissue=resolve*(.28*spine+.14*ribs+.17*margin);
				ALBEDO*=1.+tissue;
				ROUGHNESS-=.09*resolve*(1.-margin);
				AO=.78+.22*tips;
				EMISSION+=ALBEDO*(.07+.13*margin)*tips;
			}
			if(kelp && reef_weight>0.){
				vec2 grain_scale=vec2(.78,2.7);
				vec4 face=texture(swell,cutting.wx*grain_scale);
				vec4 flank=texture(swell,cutting.wy*grain_scale);
				vec4 fibres=mix(face,flank,cutting.z)-.5;
				vec3 folds=vec3((face.g-.5)*(1.-cutting.z),.32*fibres.r,(flank.g-.5)*cutting.z);
				vec3 relief=mat3(VIEW_MATRIX)*(mat3(MODEL_MATRIX)*folds)/max(.001,length(MODEL_MATRIX[0].xyz));
				NORMAL=normalize(NORMAL+.62*reef_weight*(relief-NORMAL*dot(relief,NORMAL)));
				ALBEDO*=1.+reef_weight*(.57*fibres.b+.16*fibres.a);
				ROUGHNESS=mix(ROUGHNESS,clamp(ROUGHNESS-.12-.28*fibres.b,.32,.86),reef_weight);
				SPECULAR=mix(SPECULAR,.31,reef_weight);
			}
			EMISSION+=ALBEDO*(.065+.117*tips);
		}
	}
#ifndef CAMERA_BLEND
	else if(!lava && !pool && habitat!=5 && (ground || habitat>0)){
		// Submerged sand has its own bed and shell relief below. Stacking
		// the upland gravel on it obscures the sand and costs two taps.
		vec4 relief=texture(moraine,p*.32);
		float cover=0.;
		if(streamed_ground!=0){
			float shelter=clamp(-UV2.y,0.,1.);
			float grove=max(0.,1.-abs(UV2.x-1.));
			float district_basalt=max(0.,1.-abs(UV2.x-2.));
			float frost=max(0.,1.-abs(UV2.x-3.));
			float brine=streamed_ground==2 ? max(0.,1.-UV2.x) : 0.;
			float salt=max(0.,UV2.x-3.);
			float soil=smoothstep(.54,.92,skyward);
			vec4 district_chips=texture(lithic,p*1.27+.045*stain);
			vec4 grass=texture(scatter,position.xz*.49+.033*stain);
			float noise_edge=1.45*(stain-.5)+.68*(detail-.5)+.97*(grass.a-.55);
			float district_edge=UV.x+noise_edge;
			float district_shoulder=smoothstep(1.21,2.95,district_edge);
			float trail=(1.-smoothstep(1.24,2.37,district_edge))*soil;
			float district_margin=smoothstep(.01,.41,UV.y)*(1.-smoothstep(.16,.86,position.y));
			float ledge=clamp(1.-soil+district_shoulder*(district_basalt+.68*frost),0.,1.);
			cover=district_shoulder*soil*(grove+.86*brine)*(1.-district_margin)*(1.-shelter);
			ledge=max(ledge,shelter);
			vec4 rock=texture(cleft,p*.26+.036*detail);
			relief=mix(relief,rock,ledge*.82);
			float grit_mask=(1.-cover)*(.32+.45*district_shoulder+.22*district_margin);
			relief.rg+=(district_chips.rg-.5)*grit_mask;
			relief.b*=mix(1.,district_chips.b,grit_mask);
			relief=mix(relief,vec4(grass.rg,.78+.22*grass.a,.26+.48*grass.b),cover);
			float rut=abs(UV.x-.77+.16*(stain-.5)+.064*(district_chips.b-.6));
			float district_width=min(.13,.58*fwidth(UV.x));
			float wheel=max(0.,UV2.y)*trail*smoothstep(.24,.58,stain+.28*(detail-.5));
			float groove=wheel*(1.-smoothstep(.035,.142+district_width,rut));
			float district_lip=wheel*(1.-smoothstep(.018,.084+district_width,abs(rut-.17)));
			float grains=.51+.49*district_chips.b;
			float worn=trail*(.44+.56*detail);
			ALBEDO*=mix(vec3(1.),vec3(.54,.78,.42)+grass.a*vec3(.56,.43,.29),cover);
			ALBEDO*=1.+.23*district_lip-.39*groove+.12*worn-.14*district_margin;
			ALBEDO*=1.+(district_chips.a-.5)*(.42*grit_mask+.18*district_basalt);
			float district_crust=(salt+.64*frost+.35*tide)*smoothstep(.61,.82,detail*.27+relief.a*.35+grains*.38);
			ALBEDO=mix(ALBEDO,vec3(.66,.71,.73)*grains,district_crust*district_shoulder*.62);
			ALBEDO*=mix(1.,.58+.28*rock.b+.15*district_chips.b,shelter);
			float film=max(district_margin*.86*(1.-molten_bank),damp*groove);
			ALBEDO*=1.-.27*film;
			ROUGHNESS=mix(ROUGHNESS,rock.a,ledge*(1.-sheen));
			ROUGHNESS=mix(ROUGHNESS,district_chips.a,grit_mask*.46*(1.-sheen));
			ROUGHNESS=mix(ROUGHNESS,.15,film);
			SPECULAR=mix(SPECULAR,.55,film);
			if (UV2.y < -1.5) {
				vec2 blocks = position.xz * vec2(.88, 1.38);
				blocks.x += .5 * mod(floor(blocks.y), 2.);
				vec2 joints = abs(fract(blocks) - .5);
				float edge = max(joints.x, joints.y) + .038 * (detail - .5);
				float mortar = smoothstep(.462, .502, edge);
				float bevel = smoothstep(.39, .465, edge) * (1. - mortar);
				float wear = fract(dot(floor(blocks), vec2(.382, .721)));
				ALBEDO *= (.81 + .38 * wear + .22 * bevel) * (1. - .63 * mortar);
				float seam = abs(abs(position.x) - 2.46);
				float inlay = 1. - smoothstep(.048, .082, seam);
				ALBEDO = mix(ALBEDO, vec3(.36, .172, .067) * grains, inlay);
				ROUGHNESS = mix(.52, .29, stain) + .26 * mortar;
				SPECULAR = .48;
			}
		}
		if(vale){
			vec4 blade=texture(scatter,position.xz*.28+.018*stain);
			vec4 gravel=texture(lithic,position.xz*1.17+.045*stain);
			float track=COLOR.a*3.;
			float soil=1.-smoothstep(.08,.46,position.y);
			float verge=track+1.17*(stain-.5)+.57*(detail-.5)+.97*(blade.a-.56);
			float green=smoothstep(.005,.046,COLOR.g-COLOR.b);
			cover=smoothstep(1.21,2.25,verge)*soil*green;
			float paving=1.-smoothstep(4.,6.,max(abs(position.x+34.)*.42,abs(position.z)));
			float trail=soil*(1.-smoothstep(1.2,2.12,verge))*(1.-paving);
			float rut=abs(track-.79+.26*(stain-.5)+.095*(detail-.5));
			float groove=(1.-smoothstep(.039,.179,rut))*smoothstep(.16,.57,detail)*trail;
			float lip=(1.-smoothstep(.0,.085,abs(rut-.158)))*trail;
			float chips=(1.-cover)*(.44+.56*smoothstep(.68,1.84,track));
			relief.rg+=(gravel.rg-.5)*.69*chips;
			relief.b*=mix(1.,gravel.b,chips*.81);
			relief=mix(relief,vec4(mix(blade.rg,relief.rg,.3),.92+.08*blade.a,.27+.45*blade.b),cover);
			ALBEDO*=mix(vec3(1.),mix(vec3(.77,.82,.57),vec3(1.08,1.14,.91),blade.a),cover);
			ALBEDO*=1.+.17*lip-.30*groove-.15*trail*sheen;
			ROUGHNESS=mix(ROUGHNESS,gravel.a,.24*chips*(1.-sheen));
			ROUGHNESS=mix(ROUGHNESS,.16,groove*damp);
			SPECULAR+=groove*damp*.24;
			if(damp>.84 && trail>0. && rut<.27){
				float hollow=1.-smoothstep(.085,.215,rut+.07*(gravel.b-.65));
				float water=hollow*trail*smoothstep(.84,1.,damp)*smoothstep(.5,.68,stain+.11*(detail-.5));
				vec2 rain_uv=position.xz*2.2;
				vec2 cell=floor(rain_uv);
				float drop=fract(dot(cell,vec2(.347,.713)));
				float age=fract(drop+TIME*1.47);
				vec2 ripple=fract(rain_uv)-.5+.21*(fract(vec2(drop*7.,drop*11.))-.5);
				float ring=length(ripple)-age*.36;
				float wave=(1.-smoothstep(.014,.082,abs(ring)))*(1.-age)*smoothstep(0.,.12,age);
				float sky=1.-clamp(dot(NORMAL,VIEW),0.,1.);
				relief=mix(relief,vec4(.5,.5,1.,.54)+vec4(ripple*wave,0.,0.),water);
				ALBEDO=mix(ALBEDO,vec3(.062,.077,.089)*(.72+sky+.88*wave),water);
				ROUGHNESS=mix(ROUGHNESS,.13,water);
				SPECULAR=mix(SPECULAR,.57,water);
			}
		}
		if(habitat==0 && toll.x!=0. && all(lessThan(abs(position.xz-toll+vec2(3.,0.)),vec2(16.5,12.)))){
			vec2 lane=position.xz-toll;
			vec2 lanes=abs(vec2(lane.x-4.-.17*sin(.65*lane.y),lane.y-.25*sin(.51*lane.x)));
			float district=1.-smoothstep(9.,12.,max(abs(lane.y),abs(lane.x+3.)*.73));
			float road=min(lanes.x,lanes.y);
			vec4 grass=texture(scatter,position.xz*.54+.04*stain);
			vec4 chip=texture(lithic,position.xz*1.23+.074*stain);
			float edge=road+1.3*(grass.a-.55)+2.1*(stain-.5)+.7*(detail-.5);
			cover=smoothstep(1.0,2.57,edge)*district;
			float rut=1.-smoothstep(.045,.18,abs(road-.82+.13*(chip.b-.68)));
			vec3 turf=mix(vec3(.016,.029,.014),vec3(.070,.095,.035),grass.a);
			vec3 loam=mix(ALBEDO,vec3(.103,.071,.041),.52*district);
			ALBEDO=mix(loam,turf*(.45+.62*detail+.41*stain)*(1.-.32*sheen),cover)*(1.-.35*district*rut);
			relief.rg+=(chip.rg-.5)*.74*district;
			relief.b*=mix(1.,chip.b,.84*district);
			relief=mix(relief,vec4(mix(grass.rg,relief.rg,.24),.76+.24*grass.a,.2+.5*grass.b),cover);
		}
		if(habitat==1 || habitat==3 || habitat==7){
			// A broken edge between compacted earth and wiry grass, with
			// gradual colour at a distance and individual blades close up.
			vec4 blades=texture(scatter,position.xz*.47+.026*stain);
			float verge=1.-UV.x+.58*(blades.a-.63)+.31*(stain-.5);
			cover=smoothstep(.21,.81,verge);
			relief=mix(relief,vec4(blades.rg,.78+.21*blades.a,blades.b),cover);
			ALBEDO*=mix(vec3(1.),mix(vec3(.58,.84,.74),vec3(1.27,1.07,.76),blades.a),cover);
		}
		if(habitat==2 || habitat==4){
			vec4 stone=texture(cleft,p*.162);
			relief.rg=mix(stone.rg,relief.rg,.18);
			relief.b=stone.b;
			ROUGHNESS=stone.a;
		}
		if(habitat>0){
			// Fines collect in the hollows between larger stones. The same
			// mask follows damp earth, basalt and frost to the verge.
			vec4 fines=texture(lithic,position.xz*1.17+stain*.051);
			float wear=(.31+.69*UV.x)*(1.-cover);
			relief.rg+=(fines.rg-.5)*.52*wear;
			relief.b*=mix(1.,fines.b,wear*.69);
			relief.a+=wear*(.68-fines.a)*.54;
			ROUGHNESS=mix(ROUGHNESS,fines.a,.38*wear);
			if(limestone){
				float scour=smoothstep(-.06,.22,-UV.y+.09*(stain-.5));
				relief.rg=mix(relief.rg,fines.rg,.56*scour);
				relief.b=mix(relief.b,fines.b,.48*scour);
			}
		}
		NORMAL=projected_bump(n,(relief.rg-.5)*(1.12+.23*cover),VIEW_MATRIX,NORMAL);
		AO=relief.b;
		ALBEDO*=(.61+.79*relief.a)*relief.b;
		ROUGHNESS=clamp(ROUGHNESS+.28*(.52-relief.a)-.08*cover,.21,.97);
	} else if(furnace && finish==EMBER){
		vec2 face_uv=vec2(cutting.x+.61*cutting.y,cutting.w);
		float draft=texture(grain,face_uv*vec2(.82,.34)-vec2(.012,.22)*TIME).r;
		float plume=texture(grain,face_uv*vec2(1.52,.61)+vec2(.26*draft,-.32*TIME)).r;
		float opening=length(vec2(cutting.x,max(0.,cutting.w-1.13)));
		float throat=1.-smoothstep(.36,.80,opening);
		float heat=.27+.28*draft+.65*plume+.19*throat-.31*cutting.w;
		if(cutting.y<2.1 || cutting.w>2.1) heat=.37+.37*plume+.18*draft;
		float coal=smoothstep(.07,.38,heat);
		float core=smoothstep(.42,.91,heat);
		ALBEDO=vec3(.11,.022,.007);
		EMISSION=mix(vec3(.18,.009,.002),vec3(1.17,.16,.012),coal);
		EMISSION+=vec3(.57,.61,.13)*core;
		if(cutting.w>4.6){
			float grate=abs(cutting.w-5.01+.046*(draft-.5));
			float blaze=1.-smoothstep(.012,.139,grate+.071*(plume-.5));
			EMISSION*=.54+.39*plume;
			EMISSION+=vec3(1.45,.69,.19)*blaze;
		}
		ROUGHNESS=.83;
	} else if(furnace && (finish==IRON || finish==ALLOY)){
		float scale=smoothstep(.26,.71,.52*stain+.48*detail);
		float edge=1.-abs(dot(NORMAL,VIEW));
		float gate=1.-smoothstep(.65,1.08,length(vec2(cutting.x,max(0.,cutting.w-1.13))));
		float fire=gate*smoothstep(1.92,2.14,cutting.y);
		float copper=finish==ALLOY ? 1. : 0.;
		ALBEDO=mix(COLOR.rgb*1.18,vec3(.087,.029,.014),scale*.53);
		METALLIC=mix(.86,.42,scale);
		ROUGHNESS=.27+.34*scale-.056*copper;
		SPECULAR=.55;
		EMISSION=(.024+.17*edge*edge)*mix(vec3(.62,.48,.36),vec3(1.,.57,.19),copper);
		EMISSION+=vec3(.84,.18,.024)*fire*(.061+.48*edge*edge+.055*detail);
		if(cutting.w>4.4){
			vec3 offset=vec3(cutting.xy,cutting.w-5.04);
			float glow=1.-smoothstep(.35,.86,length(offset));
			EMISSION+=vec3(.92,.205,.032)*glow*(.12+.87*cutting.z+.19*edge*edge);
		}
	} else if(conservatory && finish==REEF_LAMP){
		vec3 lamp=reef_lamp_offset(cutting.xwy);
		float rim=length(lamp.xz)/(.174+.07619*lamp.y);
		float bevel=smoothstep(.872,.983,rim);
		float wave=.012*sin(TIME*1.6+cutting.x*4.)+.034*(detail-.5);
		float wick=1.-smoothstep(.015,.18,abs(lamp.y-wave)+.071*bevel);
		float flute=sin(106.*rim+8.*detail);
		vec3 glass=mix(vec3(.018,.28,.34),vec3(.14,.78,.71),.5+.5*flute);
		ALBEDO=glass*.22;
		EMISSION=glass*(.68-.39*bevel)+vec3(.87,.93,.61)*wick*(.71+.44*detail);
		ROUGHNESS=.13+.08*bevel;
		SPECULAR=.56;
	} else if(conservatory && finish==FANLIGHT){
		vec2 fan=vec2(abs(cutting.x),cutting.w-1.543);
		vec2 folded=vec2(max(fan.x,fan.y),min(fan.x,fan.y));
		float radius=length(fan);
		vec2 vein=vec2(dot(folded,vec2(.92388,.38268)),dot(folded,vec2(-.38268,.92388)));
		float leaf=length(vec2(vein.x-.331,abs(vein.y)+.16))-.261;
		float border=radius-.536;
		float seam=min(abs(leaf),min(abs(border),abs(radius-.152)));
		float pixel=max(.0005,.48*fwidth(radius));
		float lead=1.-smoothstep(.006-pixel,.006+pixel,seam);
		float ripple=texture(grain,fan*vec2(4.2,2.7)+.19*detail).r;
		float amber=smoothstep(-.088,.14,vein.y+.08*(ripple-.5)+.21*(radius-.36));
		vec3 honey=mix(vec3(.81,.22,.035),vec3(1.,.74,.33),amber);
		vec3 enamel=mix(vec3(.021,.23,.26),honey,1.-smoothstep(-pixel,pixel,leaf));
		enamel=mix(enamel,vec3(.12,.66,.59),smoothstep(-pixel,pixel,border));
		enamel=mix(enamel,vec3(1.,.52,.12),1.-smoothstep(.152-pixel,.152+pixel,radius));
		float bevel=smoothstep(.006,.021,seam);
		vec3 ray=mat3(INV_VIEW_MATRIX)*reflect(-VIEW,NORMAL);
		float gleam=1.-smoothstep(.02,.16,abs(ray.y+.26*ray.x+.18*(stain-.5)+.08*bevel));
		ALBEDO=mix(enamel*.24,vec3(.055,.082,.079),lead);
		EMISSION=(enamel*(.32+.39*detail+.85*ripple)*(.7+.3*bevel)+vec3(.19,.31,.32)*gleam)*(1.-lead);
		METALLIC=.69*lead;
		ROUGHNESS=.14+.14*stain+.19*lead;
		SPECULAR=.53;
	} else if(conservatory && finish==OAK){
		vec2 panel=vec2(cutting.x,cutting.w);
		float id=floor(panel.x*5.538+.5);
		vec4 wood=texture(oak,panel.yx*vec2(.47,1.68)+id*vec2(.18,.37));
		float edge=abs(panel.x*5.538-id);
		float bevel=smoothstep(.39,.48,edge);
		float tide=smoothstep(.09,.64,panel.y+.2*(detail-.5));
		ALBEDO*=wood.b*(.88+1.24*wood.a+.28*bevel)*mix(vec3(.36,.63,.62),vec3(1.),tide);
		EMISSION=ALBEDO*(OUTPUT_IS_SRGB ? .48 : .068);
		ROUGHNESS=.84-.39*wood.a;
		SPECULAR=.32;
		NORMAL=projected_bump(n,(wood.gr-.5)*.72,VIEW_MATRIX,NORMAL);
	} else if(conservatory && (finish==GLASS_PANE || finish==SKYLIGHT)){
		float grazing=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		float fresnel=.045+.955*pow(grazing,4.);
		vec3 ray=mat3(INV_VIEW_MATRIX)*reflect(-VIEW,NORMAL);
		float warp=.006*(detail-.5)+.021*(stain-.5);
		vec2 sky_uv=vec2(ray.x-.32*ray.z,ray.y+warp);
		float ripples=texture(grain,sky_uv*vec2(.24,.48)+vec2(.006,-.003)*TIME,1.5).r;
		float glint=smoothstep(.37,.82,ripples+.15*ray.y);
		float band=1.-smoothstep(.015,.16,abs(ray.y-.61+.18*ray.x+warp+.12*(ripples-.5)));
		float skylight=smoothstep(-.38,.82,ray.y+warp);
		vec3 reflection=mix(vec3(.018,.062,.096),vec3(.29,.68,.77),skylight);
		float crown=finish==SKYLIGHT ? 1. : 0.;
		float sill=smoothstep(.73,1.15,cutting.w);
		float transmission=(.35+.65*sill)*(.72+.36*stain);
		vec3 tint=mix(COLOR.rgb,vec3(.047,.54,.55),.24);
		ALBEDO=tint*(.31+.16*detail);
		EMISSION=tint*transmission*(.69-.36*crown)+reflection*(fresnel+.17*glint+.26*band);
		if(finish==SKYLIGHT){
			vec3 eye=normalize(transpose(mat3(MODEL_MATRIX))*(mat3(INV_VIEW_MATRIX)*VIEW));
			vec3 inside=nursery_light(cutting.xwy,eye,stain);
			float clear=.71*(1.-fresnel);
			ALBEDO*=1.-clear*.68;
			EMISSION+=clear*(inside-tint*transmission*.33);
		}
		ROUGHNESS=.115+.12*stain;
		SPECULAR=.5;
	} else if(conservatory && finish==ALLOY){
		float tarnish=smoothstep(.43,.75,.7*stain+.3*detail);
		float edge=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		ALBEDO=mix(COLOR.rgb*1.28,vec3(.024,.135,.12),.52*tarnish);
		METALLIC=.73-.45*tarnish;
		ROUGHNESS=.24+.31*tarnish;
		SPECULAR=.49;
		EMISSION=COLOR.rgb*(.075+.24*edge*edge);
	} else if(nursery){
		float rim=1.-clamp(dot(NORMAL,VIEW),0.,1.);
		float pearl=smoothstep(.35,.62,COLOR.g)*smoothstep(.12,.26,COLOR.g-COLOR.r);
		float bone=smoothstep(.35,.75,COLOR.r);
		vec4 pores=texture(lithic,p*2.3);
		vec2 bed=position.xz+position.y*vec2(.38,-.27);
		vec4 layer=texture(cleft,bed*1.7+.11*detail);
		float phase=position.y*64.+layer.b*5.+7.*detail+4.*stain;
		float shell=.5+.5*sin(phase+rim*5.)*(1.-smoothstep(.65,3.,fwidth(phase)));
		float tide=.5+.5*sin(13.*position.y+4.*stain+6.*rim-.85*TIME);
		vec3 nacre=mix(vec3(.026,.25,.34),vec3(.31,.78,.72),tide);
		nacre=mix(nacre,vec3(.72,.58,.93),shell*shell*(.22+.48*rim));
		float salt=smoothstep(.38,.82,pores.a*.32+layer.a*.28+detail*.4);
		float patina=bone*salt*(1.-smoothstep(.15,1.55,position.y));
		vec3 ivory=COLOR.rgb*(.47+.55*pores.b)*mix(vec3(1.),vec3(.19,.59,.52),patina);
		NORMAL=projected_bump(n,(pores.rg-.5)*mix(.45,.045,pearl),VIEW_MATRIX,NORMAL);
		ALBEDO=mix(ivory,nacre*(.34+.45*rim)*(.64+.44*layer.b),pearl);
		EMISSION=nacre*pearl*(.09+.48*rim*rim+.18*shell)+bone*vec3(.04,.026,.014);
		ROUGHNESS=mix(.46+.27*pores.a,.13+.11*shell,pearl);
		SPECULAR=.32+.52*pearl;
	}
#endif
	else if(exposed_stone){
		// Only natural rock needs three projections. Reconstruct each packed
		// slope in world space before blending, so a ridge can turn a corner.
		vec3 weights = n*n;
		weights *= weights;
		weights /= max(dot(weights,vec3(1.)),.0001);
		vec3 uvw = position*(furnace ? 1.94 : .51);
		bool outcrop=boulder && !channel_rock;
		if(outcrop){
			uvw*=vec3(.48+.34*cutting.x,1.08+.51*cutting.y,.64);
			uvw.y+=dot(uvw.xz,cutting.xy-.5)*.48;
			uvw+=cutting.xyx;
		}
		vec4 side = texture(cleft,uvw.zy);
		vec4 top = texture(cleft,uvw.xz);
		vec4 face = texture(cleft,uvw.xy);
		vec2 surface = side.ba*weights.x + top.ba*weights.y + face.ba*weights.z;
		vec3 slope = vec3(0.,side.g-.5,side.r-.5)*weights.x
			+ vec3(top.r-.5,0.,top.g-.5)*weights.y
			+ vec3(face.rg-.5,0.)*weights.z;
		if(outcrop){
			float bed=position.y+dot(position.xz,cutting.xy-.5)*.39;
			vec2 ledge=vec2(dot(position.xz,vec2(.73,.46)),bed);
			float layers=texture(grain,ledge*vec2(.38,2.85)+cutting.xy+.08*detail).r;
			vec4 pores=texture(lithic,ledge*vec2(1.34,2.28)+.13*stain);
			float grit_mask=clamp(.44*layers+.35*detail+.21*stain,0.,1.);
			float oxide=smoothstep(.47,.74,.48*stain+.32*layers+.2*cutting.x);
			vec3 pigment=mix(vec3(.33,.415,.52),vec3(.68,.54,.42),oxide);
			float base=1.-smoothstep(-.06,.34,cutting.w+.23*(detail-.5)+.17*(stain-.5));
			float crust=smoothstep(.59,.74,grit_mask+.078*skyward+.16*(1.-surface.x));
			float moss=crust*smoothstep(.06,.72,skyward+.24*base);
			pigment=mix(pigment,vec3(.32,.43,.18),moss*.82);
			ALBEDO*=pigment*(.54+.82*grit_mask+.23*cutting.y)*(1.-.47*base)*pores.b;
			surface.x=mix(.42+.58*surface.x,surface.x,smoothstep(.29,.64,stain));
			slope=slope*.73+vec3(pores.r-.5,pores.g-.5,pores.r-.5)*.41;
			if(frosted_outcrop){
				float shelf=smoothstep(.24,.83,skyward+.42*(grit_mask-.5));
				float rime=shelf*smoothstep(.28,.77,surface.x)*(1.-.68*base);
				vec3 frost=vec3(.49,.62,.73)*(.67+.47*grit_mask);
				ALBEDO=mix(ALBEDO,frost,.69*rime);
				surface.y=mix(surface.y,.89,rime);
				slope*=1.-.46*rime;
			}
		}
		vec3 bump = mat3(VIEW_MATRIX)*slope*(furnace ? .49 : 1.36);
		NORMAL = normalize(NORMAL+bump-NORMAL*dot(bump,NORMAL));
		AO = surface.x;
		if(caldera && cutting.z>.5){
			float radius=length(cutting.xy);
			vec2 eddy=position.xz*1.72+vec2(-.12,.09)*TIME;
			float swirl=texture(grain,eddy+surface.y*.19).r;
			float crust=smoothstep(.24,.68,.59*surface.y+.42*swirl+radius*.45-.28);
			vec3 magma=mix(vec3(2.2,.92,.18),vec3(1.37,.107,.016),crust);
			EMISSION=magma*(1.-.96*smoothstep(.51,.86,crust));
			ALBEDO=vec3(.065,.019,.012);
		} else if((basalt || caldera) && COLOR.r>.98){
			float heat=smoothstep(.17,.47,COLOR.g);
			float crust=smoothstep(.28,.82,.58*surface.x+.42*detail);
			vec3 core=mix(vec3(.29,.025,.004),vec3(1.28,.53,.073),heat);
			EMISSION=core*mix(.21,1.,crust);
		}
		if(conservatory && finish==REEF_FOOTING && weights.y<.5){
			float courses=cutting.z;
			float height=cutting.w+.022*(detail-.5);
			float row=height/.218;
			float around=atan(cutting.y,cutting.x)*courses/TAU+.5*mod(floor(row),2.);
			vec2 joint=fract(vec2(around+.032*(stain-.5),row))-.5;
			vec2 edge=(.5-abs(joint))*vec2(15.4/courses,.218);
			float span=max(.002,.43*length(fwidth(cutting.xyw)));
			float seam=min(edge.x,edge.y);
			float bed=smoothstep(.003-span,.021+span,seam);
			float lip=bed*(1.-smoothstep(.02,.049+span,seam));
			float wear=smoothstep(.04,.41,height+.16*(detail-.5));
			float block=fract(52.982*fract(dot(vec2(mod(floor(around),courses),floor(row)),vec2(.06711,.00583))));
			vec3 stone=mix(vec3(.091,.17,.19),vec3(.27,.32,.286),.66*block+.34*stain);
			stone*=mix(vec3(.39,.68,.63),vec3(1.),wear)*(.41+.59*bed+.31*lip);
			float fit=1.-smoothstep(.648,.704,height);
			ALBEDO=mix(ALBEDO,stone,fit);
			vec3 wash=OUTPUT_IS_SRGB ? vec3(.037,.089,.098) : vec3(.003,.009,.011);
			EMISSION+=wash*surface.x*fit*(.39+.76*bed+.28*lip)*(.51+.49*wear);
		}
		vec3 facet=mat3(INV_VIEW_MATRIX)*NORMAL;
		if(caldera && cutting.z<.5 && COLOR.r<.79){
			vec3 source=vec3(-cutting.x,1.12-cutting.w,-cutting.y);
			float span2=dot(source,source);
			float inward=max(0.,dot(facet,source)*inversesqrt(span2+.04)+.18);
			float falloff=(1.-smoothstep(.16,.84,span2))/(1.+2.1*span2);
			vec3 fire=OUTPUT_IS_SRGB ? vec3(.94,.256,.052) : vec3(.78,.087,.012);
			EMISSION+=fire*inward*falloff*surface.x*(.47+.92*detail);
		}
		if(orchard_ash && COLOR.r<.79 && weights.y<.98){
			float aperture=clamp(.49+dot(facet,vec3(-.28,.59,.24)),.06,1.);
			float exposed=(1.-weights.y)*surface.x*surface.x;
			float ash=smoothstep(.38,.79,.46*surface.y+.31*detail+.23*stain);
			ALBEDO+=vec3(.074,.072,.081)*exposed*ash;
			vec3 skylight=OUTPUT_IS_SRGB ? vec3(.085,.099,.13) : vec3(.008,.011,.018);
			EMISSION+=skylight*exposed*aperture*(.39+.75*detail+.36*ash);
			float rise=position.y+.244;
			float crust=1.-smoothstep(.025,.19,rise+.115*(detail-.5)+.068*(stain-.5));
			ALBEDO*=1.-.46*crust;
			EMISSION+=vec3(.51,.075,.009)*crust*surface.x*(.21+.79*detail);
		}
		if(lava_bounce){
			vec2 flow=lava_flow(position.xz,TIME);
			float heat=smoothstep(.31,.74,flow.x+.18*flow.y);
			float rise=max(0.,position.y+.244);
			float facing=clamp(.55-facet.y,.08,1.);
			float bounce=(.36+.64*heat)*surface.x*(1.-.91*weights.y)/(1.+1.72*rise*rise);
			EMISSION+=vec3(.42,.082,.018)*bounce*(.24+facing)*(.48+1.05*detail);
		}
		ALBEDO *= surface.x*(1.24-.33*surface.y);
		ROUGHNESS = clamp(surface.y-.48*sheen,.2,.97);
		SPECULAR = .31;
	} else if(!reef && !lava && !pool){
		bool board=timber || finish==OAK;
		vec4 relief=board ? texture(oak,p*vec2(.68,.45)) : texture(cleft,p*.51);
		NORMAL=projected_bump(n,(relief.rg-.5)*(board?.96:1.36),VIEW_MATRIX,NORMAL);
		AO=relief.b;
		ALBEDO*=relief.b*(board ? .57+.81*relief.a : 1.24-.33*relief.a);
		ROUGHNESS=clamp((board ? .94-.32*relief.a : relief.a)-.48*sheen,.2,.97);
		SPECULAR=board?.22:.31;
	}
	if(habitat==0 && deposits.x+deposits.y+deposits.z>0.){
		// Only exterior variants receive the active homeland's layer. Water
		// drains from a pitch faster than a flat slab. Reuse the existing
		// weathering noise so the grain stays fixed as a thaw pulls back.
		float exposure=smoothstep(.28,.91,skyward);
		float fleck=.57*stain+.43*detail;
		float hold=exposure*(deck || dressed ? .48 : 1.);
		float film=deposits.x*(1.-bank_warmth)*mix(.13,1.,exposure)*(.56+.44*fleck);
		ALBEDO*=1.-film*(deck || timber ? .36 : .23);
		ROUGHNESS=mix(ROUGHNESS,.21,film*.69);
		SPECULAR=mix(SPECULAR,.47,film*.72);
		if(deposits.y>0. || deposits.z>0.){
			float load=max(deposits.y,deposits.z);
			// Broad drifts span both faces of a pitched roof. Keep the rock
			// projection beneath the dust out of this footprint.
			float drift=texture(grain,position.xz*.113).r;
			float lodged=smoothstep(.52,.98,mix(fleck,drift,.71)+.36*load+.13*hold-.21);
			float coat=hold*(.25+.75*lodged)*smoothstep(.0,.35,load);
			coat*=1.-smoothstep(.01,.38,max(EMISSION.g,EMISSION.r));
			bool powder=deposits.y>deposits.z;
			vec3 dust=powder ? vec3(.67,.78,.91) : vec3(.175,.155,.159);
			ALBEDO=mix(ALBEDO,dust*(.72+.46*detail),coat*(powder ? .69 : .43));
			ROUGHNESS=mix(ROUGHNESS,.93,coat);
			SPECULAR=mix(SPECULAR,.19,coat);
		}
	}
#ifndef CAMERA_BLEND
	if(habitat>0){
		vec2 uv = position.xz*0.162;
		vec4 field = texture(geology,uv);
		float cut = field.r;
		float deposit_field = 0.;
		float fleck = field.g;
		float light = limestone ? stain : field.b;
		float waterline=smoothstep(.03,.23,-UV.y);
		ALBEDO*=1.-.44*waterline;
		ROUGHNESS=mix(ROUGHNESS,.26,waterline);
		// Break up the pale dust on the trail without baking the path layout.
		ALBEDO*=mix(1.,.83+.26*light+.09*fleck,UV.x);
		if(habitat==1){
			// Damp shingle in the floodplain.
			float mud = smoothstep(.50,.72,stain+.1*fleck);
			ALBEDO *= mix(vec3(1.0),vec3(.53,.52,.51),mud);
			ROUGHNESS = mix(.81,.23,max(mud,waterline));
		} else if(habitat==2){
			// Ash gathers over fractured, blue-black glass. Two scales of
			// fractures interrupt one another at the boundaries of the plates.
			vec2 plate_uv=mat2(vec2(.71,.7),vec2(-.7,.71))*uv*.46+.006*stain;
			vec4 crust=texture(geology,plate_uv);
			float ash=smoothstep(.24,.70,.58*stain+.42*crust.g-.18*UV.x);
			float seam=max(cut*.68,crust.r*(.64+.36*fleck));
			float plume=texture(grain,p*.079).r;
			deposit_field=.65*plume+.35*crust.g;
			float heat=smoothstep(.32,.62,.34*stain+.66*plume)*(1.-.6*ash)*(1.-.7*UV.x);
			// Cold fracture shoulders trap windblown fines. Keep the
			// molten centre clear and let traffic scour the trail.
			float pocket=smoothstep(.04,.34,seam)*(1.-smoothstep(.36,.74,seam));
			pocket*=(1.-heat)*(1.-.78*UV.x)*smoothstep(.18,.62,detail);
			ash=mix(ash,1.,.82*pocket);
			deposit_field+=.24*pocket;
			vec3 slate=vec3(.032,.041,.065)*(.48+fleck);
			ALBEDO=mix(slate,ALBEDO*vec3(.82,.99,1.22),.27+.58*ash)*(1.-.77*seam);
			ALBEDO=mix(ALBEDO,vec3(.151,.14,.144)*(.65+.53*fleck),.54*pocket);
			// Dark glass breaks toward the fissures. Loose ash fills in
			// the lips and dulls the reflected light on exposed basalt.
			float bevel=smoothstep(.025,.64,seam);
			float crust_height=(.022*(crust.g-.5)-.058*bevel)*(1.-.74*ash);
			// Spalled edges settle on the cool shoulders. Leave the molten
			// interior, steep banks and frequently travelled paths clear.
			vec4 shards=texture(scatter,position.xz*.58+.035*vec2(stain,plume));
			float apron=smoothstep(.52,.86,n.y)*(1.-.87*UV.x);
			float cold=(1.-smoothstep(.30,.72,seam))*(1.-.74*heat);
			float scree=apron*cold*smoothstep(.22,.59,.57*plume+.43*ash+.22*pocket);
			float chip=shards.a*scree;
			float contact=mix(1.,shards.b,scree);
			vec2 relief=bed_tilt(position.xz,crust_height,.48);
			relief+=1.92*(shards.rg-.5)*scree;
			NORMAL=bed_bump(relief,VIEW_MATRIX,NORMAL);
			vec3 flint=mix(vec3(.018,.018,.026),vec3(.22,.185,.168),fleck);
			ALBEDO=mix(ALBEDO,flint,chip*.94)*contact;
			AO*=contact;
			AO*=1.-.38*bevel*(1.-ash);
			ROUGHNESS=mix(mix(.16+.43*ROUGHNESS,.86,ash)+.11*fleck,.31+.28*fleck,chip);
			SPECULAR=.45-.24*ash;
			// Molten glass lights the rock on both sides of a large fracture.
			// Sample the same plate field through a coarser mip. Keep the
			// bright filament narrow and lose the reflected heat under ash.
			float shoulder=texture(geology,plate_uv,2.25).r;
			float spill=smoothstep(.032,.32,shoulder)*(1.-ash)*(1.-seam);
			vec3 core=vec3(2.45,.38,.017)*seam*seam+vec3(.22,.016,.003)*seam;
			EMISSION += (core+vec3(.46,.064,.007)*spill)*heat*(.9+.1*sin(TIME+uv.x*4.));
		} else if(habitat==3 || habitat==7){
			// Shifting dapple across the trail beneath the canopy.
			float leaf = texture(grain,uv*.63+.021*sin(uv.yx*5.+TIME*.52)).r;
			float dapple = smoothstep(.36,.72,leaf*.72+detail*.28);
			ALBEDO *= mix(vec3(.48,.53,.57),vec3(1.13,1.12,.94),dapple);
			if(habitat==7){
				ROUGHNESS=mix(.69,.19,smoothstep(.39,.63,stain));
				ALBEDO *= vec3(.93,.86,.84);
			}
		} else if(limestone){
			float depth=-UV.y+.12*(stain-.5)+.06*(fleck-.5);
			float soaked_bank=smoothstep(.095,.225,depth);
			float chalk=smoothstep(.005,.095,depth)*(1.-soaked_bank);
			float pores=smoothstep(.32,.76,.68*fleck+.32*detail+.13*(stain-.5));
			ALBEDO *= mix(vec3(.82,.79,.71),vec3(1.21,1.19,1.11),pores)*(1.-cut*(.54-.31*waterline));
			ALBEDO += vec3(.14,.125,.088)*chalk*(.48+.52*pores);
			ALBEDO *= mix(vec3(1.),vec3(.46,.72,.66),soaked_bank);
			ROUGHNESS=mix(.81-.18*pores-.21*sheen,.23,soaked_bank);
		} else if(habitat==4){
			ALBEDO *= (.52+fleck*.86)*(1.-.7*cut);
			ROUGHNESS=clamp(ROUGHNESS+.18*cut-.22*fleck-.3*sheen,.29,.96);
		} else if(habitat==5){
			// Crossed currents refract a slowly moving caustic network.
			vec2 bed=position.xz;
			vec4 sand=texture(swell,bed*.082+stain*.024);
			vec2 warp=(sand.rg-.5)*.11;
			vec2 drift=tide_drift(TIME);
			float caustic=refracted_light(position,drift);
			float pool_light=smoothstep(.22,.75,texture(grain,bed*.042+drift*.23).r+.07*(sand.b-.5));
			// The current has swept the travelled channel smooth. Low ridges
			// curve with the bed instead of following the gravel texture.
			float channel=smoothstep(-.2,1.02,UV.x+.46*(sand.b-.5)+.38*(stain-.5));
			float bend=sin(bed.x*1.37+bed.y*.61+stain*2.1);
			float phase=dot(bed,vec2(3.,10.))+sand.b*5.+stain*1.2+bend*1.63;
			float fork=dot(bed,vec2(-1.18,8.64))+3.8*stain-.9*bend;
			float split=smoothstep(.28,.74,sand.b+.18*bend);
			// Fade crests before their wavelengths fall below two pixels.
			float resolved=1.-smoothstep(.85,3.1,fwidth(phase));
			float wave=mix(sin(phase),sin(fork),split);
			wave+=.16*mix(sin(phase*2.),sin(fork*2.),split)*resolved;
			float ripples=wave*resolved;
			float ridge=smoothstep(.35,.9,sand.b+.35*(1.-UV.x)+.08*detail)*(1.-.59*channel);
			float trench=smoothstep(.19,1.95,-UV.y);
			vec3 silt=ALBEDO*vec3(.63,.65,.64)*(.92+.08*light+.023*ripples);
			vec3 shelf=vec3(.018,.108,.143)*(.42+fleck)*(1.-.7*cut);
			// Strong currents expose the reef face. Accumulated pale coral
			// fragments gather along the shallower edge of the cut.
			vec4 face=texture(cleft,bed*.17+warp);
			vec4 chips=texture(scatter,bed*.5+.073*sin(bed.yx*1.13));
			float outcrop=smoothstep(.49,.83,ridge+.35*(face.b-.8)-.31*UV.x);
			float rubble=smoothstep(.12,.45,ridge)*(1.-outcrop)*(1.-trench)*(1.-.86*channel);
			shelf*=mix(1.,face.b*(.67+face.a),outcrop);
			vec2 slope=mix((sand.rg-.5)*.44,(face.rg-.5)*1.42,outcrop);
			float dunes=(1.-outcrop)*(1.-rubble)*(1.-trench)*(.38+.62*channel);
			float trough=(.5-.5*wave)*dunes*resolved;
			// Currents carry fine sand past heavier shell grit. Anchor
			// patches to the bed so they stay still under moving light.
			float bar=1.-smoothstep(.03,.29,abs(channel-.61+.16*bend));
			float grit_bed=max(trough,bar*(.51+.49*detail))*smoothstep(.24,.61,sand.a+.36*(stain-.5));
			// Keep contact in the sand just outside a shell, where the
			// coverage channel is zero but the cavity channel is still dark.
			float settled=max(rubble,grit_bed*.86)*smoothstep(.48,.87,n.y);
			float shell=settled*chips.a;
			float contact=mix(1.,chips.b,settled);
			slope+=(chips.rg-.5)*1.85*settled;
			// Derive the slope before masking to avoid false rims at rock edges.
			slope+=bed_tilt(bed,.036*wave,.43)*dunes*resolved;
			NORMAL=bed_bump(slope,VIEW_MATRIX,NORMAL);
			AO=mix(1.,face.b,outcrop)*contact*(1.-.17*trough);
			ROUGHNESS=mix(.84-.15*dunes+.12*trough,face.a,outcrop);
			ALBEDO=mix(silt,shelf,ridge*.73)*(1.-.23*grit_bed);
			ALBEDO=mix(ALBEDO,vec3(.144,.112,.076)*(.69+.84*detail),.36*bar*grit_bed);
			vec3 nacre=mix(vec3(.37,.18,.125),vec3(.68,.61,.45),smoothstep(.23,.74,fleck));
			ALBEDO=mix(ALBEDO,nacre,shell*.82)*contact;
			ALBEDO*=mix(vec3(.32,.55,.7),vec3(1.05,1.06,.99),pool_light);
			ROUGHNESS=mix(ROUGHNESS,.34+.22*stain,shell);
			ALBEDO=mix(ALBEDO,vec3(.002,.022,.051),trench*.9);
			float shimmer=caustic*(.21+.79*pool_light)*(1.-trench*.78)*(1.-.21*channel);
			ALBEDO*=vec3(.87,.92,.97)+vec3(.27,.68,.63)*shimmer;
			EMISSION=vec3(.082,.32,.37)*shimmer;
		} else if(habitat==6){
			float ice = smoothstep(.32,.59,stain);
			ROUGHNESS = mix(.88,.18,ice);
			vec4 snow=texture(swell,position.xz*.077+.023*stain);
			deposit_field=snow.b;
			float drift=smoothstep(.37,.76,(.32*stain+.68*snow.b)-UV.x*.28);
			ALBEDO=mix(ALBEDO*(.86+fleck*.23),vec3(.49,.62,.73)*(.67+.47*snow.b),drift*.76);
			ROUGHNESS=mix(ROUGHNESS,.88,drift);
			EMISSION += vec3(.18,.27,.35)*ice*cut;
		}
		// Accumulation uses the existing geology and grain samples. No
		// screen texture or extra sampler, even in the Compatibility path.
		if(deposits.x+deposits.y+deposits.z>0.){
			float apron=smoothstep(.73,.97,axis.y)*(1.-waterline);
			float hollow=.54*stain+.22*detail+.16*light+.08*fleck;
			float trail=clamp(UV.x,0.,1.);
			if(deposits.x>0.){
				float film=deposits.x*apron;
				float gloss=smoothstep(.63,.71,hollow+.19*film+.032*trail)*film*(.3+.7*trail);
				ALBEDO*=1.-.18*film-.21*gloss;
				ROUGHNESS=mix(ROUGHNESS,.155,gloss);
				SPECULAR=mix(SPECULAR,.56,gloss);
				NORMAL=normalize(mix(NORMAL,mat3(VIEW_MATRIX)*vec3(0.,1.,0.),.61*gloss));
			}
			if(habitat==6 && deposits.y>0.){
				float snowfield=.73*deposit_field+.27*hollow+.38*deposits.y-.26*trail;
				float drift=smoothstep(.55,.82,snowfield)*apron;
				float powder=drift*smoothstep(.0,.28,deposits.y);
				ALBEDO=mix(ALBEDO,vec3(.62,.72,.86)*(.74+.36*fleck),powder*.73);
				ROUGHNESS=mix(ROUGHNESS,.94,powder);
				NORMAL=normalize(mix(NORMAL,mat3(VIEW_MATRIX)*vec3(0.,1.,0.),.63*powder));
				EMISSION*=1.-.81*powder;
			}
			if(habitat==2 && deposits.z>0.){
				float blanket=smoothstep(.63,.93,.77*deposit_field+.23*hollow+.32*deposits.z-.18*trail);
				float soot=apron*blanket*(1.-smoothstep(.04,.49,EMISSION.r))*smoothstep(.0,.31,deposits.z);
				ALBEDO=mix(ALBEDO,vec3(.151,.14,.144)*(.65+.53*fleck),.58*soot);
				ROUGHNESS=mix(ROUGHNESS,.93,soot);
			}
		}
	}
	if((wagon_span || (kiln && vent_radius>0.)) && skyward>.83){
		vec2 local=abs(cutting.zw);
		vec2 across=wagon_span ? cutting.xy : (local.x<local.y ? vec2(1.,0.) : vec2(0.,-1.));
		float crossway=wagon_span ? cutting.z : dot(cutting.zw,across);
		float road=wagon_span ? (1.-smoothstep(2.45,2.5,abs(crossway)))*(1.-smoothstep(.022,.065,abs(cutting.w))) : smoothstep(vent_radius*1.11,vent_radius*1.32,length(local))*step(.88,COLOR.a);
		float distance_along=dot(position.xz,vec2(-across.y,across.x));
		float offset=.115*sin(distance_along*.53)+.05*sin(distance_along*1.23)+.064*(detail-.5);
		float axle=crossway-offset;
		float rut=abs(axle)-.79;
		float footprint=min(.11,fwidth(rut)*.52);
		float track=(1.-smoothstep(.03,.108+footprint,abs(rut)))*road;
		float traffic=track*smoothstep(.18,.67,.4*detail+.6*stain);
		float ridge=1.-smoothstep(.018,.09+footprint,abs(abs(rut)-.128));
		float verge=smoothstep(1.32,2.45,abs(crossway));
		float ash=road*(.39*ridge+.88*verge)*smoothstep(.31,.69,.67*stain+.33*detail);
		vec4 dust=texture(scatter,position.xz*.74+.045*vec2(detail,stain));
		ash*=dust.b*(1.-track);
		vec2 slope=across*sign(axle)*clamp(rut*18.,-1.,1.)*traffic;
		NORMAL=normalize(NORMAL+mat3(VIEW_MATRIX)*vec3(-slope.x,0.,-slope.y)*.26);
		ALBEDO=mix(ALBEDO,vec3(.17,.116,.092)*(.58+detail),ash);
		ALBEDO*=1.-.56*traffic;
		ROUGHNESS=mix(mix(ROUGHNESS,.92,ash),.37,traffic);
		SPECULAR=mix(SPECULAR,.42,traffic);
	}
	if(habitat>0 || ground_spill){
		// Keep the terrain detail under a root, lamp or shell. A single
		// world-space field spans the entire district, including inclines.
		vec2 bed_uv = (position.xz-bed_area.xy)*bed_area.zw+.5;
		vec2 bed = texture(canopy_or_bed,clamp(bed_uv, vec2(.001), vec2(.999))).rg;
		// Outside of terrain, only span stonework shares this map.
		// Fade above the walkway in local space so the pillar does not
		// shadow its own lamp, including on a graded approach.
		float floor_weight = (habitat>0 || streamed_ground!=0 || pool) ? 1. : 1.-smoothstep(.06,.56,cutting.w);
		float contact = (1. - bed.r)*floor_weight;
		ALBEDO *= 1. - .68*contact;
		SPECULAR *= 1. - .56*contact;
		EMISSION *= 1. - (habitat==5 ? .75 : .38)*contact;
		if(ground_spill){
			// Signed spill with a small dead band for byte rounding in the mips.
			float spill = bed.g - 128./255.;
			vec3 reflected = vec3(1.,.31,.054)*max(0.,spill-.009)
				+ vec3(.051,.73,.96)*max(0.,-spill-.009);
			vec3 bounce = reflected * (.23 + 3.2*ALBEDO)*floor_weight;
			// Other districts lack the compatibility lift for lava and reefs
			// below. Encode this contribution alone to retain dark stone.
			if (OUTPUT_IS_SRGB && habitat != 2 && habitat != 5) {
				bounce = mix(bounce, sqrt(bounce), .83);
			}
			EMISSION += bounce;
		}
	}
	if(furnace && finish==CERAMIC){
		float stack=smoothstep(2.25,4.64,cutting.w+.37*(stain-.5));
		float soot=stack*(.39+.49*detail);
		float glaze=smoothstep(.32,.68,.44*detail+.56*stain)*(1.-soot);
		ALBEDO*=mix(vec3(1.08,.96,.84),vec3(.35,.38,.42),soot);
		ROUGHNESS=mix(.83,.39,glaze);
		SPECULAR=.24+.29*glaze;
		float spill=length(vec3(cutting.x,max(0.,cutting.w-1.16),cutting.y-2.18));
		EMISSION+=vec3(.31,.057,.006)*(1.-smoothstep(.65,1.43,spill))*(.42+detail);
	}
	if((conservatory || spring) && finish==REEF_BEACON){
		vec3 gem=spring ? (cutting.xwy-vec3(0.,1.98,0.))/vec3(.34,.68,.34) : cutting.xwy;
		float aspect=spring ? .5 : cutting.z;
		mat3 local_view=transpose(mat3(MODEL_MATRIX))*mat3(INV_VIEW_MATRIX);
		vec3 normal_gem=normalize(local_view*NORMAL);
		vec3 through=normalize((local_view*refract(-VIEW,NORMAL,.68))*vec3(1.,aspect,1.));
		vec3 interior=gem-through*min(0.,dot(gem,through));
		float core=1.-smoothstep(.035,.38,length(interior*vec3(1.,.62,1.))+.06*(stain-.5));
		vec2 span_gem=abs(gem.xz);
		float seam=min(span_gem.y,abs(.8660254*span_gem.x-.5*span_gem.y));
		float edge=1.-smoothstep(.0,.055,min(seam,abs(gem.y)));
		float reflection_gem=pow(1.-clamp(dot(NORMAL,VIEW),0.,1.),3.);
		float light=.5+.5*dot(normal_gem,normalize(vec3(-.35,.8,.44)));
		vec3 tint=mix(vec3(.012,.085,.16),vec3(.032,.54,.49),light);
		ALBEDO=tint*.29;
		EMISSION=tint*(.5+.43*detail)+vec3(.47,1.,.89)*(core*.94+edge*.39+reflection_gem*.53);
		if(spring){
			EMISSION+=vec3(.09,.24,.32)*(.45+.55*light);
			if(OUTPUT_IS_SRGB) EMISSION=sqrt(EMISSION);
		}
		ROUGHNESS=.11+.06*stain;
		SPECULAR=.65;
	}
	if(conservatory && finish!=REEF_LAMP && finish!=REEF_BEACON){
		if(cutting.w>4.15){
			float height_gem=cutting.w>5.55 ? 6.806 : 5.44;
			vec3 offset_gem=vec3(cutting.xy,cutting.w-height_gem);
			float falloff=1.-smoothstep(.085,1.02,dot(offset_gem,offset_gem));
			EMISSION+=vec3(.045,.49,.46)*(.16+ALBEDO)*falloff*falloff;
		}
		vec3 lamp=reef_lamp_offset(cutting.xwy);
		lamp.y-=clamp(lamp.y,-.075,.075);
		float distance_sq=dot(lamp,lamp);
		float spill=(1.-smoothstep(.045,.52,distance_sq))/(1.+18.*distance_sq);
		float shade=1.-.85*smoothstep(.08,.26,abs(lamp.y)-.46*length(lamp.xz));
		EMISSION+=vec3(.18,.86,.76)*(.08+ALBEDO)*spill*shade;
	}
#endif
	if(channel_rock && boulder){
		float oxide=smoothstep(.32,.72,.66*stain+.34*detail);
		ALBEDO*=mix(vec3(.18,.14,.17),vec3(.42,.25,.22),oxide);
	}
	if(bank_warmth>0.){
		float crust=1.-smoothstep(.04,.32,rise_above_channel+.13*(stain-.5)+.09*(detail-.5));
		float facet=clamp(.64-.55*skyward,.11,1.);
		float heat=.69+.23*detail+.08*sin(TIME*1.7+position.x*.42+position.z*.66);
		vec3 bounce=vec3(.60,.105,.012)*bank_warmth*heat*(facet+.32*crust);
		ALBEDO*=1.-.53*crust*bank_warmth;
		ROUGHNESS=mix(ROUGHNESS,.86,crust*bank_warmth);
		EMISSION+=OUTPUT_IS_SRGB ? mix(bounce,sqrt(bounce),.58) : bounce;
	}
	if(reef_weight>0. && !ground && !pool){
		float exposure=smoothstep(-.23,.68,skyward);
		float shimmer=reef_weight*refracted_light(position,tide_drift(TIME))*exposure;
		ALBEDO*=mix(vec3(1.),vec3(.86,.96,1.),reef_weight)+vec3(.5,1.32,1.23)*shimmer;
		EMISSION+=vec3(.06,.24,.25)*shimmer*(.3+ALBEDO);
	}
	// glTF and the procedural floor both supply linear vertex colours.
	// Keep shadow detail on the compatibility renderer's sRGB lighting path.
	if(OUTPUT_IS_SRGB){
		float lift = habitat == 5 ? .57 : .31 + mix(floor_lift.x, floor_lift.y, deposits.x);
		if(kelp && reef_weight>0.){
			lift=mix(lift,.94,reef_weight);
			vec3 reflected=sqrt(max(EMISSION,vec3(0.)));
			EMISSION+=reef_weight*vec3(.59,.46,.69)*max(reflected-EMISSION,vec3(0.));
		}else if(foliage && !kelp && !canopy){
			lift=mix(.81,.43,smoothstep(.012,.20,max(ALBEDO.r,max(ALBEDO.g,ALBEDO.b))));
		}else if(indoor_finish){
			lift=timber ? (hall_finish ? .61 : .95) : .67;
		}else if(exterior_finish && !deck){
			float peak=max(ALBEDO.r,max(ALBEDO.g,ALBEDO.b));
			lift=mix(.96,.48,smoothstep(.14,.72,peak));
			if(boulder || (bridge_span && timber)) lift+=mix(floor_lift.x,floor_lift.y,deposits.x);
			if(bridge_span && timber) lift-=.42*deposits.x;
		}else if(streamed_ground==1){
			vec4 district=max(vec4(0.),1.-abs(vec4(UV2.x)-vec4(0.,1.,2.,3.)));
			float lightness=dot(ALBEDO,vec3(.2126,.7152,.0722));
			float snow=.33*(1.-smoothstep(.17,.59,lightness));
			float earth=1.-smoothstep(.36,.8,lightness);
			lift+=dot(district,vec4(vec3(.34,.54,.19)*earth,snow));
			float sand=district.x*smoothstep(.15,.34,lightness);
			float highlight=smoothstep(.32,.62,lightness);
			ALBEDO*=1.+sand*mix(vec3(.09,.064,.14),vec3(-.115,-.126,.056),highlight);
		}else if(habitat==6){
			float snow_value=dot(ALBEDO,vec3(.2126,.7152,.0722));
			lift=mix(.91,.31,smoothstep(.24,.65,snow_value));
		}else if(habitat > 0 && habitat != 2 && habitat != 5){
			float value = max(ALBEDO.r, max(ALBEDO.g, ALBEDO.b));
			lift = mix(.72, .31, smoothstep(.04, .58, value));
		}
		if((conservatory && (finish==GLASS_PANE || finish==SKYLIGHT || finish==FANLIGHT)) || (furnace && finish==EMBER)){
			vec3 radiance=max(EMISSION,vec3(0.));
			EMISSION+=max(sqrt(radiance)-radiance,vec3(0.));
		}
		if(lava_bounce || caldera){
			lift=.72;
			vec3 reflected=sqrt(max(EMISSION,vec3(0.)));
			EMISSION+=vec3(.95,.62,.50)*max(reflected-EMISSION,vec3(0.));
		}
		ALBEDO=mix(ALBEDO,sqrt(clamp(ALBEDO,vec3(0.),vec3(1.))),lift);
		if(waystone && COLOR.a<.8 && reef_weight>0.){
			float glare=smoothstep(.42,.62,max(ALBEDO.g,ALBEDO.b));
			ALBEDO.b*=1.-.043*reef_weight*glare;
		}
		if(streamed_ground==2){
			float rime=max(0.,1.-abs(UV2.x-3.));
			float lightness=dot(ALBEDO,vec3(.2126,.7152,.0722));
			ALBEDO*=1.-.105*rime*smoothstep(.34,.68,lightness);
		}
		// Preserve the thin caustic ridges and cooling cracks in the
		// compatibility path. Only the two ground materials author these masks.
		if (habitat == 2 || habitat == 5) {
			vec3 soft = sqrt(max(EMISSION,vec3(0.)));
			EMISSION = mix(EMISSION, soft, habitat == 5 ? .48 : .42);
		}
	}
}
