package com.tvbridge.client;
public class VideoModesCheck {
 public static void main(String[] args){
  int[] h={720,1080,540,2160,1440}, f={60,30,90,120};
  for(int i=0;i<h.length;i++)if(VideoModes.height(i)!=h[i])throw new AssertionError("height index "+i);
  for(int i=0;i<f.length;i++)if(VideoModes.fps(i)!=f[i])throw new AssertionError("fps index "+i);
  if(VideoModes.width(1440)!=2560||VideoModes.width(2160)!=3840||VideoModes.width(540)!=960)throw new AssertionError("width");
  if(VideoModes.refreshFits(60,120)||!VideoModes.refreshFits(119.88f,120)||!VideoModes.refreshFits(59.94f,60))throw new AssertionError("refresh");
  System.out.println("VideoModes mapping and refresh tests passed");
 }
}
