struct Camera {
 vp:mat4x4<f32>,
 light:mat4x4<f32>,
 eye:vec4<f32>,
 hero:vec4<f32>,
 clock:vec4<f32>,
 lamp:vec4<f32>,
 spine:vec4<f32>,
 paws:array<vec4<f32>,4>,
 bend:vec4<f32>,
 detail:vec4<f32>,
 tail:array<vec4<f32>,30>,
 guestSpine:vec4<f32>,
 guestPaws:array<vec4<f32>,4>,
 weather:vec4<f32>,
 emote:vec4<f32>,
 feeling:vec4<f32>,
 coat:vec4<f32>,
 season:vec4<f32>,
 childSpine:vec4<f32>,
 childPaws:array<vec4<f32>,4>,
}
@group(0) @binding(0) var<uniform> cam:Camera;
struct Input {
 @location(0) pos:vec3<f32>,
 @location(1) normal:vec3<f32>,
 @location(2) color:vec3<f32>,
 @location(3) part:f32,
 @location(4) origin:vec4<f32>,
 @location(5) motion:vec4<f32>,
}
struct Output {
 @builtin(position) clip:vec4<f32>,
 @location(0) world:vec3<f32>,
 @location(1) normal:vec3<f32>,
 @location(2) color:vec3<f32>,
 @location(3) local:vec3<f32>,
 @location(4) kind:f32,
 @location(5) part:f32,
}
fn turn(p:vec3<f32>,a:f32)->vec3<f32>{
 return vec3<f32>(cos(a)*p.x+sin(a)*p.z,p.y,cos(a)*p.z-sin(a)*p.x);
}
fn pitchAround(p:vec3<f32>,pivot:vec3<f32>,angle:f32)->vec3<f32>{
 let q=p-pivot;
 return pivot+vec3<f32>(q.x,q.y*cos(angle)+q.z*sin(angle),q.z*cos(angle)-q.y*sin(angle));
}
fn posed(i:Input)->Output{
 var o:Output;
 var p=i.pos;
 var n=i.normal;
 let t=cam.hero.w;
 let k=i.motion.y;
 var angle=i.motion.x;
 if (k==5.0){
   // Only the tip of each fur triangle is marked with a double-length normal.
   if(i.part!=3.75 && dot(n,n)>2.25){
     n=normalize(n);
     if(i.motion.z>0.){
       let wet=cam.coat.x;
       let ripple=sin(t*9.+dot(p,vec3<f32>(4.,3.,6.)));
       p=p+vec3<f32>(.039*cam.coat.y*(1.+.25*ripple),-.046*wet,-.019*cam.coat.y)-n*.031*wet;
     }
   }
   let rider=max(0.,i.motion.z);
   let body=select(select(cam.spine*rider,cam.guestSpine,i.motion.z<0.),cam.childSpine,i.motion.z< -1.);
   let flex=cam.bend*rider;
   let detail=cam.detail*rider;
   let zero=vec3<f32>(0.0);
   let bob=body.x+.017*sin(3.0*t)*(1.0-body.z);
   if (i.part>=1.0 && i.part<2.0){
     let joint=u32((i.part-1.0)*32.0);
     if(i.motion.z>0.0){
       p=p+cam.tail[joint].xyz;
     }else{
       let pivot=vec3<f32>(0.0,1.38,-1.07);
       let sway=-.64+.69*sin(1.95*t+angle-f32(joint)*.019);
       p=pivot+turn(p-pivot,sway);
       n=turn(n,sway);
     }
     p.y=p.y+bob;
     p.x=p.x+body.y*1.07;
   }else if(i.part==2.0||i.part>=5.0){
     let front=sign(p.z);
     let index=select(0,2,p.x>0.0)+select(0,1,p.z>0.0);
     var leg=vec4<f32>(0.0,.16,-front*.24,.73);
     if(i.motion.z>0.0){leg=cam.paws[index];}
     if(i.motion.z<0.0){leg=cam.guestPaws[index];}
     if(i.motion.z< -1.){leg=cam.childPaws[index];}
     let spread=select(1.0,.32,i.part==2.0);
     p.x=p.x+sign(p.x)*detail.w*spread;
     if(i.part==6.0){
       let curl=select(detail.y,detail.x,front>0.0);
       p=pitchAround(p,vec3<f32>(p.x,.16,front*.79),curl);
       n=pitchAround(n,zero,curl);
       p.z=p.z+leg.x;
       p.y=p.y+leg.y-.16;
     }else{
       let upper=i.part==2.0;
       let hip=vec2<f32>(1.3+bob,.32*leg.x);
       let joint=leg.wz;
       let a=select(joint,hip,upper);
       let b=select(leg.yx,joint,upper);
       let axis=normalize(a-b);
       let side=vec2<f32>(-axis.y,axis.x);
       let mid=select(.445,1.015,upper);
       let yz=(a+b)*.5+axis*(p.y-mid)*length(a-b)/.62+side*(p.z-front*.79);
       p.y=yz.x;
       p.z=yz.y+front*.79;
       n=vec3<f32>(n.x,axis*n.y+side*n.z);
     }
   }else if(i.part>=3.0 && i.part<4.0){
     if(i.part==3.75){n=turn(vec3<f32>(n.xy*.4,n.z),sign(p.x)*.35);}
     if(i.part==3.25){
       let tip=smoothstep(.28,1.35,abs(p.x));
       // Keep fine tips continuous at the island camera's normal distance.
       p=p+n*(.012*smoothstep(3.0,9.0,cam.clock.z));
       p.y=p.y+tip*(.015*sin(3.1*t+abs(p.x))+.028*body.w);
       p.z=p.z+tip*(.014*sin(2.4*t)-.076*body.z);
     }
     if (i.motion.z>0.) {
       let tip=smoothstep(2.51,3.15,p.y);
       p.x=p.x+sign(p.x)*tip*cam.feeling.x;
       p.y=p.y-tip*abs(cam.feeling.x)*.62;
       p.z=p.z-tip*cam.feeling.x;
       let lid=1.-cam.feeling.y;
       if(i.part==3.75){
         p.y=2.14+(p.y-2.14)*lid;
       }
     }
     let pivot=vec3<f32>(0.0,2.12,1.25);
     let glance=.09*sin(t*1.49)*(1.0-body.z);
     p=pitchAround(turn(p-pivot,glance)+pivot,vec3<f32>(0.0,1.79,.91),flex.z);
     n=pitchAround(turn(n,glance),zero,flex.z);
     p.y=p.y+bob*mix(.48,.84,body.w);
   }else{
     p.y=p.y+bob+flex.y*(1.0-smoothstep(0.0,1.14,abs(p.z)));
     p.x=p.x-body.y*p.z;
   }
   p=pitchAround(p,vec3<f32>(0.0,1.3,0.0),flex.x);
   n=pitchAround(n,zero,flex.x);
   if(i.motion.w==2.0){p.y=p.y-.36*clamp(p.y/1.12,0.0,1.0);}
 }
 if (k==12.0 || (k==5.0 && i.motion.z>0.0)){
   let prop=k==12.0;
   let roll=select(cam.emote.x,i.motion.z*1.56,prop);
   let h=select(1.29,0.,prop);
   if (!prop) {
     p.x=p.x*(1.+cam.emote.z);
     if(p.z>1.68 && p.y<2.05){p.y=p.y-cam.emote.w*.13;}
   }
   let cs=cos(roll);
   let sn=sin(roll);
   p=vec3<f32>(p.x*cs-(p.y-h)*sn,p.x*sn+(p.y-h)*cs+h+select(cam.emote.y,0.,prop),p.z);
   n=vec3<f32>(n.x*cs-n.y*sn,n.x*sn+n.y*cs,n.z);
 }
 if (k==6.0){
   let a=t*0.51+0.58;
   p=vec3<f32>(cos(a)*p.x-sin(a)*p.y,sin(a)*p.x+cos(a)*p.y,p.z);
   n=vec3<f32>(cos(a)*n.x-sin(a)*n.y,sin(a)*n.x+cos(a)*n.y,n.z);
 }
 if(k==7.0){angle=t*1.58;}
 if(k==10.0){
   let flap=0.58+0.75*sin(21.0*t+angle);
   p.y=abs(p.x)*sin(flap);
   p.x=p.x*cos(flap);
   angle=angle+1.5*t;
 }
 var world=turn(p,angle)*i.origin.w+i.origin.xyz;
 if(k==10.0){world=world+vec3<f32>(.55*cos(angle),.68+.22*sin(1.84*t+angle),.55*sin(angle));}
 if(k==7.0){world.y=world.y+0.11*sin(t*3.1+i.motion.z);}
 if(k==4.0||k==3.0){
   let breeze=sin(1.71*t+world.x*1.47+world.z*0.71);
   let gust=cam.weather.x*(0.52+0.32*sin(t*1.12+world.z*.3))+cam.weather.y*.8;
   world.x=world.x+(breeze*(1.0+.58*gust)+gust)*max(0.0,p.y)*select(0.014,0.19,k==4.0);
 }
 if(k==4.){
   let delta=world.xz-cam.hero.xz;
   let press=1.-smoothstep(.12,.94,length(world-cam.hero.xyz));
   world=world+vec3<f32>(delta.x,-.38,delta.y)*press*max(0.,p.y);
 }
 o.world=world;
 o.normal=turn(n,angle);
 o.clip=cam.vp*vec4<f32>(world,1.0);
 o.local=i.pos;
 if(i.part==3.75){o.local=i.normal;}
 o.color=i.color;
 if(k==5. && i.part!=3.75){
   if(i.motion.z>0.){o.color=mix(o.color,vec3<f32>(.46,.27,.15),cam.coat.z*.32)*(1.-.22*cam.coat.x);}
   if(i.motion.w>=4. && i.color.r>.19){
     var tint=vec3<f32>(.93,.85,.68);
     if(i.motion.w==5.){tint=vec3<f32>(.95,.47,.16);}
     if(i.motion.w==6.){tint=vec3<f32>(.38,.43,.52);}
     o.color=mix(o.color,tint,.28);
   }
 }
 o.kind=k;
 o.part=i.part;
 if (k==5.0 && i.motion.w>0.0 && i.part==3.0){o.part=3.5;}
 return o;
}

