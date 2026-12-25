package com.tvbridge.client;

import java.io.*;
import java.net.*;
import java.nio.*;
import java.nio.charset.StandardCharsets;
import java.util.*;
import javax.crypto.*;
import javax.crypto.spec.*;

/** Local, authenticated datagrams. Never feeds incomplete access units to the decoder. */
final class UdpFrames implements Closeable {
    static final int CHUNK=1168, MAX=8*1024*1024;
    final DatagramSocket socket;
    final InetAddress host;
    final SecretKeySpec key;
    final Cipher cipher;
    final byte[] packet=new byte[1201];
    long newest=0, delivered=0, losses=0, recovered=0;
    byte[] frame; boolean[] seen; byte[][] parity; int filled; boolean needIDR=true;
    UdpFrames(DatagramSocket socket, InetAddress host, String secret, String salt)throws Exception {
        if(salt==null||!salt.matches("[0-9a-f]{64}"))throw new IOException("UDP handshake unavailable");
        byte[] b=new byte[32]; for(int i=0;i<32;i++)b[i]=(byte)Integer.parseInt(salt.substring(i*2,i*2+2),16);
        Mac mac=Mac.getInstance("HmacSHA256");mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8),"HmacSHA256"));
        mac.update("TVBridge UDP v1|".getBytes(StandardCharsets.UTF_8));key=new SecretKeySpec(mac.doFinal(b),"AES");
        this.socket=socket;this.host=host;cipher=Cipher.getInstance("AES/GCM/NoPadding");socket.setSoTimeout(300);
    }
    byte[] next(long timeoutMs)throws Exception {
        long deadline=System.nanoTime()+timeoutMs*1_000_000L;
        while(System.nanoTime()<deadline){
            DatagramPacket p=new DatagramPacket(packet,packet.length);
            try{socket.receive(p);}catch(SocketTimeoutException e){continue;}
            if(!host.equals(p.getAddress()))continue;
            byte[] f=accept(packet,p.getLength());if(f!=null)return f;
        }
        throw new SocketTimeoutException("UDP: no complete decodable frame");
    }
    byte[] accept(byte[] b,int len)throws Exception {
        if(len<33||len>1200||b[0]!='T'||b[1]!='V'||b[2]!='B'||b[3]!='1')return null;
        ByteBuffer h=ByteBuffer.wrap(b,0,16);h.position(4);long seq=Integer.toUnsignedLong(h.getInt());int part=h.getShort()&65535,count=h.getShort()&65535,size=h.getInt();
        boolean fec=(part&0x8000)!=0;int group=fec?(part&0x7fff):part/8;
        if(seq==0||seq<newest||seq<=delivered||size<1||size>MAX||count!=(size+CHUNK-1)/CHUNK||(!fec&&part>=count)||(fec&&(group>=(count+7)/8||Math.min(8,count-group*8)<2)))return null;
        int bytes=fec?CHUNK:Math.min(CHUNK,size-part*CHUNK);if(len!=16+bytes+16)return null;
        byte[] nonce=new byte[12];System.arraycopy(b,4,nonce,4,6);byte[] plain;
        try{cipher.init(Cipher.DECRYPT_MODE,key,new GCMParameterSpec(128,nonce));cipher.updateAAD(b,0,16);plain=cipher.doFinal(b,16,len-16);}catch(AEADBadTagException e){return null;}
        if(seq>newest){
            if((newest!=0&&seq!=newest+1)||(frame!=null&&filled!=seen.length)){needIDR=true;losses++;}
            newest=seq;frame=new byte[size];seen=new boolean[count];parity=new byte[(count+7)/8][];filled=0;
        }
        if(frame==null||frame.length!=size||seen.length!=count)return null;
        if(fec){if(parity[group]!=null)return null;parity[group]=plain;}
        else {if(seen[part])return null;System.arraycopy(plain,0,frame,part*CHUNK,bytes);seen[part]=true;filled++;}
        recover(group);
        if(filled!=count)return null;
        byte[] out=frame;frame=null;delivered=seq;
        if(needIDR){if(!recovery(out))return null;needIDR=false;}
        return out;
    }
    private void recover(int group){
        if(parity[group]==null)return;int start=group*8,end=Math.min(start+8,seen.length),missing=-1;
        for(int j=start;j<end;j++)if(!seen[j]){if(missing!=-1)return;missing=j;}
        if(missing<0)return;byte[] b=parity[group].clone();
        for(int j=start;j<end;j++)if(j!=missing){int n=Math.min(CHUNK,frame.length-j*CHUNK);for(int k=0;k<n;k++)b[k]^=frame[j*CHUNK+k];}
        System.arraycopy(b,0,frame,missing*CHUNK,Math.min(CHUNK,frame.length-missing*CHUNK));seen[missing]=true;filled++;recovered++;
    }
    static boolean recovery(byte[] b){boolean s=false,p=false,i=false;for(int n=0;n+4<b.length;n++)if(b[n]==0&&b[n+1]==0&&b[n+2]==0&&b[n+3]==1){int t=b[n+4]&31;s|=t==7;p|=t==8;i|=t==5;n+=3;}return s&&p&&i;}
    @Override public void close(){socket.close();}
}
