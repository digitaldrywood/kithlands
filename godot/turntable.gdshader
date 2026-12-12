shader_type spatial;

uniform sampler2D stone : source_color, repeat_enable, filter_linear_mipmap;
varying vec2 local;

void vertex(){
	local = VERTEX.xz;
}

void fragment(){
	float r = length(local);
	float angle = atan(local.y, local.x + .0001);
	float cuts = abs(sin(angle*12.0));
	float rim = smoothstep(.75,.76,r);
	float tile = floor(angle * 3.819719);
	vec3 ore = texture(stone,local*.58 + rim * sin(tile)*.18).rgb;
	float grain = dot(ore,vec3(.30,.55,.15));
	float stamp = abs(r - (.83 + .05*abs(sin(6.*angle))));
	float border = min(abs(r-.75),abs(r-.947));
	float brass = max(1.-smoothstep(.005,.014,border),1.-smoothstep(.003,.011,stamp));
	vec3 slate = mix(vec3(.022,.036,.046),vec3(.22,.28,.31),clamp(grain*2.,0.,1.));
	slate *= 1.-rim*(1.-smoothstep(.008,.078,cuts))*.75;
	float shade = smoothstep(.04,.58,length(local*vec2(.94,1.4)));
	ALBEDO = mix(slate,vec3(.64,.34,.105),brass)*mix(.23,1.,shade);
	METALLIC = .12+.63*brass;
	ROUGHNESS = mix(.83,.33,brass);
}