// Wrap in world coordinates so turning the camera never drags the rain across the landscape.
@vertex fn falling(i:Input)->Output{
 var o:Output;
 let t=cam.hero.w;
 let seed=i.pos;
 let size=i.normal.z;
 let corner=i.normal.xy;
 let snow=cam.weather.w>0.;
 let speed=select(15.+5.*size,1.24+.84*size,snow);
 let wind=select(3.4,1.12,snow);
 let box=vec3<f32>(36.,18.,36.);
 let drift=vec3<f32>(wind*t,-speed*t,0.46*t);
 var p=cam.eye.xyz+(fract(seed+(drift-cam.eye.xyz)/box)-.5)*box;
 let right=normalize(vec3<f32>(cam.vp[0].x,cam.vp[1].x,cam.vp[2].x));
 let up=normalize(vec3<f32>(cam.vp[0].y,cam.vp[1].y,cam.vp[2].y));
 if(snow){
   p.x=p.x+.48*sin(1.44*t+seed.z*39.);
   p.z=p.z+.36*cos(1.27*t+seed.y*35.);
   p=p+(right*corner.x+up*corner.y)*(.029+.066*size*size);
 }else{
   p=p+right*(corner.x*(.011+.008*size))+vec3<f32>(wind,-speed,.46)*corner.y*.014;
 }
 let d=distance(cam.eye.xyz,p);
 let opacity=smoothstep(1.3,3.6,d)*(1.-smoothstep(12.,18.,d));
 o.clip=cam.vp*vec4<f32>(p,1.);
 o.local=vec3<f32>(corner,opacity*(.55+.45*size));
 return o;
}
@fragment fn precip(i:Output)->@location(0) vec4<f32>{
 let p=i.local;
 let drop=(1.-smoothstep(.12,1.,abs(p.x)))*(.64+.36*p.y);
 let flake=1.-smoothstep(.32,1.,length(p.xy));
 let alpha=p.z*(cam.weather.y*drop*.86+cam.weather.w*flake*.96);
 return vec4<f32>(mix(vec3<f32>(.73,.90,1.),vec3<f32>(1.),cam.weather.w),alpha);
}

