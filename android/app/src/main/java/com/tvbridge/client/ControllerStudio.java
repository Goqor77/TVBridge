package com.tvbridge.client;
final class ControllerStudio {
 static final int COUNT=4;
 static final class State {
  int device=-1, buttons,dpad,lx,ly,rx,ry,lt,rt;
  State copy(){State s=new State();s.device=device;s.buttons=buttons;s.dpad=dpad;s.lx=lx;s.ly=ly;s.rx=rx;s.ry=ry;s.lt=lt;s.rt=rt;return s;}
  void neutral(){buttons=dpad=lx=ly=rx=ry=lt=rt=0;}
 }
 private final State[] slots=new State[COUNT];
 ControllerStudio(){for(int i=0;i<COUNT;i++)slots[i]=new State();}
 synchronized int slot(int device,int limit){if(device<0)return -1;limit=Math.max(1,Math.min(COUNT,limit));for(int i=0;i<limit;i++)if(slots[i].device==device)return i;for(int i=0;i<limit;i++)if(slots[i].device==-1){slots[i].device=device;return i;}return -1;}
 synchronized void neutralAll(){for(State s:slots)s.neutral();}
 synchronized State snapshot(int slot){return slots[slot].copy();}
 synchronized void axes(int slot,int x,int y,int a,int b,int l,int r,int d){State s=slots[slot];s.lx=x;s.ly=y;s.rx=a;s.ry=b;s.lt=l;s.rt=r;s.dpad=d;}
 synchronized void button(int slot,int mask,boolean down){if(down)slots[slot].buttons|=mask;else slots[slot].buttons&=~mask;}
 synchronized State remove(int slot,int device){State s=slots[slot];if(s.device!=device)return null;s.neutral();State out=s.copy();s.device=-1;return out;}
 static int axis(float raw,int deadzone,int sensitivity){if(!Float.isFinite(raw))return 0;float x=Math.max(-1,Math.min(1,raw));float d=Math.max(0,Math.min(40,deadzone))/100f;float a=Math.abs(x);if(a<=d)return 0;return Math.round(Math.copySign(Math.min(1,(a-d)/(1-d)*Math.max(50,Math.min(200,sensitivity))/100f),x)*32767);}
 static int remap(int b,int mapping){if(mapping==1){b=swap(b,4096,8192);b=swap(b,16384,32768);}else if(mapping==2){b=swap(b,256,512);}return b;}
 static int swap(int b,int a,int c){return (b&~(a|c))|((b&a)!=0?c:0)|((b&c)!=0?a:0);}
 static int vibration(int large,int small,int percent){return Math.max(0,Math.min(255,Math.max(large,small)*Math.max(0,Math.min(100,percent))/100));}
}
