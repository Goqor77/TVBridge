package com.tvbridge.client;
public class ControllerProCheck {
 static void check(boolean v){if(!v)throw new AssertionError();}
 public static void main(String[] a){ControllerProfile p=new ControllerProfile(5,150,50,1,true,true,false,"ds4"), q=new ControllerProfile(20,75,100,0,false,false,true,"x360");check(p.deadzone==5&&q.deadzone==20);check(p.type.equals("ds4")&&q.type.equals("x360"));int[] m=p.motors(255,80);check(m[0]==127&&m[1]==40);m=q.motors(255,80);check(m[0]==80&&m[1]==255);ControllerProfile n=new ControllerProfile(-1,900,-2,7,false,false,false,"bad");check(n.deadzone==0&&n.sensitivity==200&&n.mapping==2&&n.type.equals("x360")&&n.motors(255,255)[0]==0);System.out.println("Controller Pro checks passed");}
}