@vertex fn vs(i:Input)->Output{
 return posed(i);
}
@vertex fn shadowVertex(i:Input)->Output{
 var o=posed(i);
 o.clip=cam.light*vec4<f32>(o.world,1.0);
 return o;
}
@fragment fn depth(i:Output)->@location(0) vec4<f32>{
 return vec4<f32>(i.clip.z,0.0,0.0,1.0);
}
@group(1) @binding(0) var shade:texture_2d<f32>;
@group(1) @binding(1) var nearest:sampler;
fn shadow(pos:vec3<f32>,n:vec3<f32>)->f32{
 let q=cam.light*vec4<f32>(pos+n*0.022,1.0);
 let edge=max(abs(q.x),abs(q.y));
 if(edge>=.99){return 0.0;}
 let st=q.xy*vec2<f32>(0.5,-0.5)+0.5;
 var dark=0.0;
 for(var x:i32=-1;x<=1;x=x+1){
   for(var y:i32=-1;y<=1;y=y+1){
     let offset=vec2<f32>(f32(x),f32(y))/1536.0;
     let z=textureSampleLevel(shade,nearest,st+offset,0.0).r;
     dark=dark+step(z+.00073,q.z);
   }
 }
 return dark*(1.0-smoothstep(.8,.99,edge))/9.0;
}
fn hash(p:vec2<f32>)->f32{
 let q=fract(p*vec2<f32>(0.1031,0.1099));
 let a=q+dot(q,q.yx+33.33);
 return fract((a.x+a.y)*a.x);
}
fn noise(p:vec2<f32>)->f32{
 let a=floor(p);
 let b=fract(p);
 let f=b*b*(3.0-2.0*b);
 return mix(mix(hash(a),hash(a+vec2<f32>(1.0,0.0)),f.x),mix(hash(a+vec2<f32>(0.0,1.0)),hash(a+vec2<f32>(1.0,1.0)),f.x),f.y);
}
fn eyeColor(uv:vec2<f32>,iris:vec3<f32>)->vec3<f32>{
 let rim=vec3<f32>(.13,.075,.105);
 let pupil=vec3<f32>(.085,.047,.105)+vec3<f32>(.075,.055,.09)*smoothstep(.0,.85,-uv.y);
 let r=length(uv);
 let ring=iris*(.68+.44*smoothstep(-.27,.78,-uv.y));
 let irisColor=mix(ring,rim,smoothstep(.81,.88,r));
 let inner=length((uv-vec2<f32>(0.,.045))*vec2<f32>(1.64,1.37));
 let base=mix(pupil,irisColor,smoothstep(.95,1.04,inner));
 let light=1.-smoothstep(.175,.226,length(uv-vec2<f32>(-.21,.37)));
 let glint=1.-smoothstep(.064,.113,length(uv-vec2<f32>(.23,-.29)));
 return mix(base,vec3<f32>(1.),max(light,glint));
}
@fragment fn fs(i:Output)->@location(0) vec4<f32>{
 let pos=i.world;
 let t=cam.hero.w;
 let night=cam.eye.w;
 let dir=normalize(pos-cam.eye.xyz);
 let n=normalize(i.normal);
 let k=i.kind;
 if(k==11.0){return vec4<f32>(i.color,1.0);}
 let sun=normalize(vec3<f32>(-0.54+0.27*cam.clock.x,0.88,0.37));
 let cloudCover=cam.weather.x;
 let rain=cam.weather.y;
 let fog=cam.weather.z;
 let snow=cam.weather.w;
 let grey=mix(vec3<f32>(.78,.85,.91),vec3<f32>(.21,.27,.41),night);
 let horizon=mix(mix(vec3<f32>(0.95,0.962,0.86),vec3<f32>(0.22,0.25,0.48),night),grey,max(cloudCover,fog));
 let lightColor=vec3<f32>(1.0,0.7,0.265);
 let ray=cam.lamp.xyz-cam.eye.xyz;
 let lens=length(ray-dir*clamp(dot(ray,dir),0.0,length(pos-cam.eye.xyz)+.55));
 let flare=lightColor*(exp(-3.2*lens)+.42*exp(-1.2*lens))*cam.lamp.w;
 if(k>8.5&&k<9.5){
   if(cam.season.w>.5){return vec4<f32>(mix(vec3<f32>(.035,.19,.37),vec3<f32>(.25,.92,.89),smoothstep(-.6,.69,dir.y)),1.);}
   if(cam.clock.w>0.5){
     let radius=length(dir.xy+vec2<f32>(0.0,.18));
     let glow=exp(-7.8*radius*radius);
     let stars=dir.xy*68.0;
     let grain=hash(floor(stars));
     let glint=step(.945,grain)*(1.0-smoothstep(.0,.174,length(fract(stars)-.5)))*(.48+.36*sin(t*2.0+grain*690.0));
     let back=mix(vec3<f32>(.095,.083,.20),vec3<f32>(.28,.54,.60),glow);
     return vec4<f32>(back+vec3<f32>(1.0,.84,.52)*glint,1.0);
   }
   var sky=mix(horizon,mix(vec3<f32>(0.29,0.73,0.994),vec3<f32>(0.038,0.069,0.21),night),smoothstep(-0.12,0.32,dir.y));
   sky=mix(sky,grey*(1.-.28*max(0.,dir.y)),max(cloudCover*.94,fog));
   let q=dir.xz/(0.12+max(0.0,dir.y))*1.35+vec2<f32>(0.014*t+.33*cloudCover*sin(.19*t),0.0);
   let cloud=smoothstep(0.62-cloudCover*.32,0.73-cloudCover*.14,noise(q)*0.84+noise(q*3.0)*0.22);
   sky=mix(sky,mix(vec3<f32>(1.0,0.995,0.951),grey*.87,cloudCover),cloud*(1.0-night)*smoothstep(0.025,0.12,dir.y));
   let stars=dir.xy*185.0;
   let star=step(0.992,hash(floor(stars)))*night*(1.0-smoothstep(.02,.39,length(fract(stars)-.5)));
   return vec4<f32>(sky+star*(1.-cloudCover)+flare,1.0);
 }
 var base=i.color;
 if(k==14.||k==15.){
   if(base.g>base.r*1.3){base=select(vec3<f32>(.88,.24,.4),vec3<f32>(.19,.28,.83),k==15.);}
   if(i.local.y>1.8 && base.b<.3){base=select(vec3<f32>(.55,.3,.68),vec3<f32>(.33,.69,.47),k==15.);}
 }
 if(k==16.){return vec4<f32>(.86,.96,1.,1.);}
 if(k>=17.&&k<=20.){
  var dye=vec3<f32>(1.,.37,.59);
  if(k==18.){dye=vec3<f32>(.19,.87,.64);}
  if(k==19.){dye=vec3<f32>(.32,.58,1.);}
  if(k==20.){dye=vec3<f32>(1.,.53,.15);}
  base=mix(base,dye*(.29+dot(base,vec3<f32>(.25,.5,.25))),.69);
 }
 if(k==23.){return vec4<f32>(.054,.091,.148,1.);}
 if(k>=24.){
   let p=pos.xz;
   let flecks=noise(p*4.);
   if(k==24.){base=mix(vec3<f32>(.12,.43,.22),vec3<f32>(.81,.68,.35),noise(p*.72));}
   if(k==25.){base=mix(vec3<f32>(.4,.28,.44),vec3<f32>(.71,.55,.48),noise(p*1.57));}
   if(k==26.){base=vec3<f32>(.068,.56,.85)+.25*sin(p.x*1.7+sin(p.y*2.+t)+t*.6);}
   if(k==28.||k==30.){
     let plank=fract(p.y*1.33);
     base=vec3<f32>(.83,.49,.22)*(.62+.29*smoothstep(.01,.04,plank)+noise(p*vec2<f32>(.91,18.))*.24);
   }
   if(k==29.){base=mix(vec3<f32>(.58,.78,.35),vec3<f32>(.99,.79,.71),noise(p*.47));}
   if(k==31.){base=vec3<f32>(.6,.74,.86);}
   base=base*(.91+.16*flecks);
 }
 if(cam.season.z>.5 && (k==1. || k==3. || k==4.)){
   let leaves=k==3. && i.local.y>1.6;
   if(cam.season.x==0. && leaves){base=mix(base,vec3<f32>(.99,.58,.69),.31);}
   if(cam.season.x==1.){base=base*vec3<f32>(.81,1.04,.88);}
   if(cam.season.x==2.){base=mix(base,vec3<f32>(.94,.44,.11),select(.27,.57,leaves));}
   if(cam.season.x==3.){base=mix(base,vec3<f32>(.91,.96,1.),.8*smoothstep(-.24,.7,n.y+.27));}
 }
 let uv=pos.xz+pos.y*vec2<f32>(0.48,1.12);
 let view=max(0.0,dot(-dir,n));
 if(k>0.5&&k<1.5){
   base=base*(0.90+noise(uv*2.0)*0.14+noise(uv*52.0)*0.07);
   base=base+0.086*smoothstep(.8,.88,noise(uv*11.0));
   if(rain>0.){
     let gloss=smoothstep(.3,.74,noise(uv*1.4));
     base=mix(base*.79,horizon,.45*gloss*(1.-view))*rain+base*(1.-rain);
   }
 }
 if(k>1.5&&k<2.5){
   let ripple=sin(uv.x*4.4+t*1.1+sin(uv.y*4.))+sin(uv.y*6.3-t*.82);
   base=base+vec3<f32>(.39,.41,.29)*smoothstep(1.72,2.,ripple);
   let wave=noise(uv*vec2<f32>(1.8,8.0)+t*.84);
   base=mix(base,horizon,0.47*(1.0-view)+wave*.16)+0.44*smoothstep(.817,.94,wave);
 }
 if(rain>0. && k>.5 && k<2.5){
   let cell=pos.xz*1.42;
   let seed=hash(floor(cell));
   let age=fract(t*1.64+seed*29.);
   let radius=length(fract(cell)-.5);
   let rim=1.-smoothstep(.002,.026,abs(radius-.35*age));
   base=base+vec3<f32>(.36,.54,.64)*rim*rain*(1.-age)*step(.76,seed);
 }
 if(k<0.5){
   base=base*(0.946+noise(uv*vec2<f32>(6.0,43.0))*0.083+noise(uv*100.0)*0.044);
 }
 if(k>4.5&&k<5.5){
   let p=i.local;
   // Paint the white bridge in rest space so head turns and blinking cannot move it.
   if((abs(i.part-3.125)<.01 || abs(i.part-3.625)<.01) && p.z>1.42){
     let wide=i.part<3.25;
     let h=p.y-2.12;
     let shift=base.r*3.+base.g*.87;
     let offset=.019*sin(h*10.+shift)+.012*sin(p.z*18.+h*4.);
     let x=abs(p.x-offset);
     let bridge=select(.069,.107,wide);
     let top=select(.24,.344,wide)+.043*sin(shift*3.);
     let rise=clamp((h+.076)/(top+.076),0.,1.);
     let arch=bridge*sqrt(max(0.,1.-rise*rise));
     let flare=clamp((.18-h+.029*sin(p.x*9.+shift))/.56,0.,1.);
     let cheeks=flare*flare*flare*(.72-.063*sin(p.x*7.));
     let edge=noise(p.xy*vec2<f32>(65.,31.))*.032+noise(p.xy*15.+shift)*.042-.037;
     let width=arch+cheeks+edge;
     let whiteMask=(1.-smoothstep(width-.026,width+.026,x))*(1.-smoothstep(top-.048,top+.02,h+edge)) * smoothstep(1.42,1.65,p.z);
     base=mix(base,vec3<f32>(1.,.957,.89),whiteMask);
   }
   if(i.part==3.0&&p.z<1.2&&p.y>2.06&&abs(p.x)<0.58&&base.y>0.38){
     let stripe=abs(fract(p.x*2.87+0.5+0.04*sin(p.y*9.0))-0.5);
     base=base*(1.0-0.32*(1.0-smoothstep(0.09,0.23,stripe))*smoothstep(2.06,2.72,p.y));
   }
   if(i.part==3.75){
     base=eyeColor(p.xy,i.color);
   }else{
     let strand=noise(vec2<f32>((p.x+p.z*.41)*212.0,p.y*66.0));
     base=base*(0.94+0.12*strand);
   }
 }
 if(snow>0. && (k<1.5 || k==3. || k==4.)){
   let dust=smoothstep(.22,.85,n.y)*(.49+.51*noise(uv*1.5));
   base=mix(base,vec3<f32>(.94,.98,1.),snow*dust);
 }
 let lambert=clamp(dot(n,sun),-1.0,1.0)*(1.-.66*cloudCover);
 let warmth=vec3<f32>(1.0,0.963,0.87);
 let ambient=vec3<f32>(0.70,0.705,0.78)+0.071*n.y;
 var color=base*(ambient+warmth*(0.085+0.263*lambert));
 if(k>4.5&&k<5.5){color=color+warmth*pow(1.0-view,3.0)*.22;}
 let delta=pos.xz-cam.hero.xz;
 if(k<2.5){color=color*(1.0-0.43*exp(-dot(delta,delta)*6.62)/(1.0+cam.clock.y));}
 color=color*mix(vec3<f32>(1.0),vec3<f32>(0.64,0.705,0.8),shadow(pos,n)*(1.-.7*cloudCover));
 color=color*mix(vec3<f32>(1.),vec3<f32>(.77,.86,.98),cloudCover);
 color=color*mix(vec3<f32>(1.0),vec3<f32>(0.34,0.46,0.68),night);
 if(k==30.||k==28.){
   let lights=exp(-abs(length(pos.xz)-8.8))+.6*exp(-abs(pos.z+3.));
   color=color+vec3<f32>(.61,.26,.055)*lights;
 }
 if(k==26.){color=color+vec3<f32>(.03,.34,.48)*pow(noise(uv*2.+t*.47),3.);}
 if(k>6.5&&k<7.5){color=base*(.95+.23*lambert);}
 if(k>7.5&&i.local.y>5.0&&i.local.y<6.0){color=vec3<f32>(1.0,.86,.43);}
 let fromLamp=pos-cam.lamp.xyz;
 let sweep=smoothstep(.86,.99,dot(normalize(fromLamp),normalize(vec3<f32>(cos(t),-.24,sin(t)))));
 color=color+lightColor*(.67*sweep+.44)*cam.lamp.w*exp(-.163*length(fromLamp));
 color=color+base*night*.47*exp(-.32*length(pos-cam.hero.xyz));
 let dist=length(pos-cam.eye.xyz);
 if(cam.season.w>.5){
   let ripple=sin(uv.x*2.8+t+sin(uv.y*2.4))+sin(uv.y*3.6+t*.67+sin(uv.x*3.));
   let caustic=smoothstep(1.31,2.,ripple);
   let lit=color*vec3<f32>(.84,1.,1.05)+vec3<f32>(.18,.34,.31)*caustic;
   return vec4<f32>(mix(lit,vec3<f32>(.026,.39,.54),smoothstep(6.,26.,dist)),1.);
 }
 let beyond=max(0.,dist-max(6.,cam.clock.z));
 let mist=1.-exp(-.00058*max(0.,dist-6.)*max(0.,dist-6.)-.012*fog*fog*beyond*beyond);
 return vec4<f32>(mix(color,horizon,mist)+flare,1.0);
}
