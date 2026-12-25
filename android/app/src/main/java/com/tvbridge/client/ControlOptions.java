package com.tvbridge.client;
final class ControlOptions {
 private static final int[] RATES={5,10,20,35,60,90}, HOME={10,20,35,60,90,5}, DEAD={0,5,10,12,15,20,25};
 static int volume(int n){return Math.max(0,Math.min(100,n));}
 static int stepRate(int n,int d){if(d>0){for(int r:RATES)if(r>n)return r;return 90;}for(int i=RATES.length-1;i>=0;i--)if(RATES[i]<n)return RATES[i];return 5;}
 static int rateIndex(int n){for(int i=0;i<HOME.length;i++)if(HOME[i]==n)return i;return 0;}
 static int deadIndex(int n){for(int i=0;i<DEAD.length;i++)if(DEAD[i]==n)return i;return 3;}
 static int nextDead(int n){return DEAD[(deadIndex(n)+1)%DEAD.length];}
}
