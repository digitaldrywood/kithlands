shader_type canvas_item;
uniform vec4 hue : source_color;
void fragment(){
	vec4 portrait=texture(TEXTURE,UV);
	float r=length(UV-.5);
	vec3 ground=mix(hue.rgb,vec3(.019,.03,.045),smoothstep(.12,.58,r));
	vec3 subject = mix(ground,portrait.rgb,portrait.a);
	subject*=1.-.24*smoothstep(.36,.5,r);
	subject=mix(subject,vec3(.87,.65,.32),smoothstep(.468,.475,r)*(1.-smoothstep(.478,.486,r)));
	COLOR = vec4(subject,1.-smoothstep(.492,.499,r));
}
