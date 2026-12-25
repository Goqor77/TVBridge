package com.tvbridge.client;
public final class SmartBitrateCheck {
 static void expect(int a,int b){if(a!=b)throw new AssertionError(a+" != "+b);}
 public static void main(String[] args){
  SmartBitrate c=new SmartBitrate(35,0);int r=35;
  expect(c.observe(0,r,60,60,8,0,true),35);
  for(int t=1000;t<4000;t+=1000)expect(c.observe(t,r,60,40,80,1,true),35);
  r=c.observe(4000,r,60,40,80,1,true);expect(r,20);
  for(int t=5000;t<16000;t+=1000)expect(c.observe(t,r,60,35,120,2,true),20);
  r=c.observe(16000,r,60,35,120,2,true);expect(r,10);
  for(int t=17000;t<47000;t+=1000)expect(c.observe(t,r,60,60,8,0,true),10);
  r=c.observe(47000,r,60,60,8,0,true);expect(r,20);
  for(int t=48000;t<78000;t+=1000)expect(c.observe(t,r,60,60,8,0,true),20);
  r=c.observe(78000,r,60,60,8,0,true);expect(r,35);
  for(int t=79000;t<120000;t+=1000)expect(c.observe(t,r,60,60,8,0,true),35);
  SmartBitrate d=new SmartBitrate(20,0);d.observe(0,20,60,60,5,0,true);
  for(int t=1000;t<=10000;t+=1000)expect(d.observe(t,20,60,10,5,0,true),20); // slow GPU alone isn't congestion
  for(int t=11000;t<=15000;t+=1000)expect(d.observe(t,20,60,10,200,3,false),20);
  expect(d.observe(16000,20,60,10,200,3,true),20);
  expect(d.observe(19000,20,60,10,200,3,true),10);
  SmartBitrate e=new SmartBitrate(5,0);for(int t=0;t<60000;t+=1000)expect(e.observe(t,5,60,5,300,2,true),5);
  SmartBitrate f=new SmartBitrate(90,0);for(int t=0;t<60000;t+=1000)expect(f.observe(t,10,60,60,-1,0,true),10);
  System.out.println("SmartBitrate checks passed");
 }
}
