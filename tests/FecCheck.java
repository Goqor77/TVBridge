package com.tvbridge.client;
import java.nio.file.*;import java.net.*;import java.util.*;
public class FecCheck {public static void main(String[] args)throws Exception {
 List<String> l=Files.readAllLines(Paths.get(args[0]));byte[] p=UdpCheck.hex(l.get(0)),d=UdpCheck.hex(l.get(1)),expected=UdpCheck.hex(l.get(2));
 try(UdpFrames u=new UdpFrames(new DatagramSocket(),InetAddress.getLoopbackAddress(),"a".repeat(32),"0".repeat(64))){byte[] bad=p.clone();bad[bad.length-1]^=1;UdpCheck.check(u.accept(bad,bad.length)==null);UdpCheck.check(u.accept(p,p.length)==null);UdpCheck.check(Arrays.equals(expected,u.accept(d,d.length)));UdpCheck.check(u.recovered==1);UdpCheck.check(u.accept(p,p.length)==null);}
 FramePacer f=new FramePacer(60);UdpCheck.check(f.target(0)==0);UdpCheck.check(f.target(1)==16666666L);UdpCheck.check(f.target(2)==-1);UdpCheck.check(f.target(100000000)==100000000);System.out.println("FEC recovery, authenticated parity, duplicate rejection, bounded pacing passed");}}
