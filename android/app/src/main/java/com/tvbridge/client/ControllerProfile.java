package com.tvbridge.client;
final class ControllerProfile {
 final int deadzone,sensitivity,vibration,mapping;
 final boolean invertY,split,swapMotors;
 final String type;
 ControllerProfile(int d,int s,int v,int m,boolean i,boolean split,boolean swap,String type){
  deadzone=clamp(d,0,40);sensitivity=clamp(s,50,200);vibration=clamp(v,0,100);mapping=clamp(m,0,2);invertY=i;this.split=split;swapMotors=swap;this.type="ds4".equals(type)?"ds4":"x360";
 }
 static int clamp(int a,int lo,int hi){return Math.max(lo,Math.min(hi,a));}
 int[] motors(int large,int small){int l=clamp(large,0,255)*vibration/100,r=clamp(small,0,255)*vibration/100;return swapMotors?new int[]{r,l}:new int[]{l,r};}
}
