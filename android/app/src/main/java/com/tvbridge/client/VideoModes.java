package com.tvbridge.client;

/** Stable index mappings: preserve the settings of clients upgraded from 0.5.3. */
final class VideoModes {
 static final int[] HEIGHTS={720,1080,540,2160,1440};
 static final int[] FPS={60,30,90,120};
 static int height(int index){return HEIGHTS[Math.max(0,Math.min(HEIGHTS.length-1,index))];}
 static int fps(int index){return FPS[Math.max(0,Math.min(FPS.length-1,index))];}
 static int width(int height){switch(height){case 2160:return 3840;case 1440:return 2560;case 1080:return 1920;case 720:return 1280;default:return 960;}}
 static boolean refreshFits(float hz,int fps){return hz+0.6f>=fps;}
}
