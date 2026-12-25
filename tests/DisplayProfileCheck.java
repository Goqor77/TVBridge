package com.tvbridge.client;
import java.util.Arrays;
final class DisplayProfileCheck {
 static void check(int[] actual,int... expected){if(!Arrays.equals(actual,expected))throw new AssertionError(Arrays.toString(actual));}
 public static void main(String[] args){
  check(DisplayProfile.choose(3840,2160,60,1920,1080,144,(w,h,f)->true),1,0);
  check(DisplayProfile.choose(1920,1080,59.94f,3840,2160,60,(w,h,f)->h<=720),0,0);
  check(DisplayProfile.choose(3840,2160,120,3840,2160,120,(w,h,f)->true),3,0);
  check(DisplayProfile.choose(1920,1080,30,1920,1080,60,(w,h,f)->true),1,1);
  if(DisplayProfile.choose(1920,1080,60,1920,1080,60,(w,h,f)->false)!=null)throw new AssertionError("unsupported decoder");
  System.out.println("DisplayProfile OK");
 }
}
