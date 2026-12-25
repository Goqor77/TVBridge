package com.tvbridge.client;
/** Bounded cadence scheduler. Negative result means drop decoded output, never input reference frames. */
final class FramePacer {
 private final long interval; private long next=Long.MIN_VALUE;
 FramePacer(int fps){interval=1_000_000_000L/fps;}
 long target(long now){
  if(next==Long.MIN_VALUE || next<now-interval) next=now;
  if(next-now>interval)return -1;
  long t=Math.max(now,next);next=t+interval;return t;
 }
}
