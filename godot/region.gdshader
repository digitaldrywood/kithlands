shader_type spatial;
render_mode cull_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D oak : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D moraine : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D geology : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D sward : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D swell : repeat_enable, filter_linear_mipmap;
uniform sampler2D leaflets : repeat_enable, filter_linear_mipmap;
uniform bool canopy;
uniform int habitat;
uniform float wet;
uniform bool foliage;
uniform bool timber;
uniform bool ground;
uniform bool pool;
uniform bool lava;
uniform bool reef;
uniform vec3 subject;
varying vec3 position;
varying vec3 axis;
void vertex(){
	position = (MODEL_MATRIX*vec4(VERTEX,1.0)).xyz;
	axis = abs((MODEL_MATRIX*vec4(NORMAL,0.0)).xyz);
	if(foliage){
		float gust=sin(TIME*1.5+position.z*1.7+position.x);
		float flex=canopy ? 0. : smoothstep(0.04,0.54,VERTEX.y)*(1.0-smoothstep(0.9,1.6,VERTEX.y));
		VERTEX.x += smoothstep(1.0,4.0,VERTEX.y)*0.048*gust;
		VERTEX.xz += flex*vec2(.042,.019)*(gust+.35*sin(TIME*3.8+position.x*3.));
	}
	if(pool){
		VERTEX.y+=.021*sin(TIME*1.9+position.x*1.75+position.z)*smoothstep(.0,.31,-.244-UV.y);
	}
}
void fragment(){
	// Cut a soft-edged aperture through scenery between the camera and party.
	if(!ground && position.y>0.25){
		vec3 local = (VIEW_MATRIX*vec4(position-subject,0.0)).xyz;
		float r = length((local.xy-vec2(0.0,0.65))*vec2(0.78,1.0));
		float cover = (1.0-smoothstep(1.12,1.68,r))*smoothstep(0.35,1.5,local.z);
		float h = fract(52.982*fract(dot(FRAGCOORD.xy,vec2(0.06711,0.00583))));
		if (cover>h) discard;
	}
	vec2 p = axis.y>max(axis.x,axis.z) ? position.xz : vec2(axis.x>axis.z ? position.z:position.x,position.y);
	float stain = texture(grain,p*0.25).r;
	float detail = texture(grain,p*(timber ? vec2(1.46,0.19):vec2(0.96))+stain*0.06).r;
	float grit = texture(grain,p*2.9).r;
	float sheen=wet*smoothstep(0.38,0.72,stain*0.85+grit*0.15)*(foliage ? 0.17:1.0);
	ALBEDO = COLOR.rgb*clamp(0.88*stain+0.94*detail+0.64*grit-0.25,0.56,1.46)*(1.0-0.22*sheen);
	ROUGHNESS=mix(0.9,0.26,sheen);
	SPECULAR=0.15+0.23*sheen;
	if (COLOR.r>0.98 && COLOR.g>0.35) EMISSION=vec3(1.0,0.46,0.07)*0.9;
	else if(COLOR.g>0.75 && COLOR.b>0.67) EMISSION=vec3(0.04,0.62,0.67)*0.74;
	if(pool){
		// Two sets of waves meet on the same bank as the dry ground.
		vec4 roll=texture(swell,position.xz*.17+vec2(.021,-.043)*TIME);
		vec4 wake=texture(swell,position.zx*vec2(.24,.32)+vec2(-.024,.069)*TIME+.04*roll.b);
		vec2 tilt=(roll.rg-.5)*.71+(wake.gr-.5)*.47;
		NORMAL=normalize((VIEW_MATRIX*vec4(tilt.x,1.,tilt.y,0.)).xyz);
		float depth=UV.y<0. ? -.244-UV.y : .44;
		float shoal=1.-smoothstep(.01,.42,depth+.08*(roll.b-.5));
		float rim=1.-smoothstep(.0,.11,depth-.045*sin(TIME*2.4+position.x+roll.b*4.));
		float foam=rim*smoothstep(.45,.81,wake.a*.6+roll.a*.4);
		float fresnel=pow(1.-clamp(dot(NORMAL,VIEW),0.,1.),3.);
		vec3 bed=mix(vec3(.007,.093,.122),vec3(.072,.292,.235),shoal);
		ALBEDO=mix(bed*(.68+.37*roll.b+.24*wake.b),vec3(.52,.74,.72),foam);
		EMISSION=(1.-foam)*vec3(.135,.235,.29)*fresnel;
		ROUGHNESS=mix(.26,.78,foam);
		SPECULAR=.23;
	}
	if(lava){
		vec2 stream=position.xz*vec2(0.26,0.33);
		float crust=texture(grain,stream+vec2(-0.08,0.11)*TIME).r;
		float heat=texture(grain,stream*0.62+vec2(0.09,-0.05)*TIME+crust*0.31).r;
		float edge=smoothstep(0.49,0.8,heat+crust*0.12);
		vec4 raft=texture(geology,position.xz*.17+vec2(.012,-.017)*TIME+heat*.043);
		float cooled=smoothstep(.36,.68,crust+.13*raft.g)*(1.-raft.r);
		ALBEDO=vec3(0.065,0.002,0.003);
		EMISSION=mix(vec3(0.58,0.017,0.0),vec3(1.55,0.58,0.011),edge)*smoothstep(0.31,0.45,crust+heat*0.18);
		EMISSION*=.22+.73*(1.-cooled);
		ALBEDO+=cooled*vec3(.055,.017,.015);
		ROUGHNESS=0.8;
	}
	if(reef && habitat==0){
		vec2 uv=position.xz*vec2(0.28,0.36);
		float a=texture(grain,uv+TIME*vec2(0.038,0.051)+detail*0.11).r;
		float b=texture(grain,uv*0.71-TIME*vec2(0.027,0.043)).r;
		float foam=1.0-smoothstep(0.0,0.058,abs(a+b-1.01));
		EMISSION=vec3(0.032,0.14,0.159)*foam;
		ROUGHNESS=0.76;
	}
	vec3 n = axis;
	if(dot(NORMAL, VIEW)<0.0) NORMAL=-NORMAL;
	if(foliage){
		ALBEDO *= mix(vec3(0.54,0.59,0.50),vec3(0.82,0.96,0.89),smoothstep(0.0,4.2,position.y));
		if(canopy && position.y>.59){
			// The crown atlas is projected using the rest position, so its
			// veins and notches travel with the vertex wind motion.
			vec4 leaf=texture(leaflets,position.xz*.46+position.y*vec2(.31,.19));
			bool wood=COLOR.r>COLOR.g*1.24 && COLOR.b<COLOR.g*.81 && COLOR.r<.19;
			if(!wood && position.y>1.23){
				if(leaf.a<.21)discard;
				ALBEDO*=.65+.97*leaf.b;
				NORMAL=normalize(NORMAL+(VIEW_MATRIX*vec4(leaf.r-.5,0.,leaf.g-.5,0.)).xyz*.54);
				ROUGHNESS=clamp(.81-.26*leaf.b-.32*sheen,.29,.96);
				EMISSION+=ALBEDO*.084;
			}else{
				vec4 bark=texture(oak,p*vec2(.76,.36));
				ALBEDO*=.32+1.11*bark.a;
			}
		}
	} else if(!reef && !lava && !pool){
		vec4 relief = timber ? texture(oak,p*vec2(0.68,0.45)) : texture(moraine,p*0.32);
		if(habitat==1 || habitat==3 || habitat==7){
			// Soil and meadow are blended using the generated path mask.
			vec4 blades=texture(sward,position.xz*.47+.026*stain);
			float cover=smoothstep(.12,.83,1.-UV.x+.38*(blades.a-.63));
			relief=mix(relief,vec4(blades.rg,.78+.21*blades.a,blades.b),cover);
			ALBEDO=mix(ALBEDO,COLOR.rgb*(.89+.19*stain),cover*.74);
			ALBEDO*=mix(vec3(1.),mix(vec3(.64,.84,.71),vec3(1.13,1.02,.74),blades.a),cover);
		}
		vec2 tilt = relief.rg*2.0-1.0;
		vec3 bump = n.y>max(n.x,n.z) ? vec3(tilt.x,0.,tilt.y) :
			(n.x>n.z ? vec3(0.,tilt.y,tilt.x) : vec3(tilt,0.));
		vec3 slope = (VIEW_MATRIX*vec4(bump,0.)).xyz;
		NORMAL = normalize(NORMAL + slope*(timber ? 0.62 : 0.76));
		AO = relief.b;
		ALBEDO *= mix(0.24,1.74,relief.a)*relief.b;
		ROUGHNESS = clamp(ROUGHNESS+0.32*(0.52-relief.a),0.19,0.98);
	}
	if(habitat>0){
		vec2 uv = position.xz*0.162;
		vec4 field = texture(geology,uv);
		float cut = field.r;
		float fleck = field.g;
		float light = field.b;
		float waterline=smoothstep(.03,.23,-UV.y);
		ALBEDO*=1.-.44*waterline;
		// Break up the pale dust on the trail without baking the path layout.
		ALBEDO*=mix(1.,.83+.26*light+.09*fleck,UV.x);
		if(habitat==1){
			// Damp shingle in the floodplain.
			float mud = smoothstep(.50,.72,stain+.1*fleck);
			ALBEDO *= mix(vec3(1.0),vec3(.53,.52,.51),mud);
			ROUGHNESS = mix(.81,.23,max(mud,waterline));
		} else if(habitat==2){
			// Heat breaks through fissures in cooling basalt.
			ALBEDO *= (.52+fleck*.72)*(1.-.74*cut);
			EMISSION += vec3(.85,.115,.009)*cut*cut*smoothstep(.38,.68,stain)*(.87+.13*sin(TIME+uv.x*4.));
		} else if(habitat==3 || habitat==7){
			// Shifting dapple across the trail beneath the canopy.
			float leaf = texture(grain,uv*.63+.021*sin(uv.yx*5.+TIME*.52)).r;
			float dapple = smoothstep(.36,.72,leaf*.72+detail*.28);
			ALBEDO *= mix(vec3(.48,.53,.57),vec3(1.13,1.12,.94),dapple);
			if(habitat==7){
				ROUGHNESS=mix(.69,.19,smoothstep(.39,.63,stain));
				ALBEDO *= vec3(.93,.86,.84);
			}
		} else if(habitat==4){
			ALBEDO *= (.52+fleck*.86)*(1.-.7*cut);
			ROUGHNESS=clamp(.74+.22*cut-.36*fleck,.35,.97);
		} else if(habitat==5){
			float ray=texture(geology,uv+vec2(TIME*.012,.02*sin(uv.x*6.0+TIME*.51))).a;
			float band=texture(geology,uv.yx*.87-vec2(TIME*.017,.025*detail)).a;
			vec4 sand=texture(swell,position.xz*.13+stain*.041);
			NORMAL=normalize(NORMAL+(VIEW_MATRIX*vec4(sand.r-.5,0.,sand.g-.5,0.)).xyz*.64);
			ALBEDO*=.62+light*.18+sand.b*.43;
			EMISSION=vec3(.093,.31,.29)*(ray*band+.32*ray+.26*band);
		} else if(habitat==6){
			float ice = smoothstep(.32,.59,stain);
			ROUGHNESS = mix(.88,.18,ice);
			vec4 snow=texture(swell,position.xz*.077+.023*stain);
			float drift=smoothstep(.37,.76,(.32*stain+.68*snow.b)-UV.x*.28);
			ALBEDO=mix(ALBEDO*(.86+fleck*.23),vec3(.49,.62,.73)*(.67+.47*snow.b),drift*.76);
			ROUGHNESS=mix(ROUGHNESS,.88,drift);
			EMISSION += vec3(.18,.27,.35)*ice*cut;
		}
	}
	// glTF and the procedural floor both supply linear vertex colours.
	// Keep shadow detail on the compatibility renderer's sRGB lighting path.
	if(OUTPUT_IS_SRGB){
		ALBEDO=mix(ALBEDO,sqrt(clamp(ALBEDO,vec3(0.),vec3(1.))),.31);
	}
}
