package com.tvbridge.client;

/** Conservative, explicit profile selection: no changes to PC display or bitrate. */
final class DisplayProfile {
 interface Decoder { boolean supports(int w,int h,int fps); }
 static int[] choose(int tw,int th,float tvHz,int sw,int sh,int pcHz,Decoder decoder){
  if(tw<=0||th<=0||sw<=0||sh<=0||!Float.isFinite(tvHz)||tvHz<29.4f)return null;
  int mw=Math.min(tw,sw),mh=Math.min(th,sh);
  // Favor responsiveness; never opt into experimental 90/120 automatically.
  for(int fi:new int[]{0,1}){
   int f=VideoModes.fps(fi);
   if(!VideoModes.refreshFits(tvHz,f)||(pcHz>1&&pcHz+1<f))continue;
   for(int ri:new int[]{3,4,1,0,2}){
    int h=VideoModes.height(ri),w=VideoModes.width(h);
    if(w<=mw&&h<=mh&&decoder.supports(w,h,f))return new int[]{ri,fi};
   }
  }
  return null;
 }
}
