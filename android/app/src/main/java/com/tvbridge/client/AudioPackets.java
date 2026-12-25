package com.tvbridge.client;
import java.io.*;
import java.nio.*;
import java.nio.charset.StandardCharsets;

/** Length-prefixed OpusHead followed by 10 ms raw Opus packets. */
final class AudioPackets {
    static byte[] read(DataInputStream in, int max) throws IOException {
        int n=in.readInt(); if(n<1||n>max)throw new IOException("Invalid audio packet length");
        byte[] p=new byte[n];in.readFully(p);return p;
    }
    static byte[] head(DataInputStream in) throws IOException {
        byte[] h=read(in,19);
        if(h.length!=19||!new String(h,0,8,StandardCharsets.US_ASCII).equals("OpusHead")||h[8]!=1||h[9]!=2||h[18]!=0)throw new IOException("Unsupported Opus header");
        return h;
    }
    static long preSkipNs(byte[] h){return ((h[10]&255)|((h[11]&255)<<8))*1000000000L/48000;}
    static ByteBuffer ns(long value){ByteBuffer b=ByteBuffer.allocate(8).order(ByteOrder.nativeOrder());b.putLong(value);b.flip();return b;}
}
