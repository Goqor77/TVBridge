package com.tvbridge.client;
import java.io.*;
public final class AudioPacketsCheck {
 public static void main(String[] args)throws Exception{
  byte[] h=new byte[19];System.arraycopy("OpusHead".getBytes("US-ASCII"),0,h,0,8);h[8]=1;h[9]=2;h[10]=120;
  ByteArrayOutputStream b=new ByteArrayOutputStream();DataOutputStream d=new DataOutputStream(b);d.writeInt(19);d.write(h);d.writeInt(3);d.write(new byte[]{1,2,3});
  DataInputStream in=new DataInputStream(new ByteArrayInputStream(b.toByteArray()));if(AudioPackets.preSkipNs(AudioPackets.head(in))!=2500000L||AudioPackets.read(in,1275)[2]!=3)throw new AssertionError();
  try{AudioPackets.read(new DataInputStream(new ByteArrayInputStream(new byte[]{0,0,8,0})),1275);throw new AssertionError();}catch(IOException expected){}
  System.out.println("Audio wire header, preskip and bounds OK");
 }
}
