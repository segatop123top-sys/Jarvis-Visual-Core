var UltronOrb=(()=>{var Y=Object.defineProperty;var pt=Object.getOwnPropertyDescriptor;var mt=Object.getOwnPropertyNames;var ft=Object.prototype.hasOwnProperty;var bt=(n,a,t)=>a in n?Y(n,a,{enumerable:!0,configurable:!0,writable:!0,value:t}):n[a]=t;var gt=(n,a)=>{for(var t in a)Y(n,t,{get:a[t],enumerable:!0})},dt=(n,a,t,e)=>{if(a&&typeof a=="object"||typeof a=="function")for(let r of mt(a))!ft.call(n,r)&&r!==t&&Y(n,r,{get:()=>a[r],enumerable:!(e=pt(a,r))||e.enumerable});return n};var vt=n=>dt(Y({},"__esModule",{value:!0}),n);var p=(n,a,t)=>bt(n,typeof a!="symbol"?a+"":a,t);var Ot={};gt(Ot,{DONE_MS:()=>tt,ERROR_MS:()=>et,NeuralOrb:()=>Q,ORB_PARAMS:()=>j,OrbParams:()=>K,PARAM_INDEX:()=>I,WAKE_MS:()=>$,resolveOrbState:()=>nt});var xt=["morph","ring","spin","flow","fire","pulse","heat","ember","ripple","glitch","bright","core","effort","energy","flush","scatter"],I=Object.fromEntries(xt.map((n,a)=>[n,a])),j={idle:[0,0,.35,.1,.1,.5,0,0,0,0,.85,.15,0,.05,0,0],wake:[.04,0,.7,.2,.35,1,.15,0,.3,0,1.15,.45,0,.6,1,0],listen:[.08,0,.45,.2,.2,.8,.05,0,1,0,1,.3,0,.2,0,.12],easy:[.4,0,.6,.35,.25,1,.12,0,0,0,1,.35,1,.3,0,0],normal:[.7,0,1,.6,.5,1.6,.35,.15,0,0,1.1,.5,2,.55,0,0],hard:[1,0,2,1.1,.97,2.8,.95,1,0,0,1.3,1,3,.8,0,0],tool:[.35,.9,1.2,.8,.45,2,.35,0,0,0,1.1,.55,0,.45,0,0],speak:[.62,0,.8,.5,.6,1.6,.3,.1,0,0,1.15,.6,0,.6,0,0],success:[.04,0,.6,.3,.3,1,.2,0,0,0,1.3,.7,0,.8,.6,0],error:[.2,0,.2,.1,.05,.3,0,0,0,1,.7,.1,0,0,0,1]},$=700,tt=1800,et=2600;function nt(n){return n.now-n.errorAt<et?"error":n.now-n.wakeAt<$?"wake":n.phase==="thinking"?n.tools>0?"tool":n.effort:n.phase==="speaking"?"speak":n.now-n.doneAt<tt?"success":n.phase==="listening"?"listen":"idle"}var K=class{constructor(a=.32){p(this,"tau",a);p(this,"v",Float32Array.from(j.idle))}step(a,t){let e=j[a],r=1-Math.exp(-Math.max(0,Math.min(t,.25))/this.tau);for(let s=0;s<this.v.length;s++)this.v[s]+=(e[s]-this.v[s])*r;return this.v}get(a){return this.v[I[a]]}};var Mt=[["idle",2.6],["wake",1.6],["listen",2.6],["easy",2.4],["normal",2.4],["hard",3.2],["tool",2.6],["speak",3],["success",1.8],["error",2]],Ut=Mt.reduce((n,[,a])=>n+a,0);var B=Math.PI*2,ot=24.2,yt=288e3/(1080*1080),At=12e3/(1080*1080),Rt=`#version 300 es
precision highp float;
layout(location=0) in vec4 a0;
layout(location=1) in vec4 a1;
layout(location=2) in vec4 a2;
uniform int uKind;            // 0 grains, 1 dust, 2 embers
uniform float uTh, uPhi, uYaw, uPitch, uRingAng, uSwirl, uTime, uVl, uAmp, uWk, uBreathe;
uniform float uMorph, uRing, uHeat, uBright, uRipple, uScatter, uEnergy, uFlush, uEmber, uEmberPhase;
uniform float uR, uGain, uPS;
uniform vec2 uC, uRes;
out vec4 vW;

const float TAU = 6.28318530718;
const float PI = 3.14159265359;

float sstep(float x) { x = clamp(x, 0.0, 1.0); return x * x * x * (x * (6.0 * x - 15.0) + 10.0); }

vec3 rot(vec3 p, float yaw, float pitch) {
  float x1 = p.x * cos(yaw) + p.z * sin(yaw);
  float z1 = -p.x * sin(yaw) + p.z * cos(yaw);
  float y2 = p.y * cos(pitch) - z1 * sin(pitch);
  float z2 = p.y * sin(pitch) + z1 * cos(pitch);
  return vec3(x1, y2, z2);
}

// coherent fold: flatten into a sail, twist, curl into a crescent, sweep
vec3 warp(vec3 p, float phi, float T, float th) {
  float ax = cos(th * 2.0 + 0.6), az = sin(th * 2.0 + 0.6);
  float d = p.x * ax + p.z * az;
  float k = 1.0 - 0.5 * T;
  float x = p.x - d * ax * (1.0 - k), y = p.y, z = p.z - d * az * (1.0 - k);
  float a = T * (2.6 * y + 1.1 * sin(phi + 1.8 * x));
  float ca = cos(a), sa = sin(a);
  float x2 = x * ca + z * sa; z = -x * sa + z * ca; x = x2;
  float b = T * (1.5 * sin(phi + 1.4 * y) + 0.9 * x);
  float cb = cos(b), sb = sin(b);
  x2 = x * cb - y * sb; y = x * sb + y * cb; x = x2;
  x = x + T * 0.42 * sin(1.3 * y + phi + 0.7 * z);
  y = y + T * 0.22 * sin(1.1 * z - phi + x);
  z = z + T * 0.42 * sin(1.2 * x + phi * 2.0 + 0.5);
  return vec3(x, y, z);
}

vec3 scatterf(vec3 p, float phi, float s) {
  float dx = sin(3.1 * p.y + 1.7 * p.z + phi) + 0.5 * sin(7.3 * p.z - 5.1 * p.x + 2.0 * phi);
  float dy = sin(2.7 * p.z + 2.3 * p.x - phi) + 0.5 * sin(6.7 * p.x + 4.3 * p.y - phi);
  float dz = sin(3.3 * p.x + 1.9 * p.y + 0.5 * phi) + 0.5 * sin(5.9 * p.y - 6.1 * p.z + phi);
  return p + s * 0.22 * vec3(dx, dy, dz);
}

void place(vec3 P, float w) {
  float pp = 3.4 / (3.4 - P.z);
  vec2 s = uC + P.xy * uR * pp;
  gl_Position = vec4(s.x / uRes.x * 2.0 - 1.0, 1.0 - s.y / uRes.y * 2.0, 0.0, 1.0);
  gl_PointSize = uPS;
  if (w <= 0.0) gl_Position = vec4(2.0, 2.0, 2.0, 1.0);
}

void main() {
  float th = uTh;
  if (uKind == 1) {               // drifting dust inside the cloud
    float dr = a0.x, dth = a0.y, dph = a0.z, dsp = a0.w;
    float ph = dph + dsp * th * 2.0;
    vec3 P = rot(vec3(dr * sin(dth) * cos(ph), dr * cos(dth), dr * sin(dth) * sin(ph)), uYaw, uPitch);
    float w = (0.12 + 0.12 * uAmp) * uBright * uGain;
    vW = vec4(w, 0.0, 0.0, 0.0);
    place(P, w);
    return;
  }
  if (uKind == 2) {               // embers flung out of a molten core
    float dth = a0.y, dph = a0.z, eph = a1.x, ereach = a1.y;
    float u = fract(eph + uEmberPhase);
    float er = 0.2 + u * ereach * (0.55 + 0.35 * uEmber);
    vec3 P = rot(vec3(sin(dth) * cos(dph) * er, cos(dth) * er - u * u * 0.25, sin(dth) * sin(dph) * er), uYaw * 0.5, uPitch);
    float w = uEmber * pow(4.0 * u * (1.0 - u), 1.2) * pow(1.0 - u, 0.5) * 0.9 * uGain;
    vW = vec4(w, 0.0, 0.0, 0.0);
    place(P, w);
    return;
  }
  vec3 bd = a0.xyz;
  float bdep = a0.w, pbright = a1.x, lag = a1.y, lagw = a1.z, s0 = a1.w;
  float even = a2.x, rdelay = a2.y, vv = a2.z, uu = a2.w;
  float T = uMorph;
  float ripple = uRipple * (0.25 + uVl);
  float nzb = 0.10 * sin(2.1 * bd.x + 1.3 * bd.y + th * 3.0) * cos(1.7 * bd.z - 2.0 * th * 3.0)
    + 0.065 * sin(3.3 * bd.y - 2.2 * bd.z + 2.0 * th * 4.0 + 1.0)
    + 0.045 * sin(4.1 * bd.z + 2.7 * bd.x - 3.0 * th * 3.0)
    + 0.10 * (1.0 - 0.6 * T) * cos(5.0 * atan(bd.z, bd.x) + 2.0 * th + 1.3 * bd.y) * (1.0 - bd.y * bd.y)
    + 0.04 * (1.0 - 0.6 * T) * cos(3.0 * acos(clamp(bd.y, -1.0, 1.0)) - th)
    + ripple * 0.05 * sin(6.0 * bd.y + 4.0 * bd.x + uTime * 9.0)
    + ripple * 0.03 * sin(8.0 * bd.z - 5.0 * bd.y - uTime * 12.0);
  if (uWk >= 0.0) nzb += 0.12 * sin(PI * uWk) * sin(10.0 * bd.y - uWk * 20.0);
  float br = 0.86 * (1.0 + nzb + 0.02 * uBreathe + 0.06 * uAmp) * (1.0 - bdep);
  vec3 p = bd * br;
  float phi = uPhi - lag * (0.12 + 0.55 * T);       // lagging grains trail behind as streaks
  p = warp(p, phi, T * (0.85 + 0.3 * lagw), th);
  if (uScatter > 0.001) p = scatterf(p, uPhi, uScatter * (0.45 + 0.9 * lagw));
  // tool: the dust gathers into two counter-rotating gyroscope rings
  float ri = sstep(uRing * 1.5 - rdelay * 0.5);
  if (uRing > 0.001) {
    float ang = TAU * s0 + uRingAng * (even > 0.5 ? 1.0 : -1.0) - lag * 0.6;
    float rr = 1.08 + 0.035 * vv;
    vec3 g = even > 0.5 ? vec3(rr * cos(ang), 0.025 * uu, rr * sin(ang)) : vec3(rr * cos(ang), rr * sin(ang), 0.025 * uu);
    p = mix(p, g, ri);
  }
  vec3 P = rot(p, uYaw, uPitch);
  float depth = clamp((P.z + 1.2) / 2.4, 0.0, 1.0);
  // light from the upper left: warm lit side, crimson rim on the shadow side
  vec3 n = rot(bd, uYaw, uPitch);
  float lit = clamp(-0.55 * n.x - 0.5 * n.y + 0.67 * n.z, 0.0, 1.0);
  float shadow = clamp(0.6 * n.x + 0.45 * n.y - 0.2 * n.z, 0.0, 1.0) * pow(1.0 - abs(n.z), 1.5);
  float solid = 1.0 - 0.65 * T;
  float w = (0.05 + 0.75 * pow(lit, 1.4) * solid + 0.35 * depth * depth * (1.0 - solid)) * (0.55 + 0.45 * pbright);
  w *= (1.0 - 0.55 * lag * T) * uBright * (1.0 + 0.5 * uAmp + 0.35 * uHeat) * 0.62;
  // amber swirl through the core as Ultron works, or a flush over the whole surface
  float en = uEnergy * (1.0 + 0.8 * uAmp);
  float r_ = length(P.xy), a_ = atan(P.y, P.x);
  float arms = 0.5 + 0.5 * cos(2.0 * a_ + 5.5 * r_ - TAU * uSwirl + 0.8 * sin(3.0 * r_ - th));
  float ew = en * exp(-pow(r_ / (0.62 + 0.18 * T), 2.0)) * arms * arms * arms * (0.35 + 0.65 * depth);
  ew += uFlush * (0.25 + 0.75 * lit) * (0.5 + 0.5 * sin(4.0 * bd.y - 3.0 * bd.x + 6.0 * th));
  ew *= (0.55 + 0.45 * pbright) * 1.6 * (1.0 - 0.4 * lag * T);
  float rim = (shadow * 0.55 + 0.25 * pow(1.0 - abs(n.z), 5.0)) * (1.0 - ri) * (1.0 + 1.5 * ripple) * 0.5;
  vW = vec4(w, 0.0, rim, ew) * uGain;
  place(P, 1.0);
}`,st=`#version 300 es
precision highp float;
in vec4 vW;
out vec4 o;
void main() { o = vW; }`,Et=`#version 300 es
precision highp float;
layout(location=0) in vec4 a;
uniform vec2 uRes;
uniform float uPS;
out vec4 vW;
void main() {
  gl_Position = vec4(a.x / uRes.x * 2.0 - 1.0, 1.0 - a.y / uRes.y * 2.0, 0.0, 1.0);
  gl_PointSize = uPS;
  vW = vec4(a.z, a.w, 0.0, 0.0);
}`,rt=`#version 300 es
out vec2 vUv;
void main() {
  vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
  vUv = p;
  gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}`,wt=`#version 300 es
precision highp float;
in vec2 vUv;
uniform sampler2D uT;
out vec4 o;
void main() { o = texture(uT, vUv); }`,Pt=`#version 300 es
precision highp float;
in vec2 vUv;
uniform sampler2D uT;
uniform vec2 uDir;     // one texel step along the blur axis
uniform float uSigma;  // in texels
out vec4 o;
void main() {
  float step = max(1.0, uSigma / 3.0);
  vec4 acc = vec4(0.0);
  float tot = 0.0;
  for (int i = -7; i <= 7; i++) {
    float x = float(i) * step;
    float w = exp(-0.5 * x * x / (uSigma * uSigma));
    acc += texture(uT, vUv + uDir * x) * w;
    tot += w;
  }
  o = acc / tot;
}`,Tt=`#version 300 es
precision highp float;
uniform sampler2D uA, uM, uW;
uniform vec2 uRes, uC;
uniform float uR, uSC, uHeat, uCore, uBreathe, uAmp, uGlitch, uTime, uWakeU, uDoneU;
uniform vec2 uHue;     // cos / sin of the hue turn toward the accent colour
out vec4 o;

vec3 ramp(float v) {
  const vec3 c0 = vec3(0.0), c1 = vec3(70.0, 3.0, 6.0), c2 = vec3(190.0, 16.0, 18.0),
             c3 = vec3(255.0, 60.0, 40.0), c4 = vec3(255.0, 150.0, 110.0), c5 = vec3(255.0, 238.0, 228.0);
  if (v < 0.18) return mix(c0, c1, v / 0.18);
  if (v < 0.42) return mix(c1, c2, (v - 0.18) / 0.24);
  if (v < 0.68) return mix(c2, c3, (v - 0.42) / 0.26);
  if (v < 0.86) return mix(c3, c4, (v - 0.68) / 0.18);
  return mix(c4, c5, clamp((v - 0.86) / 0.14, 0.0, 1.0));
}

float sstep(float x) { x = clamp(x, 0.0, 1.0); return x * x * x * (x * (6.0 * x - 15.0) + 10.0); }

float shockAt(float d, float imp, float strength) {
  if (imp < 0.0 || imp > 1.0) return 0.0;
  float rad = (1.0 + 1.4 * sstep(imp)) * uR;
  float dd = d - rad;
  float wdt = 6.0 * uSC + 20.0 * uSC * imp;
  return strength * pow(1.0 - imp, 1.5) * exp(-(dd / wdt) * (dd / wdt));
}

// p in top-left pixel coordinates
vec3 colorAt(vec2 p) {
  vec2 uv = vec2(p.x, uRes.y - p.y) / uRes;
  vec4 A = texture(uA, uv), M = texture(uM, uv), W = texture(uW, uv);
  float I = 1.3 * A.r + 0.45 * M.r + 3.0 * A.g + 4.0 * M.g + 0.08 * (W.r + W.g);
  vec2 d = p - uC;
  float rr2 = dot(d, d) / (uR * uR);
  I += (0.12 + 0.6 * uCore + 0.06 * uBreathe) * exp(-rr2 / (0.010 + 0.008 * uHeat)) * 2.6;
  I += (0.2 + 0.4 * uCore) * exp(-rr2 / 0.35) * 0.9;
  float v = 1.0 - exp(-I * 0.55 * (1.0 + 1.3 * uHeat));
  vec3 rgb = ramp(v);
  float rimI = A.b * 1.4 + M.b * 3.0;
  rgb += (1.0 - exp(-rimI * 0.35)) * vec3(205.0, 18.0, 42.0);
  float eI = A.a * 2.2 + M.a * 1.8;
  rgb += (1.0 - exp(-eI * 0.45)) * vec3(255.0, 165.0, 55.0);
  rgb += (1.0 - exp(-eI * 0.10)) * vec3(120.0, 110.0, 80.0);
  float dist = sqrt(dot(d, d));
  rgb += (shockAt(dist, uWakeU, 1.0) + shockAt(dist, uDoneU, 1.3)) * vec3(255.0, 110.0, 90.0);
  float haze = exp(-rr2 / 2.4);
  rgb += vec3(28.0 * haze * (1.0 + 0.6 * uAmp + 0.8 * uHeat), 2.0 * haze + 6.0 * uHeat * haze, 4.0 * haze);
  return rgb;
}

void main() {
  vec2 p = vec2(gl_FragCoord.x, uRes.y - gl_FragCoord.y);
  vec3 rgb;
  float gl = uGlitch;
  if (gl > 0.01) {
    // error: glitch bands, colour split, flicker
    float shift = (sin(p.y / (37.0 * uSC) + uTime * 5.0) * 0.6 + sin(p.y / (11.0 * uSC) - uTime * 3.0) * 0.4) * 10.0 * uSC * gl;
    vec2 q = vec2(p.x + shift, p.y);
    rgb = colorAt(q);
    rgb.r = colorAt(q - vec2(floor(gl * 4.0 * uSC + 0.5), 0.0)).r;
    rgb *= 1.0 - gl * (0.22 + 0.06 * sin(uTime * 6.0));
    float grey = (rgb.r + rgb.g + rgb.b) / 3.0;
    rgb = rgb * (1.0 - 0.3 * gl) + grey * vec3(1.1, 0.35, 0.45) * 0.3 * gl;
  } else {
    rgb = colorAt(p);
  }
  vec3 c = clamp(rgb / 255.0, 0.0, 1.0);
  if (uHue.y != 0.0) {  // turn the hue toward the accent (YIQ rotation), keeping brightness
    mat3 toYiq = mat3(0.299, 0.596, 0.211, 0.587, -0.274, -0.523, 0.114, -0.322, 0.312);
    mat3 toRgb = mat3(1.0, 1.0, 1.0, 0.956, -0.272, -1.106, 0.621, -0.647, 1.703);
    vec3 yiq = toYiq * c;
    yiq.yz = vec2(yiq.y * uHue.x - yiq.z * uHue.y, yiq.y * uHue.y + yiq.z * uHue.x);
    c = clamp(toRgb * yiq, 0.0, 1.0);
  }
  float a = max(c.r, max(c.g, c.b));
  o = vec4(c, a);     // premultiplied: glow lies over the HUD
}`;function it(n){let a=n>>>0;return()=>{a=a+1831565813>>>0;let t=a;return t=Math.imul(t^t>>>15,t|1),t^=t+Math.imul(t^t>>>7,t|61),((t^t>>>14)>>>0)/4294967296}}function k(n){let a=Math.max(1e-9,n());return Math.sqrt(-2*Math.log(a))*Math.cos(B*n())}var ut=n=>(n=Math.min(1,Math.max(0,n)),n*n*n*(n*(6*n-15)+10));function ct(n){let a=parseInt(n.replace("#","").slice(0,6),16),t=(a>>16&255)/255,e=(a>>8&255)/255,r=(a&255)/255,s=.596*t-.274*e-.322*r,o=.211*t-.523*e+.312*r;return Math.atan2(o,s)}var St=ct("#ff2a1f");function _t(n){let t=new Float32Array(690);for(let i=0;i<230;i++){let h=.25+.72*Math.pow(n(),.6),c=Math.acos(n()*2-1),m=n()*B;t.set([h*Math.sin(c)*Math.cos(m),h*Math.cos(c),h*Math.sin(c)*Math.sin(m)],i*3)}let e=new Set,r=[];for(let i=0;i<230;i++){let h=[];for(let c=0;c<230;c++)c!==i&&h.push([Math.hypot(t[c*3]-t[i*3],t[c*3+1]-t[i*3+1],t[c*3+2]-t[i*3+2]),c]);h.sort((c,m)=>c[0]-m[0]);for(let[c,m]of h.slice(0,3)){let b=Math.min(i,m)*230+Math.max(i,m);c<.45&&!e.has(b)&&(e.add(b),r.push(Math.min(i,m),Math.max(i,m)))}}let s=r.length/2,o=i=>Float32Array.from({length:s},i);return{NN:230,NE:s,pos:t,edges:Uint16Array.from(r),off:o(n),spd:o(()=>1+Math.floor(n()*3)),rank:o(n),bend:o(()=>k(n)*.18),dir:o(()=>n()<.5?0:1),seed:Float32Array.from({length:230},()=>n()*B),jit:Float32Array.from({length:690},()=>k(n))}}function Ft(n,a,t,e,r){let s=n*Math.cos(e)+t*Math.sin(e),o=-n*Math.sin(e)+t*Math.cos(e);return[s,a*Math.cos(r)-o*Math.sin(r),a*Math.sin(r)+o*Math.cos(r)]}function Nt(n,a,t,e,r,s){if(r<1e-4)return[n,a,t];let o=Math.cos(s*2+.6),i=Math.sin(s*2+.6),h=n*o+t*i,c=1-.5*r;n-=h*o*(1-c),t-=h*i*(1-c);let m=r*(2.6*a+1.1*Math.sin(e+1.8*n));[n,t]=[n*Math.cos(m)+t*Math.sin(m),-n*Math.sin(m)+t*Math.cos(m)];let b=r*(1.5*Math.sin(e+1.4*a)+.9*n);return[n,a]=[n*Math.cos(b)-a*Math.sin(b),n*Math.sin(b)+a*Math.cos(b)],n+=r*.42*Math.sin(1.3*a+e+.7*t),a+=r*.22*Math.sin(1.1*t-e+n),t+=r*.42*Math.sin(1.2*n+e*2+.5),[n,a,t]}function Dt(n,a,t,e,r){let s=Math.sin(3.1*a+1.7*t+e)+.5*Math.sin(7.3*t-5.1*n+2*e),o=Math.sin(2.7*t+2.3*n-e)+.5*Math.sin(6.7*n+4.3*a-e),i=Math.sin(3.3*n+1.9*a+.5*e)+.5*Math.sin(5.9*a-6.1*t+e);return[n+r*.22*s,a+r*.22*o,t+r*.22*i]}var Q=class n{constructor(a,t,e){p(this,"gl");p(this,"grainProg");p(this,"pointProg");p(this,"copyProg");p(this,"blurProg");p(this,"compProg");p(this,"grainVao");p(this,"dustVao");p(this,"pointVao");p(this,"quadVao");p(this,"pointBuf");p(this,"pointData",new Float32Array(4*12e4));p(this,"nGrains");p(this,"nDust");p(this,"targets",{});p(this,"size",0);p(this,"web",_t(it(7)));p(this,"uni",new Map);p(this,"yaw",0);p(this,"field",0);p(this,"pulse",0);p(this,"ringspin",0);p(this,"swirl",0);p(this,"lost",!1);this.gl=t,a.addEventListener("webglcontextlost",()=>{this.lost=!0}),this.grainProg=this.program(Rt,st),this.pointProg=this.program(Et,st),this.copyProg=this.program(rt,wt),this.blurProg=this.program(rt,Pt),this.compProg=this.program(rt,Tt);let r=it(11);this.nGrains=e;let s=new Float32Array(e*12);for(let i=0;i<e;i++){let h=k(r),c=k(r),m=k(r),b=Math.hypot(h,c,m)||1;h/=b,c/=b,m/=b,s.set([h,c,m,Math.pow(r(),3)*.1,Math.pow(r(),2)*.9+.1,Math.pow(r(),3),r(),r(),i%2===0?1:0,r(),k(r),k(r)],i*12)}this.grainVao=this.vao(s,[4,4,4]),this.nDust=Math.round(e/24);let o=new Float32Array(this.nDust*12);for(let i=0;i<this.nDust;i++)o.set([Math.sqrt(r()),Math.acos(r()*2-1),r()*B,r()<.5?-1:1,r(),.6+r()*1.1,0,0,0,0,0,0],i*12);this.dustVao=this.vao(o,[4,4,4]),this.pointBuf=t.createBuffer(),this.pointVao=t.createVertexArray(),t.bindVertexArray(this.pointVao),t.bindBuffer(t.ARRAY_BUFFER,this.pointBuf),t.bufferData(t.ARRAY_BUFFER,this.pointData.byteLength,t.DYNAMIC_DRAW),t.enableVertexAttribArray(0),t.vertexAttribPointer(0,4,t.FLOAT,!1,16,0),this.quadVao=t.createVertexArray(),t.bindVertexArray(null)}static create(a,t=96e3){let e=r=>{let s=r.getContext("webgl2",{premultipliedAlpha:!0,alpha:!0,antialias:!1});return s&&s.getExtension("EXT_color_buffer_float")?s:null};try{let r=document.createElement("canvas");r.width=r.height=64;let s=e(r);if(!s)return null;let o=new n(r,s,64);o.target("probe",8,8),o.dispose(),s.getExtension("WEBGL_lose_context")?.loseContext();let i=e(a);return i?new n(a,i,t):null}catch(r){return console.warn("[ultron] neural orb unavailable:",r.message),null}}get contextLost(){return this.lost||this.gl.isContextLost()}program(a,t){let e=this.gl,r=(o,i)=>{let h=e.createShader(o);if(e.shaderSource(h,i),e.compileShader(h),!e.getShaderParameter(h,e.COMPILE_STATUS))throw new Error(e.getShaderInfoLog(h)||"shader");return h},s=e.createProgram();if(e.attachShader(s,r(e.VERTEX_SHADER,a)),e.attachShader(s,r(e.FRAGMENT_SHADER,t)),e.linkProgram(s),!e.getProgramParameter(s,e.LINK_STATUS))throw new Error(e.getProgramInfoLog(s)||"link");return s}vao(a,t){let e=this.gl,r=e.createVertexArray();e.bindVertexArray(r);let s=e.createBuffer();e.bindBuffer(e.ARRAY_BUFFER,s),e.bufferData(e.ARRAY_BUFFER,a,e.STATIC_DRAW);let o=t.reduce((h,c)=>h+c,0)*4,i=0;return t.forEach((h,c)=>{e.enableVertexAttribArray(c),e.vertexAttribPointer(c,h,e.FLOAT,!1,o,i),i+=h*4}),e.bindVertexArray(null),r}u(a,t){let e=this.uni.get(a);return e||this.uni.set(a,e=new Map),e.has(t)||e.set(t,this.gl.getUniformLocation(a,t)),e.get(t)}set(a,t){let e=this.gl;for(let[r,s]of Object.entries(t)){let o=this.u(a,r);Array.isArray(s)?e.uniform2f(o,s[0],s[1]):e.uniform1f(o,s)}}target(a,t,e){let r=this.gl,s=this.targets[a];if(s&&s.w===t&&s.h===e)return s;s&&(r.deleteFramebuffer(s.fb),r.deleteTexture(s.tex));let o=r.createTexture();r.bindTexture(r.TEXTURE_2D,o),r.texImage2D(r.TEXTURE_2D,0,r.RGBA16F,t,e,0,r.RGBA,r.HALF_FLOAT,null),r.texParameteri(r.TEXTURE_2D,r.TEXTURE_MIN_FILTER,r.LINEAR),r.texParameteri(r.TEXTURE_2D,r.TEXTURE_MAG_FILTER,r.LINEAR),r.texParameteri(r.TEXTURE_2D,r.TEXTURE_WRAP_S,r.CLAMP_TO_EDGE),r.texParameteri(r.TEXTURE_2D,r.TEXTURE_WRAP_T,r.CLAMP_TO_EDGE);let i=r.createFramebuffer();if(r.bindFramebuffer(r.FRAMEBUFFER,i),r.framebufferTexture2D(r.FRAMEBUFFER,r.COLOR_ATTACHMENT0,r.TEXTURE_2D,o,0),r.checkFramebufferStatus(r.FRAMEBUFFER)!==r.FRAMEBUFFER_COMPLETE)throw new Error("float target unsupported");return this.targets[a]={fb:i,tex:o,w:t,h:e}}pass(a,t,e,r,s){let o=this.gl;o.bindFramebuffer(o.FRAMEBUFFER,e?e.fb:null),o.viewport(0,0,r,s),o.useProgram(a),o.activeTexture(o.TEXTURE0),o.bindTexture(o.TEXTURE_2D,t.tex),o.uniform1i(this.u(a,"uT"),0),o.bindVertexArray(this.quadVao),o.drawArrays(o.TRIANGLES,0,3)}blur(a,t,e,r){this.gl.useProgram(this.blurProg),this.set(this.blurProg,{uSigma:r,uDir:[1/a.w,0]}),this.pass(this.blurProg,a,t,t.w,t.h),this.set(this.blurProg,{uSigma:r,uDir:[0,1/a.h]}),this.pass(this.blurProg,t,e,e.w,e.h)}render(a){let t=this.gl;if(this.contextLost)return;let e=t.drawingBufferWidth;if(e<8)return;this.size=e;let r=e/1080,s=a.params,o=F=>s[I[F]],i=o("morph"),h=o("ring"),c=o("heat"),m=Math.min(Math.max(a.dt,0),.1);this.yaw+=o("spin")*.55*m,this.field+=o("flow")*.32*m,this.pulse+=o("pulse")*m,this.ringspin+=h*1.2*m,this.swirl+=o("spin")*.3*m;let b=a.t,O=B*b/ot,S=Math.min(1,Math.max(0,a.amp)),J=Math.min(1,Math.max(0,a.listen)),W=Math.sin(10*O),z=a.sinceWake>=0&&a.sinceWake<=.6?a.sinceWake/.6:-1,X=z>=0?Math.sin(Math.PI*z)*.12:0,w=a.sinceDone,N=w>=0&&w<1.7?ut(w/.18)*Math.exp(-Math.max(0,w-.18)/.35):0,v=e*.24*(1+.02*W+.1*S+X+.04*c-.05*N),g=e/2,U=.42+.12*Math.sin(O),G=B*this.field,H=this.target("acc",e,e),M=Math.max(2,e>>1),x=Math.max(1,e>>2),q=this.target("half",M,M),_=this.target("halfTmp",M,M),C=this.target("halfBlur",M,M),u=this.target("quarter",x,x),l=this.target("quarterTmp",x,x),f=this.target("quarterBlur",x,x);t.bindFramebuffer(t.FRAMEBUFFER,H.fb),t.viewport(0,0,e,e),t.clearColor(0,0,0,0),t.clear(t.COLOR_BUFFER_BIT),t.enable(t.BLEND),t.blendFunc(t.ONE,t.ONE);let d=this.grainProg;t.useProgram(d),this.set(d,{uTh:O,uPhi:G,uYaw:this.yaw,uPitch:U,uRingAng:this.ringspin*B,uSwirl:this.swirl,uTime:b,uVl:J,uAmp:S,uWk:z,uBreathe:W,uMorph:i,uRing:h,uHeat:c,uBright:o("bright"),uRipple:o("ripple"),uScatter:o("scatter"),uEnergy:o("energy"),uFlush:o("flush"),uEmber:o("ember"),uEmberPhase:16*b/ot,uR:v,uPS:1,uC:[g,g],uRes:[e,e],uGain:yt/(this.nGrains/(e*e))}),t.uniform1i(this.u(d,"uKind"),0),t.bindVertexArray(this.grainVao),t.drawArrays(t.POINTS,0,this.nGrains),t.bindVertexArray(this.dustVao),t.uniform1i(this.u(d,"uKind"),1),this.set(d,{uGain:At/(this.nDust/(e*e))}),t.drawArrays(t.POINTS,0,this.nDust),o("ember")>.01&&(t.uniform1i(this.u(d,"uKind"),2),this.set(d,{uGain:Math.sqrt(12e3/this.nDust)}),t.drawArrays(t.POINTS,0,this.nDust));let y=this.buildWeb(a,{th:O,phi:G,pitch:U,R:v,C:g,S:e,amp:S,flash:N,morph:i,ring:h,heat:c});y>0&&(t.useProgram(this.pointProg),this.set(this.pointProg,{uRes:[e,e],uPS:1}),t.bindVertexArray(this.pointVao),t.bindBuffer(t.ARRAY_BUFFER,this.pointBuf),t.bufferSubData(t.ARRAY_BUFFER,0,this.pointData,0,y*4),t.drawArrays(t.POINTS,0,y)),t.disable(t.BLEND),this.pass(this.copyProg,H,q,M,M),this.blur(q,_,C,5.5*r/2),this.pass(this.copyProg,q,u,x,x),this.blur(u,l,f,10*r);let A=this.compProg;t.bindFramebuffer(t.FRAMEBUFFER,null),t.viewport(0,0,e,e),t.useProgram(A);let L=(F,V,P)=>{t.activeTexture(t.TEXTURE0+F),t.bindTexture(t.TEXTURE_2D,V.tex),t.uniform1i(this.u(A,P),F)};L(0,H,"uA"),L(1,C,"uM"),L(2,f,"uW");let R=ct(a.accent)-St,D=Math.abs(Math.atan2(Math.sin(R),Math.cos(R)))<.05;this.set(A,{uRes:[e,e],uC:[g,g],uR:v,uSC:r,uHeat:c,uBreathe:W,uAmp:S,uCore:o("core")+1.4*S+2.5*N,uGlitch:o("glitch"),uTime:b,uWakeU:a.sinceWake>=0&&a.sinceWake<=.9?a.sinceWake/.9:-1,uDoneU:w>=0&&w<=.9?w/.9:-1,uHue:D?[1,0]:[Math.cos(R),Math.sin(R)]}),t.bindVertexArray(this.quadVao),t.drawArrays(t.TRIANGLES,0,3),t.bindVertexArray(null)}buildWeb(a,t){let e=this.web,r=a.params,s=r[I.fire],o=r[I.scatter],{th:i,phi:h,pitch:c,R:m,C:b,S:O,amp:S,flash:J,morph:W,ring:z,heat:X}=t,w=a.stateAge,N=.07*Math.exp(-w/.55)*Math.sin(w*7.5),v=new Float32Array(e.NN),g=new Float32Array(e.NN),U=new Float32Array(e.NN);for(let u=0;u<e.NN;u++){let l=e.seed[u],f=.72+.1*Math.max(W,z)+.04*Math.sin(12*i+l)+.05*S*Math.sin(66*i+l*2),d=e.pos[u*3]*f+.035*Math.sin(i*2+l)+.02*Math.sin(i*5+l*3)+N*e.jit[u*3],y=e.pos[u*3+1]*f+.035*Math.sin(i*3+l*2)+.02*Math.cos(i*4+l)+N*e.jit[u*3+1],A=e.pos[u*3+2]*f+.035*Math.cos(i*2+l*1.7)+N*e.jit[u*3+2];[d,y,A]=Nt(d,y,A,h,W,i),o>.001&&([d,y,A]=Dt(d,y,A,h,o*.8));let[L,R,D]=Ft(d,y,A,this.yaw,c),F=3.4/(3.4-D);v[u]=b+L*m*F,g[u]=b+R*m*F,U[u]=Math.min(1,Math.max(0,(D+1.2)/2.4))}let G=.35+.65*Math.max(W,z),H=s+.3*S+.8*J,M=new Float32Array(e.NN),x=this.pointData,q=x.length/4,_=0,C=(u,l,f,d)=>{_>=q||u<0||l<0||u>=O||l>=O||(x[_*4]=u,x[_*4+1]=l,x[_*4+2]=f,x[_*4+3]=d,_++)};for(let u=0;u<e.NE;u++){let l=e.edges[u*2],f=e.edges[u*2+1];e.dir[u]&&([l,f]=[f,l]);let d=e.bend[u]*(1+.35*Math.sin(i*3+u))+N*.6*Math.sin(u*1.7),y=(v[l]+v[f])/2-(g[f]-g[l])*d,A=(g[l]+g[f])/2+(v[f]-v[l])*d,L=Math.hypot(v[f]-v[l],g[f]-g[l]),R=Math.max(8,Math.floor(L*2)),D=(U[l]+U[f])/2,F=(.05+.16*D*D)*(G+.4*S+.3*X)*2;for(let P=0;P<R;P++){let E=P/(R-1);C((1-E)**2*v[l]+2*(1-E)*E*y+E*E*v[f],(1-E)**2*g[l]+2*(1-E)*E*A+E*E*g[f],F,0)}let V=ut((H-e.rank[u])*3);if(V>0){let P=(e.off[u]+e.spd[u]*this.pulse)%1,E=Math.pow(Math.sin(Math.PI*P),.6),ht=V*(.6+1.4*D)*.55*(.45+.55*G)*(120/R)*.5;for(let Z=0;Z<R;Z++){let at=Z/(R-1),T=Math.min(1,Math.max(0,P-at*(.18+.1*X))),lt=(1-at)**2*E;C((1-T)**2*v[l]+2*(1-T)*T*y+T*T*v[f],(1-T)**2*g[l]+2*(1-T)*T*A+T*T*g[f],0,lt*ht)}M[f]+=V*Math.exp(-(((1-P)/.12)**2)),M[l]+=V*.5*Math.exp(-((P/.12)**2))}}for(let u=0;u<e.NN;u++)C(v[u],g[u],0,.3*(.6+1.6*U[u]**2)*(1+2.5*Math.min(1.5,M[u]))*G);return _}dispose(){let a=this.gl;for(let t of Object.values(this.targets))a.deleteFramebuffer(t.fb),a.deleteTexture(t.tex);this.targets={}}};return vt(Ot);})();
